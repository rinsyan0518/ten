# 開発

[English](development.md) | 日本語

E2Eテスト（`test/e2e`）はビルド済みの `ten` バイナリを実際のファイルシステムに書き込みながらエンドツーエンドで動かし、hookコマンドも実行するため、ローカル環境を汚さないよう（testcontainers経由の）Dockerサンドボックス内でのみ実行されます。実行にはDockerが必要です。

E2Eテストは独立したGoモジュール（`test/e2e/go.mod`）になっているため、testcontainersとその依存はルートの `go.mod` に含まれません。ルートでの `go test ./...` はユニットテストのみを実行します。E2Eテストは `make e2e` で実行してください。`make lint`・`make fmt`・`make fmt-check`・`make vulncheck` は両方のモジュールを対象にします。

```bash
make build      # go build -o bin/ten ./cmd/ten
make test       # go test ./... (unit tests)
make e2e        # go test -p 1 ./... in test/e2e (needs Docker)
make lint       # golangci-lint run
make fmt        # golangci-lint fmt (rewrites files)
make fmt-check  # golangci-lint fmt --diff (fails if formatting is needed)
make vulncheck  # govulncheck ./...
make ci         # build + fmt-check + lint + vulncheck + test + e2e
```

## Nix

`nix develop` でGoツールチェーンと `make` が使えるシェルに入れます。golangci-lintとgovulncheckは意図的に含めていません。Nix外と同じく、上記の `make` ターゲットが `tools/go.mod` で固定したバージョンを `go tool` 経由で実行します。固定バージョンはDependabotが更新します。

`nix build` は `ten` を `./result/bin/ten` にビルドします。テストはDockerが必要なため実行しません（CIで別途実行します）。

依存やツールチェーンを変更するときはflakeも合わせて更新してください:

- **`go.mod` / `go.sum` を変更した** — `flake.nix` の `vendorHash` が古くなり、`nix build` がhash mismatchで失敗します。エラーの `got:` に出たハッシュで `vendorHash` を置き換えてください（先に `pkgs.lib.fakeHash` にしておくとハッシュを得られます）。
- **Goのバージョンを上げた**（`go.mod`、`test/e2e/go.mod`、`tools/go.mod`、`.go-version`）— 同じ変更で `nix flake update` を実行し、`go_1_27`（または `flake.nix` の新しい `go_1_XX`）がそのバージョンを提供するようにしてください。nixpkgsにまだ入っていないバージョンだとflakeのビルドが失敗するため、nixpkgsへの反映を待ってから上げてください。
