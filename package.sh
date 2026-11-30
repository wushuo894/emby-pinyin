#!/bin/sh

# 构建 Vuetify 前端和 Go 后端，输出可直接运行的二进制。
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
UI_DIR="$ROOT_DIR/emby-pinyin-ui"

if ! command -v pnpm >/dev/null 2>&1; then
  corepack enable
fi
pnpm --dir "$UI_DIR" install --frozen-lockfile
pnpm --dir "$UI_DIR" run build

mkdir -p "$ROOT_DIR/internal/web/public"
cp -R "$UI_DIR/dist/." "$ROOT_DIR/internal/web/public/"

GO_BIN=${GO_BIN:-go}
"$GO_BIN" build -trimpath -ldflags "-s -w" -o "$ROOT_DIR/emby-pinyin" "$ROOT_DIR/cmd/emby-pinyin"
echo "构建完成: $ROOT_DIR/emby-pinyin"
