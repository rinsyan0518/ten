# 開発

[English](development.md) | 日本語

一部のテスト（`cmd/ten`）はビルド済みの `ten` バイナリを実際のファイルシステムに書き込みながらエンドツーエンドで動かし、hookコマンドも実行するため、ローカル環境を汚さないようDockerサンドボックス内でのみ実行されます。実行にはDockerが必要です。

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

`nix develop` でGoツールチェーンと `make` が使えるシェルに入れます。golangci-lintとgovulncheckは意図的に含めていません。Nix外と同じく、上記の `make` ターゲットが `tools/go.mod` で固定したバージョンを `go tool` 経由で実行します。固定バージョンはDependabotが更新します。

`nix build` は `ten` を `./result/bin/ten` にビルドします。テストはDockerが必要なため実行しません（CIで別途実行します）。

依存やツールチェーンを変更するときはflakeも合わせて更新してください:

- **`go.mod` / `go.sum` を変更した** — `flake.nix` の `vendorHash` が古くなり、`nix build` がhash mismatchで失敗します。エラーの `got:` に出たハッシュで `vendorHash` を置き換えてください（先に `pkgs.lib.fakeHash` にしておくとハッシュを得られます）。
- **Goのバージョンを上げた**（`go.mod`、`.go-version`）— 同じ変更で `nix flake update` を実行し、`go_1_27`（または `flake.nix` の新しい `go_1_XX`）がそのバージョンを提供するようにしてください。nixpkgsにまだ入っていないバージョンだとflakeのビルドが失敗するため、nixpkgsへの反映を待ってから上げてください。
