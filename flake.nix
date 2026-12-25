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
          mmbridge = pkgs.buildGoModule {
            pname = "mmbridge";
            version = "0.1.0"; # x-release-please-version
            src = ./.;
            vendorHash = "sha256-mlvFQITLCV87TCII7WbZaDrTqtPdt2vqhOqjAs1DzGo=";
            subPackages = [ "cmd/mmbridge" ];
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
      }
    )
    // {
      nixosModules = {
        mmbridge = import ./module.nix self;
        default = self.nixosModules.mmbridge;
      };
    };
}
