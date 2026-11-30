# 前端构建阶段：产物会由 Go 服务统一托管。
FROM node:22-alpine AS ui-builder
WORKDIR /src/emby-pinyin-ui
COPY emby-pinyin-ui/package.json emby-pinyin-ui/pnpm-lock.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY emby-pinyin-ui/ ./
RUN pnpm run build

# 后端构建阶段：使用静态链接，运行镜像无需 Go 环境。
FROM golang:1.23-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY --from=ui-builder /src/emby-pinyin-ui/dist/ internal/web/public/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/emby-pinyin ./cmd/emby-pinyin

# 运行阶段只保留二进制、静态页面和配置卷。
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=go-builder /out/emby-pinyin /app/emby-pinyin
COPY --from=ui-builder /src/emby-pinyin-ui/dist /app/dist
VOLUME /config
ENV PORT=9198 CONFIG=/config WEB_ROOT=/app/dist TZ=Asia/Shanghai
EXPOSE 9198
ENTRYPOINT ["/app/emby-pinyin"]
