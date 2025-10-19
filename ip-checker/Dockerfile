# ステージ1: Goアプリケーションのビルド
FROM golang:1.22-alpine AS builder

WORKDIR /app

# go.mod をコピー
COPY go.mod ./
# RUN go mod download で依存関係をダウンロード。
RUN go mod download

# ソースコード全体をコピー
COPY . .

# アプリケーションをビルド
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" -o /app/ip-checker-app .

# ステージ2: 実行イメージの作成
FROM alpine:latest

WORKDIR /app

# ビルドされたバイナリをコピー
COPY --from=builder /app/ip-checker-app /app/ip-checker-app

# アプリケーションがリッスンするポート (コンテナ内部)
EXPOSE 8080

# コンテナ起動時のコマンド
CMD ["/app/ip-checker-app"]

