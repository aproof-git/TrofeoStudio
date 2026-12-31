[Deutsch](README.md) · **English**

# Trofeo Studio 1.8.0-beta.2

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

The public beta includes Windows Setup, per-user Linux installation, profile management, seven Classic templates and the visual editor. Direct USB output for the Trofeo Vision 9.16 is optional. The existing renderer remains the default.

[Public Beta 2](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.0-beta.2) · [Native display output](docs/DISPLAY.en.md)

[Editor](docs/EDITOR.en.md) · Pick elements visually and edit them in the preview. The previous tools are available under **Expert**.

Back up the data folder before updating. This Windows beta is unsigned.

[Manage profiles](docs/PROFILES.en.md) · Search, rename and archive profiles. After backing up the library, Studio removes unchanged, inactive Classic defaults. Customized and active legacy profiles become personal profiles.

[Install and update](docs/INSTALL.en.md) · Windows Setup and Linux installation with optional desktop shortcuts. The portable downloads below are for 1.7.

[Desktop](docs/DESKTOP.en.md) · With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

![Trofeo Studio — designed for Thermalright Trofeo Vision 9.16](docs/branding/banner.svg)

[![Release](https://img.shields.io/github/v/release/aproof-git/TrofeoStudio)](https://github.com/aproof-git/TrofeoStudio/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/aproof-git/TrofeoStudio/total)](https://github.com/aproof-git/TrofeoStudio/releases)
[![CI](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-GPL--3.0--or--later-blue)](LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%20x64%20%7C%20Linux%20x86__64-16766b)
![Vendor: Thermalright](https://img.shields.io/badge/vendor-Thermalright-7863ef)

Design dashboards for the Thermalright Trofeo Vision 9.16 in Studio. Arrange temperatures, fan speeds and game FPS in portrait or landscape, save profiles and send a dashboard to the display over USB.

[Roadmap](docs/ROADMAP.en.md) · [Hardware validation](docs/ROADMAP.en.md#hardware) · [Version history](docs/ROADMAP.en.md#version-history)

**Atlas** · [Atlas and upgrades](docs/ATLAS.en.md)

In custom layouts with a spectrum layer, enable **Profile → Performance & audio → Show audio spectrum**. It starts off, including for earlier drafts. The setting covers both orientations of this profile. Adding a spectrum layer in the editor enables it. Hiding it keeps your layers intact. Apply the profile to change the LCD. The music screen has its own setting.

**Atlas · 13 profiles** — With the complete artwork pack, Studio loads these profiles and their animated backgrounds automatically. Select a profile in the sidebar. Switch orientation above the preview to load the matching GIF. **Templates** opens an editable copy. **Apply to LCD** activates it.

Keep the entire package together. Each folder under `BG/Atlas` contains `portrait.gif` (462 × 1920) and `landscape.gif` (1920 × 462). After backing up the library, Studio removes unchanged, inactive Classic defaults. Customized and active legacy profiles become personal profiles.

<details>
<summary><strong>Contents</strong></summary>

- [New in 1.7](#new-in-17)
- [Stable downloads · 1.7.0](#stable-downloads--170)
- [Quick start](#quick-start)
- [Compatibility](#compatibility)
- [Profiles](#profiles)
- [Updates and backup](#updates-and-backup)
- [Editor](#editor)
- [Media](#media)
- [Sensors](#sensors)
- [Parameters and logs](#parameters-and-logs)
- [Autostart](#autostart)
- [Troubleshooting](#troubleshooting)
- [Development](#development)
- [Credits and licence](#credits-and-licence)

</details>

## New in 1.7

The desktop window remembers its position. The tray menu can reopen the editor or launch the browser. Windows restores a valid active LCD profile on startup. The template picker offers seven Classic designs.

Studio removes decorative dashes from unchanged Atlas layouts in both orientations. It compares each orientation separately, including copies. Custom layouts stay intact. Before updating, Studio saves the library to `StudioData/Backup/*-pre-1.7.json`. Use **Apply to LCD** to update the active display.

13 animated profiles for Windows and Linux. Each orientation loads its own artwork automatically.

![Atlas · Portrait](docs/screenshots/atlas-en.png)

### Setup and system

**Windows x64 and Linux x86_64** · [Packages and checksums](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.7.0)

[Setup and System](docs/SYSTEM.en.md) · [Sensors](docs/SENSORS.en.md) · [Linux](docs/Linux.en.md) · [Tests](docs/TESTING.en.md) · [Changes](CHANGELOG.en.md)

**System** checks USB, the renderer, profiles, media and sensors. Manage autostart, back up your profile library or restore an earlier state here.

![System Health Center with sample data](docs/screenshots/system-en.png)

**Setup** opens automatically for a new profile library. Existing users can open it in the sidebar. Choose Studio and LCD languages, orientation, sensor source and starter profile. Review the snapshot and check fan wiring. Choose **Set up later** to continue without sensors. PNG preview requires the matching renderer. Autostart changes only on request. Studio backs up the library and saves a new profile. Choose **Apply to LCD** to update the display.

**Stop trofeo_lcd.exe** targets the renderer in this Windows installation and session. Older processes may require separate confirmation to force quit. Interrupted USB transfers can require reconnecting the panel. **Stop LCD service** stops the Linux renderer launched by Studio. Studio, the optional power service and startup settings stay intact. Apply a profile again to restart.

### Language and hardware

Choose **Deutsch** or **English** in the header. After setup Studio stores the language in `StudioData/profiles.json`. Earlier installations use `StudioData/language.txt`. Changing the interface language leaves your draft, LCD language, profile names, sensor IDs and configuration keys intact. See [Intel and Radeon testing](docs/SENSORS.en.md#intel-and-radeon) for hardware-specific limitations. Screenshots use sample data.

## Stable downloads · 1.7.0

| System | Package | Setup |
|---|---|---|
| Windows x64 | [ZIP](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.7.0/TrofeoStudio-1.7.0-Windows-x64.zip) | [Windows](#windows) |
| Linux x86_64 | [TAR.GZ](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.7.0/TrofeoStudio-1.7.0-Linux-x86_64.tar.gz) | [Linux](#linux) |

[SHA-256 checksums](https://github.com/aproof-git/TrofeoStudio/releases/download/v1.7.0/SHA256SUMS.txt) · [All releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Changes](CHANGELOG.en.md) · [Roadmap](docs/ROADMAP.en.md) · [Contributing](CONTRIBUTING.en.md) · [Builds and releases](docs/RELEASE.en.md)

![Horizon Pro in portrait mode](docs/screenshots/overview-en.png)

[Quick start](#quick-start) · [Profiles](#profiles) · [Editor](#editor) · [Media](#media) · [Sensors](#sensors) · [Autostart](#autostart) · [Troubleshooting](#troubleshooting) · [Development](#development)

## Quick start

Extract the complete package to a permanent writable folder. Keep Studio and its matching renderer together. You can design a profile before connecting the LCD. Keep the local session URL private.

### Windows

The Windows executable is unsigned and requests administrator privileges. Extract it into a writable directory where only trusted users can modify files.

On Windows 11 x64, verify the [package hashes](docs/RELEASE.en.md), then start `TrofeoStudio.exe`. Windows uses WebView2 for the editor. Keep `trofeo_lcd.exe` beside Studio. For hardware readings, enable the local web server in [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor). Close other software controlling the display.

### Linux

Use a graphical session with glibc 2.39 or newer, libudev and libpulse. See the [Linux guide](docs/Linux.en.md) for libraries, USB permissions, systemd and Steam.

```bash
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.7.0-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
cd "$HOME/.local/opt/TrofeoStudio"
sha256sum -c SHA256SUMS.txt
```

Check that every file passes verification. Run `./trofeo-studio` as your normal user. The terminal prints the session URL. Studio uses hwmon by default. Configure [USB permissions](docs/Linux.en.md) before using the physical display.

### First dashboard

1. Choose **Duel** or **Horizon**. Set the orientation to match your panel.
2. Select **Trofeo PNG** for a still image from the renderer. The interactive preview uses sample values.
3. Review the [sensor mappings](docs/SENSORS.en.md). Click **Save** to keep a draft.
4. Choose **Apply to LCD**. Studio validates the profile and backs up the configuration before activation. Check the physical display. Later edits remain drafts until applied.

## Compatibility

| Device specification | Value |
|---|---|
| Target device | Thermalright Trofeo Vision 9.16 |
| USB ID | `0416:5408` |
| Resolution | 1920 × 462 landscape; 462 × 1920 portrait |
| Built-in profiles | 13 Atlas profiles and seven Classic choices, each with both orientations |

The upstream renderer also supports the Trofeo Vision 11.3 and 6.86. Studio layouts and previews target the 9.16; other panel sizes may require adjustments. Display tests used AMD Ryzen and NVIDIA GeForce. Studio also recognizes [Intel CPUs and AMD Radeon](docs/SENSORS.en.md#intel-and-radeon) when the sensor source exposes readings. See [hardware validation](docs/ROADMAP.en.md#hardware) for Windows and Linux coverage.

| Component | Windows x64 | Linux x86_64 |
|---|---|---|
| Editor and profiles | WebView2 or browser | WebKitGTK or browser |
| Renderer | Bundled 3.20.0 executable | Native Rust build |
| Sensor sources | Local LHM server | hwmon, optional NVML or nvidia-smi, local LHM |
| Game FPS | Renderer FPS monitor | MangoHud or external file |
| Startup | Scheduled tasks | XDG desktop autostart |
| Audio | Windows audio | PulseAudio or PipeWire with PulseAudio support |

Studio manages profiles, media, sensor assignments and logging. The renderer draws frames and drives USB. Hardware, permissions and drivers determine which readings are available. The target resolution is 462 × 1920 or 1920 × 462.

### Component responsibilities

Studio runs on `127.0.0.1` with a varying local port. Both packages include Studio and the renderer. Normal startup does not require Python or Node.js; the optional Linux power service uses Python.

| Component | Purpose |
|---|---|
| Linux hwmon | Default local sensor source |
| NVML / nvidia-smi | NVIDIA-specific readings |
| [Linux power service and MangoHud](docs/Linux.en.md) | CPU package power when RAPL cannot be read, and game FPS |
| [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases) | Additional temperatures, RPM, live values, peaks and CSV; recommended for Thermal and Horizon Pro |
| [PawnIO](https://github.com/namazso/PawnIO) | Direct renderer readings for supported AMD Ryzen CPUs; LHM can provide missing CPU readings |
| Vendor GPU drivers | GPU load, clocks, temperature and power, depending on hardware |
| [FFmpeg](https://ffmpeg.org/download.html) | Video backgrounds; not required for images or animated GIFs |

Weather and other online renderer features may contact external services. Defaults contain no weather location or personal sensor mappings; LHM and both logging options are disabled.

## Profiles

**Atlas** · Duel, Apex, Prism, Horizon, Glacier, Canopy, Ember, Ion, Meadow, Allstars, Aura, Raptor, Rooms

![Atlas · Landscape](docs/screenshots/atlas-wide-en.png)

[Atlas and upgrades](docs/ATLAS.en.md)

### Classic templates

| Profile | Focus |
|---|---|
| **Frame rate** | Large FPS readout with a colour scale |
| **System load** | Clock, system load and disk activity |
| **Game overlay** | Compact game metrics over your artwork |
| **Clock & network** | Time, date, networking and resources over your background |
| **Cooling** | Sixteen tiles for temperatures, cooling, power and FPS |
| **Sensors & peaks** | Current and peak readings for CPU, GPU, cooling, RAM and drives |
| **Temperature & clocks** | Temperatures and clock speeds from CPU and GPU sensors |

After backing up the library, Studio removes unchanged, inactive Classic defaults. Customized and active legacy profiles become personal profiles.

**Duplicate profile** copies the layout and sensor choices with logging disabled. **Reset** restores both built-in orientations in the draft. To delete a custom profile, activate another one first.

![Landscape preview](docs/screenshots/landscape-en.png)

Choose portrait or landscape before arranging elements. Each orientation stores its own layout, layers, tile arrangement, background scaling, position and offsets. Atlas stores one background per orientation. Classic profiles share their background. Sensor mappings and logging are shared in both sets. Thermal arranges its 16 tiles in two rows in landscape; Horizon Pro places CPU, GPU, cooling and memory temperatures side by side. Use **Trofeo PNG** to check the selected orientation with the renderer before applying. Check both versions before applying. Use **Rotate 180°** for an upside-down display.

## Updates and backup

Stop the renderer, quit Studio and back up the entire data folder. Windows stores `StudioData`, `BG`, `layouts` and `trofeo.conf` next to the executable. Copy these into the new installation. Linux uses `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio` unless you specified `--data-dir`. Reuse that folder. Keep the two binaries from the same package.

When upgrading from Windows 1.1.0, you can retain the verified 3.20.0 renderer. Studio backs up the old profile library under `StudioData/Backup/` before adding the second orientation to built-in profiles. Review layouts, media and sensor IDs after migration. Reapply the profile and update startup paths if you moved the programs.

## Editor

![Layer editor](docs/screenshots/editor-en.png)

In **Standard**, choose **Add element** to start. **Expert** lets you select `custom` for editable layers. Duplicate a profile before loading a template, as loading replaces its draft layers. Select a layer or drag it in the preview. Use percentages for position and size. Check anchors, colour, opacity and layer order. Built-in tile layouts use their own arrangement. To edit a layout directly, open the layout source and update the layers after editing.

```text
rect x=0 y=0 w=100 h=19 color=#061322 opacity=70
text x=5 y=4 anchor=l size=4 color=#66F2D1 text="CPU {cpu}"
text x=95 y=4 anchor=r size=4 color=#FF617A text="GPU {gpu}"
text x=5 y=10 anchor=l size=5 color=#FFFFFF text="{cpu_temp}"
text x=95 y=10 anchor=r size=5 color=#FFFFFF text="{gpu_temp}"
text x=5 y=15 anchor=l size=3 color=#FFFFFF text="{cpu_freq}"
text x=95 y=15 anchor=r size=3 color=#FFFFFF text="{gpu_power}"
spectrum x=5 y=85 w=90 h=8 style=mirror bars=48 sym=true color=#66F2D1 color2=#FF617A
text x=50 y=97 w=90 anchor=c size=3 color=#FFFFFF text="{song}"
```

## Media

Import files into `BG/Studio`. For **Random Mood GIF**, place GIFs in `BG/Mood`. Apply the profile to retain the selected file. Gallery thumbnails are stills. Use the background field for animation and an image layer for static artwork. MP4 requires FFmpeg.

| Scaling | Result |
|---|---|
| `original` | Native size, ideal for artwork matching the panel |
| `contain` | Whole image with possible margins |
| `cover` | Full panel with cropping |
| `stretch` | Independent scaling on both axes, which may distort the image |

If the picture is too dark, reduce `background_dim`. Check `tiles_opacity` in Thermal or opaque rectangles in custom layouts.

## Sensors

![Sensor assignments](docs/screenshots/sensors-en.png)

On Linux choose **Sensors → Use Linux sensors**. On Windows run LHM as administrator and enable its local Remote Web Server at `http://127.0.0.1:8085`. Open **Map sensors · per profile → Load local sensors**. Compare device paths, units and readings against a reference under load. Verify each fan against the motherboard wiring.

**Save as global defaults** shares activation and mappings across profiles with the same source. Profile overrides take precedence. See the [mapping guide](docs/SENSORS.en.md) for exceptions, missing readings, diagnostics and the difference between tile names and custom layouts.

Use the warning thresholds to control colour placeholders. Zero disables a threshold. Keep Studio running for dynamic values. A dash means no reading. A stationary fan can report zero.

```text
text x=5 y=10 w=90 anchor=l size=4 color=@COLORCPU@ text="CPU @CPU@ C   MAX @MAXCPU@ C"
```

## Parameters and logs

![Parameter search](docs/screenshots/parameters-en.png)

The parameter catalogue contains 389 fields from the Trofeo 3.20.0 schema. Search by key, category or description and hover for help. Blank fields use renderer defaults. ↻ calls for a renderer restart. Expert mode exposes raw settings. For example, `layout = default:30, weather:5` alternates 30 seconds of the default screen with five seconds of weather. Use `layout = custom` for editor layers. Configuration may contain plain-text credentials.

Enable sensors and **Sensor CSV** per profile, apply and wait for a full sample. Reset active peaks before benchmarking. Keep Studio running, then disable CSV and apply again. Logs in `StudioData/Logs/` contain timestamps with time zone, status and 29 readings (25 in 1.3.0). CSV uses semicolons and decimal commas in both languages. Missing values stay empty. The separate `perf_log=true` option records rendering performance in `trofeo-perf.txt` about once a minute for the first display.

Each application starts a new session. If neither dynamic Studio placeholders nor CSV logging are active, Studio does not collect peaks in the background. Logs remain until manually deleted. The snapshot retention limit is configured under **System**.

## Autostart

In 1.7, open **System** for status and controls. In 1.3.0, use **Checks**.

Apply a profile first. Closing the browser leaves Studio running. Launch Studio again to reopen the interface.

### Linux desktop login

Start Studio without `--offline`. Select **System → Enable Studio autostart**. Sign out of the graphical desktop and back in. Studio starts silently and launches the renderer if a profile is active and the LCD is accessible. Check the stored paths with this command.

```bash
grep '^Exec=' "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/trofeo-studio.desktop"
```

See [XDG autostart](docs/Linux.en.md#desktop-login) for removal and troubleshooting.

### Windows login

Use the [renderer instructions](https://github.com/haven80/trofeo-lcd-rs/blob/main/docs/AUTOSTART.md) for the LCD. Check the path of any existing `TrofeoLCD` task. For live placeholders and CSV, enable Studio autostart under **System**. This creates or updates the separate Studio task. **Remove Studio autostart** removes only that task. Arrange for LHM to start if you use it. With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

## Troubleshooting

**Privacy:** Configuration and backups may contain locations, local paths and plain-text credentials. Share only the version, profile name, error message and anonymized excerpts. Keep the session URL and complete LHM data private.

![Checks and startup settings](docs/screenshots/checks-en.png)

- **Missing effects** — The editor may omit effects, and a background image may hide them. Temporarily remove the picture and compare with the LCD.
- **Missing data** — Check activation, the source URL and mappings. For LHM, run the commands below. Treat the response as private.
- **Blank LCD** — Confirm the active profile, orientation, USB access and renderer version. Stop conflicting software. On Linux read `StudioData/renderer.log`.
- **Damaged profiles** — Preserve the current files. Use [System → Restore](docs/SYSTEM.en.md#restore-a-profile-library) for 1.5 snapshots. If Studio cannot start, quit the renderer and recover a full data directory from your separate copy. Reapply the chosen profile.

```powershell
Test-NetConnection 127.0.0.1 -Port 8085
$tree = Invoke-RestMethod -Uri "http://127.0.0.1:8085/data.json" -TimeoutSec 5
$tree.Children | Select-Object Text
.\trofeo_lcd.exe --lhm-list
```

## Development

### Linux build

Install the [Linux build dependencies](docs/Linux.en.md#build-from-source).

```bash
bash linux/build.sh
./dist/TrofeoStudio/trofeo-studio
```

### Windows build

Use Go 1.25.4 and build from the repository root.

```powershell
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
New-Item -ItemType Directory -Force -Path .\dist | Out-Null
go vet ./...
go test ./...
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o .\dist\TrofeoStudio.exe .
```

Copy `trofeo_lcd.exe` from the Windows release into `dist`. The source archive contains no precompiled programs. Studio checks its SHA-256 digest. A different build of the same version can have a different hash.

```text
8b9a3e93bd74926b9ff2e3f2ecb22e51be4930b39a295f4ff35414b8125cdf35
```

```powershell
Get-FileHash .\dist\trofeo_lcd.exe -Algorithm SHA256
```

### Tests and documentation

The [CI workflow](.github/workflows/ci.yml) tests Go on Windows and Linux, checks JavaScript, Rust and the Windows cross-build, and provides both packages as artifacts. The Linux job builds the native renderer and checks PNG output for 13 Atlas profiles and seven Classic templates in both orientations. Windows process startup, UAC, scheduled tasks and physical USB output require separate target-system tests.

```bash
go vet ./...
go test -race -count=1 -v ./...
node --check web/i18n.js
node --check web/app.js
node --check web/editor.js
node --check web/setup.js
node --check web/system.js
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o TrofeoStudio.exe .
```

Run the browser test with Playwright and Chromium on Linux.

```bash
python3 -m venv .venv
. .venv/bin/activate
python -m pip install playwright
go build -o /tmp/trofeo-studio-test .
CHROME=/usr/bin/chromium python tools/browser_test.py /tmp/trofeo-studio-test --screenshots
```

[Contributing](CONTRIBUTING.en.md) · [Test reports](docs/TESTING.en.md) · [Release process](docs/RELEASE.en.md)

## Credits and licence

Trofeo Studio is released under [GPL-3.0-or-later](LICENSE). It uses [trofeo-lcd-rs](https://github.com/haven80/trofeo-lcd-rs). See [third-party notices](THIRD_PARTY.en.md).

Trofeo Studio is an independent open-source project targeting the Thermalright Trofeo Vision 9.16. It is not affiliated with, endorsed by, or sponsored by Thermalright.

## Display control in 1.8 test builds

[Native display control and USB tests](docs/DISPLAY.en.md) for the Trofeo Vision 9.16.
