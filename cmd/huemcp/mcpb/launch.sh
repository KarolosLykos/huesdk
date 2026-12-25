#!/bin/sh
# Starts the huemcp binary for this machine. An MCP bundle can choose a
# command per OS but not per CPU, so on macOS and Linux this script does it.
dir=$(cd "$(dirname "$0")" && pwd) || exit 1

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) echo "huemcp: unsupported system: $(uname -s)" >&2; exit 1 ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) echo "huemcp: unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac

exec "$dir/huemcp-$os-$arch" "$@"
