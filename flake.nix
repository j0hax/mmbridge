{
  description = "mmbridge - Minecraft to Matrix chat bridge daemon";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages = {
          mmbridge =
            let
              # The version follows the checked-out git revision, so every
              # build identifies its exact source; the fallbacks cover dirty
              # and non-git trees. ldflags feed it to the -version flag.
              version =
                if self ? shortRev then self.shortRev
                else if self ? dirtyShortRev then self.dirtyShortRev
                else "dev";
            in
            pkgs.buildGoModule {
              pname = "mmbridge";
              inherit version;
              src = ./.;
              vendorHash = "sha256-JSNT5MXITIBuSKLwdYuA4iaYG2x1fT3iMfbo1XmT2Ec=";
              subPackages = [ "cmd/mmbridge" ];
              ldflags = [ "-s" "-w" "-X main.version=${version}" ];
              # mautrix >= 0.34 imports the experimental encoding/json/v2, which
              # Go 1.26 only exposes when the jsonv2 experiment is enabled.
              env.GOEXPERIMENT = "jsonv2";
              meta = {
                description = "Minecraft to Matrix chat bridge using RCON and the Matrix Application Service API";
                mainProgram = "mmbridge";
              };
            };
          default = self.packages.${system}.mmbridge;
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
          ];
        };

        checks = {
          # Evaluates the NixOS module against a small configuration and
          # asserts the generated systemd unit and the YAML config file
          # rendered purely from module options look right. Caught here
          # instead of at the first production deployment.
          nixos-module =
            let
              probe = nixpkgs.lib.nixosSystem {
                inherit system;
                modules = [
                  self.nixosModules.mmbridge
                  {
                    services.mmbridge = {
                      enable = true;
                      minecraft.rconAddress = "localhost:25575";
                      minecraft.rconPasswordFile = "/run/secrets/rcon_password";
                      matrix.homeserver = "https://matrix.example.org";
                      matrix.domain = "example.org";
                      matrix.appserviceTokenFile = "/run/secrets/as_token";
                      matrix.homeserverTokenFile = "/run/secrets/hs_token";
                      matrix.roomId = "!bridge:example.org";
                    };
                  }
                ];
              };
            in
            pkgs.runCommand "mmbridge-nixos-module"
              {
                unit = "${probe.config.systemd.units."mmbridge.service".unit}/mmbridge.service";
              }
              ''
                set -euo pipefail

                # The systemd unit rendered by the module.
                grep -q 'ExecStart=.*-config /nix/store/' "$unit"
                grep -q 'ExecStart=.*-log-level info' "$unit"
                grep -q 'LoadCredential=rcon_password:/run/secrets/rcon_password' "$unit"
                grep -q 'LoadCredential=as_token:/run/secrets/as_token' "$unit"
                grep -q 'LoadCredential=hs_token:/run/secrets/hs_token' "$unit"
                grep -q 'ProtectSystem=strict' "$unit"
                grep -q 'NoNewPrivileges=true' "$unit"
                grep -q 'WantedBy=multi-user.target' "$unit"

                # The YAML config the module generates. Its store path is
                # extracted from ExecStart so this fails when the wiring
                # between unit and config changes.
                config=$(sed -n -E 's/^ExecStart=.*-config ([^ ]+) -log-level.*/\1/p' "$unit")
                test -n "$config"
                grep -q 'rcon_address: localhost:25575' "$config"
                grep -q 'rcon_password_file: /run/credentials/mmbridge.service/rcon_password' "$config"
                grep -q "room_id: '!bridge:example.org'" "$config"
                grep -q 'as_token_file: /run/credentials/mmbridge.service/as_token' "$config"
                grep -q 'relay_server_messages: true' "$config"
                touch "$out"
              '';
        };
      }
    )
    // {
      nixosModules = {
        mmbridge = import ./module.nix self;
        default = self.nixosModules.mmbridge;
      };
    };
}
