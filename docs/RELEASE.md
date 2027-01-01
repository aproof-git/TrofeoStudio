**Deutsch** · [English](RELEASE.en.md)

# Build · Pulse

Go (siehe go.mod) · Rust 1.91.1 · Python 3 · Git · Node.js

Im Quellarchiv aus dem Installationspaket fehlen die GIFs. Kopiere BG/Atlas nach artwork/Atlas. Der Git-Checkout enthält die GIFs bereits.

```sh
go test ./...
cargo test --locked --release --manifest-path display/Cargo.toml
python3 tools/ci_package.py test
```

**Linux** · `bash linux/build.sh`

**Windows** · [CI](../.github/workflows/ci.yml) · Inno Setup · `installer/build.ps1`

Der Build bindet die SHA-256-Prüfsumme von Trofeo Display in Studio ein. Ein Tag auf main erzeugt über GitHub Actions die Windows- und Linux-Pakete samt SHA256SUMS.txt. Das Windows-Setup ist unsigniert.
