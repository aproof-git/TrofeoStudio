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

## Maintaining Pulse 1.8.x

- `main` holds the stable line. Each published release is identified by its tag. Develop new features on `develop`.
- In Git Bash, run `bash tools/maintenance.sh hotfix lcd` for an urgent fix or `bash tools/maintenance.sh fix editor` for a routine fix. The script creates a separate working directory next to the repository.
- Target `maintenance/1.8`. For display changes, test both orientations on hardware. After approval, `bash tools/maintenance.sh integrate 123` merges checked PR #123 and opens a separate PR for `develop`. Use `port 123` for an existing merge. Resolve conflicts in the reported working directory.
- Keep version changes separate. Create a release branch from `maintenance/1.8` and run e.g. `python3 tools/patch_version.py prepare 1.8.3 "Deutscher Änderungstext" "English release notes"`. Review and submit the changes to `maintenance/1.8`. Skip porting this version PR.
- While 1.8 is the current stable line, use a temporary branch to merge the tested maintenance commit into `main` through a merge PR. Tag the merged maintenance commit or the merge commit on `main` with the identical tree using an annotated tag. Pushing the tag starts a public build. Review the release path for older versions when the stable line changes.
- Windows and Linux packages share SHA256SUMS.txt. Dependabot checks for maintenance patches weekly. Review default branch security alerts for 1.8.x separately.
