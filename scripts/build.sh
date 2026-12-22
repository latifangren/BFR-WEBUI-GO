#!/usr/bin/env bash
set -e

# Scripts live in scripts/; always operate from the repository root.
cd "$(dirname "$0")/.."

FLAVOR="${1:-}"
if [ -z "$FLAVOR" ]; then
    CURRENT_BRANCH=$(git branch --show-current 2>/dev/null || echo "dev")
    if [[ "$CURRENT_BRANCH" == *"no-modem"* ]]; then
        FLAVOR="nomodem"
    else
        FLAVOR="full"
    fi
fi

echo "========================================================"
echo " BFR-WEBUI-GO Builder [Target Flavor: ${FLAVOR}]"
echo "========================================================"

echo "1. Compiling frontend (Svelte 5 + Vite)..."
(cd frontend && (bun run build || pnpm build || npm run build))

echo "2. Building Go binary for Android ARM64..."
export GOOS=android
export GOARCH=arm64
export CGO_ENABLED=1

ANDROID_API="${ANDROID_API:-21}"
ANDROID_NDK_VERSION="${ANDROID_NDK_VERSION:-27.0.12077973}"
ANDROID_NDK_ROOT="${ANDROID_NDK_ROOT:-${ANDROID_NDK_HOME:-}}"
if [ -z "$ANDROID_NDK_ROOT" ]; then
    ANDROID_SDK_ROOT="${ANDROID_SDK_ROOT:-${ANDROID_HOME:-}}"
    if [ -z "$ANDROID_SDK_ROOT" ]; then
        echo "[ERROR] Android NDK not found. Set ANDROID_NDK_HOME or ANDROID_SDK_ROOT." >&2
        exit 1
    fi
    ANDROID_NDK_ROOT="$ANDROID_SDK_ROOT/ndk/$ANDROID_NDK_VERSION"
fi

case "$(uname -s)" in
    Darwin) ANDROID_NDK_HOST_TAG="darwin-x86_64" ;;
    Linux) ANDROID_NDK_HOST_TAG="linux-x86_64" ;;
    *) echo "[ERROR] Unsupported build host for Android cgo: $(uname -s)" >&2; exit 1 ;;
esac
export CC="$ANDROID_NDK_ROOT/toolchains/llvm/prebuilt/$ANDROID_NDK_HOST_TAG/bin/aarch64-linux-android${ANDROID_API}-clang"
if [ ! -x "$CC" ]; then
    echo "[ERROR] Android NDK compiler not executable: $CC" >&2
    exit 1
fi

BUILD_TAGS=""
if [ "$FLAVOR" = "nomodem" ]; then
    echo "[INFO] Applying build tag: nomodem (zero vendor modem code)"
    BUILD_TAGS="-tags nomodem"
else
    echo "[INFO] Full private build (all vendor baseband tools included)"
fi

go build $BUILD_TAGS -ldflags "-s -w" -o bfr-webui-android-arm64 .

echo "[SUCCESS] Build successful: bfr-webui-android-arm64 (${FLAVOR})"
