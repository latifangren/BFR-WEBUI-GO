#!/bin/sh
# Rebuilds module/bin/text_inject.dex from TextInject.java.
# Requires: JDK (javac) and an Android SDK with a platform android.jar + d8.
# Point ANDROID_SDK at your SDK root if it is not auto-detected.
set -eu
cd "$(dirname "$0")"

SDK="${ANDROID_SDK:-$HOME/android-sdk}"
ANDROID_JAR="$(ls "$SDK"/platforms/*/android.jar 2>/dev/null | sort -V | tail -n 1)"
D8="$(ls "$SDK"/build-tools/*/d8 2>/dev/null | sort -V | tail -n 1)"
[ -n "$ANDROID_JAR" ] && [ -n "$D8" ] || {
  echo "Android SDK platform/build-tools not found under $SDK" >&2
  exit 1
}

rm -rf build
mkdir build
javac -cp "$ANDROID_JAR" -d build TextInject.java
"$D8" --min-api 26 --output build build/org/bfr/textinject/TextInject.class
cp build/classes.dex ../../module/bin/text_inject.dex
echo "Wrote module/bin/text_inject.dex"
