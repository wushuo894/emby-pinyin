#!/bin/sh

# 新镜像直接使用 Go 入口，保留脚本作为旧部署的兼容入口。
exec /app/emby-pinyin "$@"
