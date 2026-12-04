# Installation

English | [日本語](installation.ja.md)

Prebuilt binaries are published for Linux and macOS (amd64/arm64); Windows is not supported.

Just want to try it out? Run the install script, which downloads the latest release, verifies its checksum, and installs it to `$HOME/.local/bin` (override with `INSTALL_DIR`; pin a version with `TEN_VERSION`):

```bash
curl -fsSL https://raw.githubusercontent.com/rinsyan0518/ten/main/install.sh | sh
```

Or via Go:

```bash
go install github.com/rinsyan0518/ten/cmd/ten@latest
```

Or via Nix (flakes), on x86_64-linux, aarch64-linux and aarch64-darwin (nixpkgs no longer supports Intel Macs; use one of the other methods there). The flake builds from the latest `main`, so `ten --version` reports `(devel)+<commit>`:

```bash
nix run github:rinsyan0518/ten -- --help   # try it without installing
nix profile install github:rinsyan0518/ten # install into your profile
```

To manage it declaratively, add the flake as an input and use its package, e.g. with home-manager:

```nix
{
  inputs.ten.url = "github:rinsyan0518/ten";

  # in your home-manager module:
  # home.packages = [ inputs.ten.packages.${pkgs.stdenv.hostPlatform.system}.default ];
}
```

Or clone and build:

```bash
git clone https://github.com/rinsyan0518/ten.git
cd ten
go build -o ten ./cmd/ten
```

Next: [Quick start](quick-start.md)
