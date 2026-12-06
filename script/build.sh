#!/usr/bin/env bash
# 一键构建 fs_server：
#   1. 编译 src/ 下的 Go 工程
#   2. 新建输出文件夹 dist/，把二进制和 public/ 下的内容拷贝进去
#
# 用法：
#   ./script/build.sh [name]              # 第一个参数为二进制名，缺省为 go_bin
#   DIST_DIR=/tmp/out ./script/build.sh   # 自定义输出目录
#   GOOS=arm64 GOARCH=arm64 ./script/build.sh   # 交叉编译（环境变量透传）
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
SRC_DIR="$PROJECT_ROOT/src"
DIST_DIR="${DIST_DIR:-$PROJECT_ROOT/dist}"
BINARY_NAME="${1:-go_bin}"

echo "==> 清理并新建输出目录: $DIST_DIR"
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"

echo "==> 编译 (cd $SRC_DIR && go build)"
cd "$SRC_DIR"
go build -trimpath -ldflags "-s -w" -o "$DIST_DIR/$BINARY_NAME" .

echo "==> 拷贝 public/ 资源"
cp -r "$PROJECT_ROOT/public/." "$DIST_DIR/"

echo
echo "==> 构建完成: $DIST_DIR"
ls -lh "$DIST_DIR"
