#!/bin/sh

# 更新 Go 服务中的默认版本号。
set -eu

if [ "$#" -ne 1 ]; then
  echo "用法: $0 <version>"
  exit 1
fi

version=$1
case "$version" in
  *[!0-9A-Za-z._-]*|'') echo "版本号格式无效: $version"; exit 1 ;;
esac

VERSION="$version" python3 - <<'PY'
from pathlib import Path
import os
path = Path("internal/app/app.go")
source = path.read_text(encoding="utf-8")
old = 'var Version = "'
start = source.index(old) + len(old)
end = source.index('"', start)
path.write_text(source[:start] + os.environ["VERSION"] + source[end:], encoding="utf-8")
PY
echo "版本已更新为 $version"
