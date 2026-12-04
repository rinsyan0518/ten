# インストール

[English](installation.md) | 日本語

ビルド済みバイナリはLinuxとmacOS（amd64/arm64）向けに配布されています。Windowsには対応していません。

とりあえず試したいだけなら、インストールスクリプトを実行してください。最新リリースをダウンロードし、チェックサムを検証したうえで `$HOME/.local/bin`（`INSTALL_DIR` で変更可能）にインストールします。バージョンを固定したい場合は `TEN_VERSION` を指定してください:

```bash
curl -fsSL https://raw.githubusercontent.com/rinsyan0518/ten/main/install.sh | sh
```

またはGo経由で:

```bash
go install github.com/rinsyan0518/ten/cmd/ten@latest
```

またはNix（flakes）経由で。対応環境はx86_64-linux、aarch64-linux、aarch64-darwinです（nixpkgsはIntel Macのサポートを終了しているため、Intel Macでは他の方法を使ってください）。flakeは最新の `main` からビルドするため、`ten --version` は `(devel)+<commit>` を表示します:

```bash
nix run github:rinsyan0518/ten -- --help   # インストールせずに試す
nix profile install github:rinsyan0518/ten # プロファイルにインストール
```

宣言的に管理したい場合は、flakeをinputに追加してパッケージを使ってください。home-managerの例:

```nix
{
  inputs.ten.url = "github:rinsyan0518/ten";

  # home-managerモジュール内で:
  # home.packages = [ inputs.ten.packages.${pkgs.stdenv.hostPlatform.system}.default ];
}
```

またはクローンしてビルド:

```bash
git clone https://github.com/rinsyan0518/ten.git
cd ten
go build -o ten ./cmd/ten
```

次へ: [クイックスタート](quick-start.ja.md)
