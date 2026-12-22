// Package matrix implements the Matrix appservice side of the bridge.
// It manages the appservice lifecycle, ghost users for Minecraft players,
// and bidirectional message routing.
package matrix

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"

	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/appservice"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"github.com/johannes/mmbridge/internal/config"
	"github.com/johannes/mmbridge/internal/mojang"
)

// MessageHandler is called when a real Matrix user sends a message to the bridged room.
// Parameters: sender display name, Matrix ID (e.g. @user:example.com), message body, reply-to sender (empty if not a reply).
type MessageHandler func(sender string, mxid string, body string, replyTo string)

// Service manages the Matrix appservice connection.
type Service struct {
	cfg       *config.MatrixConfig
	as        *appservice.AppService
	processor *appservice.EventProcessor
	log       *slog.Logger

	// Ghost user intents, keyed by lowercase Minecraft player name.
	ghosts   map[string]*appservice.IntentAPI
	ghostsMu sync.Mutex

	// Callback for messages coming from Matrix into Minecraft.
	onMessage MessageHandler

	roomID id.RoomID
}

// NewService creates a new Matrix appservice service.
func NewService(cfg *config.MatrixConfig, logger *slog.Logger) (*Service, error) {
	reg := appservice.CreateRegistration()
	reg.ID = cfg.AppserviceID
	reg.AppToken = cfg.AppserviceToken
	reg.ServerToken = cfg.HomeserverToken
	reg.SenderLocalpart = cfg.BotUsername

	// Register the ghost user namespace.
	ghostRegex := fmt.Sprintf("@%s.*:%s", regexp.QuoteMeta(cfg.UserPrefix), regexp.QuoteMeta(cfg.Domain))
	reg.Namespaces.UserIDs.Register(regexp.MustCompile(ghostRegex), true)

	// Parse listen address into host and port.
	host, port, err := parseListenAddress(cfg.ListenAddress)
	if err != nil {
		return nil, fmt.Errorf("matrix: invalid listen_address %q: %w", cfg.ListenAddress, err)
	}

	as, err := appservice.CreateFull(appservice.CreateOpts{
		Registration:     reg,
		HomeserverDomain: cfg.Domain,
		HomeserverURL:    cfg.Homeserver,
		HostConfig: appservice.HostConfig{
			Hostname: host,
			Port:     port,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("matrix: create appservice: %w", err)
	}

	s := &Service{
		cfg:    cfg,
		as:     as,
		log:    logger,
		ghosts: make(map[string]*appservice.IntentAPI),
		roomID: id.RoomID(cfg.RoomID),
	}

	// Set up event processing.
	s.processor = appservice.NewEventProcessor(as)
	s.processor.On(event.EventMessage, s.handleMatrixMessage)

	return s, nil
}

// SetMessageHandler sets the callback invoked when a real Matrix user sends a message.
func (s *Service) SetMessageHandler(h MessageHandler) {
	s.onMessage = h
}

// Start starts the appservice HTTP listener and event processor.
// It blocks until the context is cancelled.
func (s *Service) Start(ctx context.Context) error {
	s.log.Info("starting matrix appservice",
		"listen", s.cfg.ListenAddress,
		"bot", fmt.Sprintf("@%s:%s", s.cfg.BotUsername, s.cfg.Domain),
	)

	// Ensure bot is registered and in the room.
	bot := s.as.BotIntent()
	if err := bot.EnsureRegistered(ctx); err != nil {
		s.log.Warn("bot registration (may already exist)", "error", err)
	}
	if err := bot.EnsureJoined(ctx, s.roomID); err != nil {
		s.log.Warn("bot join room (may already be joined)", "error", err)
	}
	if err := bot.SetPresence(ctx, mautrix.ReqPresence{Presence: event.PresenceOnline}); err != nil {
		s.log.Warn("bot presence", "error", err)
	}

	if err := bot.SetDisplayName(ctx, "Minecraft Bridge"); err != nil {
		s.log.Warn("bot display name", "error", err)
	}

	go s.processor.Start(ctx)
	go s.as.Start()

	<-ctx.Done()

	if err := bot.SetPresence(ctx, mautrix.ReqPresence{Presence: event.PresenceOffline}); err != nil {
		s.log.Warn("bot presence", "error", err)
	}

	s.as.Stop()
	s.processor.Stop()
	return ctx.Err()
}

// SendMessage sends a chat message to the Matrix room as a Minecraft player ghost.
func (s *Service) SendMessage(ctx context.Context, player, message string) error {
	intent, err := s.getOrCreateGhost(ctx, player)
	if err != nil {
		return fmt.Errorf("matrix: ghost for %s: %w", player, err)
	}

	_, err = intent.SendText(ctx, s.roomID, message)
	if err != nil {
		return fmt.Errorf("matrix: send message as %s: %w", player, err)
	}
	return nil
}

// SendEmote sends an emote (action) to the Matrix room as a Minecraft player ghost.
func (s *Service) SendEmote(ctx context.Context, player, message string) error {
	intent, err := s.getOrCreateGhost(ctx, player)
	if err != nil {
		return fmt.Errorf("matrix: ghost for %s: %w", player, err)
	}

	_, err = intent.SendMessageEvent(ctx, s.roomID, event.EventMessage, &event.MessageEventContent{
		MsgType: event.MsgEmote,
		Body:    message,
	})
	if err != nil {
		return fmt.Errorf("matrix: send emote as %s: %w", player, err)
	}
	return nil
}

// SendNotice sends a notice (system message) to the Matrix room as the bot.
func (s *Service) SendNotice(ctx context.Context, message string) error {
	_, err := s.as.BotIntent().SendNotice(ctx, s.roomID, message)
	if err != nil {
		return fmt.Errorf("matrix: send notice: %w", err)
	}
	return nil
}

// SendNoticeHTML sends a notice (system message) to the Matrix room as the
// bot with an HTML formatted body in addition to the plain text fallback.
// Callers are responsible for escaping user-provided text in htmlBody.
func (s *Service) SendNoticeHTML(ctx context.Context, body, htmlBody string) error {
	_, err := s.as.BotIntent().SendMessageEvent(ctx, s.roomID, event.EventMessage, &event.MessageEventContent{
		MsgType:       event.MsgNotice,
		Body:          body,
		Format:        event.FormatHTML,
		FormattedBody: htmlBody,
	})
	if err != nil {
		return fmt.Errorf("matrix: send notice: %w", err)
	}
	return nil
}

// handleMatrixMessage processes incoming Matrix messages and forwards them to Minecraft.
func (s *Service) handleMatrixMessage(ctx context.Context, evt *event.Event) {
	s.log.Debug("matrix event received",
		"sender", evt.Sender,
		"room", evt.RoomID,
		"type", evt.Type.Type,
	)

	// Ignore messages from our own bot or ghost users.
	if s.isOwnUser(evt.Sender) {
		s.log.Debug("ignoring own user", "sender", evt.Sender)
		return
	}

	// Only handle messages in our bridged room.
	if evt.RoomID != s.roomID {
		s.log.Debug("ignoring wrong room", "got", evt.RoomID, "want", s.roomID)
		return
	}

	// Ensure content is parsed. If already parsed, the error is harmless.
	_ = evt.Content.ParseRaw(evt.Type)

	content := evt.Content.AsMessage()
	if content == nil {
		s.log.Debug("event content is not a message (nil)")
		return
	}

	s.log.Debug("message content", "msgtype", content.MsgType, "body", content.Body)

	if content.MsgType != event.MsgText {
		s.log.Debug("ignoring non-text message", "msgtype", content.MsgType)
		return
	}

	// Check if this is a reply to another message
	replyTo := ""
	if content.RelatesTo != nil && content.RelatesTo.InReplyTo != nil {
		// This is a reply, try to get the original sender
		replyTo = s.getReplySender(ctx, content.RelatesTo.InReplyTo.EventID)
	}

	displayName := s.getDisplayName(ctx, evt.Sender)

	s.log.Debug("matrix->mc", "sender", displayName, "body", content.Body, "reply_to", replyTo)

	if s.onMessage != nil {
		s.onMessage(displayName, string(evt.Sender), content.Body, replyTo)
	}
}

// isOwnUser checks if a user ID belongs to the bridge (bot or ghost).
func (s *Service) isOwnUser(userID id.UserID) bool {
	localpart, domain, err := userID.Parse()
	if err != nil {
		return false
	}
	if domain != s.cfg.Domain {
		return false
	}
	if localpart == s.cfg.BotUsername {
		return true
	}
	if strings.HasPrefix(localpart, s.cfg.UserPrefix) {
		return true
	}
	return false
}

// getDisplayName fetches the display name of a Matrix user.
func (s *Service) getDisplayName(ctx context.Context, userID id.UserID) string {
	resp, err := s.as.BotIntent().GetDisplayName(ctx, userID)
	if err != nil || resp.DisplayName == "" {
		localpart, _, _ := userID.Parse()
		return localpart
	}
	return resp.DisplayName
}

// getReplySender fetches the sender of the event being replied to.
// Returns an empty string if the event cannot be found or has no sender.
func (s *Service) getReplySender(ctx context.Context, eventID id.EventID) string {
	// Try to get the original event from the room
	evt, err := s.as.BotIntent().GetEvent(ctx, s.roomID, eventID)
	if err != nil {
		s.log.Debug("could not fetch reply parent event", "event_id", eventID, "error", err)
		return ""
	}

	// Check if the event has a sender
	if evt.Sender == "" {
		return ""
	}

	// Get the display name of the original sender
	return s.getDisplayName(ctx, evt.Sender)
}

func (s *Service) updateAvatar(ctx context.Context, avatar []byte, ghost *appservice.IntentAPI) error {
	req := mautrix.ReqUploadMedia{
		ContentBytes: avatar,
		ContentType:  "image/png",
	}
	resp, err := ghost.UploadMedia(ctx, req)
	if err != nil {
		return fmt.Errorf("upload media: %w", err)
	}

	if err = ghost.SetAvatarURL(ctx, resp.ContentURI); err != nil {
		return fmt.Errorf("set avatar: %w", err)
	}

	s.log.Info("updated avatar", "userid", ghost.UserID)

	return nil
}

// updateAvatarIfNeeded uploads a profile picture to the ghost if:
// it does not exist, or does not match what the Minecraft API says (i.e. updated)
func (s *Service) updateAvatarIfNeeded(ctx context.Context, playerName string, ghost *appservice.IntentAPI) error {
	s.log.Debug("checking if ghost needs avatar update", "player", playerName)
	// Step 1: check if the player has a skin on Minecraft's account servers.
	pdata, err := mojang.GetPlayer(playerName)
	if err != nil {
		return fmt.Errorf("could not fetch player data for %s: %w", playerName, err)
	}

	face, err := pdata.GetFacePNG(1024)
	if err != nil {
		return fmt.Errorf("could not generate player face PNG for %s: %w", playerName, err)
	}

	// Step 2: check if the player has an avatar on Matrix
	avatarURL, err := ghost.GetOwnAvatarURL(ctx)
	if err != nil {
		return fmt.Errorf("could not get Matrix avatar URL for %s: %w", ghost.UserID, err)
	}

	// Immediately update the avatar if none is set and we have the data
	if avatarURL.IsEmpty() {
		return s.updateAvatar(ctx, face, ghost)
	}

	// Otherwise, check if the avatar matches what Minecraft reports.
	data, err := ghost.DownloadBytes(ctx, avatarURL)
	if err != nil {
		return fmt.Errorf("could not download player avatar for %s: %w", ghost.UserID, err)
	}

	if !bytes.Equal(data, face) {
		return s.updateAvatar(ctx, face, ghost)
	} else {
		s.log.Debug("Matrix avatar and skin are identical")
	}

	return nil
}

// getOrCreateGhost returns (and lazily provisions) an intent for a Minecraft player ghost.
func (s *Service) getOrCreateGhost(ctx context.Context, player string) (*appservice.IntentAPI, error) {
	key := strings.ToLower(player)

	s.ghostsMu.Lock()
	intent, ok := s.ghosts[key]
	s.ghostsMu.Unlock()
	if ok {
		return intent, nil
	}

	localpart := s.cfg.UserPrefix + strings.ToLower(player)
	userID := id.NewUserID(localpart, s.cfg.Domain)
	intent = s.as.Intent(userID)

	if err := intent.EnsureRegistered(ctx); err != nil {
		s.log.Debug("ghost register (may already exist)", "player", player, "error", err)
	}

	if err := intent.SetDisplayName(ctx, player); err != nil {
		s.log.Warn("ghost set display name", "player", player, "error", err)
	}

	// Update the profile picture in the background
	go func() {
		if err := s.updateAvatarIfNeeded(ctx, player, intent); err != nil {
			s.log.Warn("updating ghost avatar", "player", player, "error", err)
		}
	}()

	if err := intent.EnsureJoined(ctx, s.roomID); err != nil {
		return nil, fmt.Errorf("ghost join room: %w", err)
	}

	s.ghostsMu.Lock()
	s.ghosts[key] = intent
	s.ghostsMu.Unlock()

	s.log.Info("provisioned ghost user", "player", player, "mxid", userID)
	return intent, nil
}

// SetOnline sets a players status to online or offline.
func (s *Service) SetOnline(ctx context.Context, player string, online bool) error {
	intent, err := s.getOrCreateGhost(ctx, player)
	if err != nil {
		return fmt.Errorf("getting ghost: %w", err)
	}

	var p event.Presence
	if online {
		p = event.PresenceOnline
	} else {
		p = event.PresenceOffline
	}
	if err := intent.SetPresence(ctx, mautrix.ReqPresence{Presence: p}); err != nil {
		return fmt.Errorf("setting presence: %w", err)
	}

	return nil
}

// parseListenAddress splits ":8009" or "0.0.0.0:8009" into host and port.
func parseListenAddress(addr string) (string, uint16, error) {
	// Handle ":port" form
	if strings.HasPrefix(addr, ":") {
		var port uint16
		_, err := fmt.Sscanf(addr, ":%d", &port)
		if err != nil {
			return "", 0, fmt.Errorf("parse port: %w", err)
		}
		return "0.0.0.0", port, nil
	}

	// Handle "host:port" form
	parts := strings.SplitN(addr, ":", 2)
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("expected host:port, got %q", addr)
	}
	var port uint16
	_, err := fmt.Sscanf(parts[1], "%d", &port)
	if err != nil {
		return "", 0, fmt.Errorf("parse port: %w", err)
	}
	return parts[0], port, nil
}
