{
  description = "upda flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable-small";
    flake-parts.url = "github:hercules-ci/flake-parts";
    versync = {
      url = "git+https://git.myservermanager.com/varakh/versync?ref=refs/tags/v0.2.0";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      flake-parts,
      nixpkgs,
      self,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      perSystem =
        {
          pkgs,
          config,
          inputs',
          ...
        }:
        let
          version = "9.0.1";
          frontend = pkgs.stdenv.mkDerivation (finalAttrs: {
            pname = "upda-ui";
            inherit version;
            src = ./internal/server/web;

            nativeBuildInputs = with pkgs; [
              nodejs_24
              pnpm_12
              pnpmConfigHook
            ];

            pnpmDeps = pkgs.fetchPnpmDeps {
              inherit (finalAttrs)
                pname
                version
                src
                ;
              fetcherVersion = 4;
              hash = "sha256-1usNXQnWasahxTpggAzkf9DUO+glGiK3nXU+ycO9dng=";
            };

            buildPhase = ''
              pnpm build
              rm -rf build/conf
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p $out
              cp -r build $out/
              runHook postInstall
            '';
          });
        in
        {
          packages.frontend = frontend;

          packages.server = pkgs.buildGoModule {
            pname = "upda";
            inherit version;
            src = pkgs.lib.cleanSourceWith {
              src = ./.;
              filter = path: type: !(type == "directory" && builtins.baseNameOf path == "node_modules");
            };
            go = pkgs.go_1_27;
            tags = [ "prod" ];
            doCheck = false;
            env.CGO_ENABLED = "0";
            ldflags = [
              "-s"
              "-w"
            ];
            vendorHash = "sha256-GQxzOoJX9HPhRMwck+mewwMyk7Kiafwkkg4ZXHgTlR8=";

            preBuild = ''
              mkdir -p internal/server/web
              cp -r ${frontend}/build internal/server/web
            '';
            buildInputs = [ frontend ];
          };

          packages.default = config.packages.server;

          packages.oci = pkgs.dockerTools.buildLayeredImage {
            name = "upda";
            tag = "build";
            contents = [ pkgs.cacert ];
            config = {
              Entrypoint = [ "${config.packages.server}/bin/upda" ];
              Cmd = [
                "server"
                "serve"
              ];
              User = "65532:0";
              Env = [
                "SERVER_LISTEN=0.0.0.0"
                "SERVER_PORT=8080"
                "PROMETHEUS_LISTEN=0.0.0.0"
                "SSL_CERT_FILE=${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt"
              ];
              ExposedPorts = {
                "8080/tcp" = { };
                "9090/tcp" = { };
              };
              Labels = {
                "org.opencontainers.image.authors" = "Varakh";
                "org.opencontainers.image.vendor" = "Varakh";
                "org.opencontainers.image.title" = "upda";
                "org.opencontainers.image.description" = "upda";
                "org.opencontainers.image.source" = "https://git.myservermanager.com/varakh/upda";
              };
            };
          };

          devShells.default = pkgs.mkShell {
            packages = with pkgs; [
              curl
              git-cliff
              gnumake
              go_1_27
              golangci-lint
              govulncheck
              grype
              jq
              kubernetes-helm
              nodejs_24
              openssh
              pnpm_12
              inputs'.versync.packages.default
            ];
            # @playwright/test in package.json must have the same version as playwright-driver
            PLAYWRIGHT_BROWSERS_PATH = pkgs.playwright-driver.browsers-chromium;
            PLAYWRIGHT_SKIP_VALIDATE_HOST_REQUIREMENTS = "true";
          };
        };

      flake = {
        nixosModules.default = import ./nix/module.nix {
          inherit self;
          lib = nixpkgs.lib;
        };
      };
    };
}
