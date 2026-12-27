# mmbridge

[![CI](https://github.com/j0hax/mmbridge/actions/workflows/ci.yml/badge.svg)](https://github.com/j0hax/mmbridge/actions/workflows/ci.yml)

A daemon that bridges chat between a vanilla Minecraft Java Edition server and a [Matrix](https://matrix.org/) chat room, using the [Matrix Application Service API](https://spec.matrix.org/latest/application-service-api/).

## Features

### Minecraft to Matrix

- **Chat messages**: Player chat appears in Matrix as ghost users (e.g., `Steve` → `@mc_steve:example.com`)
- **Player avatars**: Ghost users automatically fetch and display the player's Minecraft skin as their Matrix avatar
- **Join/leave events**: Notifications when players join or leave the game (configurable via `relay_join_leave`)
- **Death messages**: Death notifications are relayed to Matrix (configurable via `relay_deaths`)
- **Advancements**: Advancement notifications are relayed to Matrix (configurable via `relay_advancements`)
- **Server messages**: Messages sent via `/say` or similar commands are relayed (configurable via `relay_server_messages`)

### Matrix to Minecraft

- **Text messages**: Matrix messages appear in Minecraft with a `[Matrix]` prefix
- **Ghost user mention formatting**: Mentions of ghost users (e.g., `@mc_steve:example.com`) are simplified to just the player name (e.g., `steve`)
- **Reply handling**: When a Matrix user replies to a message, it's displayed in Minecraft with a `(to X)` indicator showing who they're replying to
- **Markdown formatting**: A subset of Markdown is converted to Minecraft formatting codes:
  - `**bold**` → §l (bold)
  - `*italic*` → §o (italic)
  - `~~strikethrough~~` → §m (strikethrough)
  - `<u>underline</u>` → §n (underline)
- **Hover information**: Hovering over the `[Matrix]` prefix shows the sender's full Matrix ID

## How it works

**Minecraft to Matrix:**

- Tails the server's `latest.log` to detect chat messages, join/leave, death, and advancement events
- Chat messages appear in the Matrix room via ghost users (e.g. player `Steve` sends as `@mc_steve:example.com`)
- Join/leave, death, and advancement events are sent as bot notices

**Matrix to Minecraft:**

- Receives events from the homeserver via the appservice HTTP listener
- Forwards messages to the Minecraft server using RCON `tellraw`, displayed as `[Matrix] <username> message`
- Hovering over the username in-game shows the sender's full Matrix ID


## Requirements

- A Minecraft Java Edition server with RCON enabled
- A Matrix homeserver that supports application services (e.g. Synapse, Conduit, Dendrite)

## Installation

### Nix flake (NixOS)

Add mmbridge as a flake input and import the module:

```nix
# flake.nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    mmbridge = {
      url = "github:j0hax/mmbridge";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { nixpkgs, mmbridge, ... }: {
    nixosConfigurations.myserver = nixpkgs.lib.nixosSystem {
      system = "x86_64-linux";
      modules = [
        ./configuration.nix
        mmbridge.nixosModules.default
      ];
    };
  };
}
```

Then configure the service:

```nix
# configuration.nix
{
  services.mmbridge = {
    enable = true;
    matrix = {
      homeserver = "https://matrix.example.com";
      domain = "example.com";
      appserviceTokenFile = "/run/secrets/mmbridge-as-token";
      homeserverTokenFile = "/run/secrets/mmbridge-hs-token";
      roomId = "!yourRoomId:example.com";
    };
  };
}
```

Secrets are loaded via systemd `LoadCredential` and never enter the Nix store. Point the `*File` options at files managed by your preferred secrets tool (sops-nix, agenix, etc.).

### From source

```sh
go build ./cmd/mmbridge/
```

### Docker

Images are published to `ghcr.io/j0hax/mmbridge`: `latest` follows `main`, release tags get `X.Y.Z` (plus `X.Y`/`X`), and a weekly rebuild keeps the image current with patched base images. Every published image is signed with [cosign](https://github.com/sigstore/cosign).

The image is distroless and runs as an unprivileged user; mount the configuration and the server log:

```sh
docker run -d --name mmbridge \
  -v ./config.yaml:/config.yaml:ro \
  -v /var/lib/minecraft/logs/latest.log:/minecraft/logs/latest.log:ro \
  ghcr.io/j0hax/mmbridge:latest \
  -config /config.yaml
```

RCON is the recommended transport for containers: FIFO mode needs a named pipe shared with the Minecraft server container via a volume, which is awkward to set up. The homeserver reaches the appservice listener over the network — make sure that port is reachable from the homeserver (publish it if the homeserver runs outside the container network).

## Manual setup

1. **Enable RCON** on your Minecraft server in `server.properties` *or* configure a Pipe to `stdin` (default on NixOS)

   ```properties
   enable-rcon=true
   rcon.port=25575
   rcon.password=your-secret-password
   ```

2. **Copy and edit the config:**

   ```sh
   cp config.example.yaml config.yaml
   # edit config.yaml with your values
   ```

3. **Generate the appservice registration** and register it with your homeserver:

   ```sh
   ./mmbridge -generate-reg -config config.yaml > registration.yaml
   ```

   Add the path to `registration.yaml` to your homeserver's `app_service_config_files` list, then restart the homeserver.

4. **Run the bridge:**

   ```sh
   ./mmbridge -config config.yaml
   ```

   Use `-log-level debug` for verbose output.

## Configuration

See [`config.example.yaml`](config.example.yaml) for all available options with comments.

Secrets can be provided inline in the YAML (`rcon_password`, `as_token`, `hs_token`) or read from files at startup (`rcon_password_file`, `as_token_file`, `hs_token_file`). The file variants take precedence when the inline value is empty.



## License

AGPLv3

### Note

This project was bootstrapped with the assistance of AI and reviewed/extended by humans.
