# マルチステージビルド
FROM golang:1.24-alpine AS builder

# 必要なパッケージのインストール
RUN apk add --no-cache git protobuf

# 作業ディレクトリの設定
WORKDIR /app

# go.modとgo.sumをコピー
COPY go.mod go.sum ./

# 依存関係のダウンロード
RUN go mod download

# ソースコードをコピー
COPY . .

# Protocol Buffersのコンパイル
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# ビルド
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# 実行用イメージ
FROM alpine:latest

# 必要なパッケージのインストール
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# ビルドされたバイナリをコピー
COPY --from=builder /app/main .

# ポートの公開
EXPOSE 50051

# アプリケーションの実行
CMD ["./main"]
