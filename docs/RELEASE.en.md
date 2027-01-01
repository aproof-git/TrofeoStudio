[Deutsch](RELEASE.md) · **English**

# Build · Pulse

Go (see go.mod) · Rust 1.91.1 · Python 3 · Git · Node.js

For the source archive inside a package, copy BG/Atlas to artwork/Atlas. The Git checkout already contains this artwork.

```sh
go test ./...
cargo test --locked --release --manifest-path display/Cargo.toml
python3 tools/ci_package.py test
```

**Linux** · `bash linux/build.sh`

**Windows** · [CI](../.github/workflows/ci.yml) · Inno Setup · `installer/build.ps1`

The build embeds the Trofeo Display SHA-256 digest in Studio. A stable tag on main builds Windows and Linux packages with SHA256SUMS.txt via GitHub Actions. Windows Setup is unsigned.
