#!/usr/bin/env bash
# Cross-compile bdinfo-rs 5.0.0 for the Android ABIs and stage it in app assets.
# eac3to has no Android build and is not part of this package.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
NDK="${ANDROID_NDK_HOME:?Set ANDROID_NDK_HOME}"
DEST="$ROOT/android/app/src/main/assets/bdinfo"
WORK="${RUNNER_TEMP:-/tmp}/muksmatt-bdinfo-android"
API=26

PREBUILT="$(find "$NDK/toolchains/llvm/prebuilt" -mindepth 1 -maxdepth 1 -type d | head -n1)"
[[ -n "$PREBUILT" ]] || { echo "Android NDK LLVM toolchain is missing" >&2; exit 1; }

if ! command -v cargo >/dev/null; then
  curl --proto '=https' --tlsv1.2 -fsSL https://sh.rustup.rs | sh -s -- -y --profile minimal
fi
# shellcheck disable=SC1091
source "$HOME/.cargo/env"
rustup target add aarch64-linux-android x86_64-linux-android

rm -rf "$WORK" "$DEST"
mkdir -p "$WORK"
git clone --depth 1 --branch v5.0.0 https://github.com/agentjp/bdinfo-rs.git "$WORK/src"
if [[ -f "$WORK/src/rust-toolchain.toml" ]]; then
  mv "$WORK/src/rust-toolchain.toml" "$WORK/src/rust-toolchain.toml.off"
fi

build_one() {
  local triple="$1" abi="$2" clang="$3"
  local cc="$PREBUILT/bin/${clang}${API}-clang"
  local linker_var="CARGO_TARGET_$(printf '%s' "$triple" | tr 'a-z-' 'A-Z_')_LINKER"
  export CC="$cc" AR="$PREBUILT/bin/llvm-ar"
  export "$linker_var=$cc"
  cargo build --manifest-path "$WORK/src/Cargo.toml" --release --target "$triple" -p bdinfo-rs
  mkdir -p "$DEST/$abi"
  install -m 0755 "$WORK/src/target/$triple/release/bdinfo-rs" "$DEST/$abi/bdinfo-rs"
}

build_one aarch64-linux-android arm64-v8a aarch64-linux-android
build_one x86_64-linux-android x86_64 x86_64-linux-android
cp "$WORK/src/LICENSE" "$DEST/LICENSE"
cat > "$DEST/NOTICE" <<'TXT'
bdinfo-rs 5.0.0
License: LGPL-2.1-or-later
Source: https://github.com/agentjp/bdinfo-rs/releases/tag/v5.0.0
Built from that tag for arm64-v8a and x86_64. eac3to is not included.
TXT
test -s "$DEST/arm64-v8a/bdinfo-rs"
test -s "$DEST/x86_64/bdinfo-rs"
echo "staged Android bdinfo-rs under $DEST"
