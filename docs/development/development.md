# Development

English | [日本語](development.ja.md)

Some tests (`cmd/ten`) drive the built `ten` binary end to end, writing to a real filesystem and executing hook commands, so they run exclusively inside a Docker sandbox to avoid touching your local environment. Docker is required to run them.

```bash
make build      # go build -o bin/ten ./cmd/ten
make test       # go test -p 1 ./...
make lint       # golangci-lint run
make fmt        # golangci-lint fmt (rewrites files)
make fmt-check  # golangci-lint fmt --diff (fails if formatting is needed)
make vulncheck  # govulncheck ./...
make ci         # build + fmt-check + lint + vulncheck + test
```

## Nix

`nix develop` opens a shell with the Go toolchain and `make`. golangci-lint and govulncheck are not part of it on purpose: the `make` targets above run the versions pinned in `tools/go.mod` via `go tool`, the same as outside Nix. Dependabot keeps those pins up to date.

`nix build` builds `ten` into `./result/bin/ten`. It does not run tests (they need Docker); CI runs those separately.

Keep the flake in sync when changing dependencies or the toolchain:

- **`go.mod` / `go.sum` changed** — the `vendorHash` in `flake.nix` goes stale and `nix build` fails with a hash mismatch. Replace `vendorHash` with the `got:` hash from the error (or set it to `pkgs.lib.fakeHash` first to get one).
- **Go version bumped** (`go.mod`, `.go-version`) — run `nix flake update` in the same change so `go_1_27` (or the new `go_1_XX` in `flake.nix`) provides that version. If nixpkgs hasn't packaged it yet, the flake build fails, so wait for nixpkgs before bumping.
