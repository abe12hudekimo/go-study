# Go Study - gRPC, Redis, Docker Compose 学習プロジェクト

このリポジトリは、gRPC、Redis、Docker Composeの学習用サンプルプロジェクトです。

## プロジェクト構成

```
.
├── backends/           # Go バックエンドサービス
│   ├── proto/         # Protocol Buffers定義
│   ├── cmd/           # メインアプリケーション
│   ├── internal/      # 内部パッケージ
│   ├── config/        # 設定管理
│   ├── docker-compose.yml  # 開発環境の設定
│   ├── Dockerfile     # バックエンド用Dockerfile
│   └── README.md      # バックエンド詳細説明
├── fronts/             # フロントエンド（将来実装予定）
│   └── README.md      # フロントエンド説明
├── README.md           # このファイル
└── SETUP.md            # セットアップ手順
```

## 機能

- **gRPCサーバー**: ユーザー管理API（作成、取得、更新、削除）
- **Redis**: セッション管理とキャッシュ
- **Docker Compose**: 開発環境の簡単セットアップ

## セットアップ

### 前提条件

- Go 1.24以上
- Docker & Docker Compose
- Protocol Buffers コンパイラー

### 起動方法

1. リポジトリをクローン
```bash
git clone <repository-url>
cd go-study
```

2. 依存関係のインストール
```bash
cd backends
go mod tidy
```

3. Docker Composeで起動
```bash
docker-compose up -d
```

4. サーバーの起動
```bash
cd backends
go run cmd/server/main.go
```

5. クライアントの実行
```bash
cd backends
go run cmd/client/main.go
```

## API仕様

### ユーザー管理

- `CreateUser`: ユーザーの作成
- `GetUser`: ユーザーの取得
- `UpdateUser`: ユーザーの更新
- `DeleteUser`: ユーザーの削除
- `ListUsers`: ユーザー一覧の取得

## 学習ポイント

- gRPCサーバー・クライアントの実装
- Protocol Buffersの定義と使用
- Redisとの連携（セッション管理、キャッシュ）
- Docker Composeによる開発環境の構築
- Go言語でのマイクロサービスアーキテクチャ
