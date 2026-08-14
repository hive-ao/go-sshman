#!/bin/bash
set -e

APP_NAME="sshman"
BUILD_DIR="./dist"
INSTALL_DIR="$HOME/.local/bin"

mkdir -p "$BUILD_DIR" "$INSTALL_DIR"

GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-arm64" ./cmd/
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-amd64" ./cmd/

echo "Build complete:"
ls -lh "$BUILD_DIR"/

LOCAL_OS="$(go env GOOS)"
LOCAL_ARCH="$(go env GOARCH)"
TMP_BIN=""

if [ "$LOCAL_OS" = "darwin" ]; then
  SRC="$BUILD_DIR/${APP_NAME}-darwin-${LOCAL_ARCH}"
else
  # 배포 대상은 macOS뿐이라 dist/에는 darwin 바이너리만 둔다.
  # WSL/Linux 등에서 실행하면 로컬 개발용으로만 현재 플랫폼 바이너리를 임시로 빌드해 설치한다.
  TMP_BIN="$(mktemp)"
  GOOS="$LOCAL_OS" GOARCH="$LOCAL_ARCH" go build -ldflags="-s -w" -o "$TMP_BIN" ./cmd/
  SRC="$TMP_BIN"
fi

rm -f "$INSTALL_DIR/${APP_NAME}"
cp "$SRC" "$INSTALL_DIR/${APP_NAME}"
[ -n "$TMP_BIN" ] && rm -f "$TMP_BIN"
echo ""
echo "Installed: $INSTALL_DIR/${APP_NAME} (from $SRC)"

# sshpass 설치 확인 (SSH 비밀번호 자동 입력 기능에 필요, macOS/Linux만 지원)
# 실패해도 빌드/설치 자체는 계속 진행한다 — 부가 기능이라 앱 설치를 막지 않는다.
echo ""
if command -v sshpass >/dev/null 2>&1; then
  echo "sshpass 확인됨: $(command -v sshpass) — 비밀번호 자동 입력 사용 가능"
elif [ "$LOCAL_OS" = "darwin" ]; then
  echo "sshpass 미설치 — 비밀번호 자동 입력 기능을 쓰려면 설치가 필요합니다."
  if command -v brew >/dev/null 2>&1; then
    echo "brew로 설치를 시도합니다 (공식 homebrew-core엔 없어 서드파티 tap 사용)..."
    if ! brew install hudochenkov/sshpass/sshpass; then
      echo "자동 설치 실패. 수동 설치: brew install hudochenkov/sshpass/sshpass"
    fi
  else
    echo "Homebrew가 없습니다. 수동 설치: brew install hudochenkov/sshpass/sshpass"
  fi
elif [ "$LOCAL_OS" = "linux" ]; then
  echo "sshpass 미설치 — 비밀번호 자동 입력 기능을 쓰려면 설치가 필요합니다."
  if command -v apt-get >/dev/null 2>&1; then
    echo "apt-get으로 설치를 시도합니다..."
    sudo apt-get install -y sshpass || echo "자동 설치 실패. 수동 설치: sudo apt-get install sshpass"
  elif command -v dnf >/dev/null 2>&1; then
    echo "dnf로 설치를 시도합니다..."
    sudo dnf install -y sshpass || echo "자동 설치 실패. 수동 설치: sudo dnf install sshpass"
  elif command -v pacman >/dev/null 2>&1; then
    echo "pacman으로 설치를 시도합니다..."
    sudo pacman -S --noconfirm sshpass || echo "자동 설치 실패. 수동 설치: sudo pacman -S sshpass"
  else
    echo "지원하는 패키지 매니저를 찾지 못했습니다. sshpass를 직접 설치하세요."
  fi
else
  echo "sshpass 미설치 — 이 OS는 자동 설치를 지원하지 않습니다. 필요하면 직접 설치하세요."
fi
