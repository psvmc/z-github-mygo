#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [ "$#" -eq 0 ]; then
  echo "正在打包默认平台：windows/amd64,darwin/universal,linux/amd64"
  go tool mygo build -platform "windows/amd64,darwin/universal,linux/amd64"
else
  echo "正在按自定义参数打包：$*"
  go tool mygo build "$@"
fi
echo "打包成功，产物位于 dist 目录。"
