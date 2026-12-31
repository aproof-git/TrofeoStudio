[Deutsch](RELEASE.md) · **English**

# Builds and releases

For 1.7 the Windows job generates the icon before building Go with `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico web/studio.ico -o studio_windows_amd64.syso`. Linux loads WebKitGTK at runtime.

## Test builds

Download studio-windows and studio-linux from Studio checks within 14 days. Extract the GitHub artifact, then the ZIP or TAR.GZ inside. The interface displays `dev-<commit>`. Pull requests, pushes to main and develop, and manual runs trigger checks. A newer commit can supersede an earlier PR run.

Windows x64 builds use the renderer and sources from TrofeoStudio-1.2.0-Windows-x64.zip in release v1.2.0. Keep this archive available. Investigate any mismatch with the pinned SHA-256 values in tools/ci_package.py. Linux uses Ubuntu 24.04, Rust 1.91.1, Cargo.lock and the Go version in go.mod. Checks include Clippy, Rust tests, Go race tests and 40 PNG previews. Complete [hardware testing](TESTING.en.md) before tagging.

## Publishing

**Pushing a qualifying tag automatically publishes a public release after successful checks.** Verify the branch, commit, version and included workflows before pushing. Use vX.Y.Z-beta.N or vX.Y.Z-rc.N for a prerelease on develop, starting at N = 1. Use vX.Y.Z for a stable release on main. Protect main, develop and v* tags. Dependabot targets develop.

The pipeline stamps the UI and package names. Source archives preserve the commit before stamping. SHA256SUMS.txt lists checksums. GitHub generates release notes. Only the publish job needs write permissions. Do not store personal tokens.

## Windows verification

The Windows x64 package targets the Thermalright Trofeo Vision 9.16. The [Studio build](../README.en.md#development) uses Go 1.25.4. The Go app embeds the interface and templates. TrofeoStudio.exe manages profiles, sensors and logs. trofeo_lcd.exe 3.20.0 renders and handles USB. See source/ for sources and the Go licence, LICENSE and THIRD_PARTY.en.md for credits.

```powershell
Get-FileHash -Algorithm SHA256 -Path .\TrofeoStudio.exe, .\trofeo_lcd.exe
Get-Content .\SHA256SUMS.txt
```

The package includes `SHA256SUMS.txt`, `source/`, `LICENSE` and `THIRD_PARTY.en.md` alongside the two executables.

Compare hashes against the matching entries. Studio is unsigned. Checksums inside the archive help detect corruption but do not authenticate the publisher. Use **Checks → Check all** to validate saved orientations. **Render all** needs the renderer and works without USB. Inspect individual profiles with **Trofeo PNG**.

[Installation](../README.en.md#quick-start) · [Changes](../CHANGELOG.en.md) · [Test scope](TESTING.en.md)

## Atlas · 1.7.0

The 40 PNG checks cover 13 Atlas profiles and seven Classic templates in both orientations. Each tracked `artwork/Atlas/<Name>/` directory must contain `portrait.gif` and `landscape.gif`. Packaging copies the 26 files to `BG/Atlas`. Verify both archives against the published SHA-256 checksums.

## 1.8 · [Installation](INSTALL.en.md)

The `studio-setup` CI artifact contains Windows Setup (Inno Setup 6). For releases, verify the Setup EXE alongside the ZIP and TAR.GZ in SHA256SUMS.txt. The Linux archive includes `install.py`.

Windows and Linux packaging checks both GIFs per Atlas design for presence, GIF signature and dimensions, including on pull requests.

## 1.8 · Display service

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

Windows Setup registers **TrofeoStudioDisplay** as an on-demand Windows service running as LocalService. Linux creates **trofeo-display.service** on demand in the systemd user session. Check with `Get-Service TrofeoStudioDisplay` or `systemctl --user status trofeo-display.service`. The transient Linux unit disappears when stopped. The service does not start automatically after reboot. Portable copies continue using the background process.
