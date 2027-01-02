#!/usr/bin/env bash
# Stage the macOS third-party tools that can actually run on a Mac.
# eac3to is closed-source and has no macOS build, so it is not included.
set -euo pipefail

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "macOS third-party bundling must run on macOS." >&2
  exit 1
fi

DEST="${1:?usage: bundle-third-party.sh DEST}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORK="${RUNNER_TEMP:-/tmp}/muksmatt-macos-tools"
FFMPEG_VERSION="7.1.1"
FFMPEG_SHA256="733984395e0dbbe5c046abda2dc49a5544e7e0e1e2366bba849222ae9e3a03b1"
FFMPEG_URL="https://ffmpeg.org/releases/ffmpeg-${FFMPEG_VERSION}.tar.xz"

brew install pkg-config nasm yasm meson ninja cmake coreutils \
  libdvdread libdvdnav libdvdcss libbluray mediainfo
export PATH="$(brew --prefix coreutils)/libexec/gnubin:${PATH}"

rm -rf "$WORK"
mkdir -p "$DEST/tools/ffmpeg/lib" "$DEST/tools/mediainfo" "$DEST/licenses" "$WORK"

echo "Building pinned libdvdcss 1.6.0"
LIBDVDCSS_PREFIX="$WORK/libdvdcss-install"
LIBDVDCSS_WORK="$WORK/libdvdcss-build"
LIBDVDCSS_PREFIX="$LIBDVDCSS_PREFIX" LIBDVDCSS_WORK="$LIBDVDCSS_WORK" \
  bash "$ROOT/scripts/build-libdvdcss.sh"
CSS_DYLIB="$(find "$LIBDVDCSS_PREFIX/lib" -type f -name 'libdvdcss*.dylib' | head -n1)"
[[ -n "$CSS_DYLIB" ]] || { echo "libdvdcss dylib was not produced" >&2; exit 1; }
mkdir -p "$DEST/licenses/libdvdcss"
cp "$LIBDVDCSS_PREFIX/share/muksmatt/libdvdcss/COPYING" "$DEST/licenses/libdvdcss/"
cp "$LIBDVDCSS_PREFIX/share/muksmatt/libdvdcss/BUILD-INFO.txt" "$DEST/licenses/libdvdcss/"
cp "$LIBDVDCSS_PREFIX/share/muksmatt/libdvdcss/libdvdcss-1.6.0-source.tar.xz" "$DEST/licenses/libdvdcss/"

echo "Building FFmpeg ${FFMPEG_VERSION} with dvdvideo and bluray"
curl --fail --location --retry 3 --proto '=https' --tlsv1.2 -o "$WORK/ffmpeg.tar.xz" "$FFMPEG_URL"
printf '%s  %s\n' "$FFMPEG_SHA256" "$WORK/ffmpeg.tar.xz" | sha256sum --check --strict
tar -xJf "$WORK/ffmpeg.tar.xz" -C "$WORK"
export PKG_CONFIG_PATH="$(brew --prefix libdvdnav)/lib/pkgconfig:$(brew --prefix libdvdread)/lib/pkgconfig:$(brew --prefix libbluray)/lib/pkgconfig:${PKG_CONFIG_PATH:-}"
pushd "$WORK/ffmpeg-${FFMPEG_VERSION}" >/dev/null
./configure \
  --prefix="$WORK/ffmpeg-install" \
  --enable-gpl \
  --enable-version3 \
  --enable-libdvdnav \
  --enable-libdvdread \
  --enable-libbluray \
  --disable-ffplay \
  --disable-doc \
  --disable-debug \
  --disable-shared \
  --enable-static \
  --extra-version=muksmatt
make -j"$(sysctl -n hw.ncpu)"
make install
popd >/dev/null
install -m 0755 "$WORK/ffmpeg-install/bin/ffmpeg" "$DEST/tools/ffmpeg/ffmpeg"
install -m 0755 "$WORK/ffmpeg-install/bin/ffprobe" "$DEST/tools/ffmpeg/ffprobe"
mkdir -p "$DEST/licenses/ffmpeg"
cp "$WORK/ffmpeg-${FFMPEG_VERSION}/COPYING.GPLv3" "$DEST/licenses/ffmpeg/"
cp "$WORK/ffmpeg-${FFMPEG_VERSION}/LICENSE.md" "$DEST/licenses/ffmpeg/" || true
cat > "$DEST/licenses/ffmpeg/BUILD-INFO.txt" <<INFO
FFmpeg version: ${FFMPEG_VERSION}
Source: ${FFMPEG_URL}
Source SHA-256: ${FFMPEG_SHA256}
Configure: --enable-gpl --enable-version3 --enable-libdvdnav --enable-libdvdread --enable-libbluray --disable-shared --enable-static
The dvdvideo demuxer makes this a GPL build. libdvdnav, libdvdread, and libbluray come from Homebrew and are copied into tools/ffmpeg/lib.
INFO

echo "Vendoring FFmpeg, MediaInfo, and the Blu-ray helper"
python3 "$ROOT/packaging/macos/vendor_macho.py" \
  --bin "$DEST/tools/ffmpeg/ffmpeg" \
  --libdir "$DEST/tools/ffmpeg/lib"
python3 "$ROOT/packaging/macos/vendor_macho.py" \
  --bin "$DEST/tools/ffmpeg/ffprobe" \
  --libdir "$DEST/tools/ffmpeg/lib"

# Prefer the pinned libdvdcss over the Homebrew copy that libdvdread linked.
cp -f "$CSS_DYLIB" "$DEST/tools/ffmpeg/lib/$(basename "$CSS_DYLIB")"
if [[ "$(basename "$CSS_DYLIB")" != "libdvdcss.2.dylib" ]]; then
  cp -f "$CSS_DYLIB" "$DEST/tools/ffmpeg/lib/libdvdcss.2.dylib"
fi
if [[ "$(basename "$CSS_DYLIB")" != "libdvdcss.dylib" ]]; then
  cp -f "$CSS_DYLIB" "$DEST/tools/ffmpeg/lib/libdvdcss.dylib"
fi
for css in "$DEST/tools/ffmpeg/lib"/libdvdcss*.dylib; do
  install_name_tool -id "@loader_path/$(basename "$css")" "$css"
  codesign --force --sign - "$css"
done
cp -f "$DEST/tools/ffmpeg/lib/libdvdcss.2.dylib" "$DEST/tools/ffmpeg/libdvdcss.2.dylib"
cp -f "$DEST/tools/ffmpeg/lib/libdvdcss.dylib" "$DEST/tools/ffmpeg/libdvdcss.dylib"

MI_BIN="$(brew --prefix mediainfo)/bin/mediainfo"
install -m 0755 "$MI_BIN" "$DEST/tools/mediainfo/mediainfo"
python3 "$ROOT/packaging/macos/vendor_macho.py" \
  --bin "$DEST/tools/mediainfo/mediainfo" \
  --libdir "$DEST/tools/mediainfo/lib"
mkdir -p "$DEST/licenses/mediainfo"
"$DEST/tools/mediainfo/mediainfo" --Version > "$DEST/licenses/mediainfo/VERSION.txt" || true
BREW_MI="$(brew --prefix mediainfo)"
find "$BREW_MI" -iname 'License.html' -o -iname 'COPYING' -o -iname 'LICENSE' | while read -r notice; do
  cp "$notice" "$DEST/licenses/mediainfo/" || true
done

cc -O2 -Wall -Wextra -Werror -o "$DEST/muksmatt-bluray-nav" \
  "$ROOT/tools/bluray/bluray_nav.c" $(pkg-config --cflags --libs libbluray)
python3 "$ROOT/packaging/macos/vendor_macho.py" \
  --bin "$DEST/muksmatt-bluray-nav" \
  --libdir "$DEST/lib"

# Do not execute "ffmpeg -demuxers" here. On the macOS runner that pipeline
# never returns: the vendored DVD/Blu-ray libraries do not finish starting,
# grep waits on the pipe, and the job dies at the 120 minute cap.
# The configure line is compiled into the binary, so read it from there.
FF="$DEST/tools/ffmpeg/ffmpeg"
FP="$DEST/tools/ffmpeg/ffprobe"
strings -a "$FF" | grep -F -q -- '--enable-libdvdnav' || { echo "bundled FFmpeg was not built with libdvdnav" >&2; exit 1; }
strings -a "$FF" | grep -F -q -- '--enable-libdvdread' || { echo "bundled FFmpeg was not built with libdvdread" >&2; exit 1; }
strings -a "$FF" | grep -F -q -- '--enable-libbluray' || { echo "bundled FFmpeg was not built with libbluray" >&2; exit 1; }
strings -a "$FF" | grep -F -q 'dvdvideo' || { echo "bundled FFmpeg lacks the dvdvideo demuxer" >&2; exit 1; }
strings -a "$FP" | grep -F -q -- '--enable-libbluray' || { echo "bundled FFprobe was not built with libbluray" >&2; exit 1; }
if ! timeout 20 "$DEST/muksmatt-bluray-nav" --version | grep -qx 'MUKSMATT_BD_NAV_1'; then
  echo "bundled Blu-ray helper did not report its version" >&2
  exit 1
fi
timeout 20 "$DEST/tools/mediainfo/mediainfo" --Version >/dev/null
echo "macOS third-party tools staged in $DEST"
