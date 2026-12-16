{
  description = "Renovate-style dependency update pull requests from one static binary";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  outputs =
    { self, nixpkgs }:
    let
      # The release binaries per Nix system. deps' nix manager moves the urls, hashes and the
      # version to each new release in one pull request.
      version = "0.20.0";
      downloads = {
        x86_64-linux = {
          url = "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_linux_amd64.tar.xz";
          hash = "sha256-FCwVCBr688k/C7p/s4GqyEKNtE3wTnHnS2LB0oSxF5s=";
        };
        aarch64-linux = {
          url = "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_linux_arm64.tar.xz";
          hash = "sha256-JaJhbfGTfeIa1h67KjgXFNiOpTlPCKyzIf2gzq4Lr+k=";
        };
        x86_64-darwin = {
          url = "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_darwin_amd64.tar.xz";
          hash = "sha256-U1S3UVYdGg7xXCd8eFgWqKqJZvY1dMuc+272t0C1KCI=";
        };
        aarch64-darwin = {
          url = "https://github.com/open-component-model/deps/releases/download/v0.20.0/deps_darwin_arm64.tar.xz";
          hash = "sha256-xWlxEqAS249iVS3iSswT9rZUD1W+f/3zTcdjaZNU6Xo=";
        };
      };
      systems = builtins.attrNames downloads;
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      package =
        pkgs:
        pkgs.stdenvNoCC.mkDerivation {
          pname = "deps";
          inherit version;
          src = pkgs.fetchurl downloads.${pkgs.stdenv.hostPlatform.system};
          sourceRoot = ".";
          nativeBuildInputs = [ pkgs.installShellFiles ];
          installPhase = ''
            runHook preInstall
            install -Dm755 deps "$out/bin/deps"
            installShellCompletion --cmd deps \
              --bash completions/deps.bash \
              --zsh completions/_deps \
              --fish completions/deps.fish
            # Renovate's built-in presets (AGPL-3.0-only), read by deps at run time; releases up
            # to v0.20.0 have no renovate/, and deps then downloads the file it needs.
            if [ -d renovate ]; then
              install -Dm644 -t "$out/share/deps/renovate" renovate/*
            fi
            runHook postInstall
          '';
          doInstallCheck = pkgs.stdenv.buildPlatform.canExecute pkgs.stdenv.hostPlatform;
          installCheckPhase = ''
            [ "$("$out/bin/deps" version)" = "v${version}" ]
          '';
          meta = {
            description = "Renovate-style dependency update pull requests from one static binary";
            homepage = "https://github.com/open-component-model/deps";
            license = with pkgs.lib.licenses; [
              asl20
              agpl3Only
            ];
            mainProgram = "deps";
            platforms = systems;
            sourceProvenance = [ pkgs.lib.sourceTypes.binaryNativeCode ];
          };
        };
    in
    {
      packages = forAllSystems (pkgs: rec {
        deps = package pkgs;
        default = deps;
      });
      overlays.default = final: _prev: { deps = package final; };
      apps = forAllSystems (pkgs: {
        default = {
          type = "app";
          program = "${self.packages.${pkgs.stdenv.hostPlatform.system}.default}/bin/deps";
          meta.description = "Run deps";
        };
      });
    };
}
