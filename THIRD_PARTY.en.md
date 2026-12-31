[Deutsch](THIRD_PARTY.md) · **English**

# Component origins

## Desktop components

Version 1.7 uses go-webview2, go-winloader and x/sys on Windows, purego and D-Bus on Linux, and systray. License texts are in `docs/licenses/`. The system supplies WebView2 and WebKitGTK.

Trofeo Studio is available under GPL-3.0-or-later. See [LICENSE](LICENSE).

## Trofeo LCD 3.20.0

- [trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs) by haven80 and contributors uses GPL-3.0-or-later according to Cargo.toml.
- templates/builtin.json combines 94 editable layout files from src/free_builtin. tools/schema.py converts settings from src/schema.rs and elements from src/free.rs to web/schema.json.
- Studio adds ten profiles, a sensor adapter, per-profile mappings and the local interface.
- Windows runs trofeo_lcd.exe separately. Its sources and build metadata ship in source/trofeo-lcd-rs/. The 3.20.0 attribution follows the supplied files. The exact upstream commit and bit-for-bit reproducibility remain unverified.
- See assets/OFL.txt and assets/OFL-Montserrat.txt for Poppins and Montserrat. The AMD module in src/resources came from the supplied renderer tree. Third-party components retain their licences.

## Linux renderer

linux/renderer includes the Linux portions of 3.20.0 with fonts and notices. On 29 December 2026 the 1.3.0-beta.1 build excluded Windows components and the separate configuration utility. Changes to src/main.rs and src/lhm.rs support the NVIDIA sensor bridge and optional FPS file. See Cargo.toml and Cargo.lock for dependencies and source/ for sources and notices.

## Other components

Studio uses the Go standard library. See source/GO-LICENSE.txt. Obtain [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor), [PawnIO](https://github.com/namazso/PawnIO) and [FFmpeg](https://ffmpeg.org/) separately. Studio queries LHM over local HTTP without linking its library.

## Atlas

The GIFs in `BG/Atlas` provide artwork for the bundled profiles. Check rights to individual images, logos and trademarks before redistributing them separately.
