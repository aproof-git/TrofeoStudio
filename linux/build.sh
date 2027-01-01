#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ "$(uname -s)-$(uname -m)" == Linux-x86_64 ]] || { echo "Linux x86_64 required" >&2; exit 1; }
out="$PWD/dist/TrofeoStudio"
mkdir -p "$out"
cargo build --manifest-path display/Cargo.toml --release --locked
mkdir -p "$out/BG"
cp -r artwork/Atlas "$out/BG/"
install -m755 display/target/release/trofeo-display "$out/trofeo-display"
display_hash=$(sha256sum "$out/trofeo-display" | cut -d' ' -f1)
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w -X main.displayHash=$display_hash" -o "$out/trofeo-studio" .
install -m644 linux/trofeo-power.* linux/70-trofeo-studio.rules LICENSE THIRD_PARTY.md THIRD_PARTY.en.md docs/Linux.md docs/Linux.en.md "$out/"
(cd "$out" && sha256sum trofeo-studio trofeo-display 70-trofeo-studio.rules > SHA256SUMS.txt)
python3 tools/linux_smoke.py "$out/trofeo-studio"
