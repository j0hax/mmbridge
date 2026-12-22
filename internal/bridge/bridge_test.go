package bridge

import (
	"strings"
	"testing"

	"github.com/johannes/mmbridge/internal/config"
	"github.com/johannes/mmbridge/internal/logtail"
)

func TestJSONEscape(t *testing.T) {
	tests := map[string]string{
		"plain text":          "plain text",
		`say "hello"`:         `say \"hello\"`,
		`C:\path\to\file`:     `C:\\path\\to\\file`,
		`quote " and \ slash`: `quote \" and \\ slash`,
		"ümlaut":              "ümlaut",
	}

	for in, want := range tests {
		if got := jsonEscape(in); got != want {
			t.Errorf("jsonEscape(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReplaceGhostMentions(t *testing.T) {
	cfg := &config.Config{
		Matrix: config.MatrixConfig{
			UserPrefix: "mc_",
			Domain:     "example.com",
		},
	}

	b := &Bridge{
		cfg: cfg,
	}

	tests := map[string]string{
		// Basic mentions
		"Hello @mc_steve:example.com":                             "Hello steve",
		"@mc_steve:example.com joined":                            "steve joined",
		"Multiple @mc_steve:example.com and @mc_alex:example.com": "Multiple steve and alex",
		"No mention here":                                         "No mention here",
		"@mc_Player123:example.com":                               "Player123",
		"@mc_player_with_underscore:example.com":                  "player_with_underscore",

		// Case-insensitive matching
		"@MC_Steve:example.com": "Steve",
		"@Mc_Steve:example.com": "Steve",
		"@mc_STEVE:example.com": "STEVE",

		// Word boundary - should NOT match partial strings
		"@mc_steve:example.comextra": "@mc_steve:example.comextra",
		"@mc_steve:example.com.":     "steve.",
		"@mc_steve:example.com!":     "steve!",
		"@mc_steve:example.com ":     "steve ",

		// Wrong prefix or domain - should NOT be replaced
		"@wrong_prefix_steve:example.com": "@wrong_prefix_steve:example.com",
		"@mc_steve:wrongdomain.com":       "@mc_steve:wrongdomain.com",

		// Position variations
		"Before @mc_steve:example.com after": "Before steve after",
		"@mc_steve:example.com":              "steve",
		"End @mc_steve:example.com":          "End steve",
	}

	for in, want := range tests {
		if got := b.replaceGhostMentions(in); got != want {
			t.Errorf("replaceGhostMentions(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAdvancementNotice(t *testing.T) {
	tests := []struct {
		name         string
		kind         string
		player       string
		title        string
		wantPlain    string
		wantHTMLBody string
	}{
		{
			name:         "advancement",
			kind:         logtail.KindAdvancement,
			player:       "Steve",
			title:        "Stone Age",
			wantPlain:    "Steve has made the advancement [Stone Age]",
			wantHTMLBody: "Steve has made the advancement <strong>[Stone Age]</strong>",
		},
		{
			name:         "goal",
			kind:         logtail.KindGoal,
			player:       "j0hax",
			title:        "Beaconator",
			wantPlain:    "j0hax has reached the goal [Beaconator]",
			wantHTMLBody: "j0hax has reached the goal <strong>[Beaconator]</strong>",
		},
		{
			name:         "challenge",
			kind:         logtail.KindChallenge,
			player:       "Alex",
			title:        "Monsters Hunted",
			wantPlain:    "Alex has completed the challenge [Monsters Hunted]",
			wantHTMLBody: "Alex has completed the challenge <strong>[Monsters Hunted]</strong>",
		},
		{
			name:         "unknown kind falls back to advancement wording",
			kind:         "custom",
			player:       "Steve",
			title:        "Stone Age",
			wantPlain:    "Steve has made the advancement [Stone Age]",
			wantHTMLBody: "Steve has made the advancement <strong>[Stone Age]</strong>",
		},
		{
			name:         "HTML escaping in title",
			kind:         logtail.KindGoal,
			player:       "Steve",
			title:        "Fire & Ice <deluxe>",
			wantPlain:    "Steve has reached the goal [Fire & Ice <deluxe>]",
			wantHTMLBody: "Steve has reached the goal <strong>[Fire &amp; Ice &lt;deluxe&gt;]</strong>",
		},
		{
			name:         "HTML escaping in player name",
			kind:         logtail.KindChallenge,
			player:       `R&D & <b>`,
			title:        "Monsters Hunted",
			wantPlain:    `R&D & <b> has completed the challenge [Monsters Hunted]`,
			wantHTMLBody: `R&amp;D &amp; &lt;b&gt; has completed the challenge <strong>[Monsters Hunted]</strong>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plain, htmlBody := advancementNotice(tt.kind, tt.player, tt.title)

			if plain != tt.wantPlain {
				t.Errorf("plain = %q, want %q", plain, tt.wantPlain)
			}
			if htmlBody != tt.wantHTMLBody {
				t.Errorf("htmlBody = %q, want %q", htmlBody, tt.wantHTMLBody)
			}
			if strings.Contains(plain, "<strong>") {
				t.Errorf("plain body %q contains HTML tags", plain)
			}
		})
	}
}
