# ===== ビルドステージ =====
FROM golang:1.25-alpine AS builder

RUN apk --no-cache add ca-certificates git

# 組織固有の証明書をコピーして追加
COPY certs/nscacert.pem /usr/local/share/ca-certificates/nscacert.crt
RUN update-ca-certificates

# Go Proxyの設定（必要なら組織のproxyへ）
ENV GOPROXY=https://proxy.golang.org,direct
ENV GOPRIVATE=""

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o todo-api ./cmd/server

# ===== 実行ステージ =====
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

# 実行ステージにも証明書を反映
COPY certs/nscacert.pem /usr/local/share/ca-certificates/nscacert.crt
RUN update-ca-certificates

ENV TZ=Asia/Tokyo
WORKDIR /app

COPY --from=builder /app/todo-api ./todo-api

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    chown -R appuser:appuser /app
USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./todo-api"]
