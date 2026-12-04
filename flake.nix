{
  description = "ten - an idempotent dotfiles manager";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs }:
    let
      # Platforms goreleaser publishes binaries for, minus x86_64-darwin:
      # nixpkgs dropped it as of 26.11 (Intel Macs can use install.sh or
      # `go install` instead).
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      # The string `ten --version` reports. The Nix build sandbox has no .git,
      # so Go can't stamp VCS info itself; mirror the "(devel)+<rev>" format
      # cmd/ten/version.go produces for a local `go build` instead.
      tenVersion =
        if self ? rev then
          "(devel)+${builtins.substring 0 12 self.rev}"
        else if self ? dirtyRev then
          "(devel)+${builtins.substring 0 12 self.dirtyRev}-dirty"
        else
          "(devel)";

      # Derivation version (store path names can't contain parentheses).
      # Follows nixpkgs' "0-unstable-YYYY-MM-DD" convention for untagged builds.
      date = self.lastModifiedDate or "19700101000000";
      drvVersion =
        "0-unstable-"
        + builtins.concatStringsSep "-" [
          (builtins.substring 0 4 date)
          (builtins.substring 4 2 date)
          (builtins.substring 6 2 date)
        ];
    in
    {
      packages = forAllSystems (
        pkgs:
        let
          # Keep in sync with the go directive in go.mod, test/e2e/go.mod,
          # tools/go.mod and .go-version.
          go = pkgs.go_1_27;
          buildGoModule = pkgs.buildGoModule.override { inherit go; };
        in
        {
          ten = buildGoModule {
            pname = "ten";
            version = drvVersion;

            # Only what the build needs, so doc/CI edits don't trigger rebuilds.
            src = pkgs.lib.fileset.toSource {
              root = ./.;
              fileset = pkgs.lib.fileset.unions [
                ./go.mod
                ./go.sum
                ./cmd
                ./internal
              ];
            };

            # Update whenever go.mod/go.sum change: set to pkgs.lib.fakeHash,
            # run `nix build`, and copy the "got:" hash from the error.
            vendorHash = "sha256-f7cmgTwgkon4SbuR7RsKIALDH0l/5L0CFa4jF6xrGTM=";

            subPackages = [ "cmd/ten" ];

            env.CGO_ENABLED = "0";

            ldflags = [
              "-s"
              "-w"
              "-X main.buildVersion=${tenVersion}"
            ];

            # Unit tests write to the real filesystem, and on macOS the Nix
            # build sandbox is off by default, so they could touch the
            # builder's real $HOME. CI runs them instead. (The e2e tests are
            # a separate module under test/e2e, outside src, and need Docker.)
            doCheck = false;

            meta = {
              description = "Idempotent, declarative dotfiles manager";
              homepage = "https://github.com/rinsyan0518/ten";
              license = pkgs.lib.licenses.mit;
              mainProgram = "ten";
              platforms = systems;
            };
          };

          default = self.packages.${pkgs.stdenv.hostPlatform.system}.ten;
        }
      );

      devShells = forAllSystems (pkgs: {
        # golangci-lint and govulncheck are intentionally not provided here:
        # the Makefile runs the versions pinned in tools/go.mod via `go tool`,
        # keeping a single source of truth for their versions.
        default = pkgs.mkShell {
          packages = [
            pkgs.go_1_27
            pkgs.gnumake
          ];
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
