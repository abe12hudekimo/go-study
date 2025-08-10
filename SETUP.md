# セットアップ手順

このドキュメントでは、gRPC、Redis、Docker Composeの学習用プロジェクトのセットアップ手順を説明します。

## セットアップ手順

### 1. リポジトリのクローン
```bash
git clone <repository-url>
cd go-study
```

### 2. 依存関係のインストール
```bash
cd backends
go mod tidy
go mod download
```

### 3. Protocol Buffersのコンパイル
```bash
# ルートディレクトリで実行
make proto
```

### 4. アプリケーションのビルド
```bash
make build
```

### 5. Docker Composeでサービスを起動
```bash
make docker-up
```

### 6. サーバーの起動
```bash
make run
```

### 7. 別のターミナルでクライアントを実行
```bash
make client
```

## 開発環境の使用

### 便利なコマンド

- `make help`: 利用可能なコマンドを表示
- `make proto`: Protocol BuffersからGoコードを生成
- `make build`: アプリケーションをビルド
- `make run`: サーバーを実行
- `make client`: クライアントを実行
- `make docker-up`: Docker Composeでサービスを起動
- `make docker-down`: Docker Composeでサービスを停止
- `make clean`: ビルド成果物をクリーン
- `make test`: テストを実行

### 開発の流れ

1. **Protocol Buffersの編集**: `backends/proto/user.proto`を編集
2. **コード生成**: `make proto`でGoコードを生成
3. **サーバー実装**: `backends/internal/server/`でビジネスロジックを実装
4. **テスト**: `make test`でテストを実行
5. **ビルド**: `make build`でアプリケーションをビルド
6. **実行**: `make run`でサーバーを起動

## トラブルシューティング

### よくある問題

#### Protocol Buffersのコンパイルエラー
```bash
# プラグインがインストールされているか確認
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

#### 依存関係のエラー
```bash
cd backends
go mod tidy
go mod download
```

#### Docker Composeのエラー
```bash
# サービスを停止して再起動
make docker-down
make docker-up
```

#### ポートの競合
```bash
# 使用中のポートを確認
lsof -i :50051
lsof -i :6379
```

## 学習のポイント

### gRPC
- Protocol Buffersによる型安全なAPI定義
- ストリーミング対応
- 効率的なバイナリ通信

### Redis
- インメモリデータベース
- セッション管理
- キャッシュとしての活用

### Docker Compose
- 複数サービスの統合管理
- 開発環境の標準化
- 依存関係の管理

## 次のステップ

1. **データベース連携**: PostgreSQLやMySQLとの連携
2. **認証・認可**: JWTやOAuth2の実装
3. **ログ・監視**: Prometheus、Grafanaの導入
4. **CI/CD**: GitHub ActionsやGitLab CIの設定
5. **Kubernetes**: 本番環境での運用

## 参考資料

- [gRPC公式ドキュメント](https://grpc.io/docs/)
- [Redis公式ドキュメント](https://redis.io/documentation)
- [Docker Compose公式ドキュメント](https://docs.docker.com/compose/)
- [Go公式ドキュメント](https://golang.org/doc/)
