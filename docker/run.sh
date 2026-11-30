#!/bin/sh

# 兼容手动挂载旧脚本的场景，Go 服务本身负责信号处理。
exec /app/emby-pinyin "$@"
