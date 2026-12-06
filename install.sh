#!/usr/bin/env bash
# ncbuilder 一键安装
#
# Termux 或 Linux 上直接跑：
#   curl -fsSL https://raw.githubusercontent.com/zhangjietao888/ncbuilder/main/install.sh | bash
#
# 装到哪：
#   Termux   $PREFIX/bin/nc        （$PREFIX 通常是 /data/data/com.termux/files/usr）
#   Linux    ~/.local/bin/nc       （如果没有写权限就用这个）
#   已经存在同名文件会先备份成 nc.bak
#
# 支持 x86_64 和 arm64 两种架构，脚本自己判断。

set -eu

REPO="zhangjietao888/ncbuilder"
TAG="v1.0.0"

info() { printf '  %s\n' "$*"; }
fail() { printf '  错误：%s\n' "$*" >&2; exit 1; }

# ---- 1. 判断架构 ----
arch="$(uname -m)"
case "$arch" in
    aarch64|arm64)
        asset="nc-linux-arm64.tar.gz"
        ;;
    x86_64|amd64)
        asset="nc-linux-amd64.tar.gz"
        ;;
    *)
        fail "不支持的架构 $arch（只提供 arm64 和 x86_64）"
        ;;
esac
info "架构 $arch -> $asset"

# ---- 2. 找下载工具 ----
if command -v curl >/dev/null 2>&1; then
    dl() { curl -fL --progress-bar "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
    dl() { wget -q --show-progress "$1" -O "$2"; }
else
    fail "需要 curl 或 wget，先跑：pkg install curl"
fi

# ---- 3. 下载 ----
url="https://github.com/$REPO/releases/download/$TAG/$asset"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

info "下载 $url"
dl "$url" "$tmp/nc.tar.gz" || fail "下载失败，检查网络"

# ---- 4. 解压 ----
command -v tar >/dev/null 2>&1 || fail "需要 tar，先跑：pkg install tar"
tar -xzf "$tmp/nc.tar.gz" -C "$tmp" || fail "解压失败"
[ -f "$tmp/nc" ] || fail "压缩包里没有 nc"

# ---- 5. 决定安装位置 ----
if [ -n "${PREFIX:-}" ] && [ -w "$PREFIX/bin" ]; then
    dest="$PREFIX/bin"
elif [ -w /usr/local/bin ]; then
    dest="/usr/local/bin"
else
    dest="$HOME/.local/bin"
    mkdir -p "$dest"
fi
info "安装到 $dest"

# 已有的话先备份
if [ -e "$dest/nc" ]; then
    mv "$dest/nc" "$dest/nc.bak"
    info "旧的已备份为 $dest/nc.bak"
fi

cp "$tmp/nc" "$dest/nc"
chmod 755 "$dest/nc"

# ---- 6. 验证 ----
if "$dest/nc" --help >/dev/null 2>&1 || [ $? -eq 2 ]; then
    info "安装完成：$dest/nc"
else
    # --help 退出码可能是 2，用别的方式确认文件可执行
    if [ -x "$dest/nc" ]; then
        info "安装完成：$dest/nc"
    else
        fail "装好了但执行不了，手动检查：$dest/nc"
    fi
fi

# ---- 7. 提示 PATH ----
case ":$PATH:" in
    *":$dest:"*)
        ;;
    *)
        info ""
        info "$dest 不在 PATH 里，把下面一行加到 ~/.bashrc 或 ~/.zshrc："
        info "  export PATH=\"$dest:\$PATH\""
        info "或者直接跑 $dest/nc"
        ;;
esac

info ""
info "下一步："
info "  nc                    交互引导进服"
info "  nc --help             看参数"
