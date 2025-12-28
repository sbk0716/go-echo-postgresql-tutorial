# 環境構築

このチャプターでは、開発に必要な環境をセットアップします。


## 必要なツール

### 1. Go 1.25以上

**インストール（Homebrew）:**
```bash
brew install go
```

**確認:**
```bash
go version
# 期待: go version go1.25.x darwin/arm64

which go
# 期待: /opt/homebrew/bin/go
```

**環境変数確認:**
```bash
go env GOPATH  # Goのワークスペース
go env GOROOT  # Goのインストールディレクトリ
```


### 2. Docker Desktop

**インストール:**
1. https://www.docker.com/products/docker-desktop からダウンロード
2. `.dmg`ファイルを開いてインストール
3. Docker Desktopを起動

**確認:**
```bash
docker --version
# 期待: Docker version 24.x.x

docker compose version
# 期待: Docker Compose version v2.x.x

docker ps
# 正常に動作していれば空のリスト表示
```


### 3. sqlc

**インストール:**
```bash
brew install sqlc
```

**確認:**
```bash
sqlc version
# 期待: v1.30.0
```

**重要:** sqlcはローカルにインストールが必須です。


### 4. エディタ（VS Code推奨）

**VS Code拡張機能:**
- Go（公式）
- Docker
- YAML
- PostgreSQL（SQL整形用）

**インストール:**
```bash
code --install-extension golang.go
code --install-extension ms-azuretools.vscode-docker
```


## 組織固有証明書の準備

### 重要：企業ネットワーク内での開発

企業ネットワーク内では、プロキシ経由でHTTPS通信が行われます。

**必要なもの:**
- 組織配布のCA証明書ファイル（`sample_cacert.pem`）

**配置場所:**
- 後ほど`certs/sample_cacert.pem`として配置

**⚠️ セキュリティ注意:**
- 証明書の取り扱いは組織のポリシーに従ってください
- Gitに含める際は事前に確認を取ってください


## 動作確認

### Go

```bash
# サンプルコード作成
cat > hello.go << 'EOF'
package main
import "fmt"
func main() {
    fmt.Println("Hello, Go!")
}
EOF

# 実行
go run hello.go
# 出力: Hello, Go!

# 削除
rm hello.go
```


### Docker

```bash
# テストコンテナ実行
docker run hello-world

# 正常に動作すれば成功メッセージが表示されます
```


## まとめ

環境構築が完了しました！

✅ Go 1.25インストール
✅ Docker Desktop起動
✅ sqlcインストール
✅ エディタ準備

次のチャプターでは、プロジェクトを作成します。

**Next →** Chapter 4: プロジェクト初期化
