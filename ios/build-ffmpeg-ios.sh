#!/usr/bin/env bash
# Static FFmpeg for the iOS app. Demux and remux are in-process.
# eac3to has no iOS build. dvdvideo is omitted: an iPhone has no DVD drive.
set -euo pipefail

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "The iOS FFmpeg build must run on macOS." >&2
  exit 1
fi

PREFIX="${1:?usage: build-ffmpeg-ios.sh PREFIX}"
FFMPEG_VERSION="7.1.1"
FFMPEG_SHA256="733984395e0dbbe5c046abda2dc49a5544e7e0e1e2366bba849222ae9e3a03b1"
WORK="${RUNNER_TEMP:-/tmp}/muksmatt-ffmpeg-ios"
SDK="$(xcrun --sdk iphoneos --show-sdk-path)"
CC="$(xcrun --sdk iphoneos -f clang)"

rm -rf "$WORK"
mkdir -p "$WORK"
curl --fail --location --retry 3 --proto '=https' --tlsv1.2 \
  -o "$WORK/ffmpeg.tar.xz" "https://ffmpeg.org/releases/ffmpeg-${FFMPEG_VERSION}.tar.xz"
printf '%s  %s\n' "$FFMPEG_SHA256" "$WORK/ffmpeg.tar.xz" | shasum -a 256 -c -
tar -xJf "$WORK/ffmpeg.tar.xz" -C "$WORK"
cd "$WORK/ffmpeg-${FFMPEG_VERSION}"
./configure \
  --prefix="$PREFIX" \
  --enable-cross-compile \
  --target-os=darwin \
  --arch=arm64 \
  --cc="$CC" \
  --as="$CC" \
  --sysroot="$SDK" \
  --extra-cflags="-arch arm64 -miphoneos-version-min=16.0 -isysroot ${SDK}" \
  --extra-ldflags="-arch arm64 -miphoneos-version-min=16.0 -isysroot ${SDK}" \
  --disable-shared \
  --enable-static \
  --enable-pic \
  --disable-programs \
  --disable-doc \
  --disable-debug \
  --disable-network \
  --disable-autodetect \
  --disable-asm \
  --disable-avdevice \
  --disable-swscale \
  --disable-swresample \
  --disable-postproc \
  --disable-bzlib \
  --disable-iconv \
  --disable-lzma \
  --disable-zlib \
  --extra-version=muksmatt-ios
make -j"$(sysctl -n hw.ncpu)"
make install
test -f "$PREFIX/lib/libavformat.a"
test -f "$PREFIX/lib/libavcodec.a"
test -f "$PREFIX/lib/libavutil.a"
echo "iOS FFmpeg staged at $PREFIX"
