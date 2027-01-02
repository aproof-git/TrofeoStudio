[Deutsch](README.md) · **English**

![Trofeo Studio](docs/branding/banner.svg)

# Trofeo Studio · Pulse

[![Release](https://img.shields.io/github/v/release/aproof-git/TrofeoStudio)](https://github.com/aproof-git/TrofeoStudio/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/aproof-git/TrofeoStudio/total)](https://github.com/aproof-git/TrofeoStudio/releases)
[![CI](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/aproof-git/TrofeoStudio/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-GPL--3.0--or--later-blue)](LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%20x64%20%7C%20Linux%20x86__64-16766b)
![Vendor: Thermalright](https://img.shields.io/badge/vendor-Thermalright-7863ef)

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently.

[**Latest stable release**](https://github.com/aproof-git/TrofeoStudio/releases/latest) · [Changelog](CHANGELOG.en.md) · [GPL-3.0-or-later](LICENSE)

[Install](docs/INSTALL.en.md) · [Display](docs/DISPLAY.en.md) · [Linux](docs/Linux.en.md) · [Desktop](docs/DESKTOP.en.md) · [Profiles](docs/PROFILES.en.md) · [Editor](docs/EDITOR.en.md) · [Sensors](docs/SENSORS.en.md) · [System](docs/SYSTEM.en.md) · [Roadmap](docs/ROADMAP.en.md) · [Build](docs/RELEASE.en.md) · [Tests](docs/TESTING.en.md)

## How is Trofeo Studio working for you?

Thanks for over 190 downloads! What works well on your display? What took a second look? Even a short note helps us improve Studio.

[Share feedback, report a bug or suggest a feature](https://github.com/aproof-git/TrofeoStudio/issues/new/choose)

If something went wrong, include your Studio version, operating system, display model and the steps to reproduce it. For updates, please also tell us your previous version and how you installed Studio. Remove personal details from screenshots and logs before posting them publicly.

## Downloads and requirements

Open **Assets** in the [latest stable release](https://github.com/aproof-git/TrofeoStudio/releases/latest) and match the end of the filename to your system. The download badge counts downloads across all releases.

| System | Filename ends in | Requirements |
|---|---|---|
| Windows x64 | `-Windows-x64-Setup.exe` | WebView2 and administrator rights for setup |
| Windows x64, portable | `-Windows-x64.zip` | WebView2, extract the entire ZIP |
| Linux x86_64 | `-Linux-x86_64.tar.gz` | GTK 3, WebKitGTK 4.1, Python 3 for installation and USB access |

Download `SHA256SUMS.txt` from the same release. Place the package and checksum file in an empty folder and open a terminal there.

- **Windows** · Run `Get-FileHash -Path .\TrofeoStudio-*-Windows-x64* -Algorithm SHA256` in PowerShell. Compare the hash with the entry for that exact filename. Windows Setup is unsigned.
- **Linux** · Run `sha256sum -c --ignore-missing SHA256SUMS.txt`. Look for **OK** next to your archive.

## Quick start

Back up the data folder before upgrading. Stop previous LCD output and disable previous display startup tasks. Close TRCC.

1. **Windows x64** · Run the unsigned installer or extract the entire portable ZIP. WebView2 is required.
2. **Linux x86_64** · Extract the archive and run `python3 install.py --desktop` · [USB](docs/Linux.en.md)
3. Open **Setup**, select the sensor source and check assignments. Open a template, choose portrait or landscape and click **Apply to LCD**. Stop the display service to release USB.

## Happy New 2027

Choose **Templates → Happy New 2027**. Fireworks light up a midnight skyline. The animation changes with orientation. CPU, GPU, clock and RAM stay clear of the lettering. Save it as a personal profile.

![Happy New 2027](docs/screenshots/pulse-2027.jpg)

## Templates and sensors

Choose from 13 starter profiles, the New Year special and seven Classic designs. Classic templates appear in the profile list after saving.

LCD output supports the bundled GIF pairs and simple layouts with text, rectangles, bars and rings. Custom media, audio spectrum, game and music screens and older tile layouts cannot be sent to the LCD in this version. Existing drafts are retained.

Windows reads LibreHardwareMonitor through its local web server. Linux uses hwmon. Hands-on testing used AMD Ryzen and NVIDIA GeForce. Readings depend on hardware and drivers. [Intel & Radeon](docs/ROADMAP.en.md#hardware)

[Atlas](docs/ATLAS.en.md) · [Community](CONTRIBUTING.en.md) · [Credits](THIRD_PARTY.en.md)

## Studio in pictures

These images show Studio on Linux in offline mode with simulated sensor and system data. In this mode, the apply button saves the draft without sending data over USB.

<details>
<summary>Profiles and both orientations</summary>

![Meadow in portrait](docs/screenshots/atlas-en.png)

![Horizon profile settings and upright preview](docs/screenshots/overview-en.png)

![Meadow in landscape](docs/screenshots/atlas-wide-en.png)

![Horizon with a wide preview above the settings](docs/screenshots/landscape-en.png)

</details>

<details>
<summary>Editor, sensors and parameters</summary>

![Horizon in the editor with layers and text formatting](docs/screenshots/editor-en.png)

![Linux sensors with simulated temperatures](docs/screenshots/sensors-en.png)

![Browse parameters by category](docs/screenshots/parameters-en.png)

</details>

<details>
<summary>System and checks</summary>

![System health and startup with simulated data](docs/screenshots/system-en.png)

![Profile validation and startup options](docs/screenshots/checks-en.png)

</details>

## From draft to LCD

1. Open **Templates** to start a personal copy. Atlas provides 13 starter profiles. **Happy New 2027** and seven Classic designs are available in the picker. Edited older profiles are retained.
2. Switch between portrait (462 × 1920) and landscape (1920 × 462). Each of the 14 animated designs has a folder under `BG/Atlas` containing `portrait.gif` and `landscape.gif`. Keep both files together.
3. Open **Editor → Add element**. Drag the layer in the preview. Hold **Alt** to move without snapping. Check each orientation separately.
4. **Save** stores your draft. **Pulse PNG** renders the LCD output without USB. **Apply to LCD** transfers supported layers. Starting output under **System** uses a stock template with current sensor assignments.

Is the display mounted upside down? Enable **Profile → Rotate 180°** and select **Apply to LCD**. The background and layers rotate together in portrait and landscape. **Pulse PNG** shows the rotated output without USB. The live preview and editor stay upright.

For LCD output select `custom`, scaling `contain`, no effects, zero offset and zero dimming. Try an unchanged template first if output fails. Custom media remain available in the editor. Back up your media separately.

<details>
<summary>Example with two text layers</summary>

```text
text x=6 y=8 anchor=l size=4 w=42 font=smooth weight=medium color=#FFD68A text="CPU {cpu_temp}"
text x=94 y=8 anchor=r size=4 w=42 font=smooth weight=medium color=#62E9F7 text="GPU {gpu_temp}"
```

</details>

## Sensors and logging

On Windows start LibreHardwareMonitor and enable the local web server. Check the address, for example `http://127.0.0.1:8085`. On Linux select **Use Linux sensors**. Check physical connections before saving global defaults. Manual profile assignments take priority.

**Sensors OK** indicates that core values are available. Temperatures may still exceed thresholds. **Partial** means a core reading is missing. **0 RPM** can be correct for stopped fans. **--** indicates a missing reading.

For a benchmark enable the sensor source and **Sensor CSV** in the profile and apply it. Wait for a sample, reset peaks and keep Studio running during recording. Each application starts a new session. Semicolon-delimited files are stored under `StudioData/Logs/`. Disable recording afterwards and apply again.

<details>
<summary>Studio and CSV readings by hardware</summary>

| Role | Meaning |
|---|---|
| CPU · CCD | CPU package and chiplet |
| GPU · HOT · VRAM | GPU core, hotspot and memory temperature |
| DELTA | Hotspot minus GPU core in kelvin |
| DIMM1 · DIMM2 | Memory modules |
| SSD1 · SSD2 | Drives |
| RAD · REAR · TOP · PUMP | Radiator, rear, top and pump RPM |
| GPU1 · GPU2 | Graphics card fans |
| CPU_W · GPU_W | Power in watts |
| CPU_MAX · CPU_MHZ | Hottest core and CPU clock |
| GPU_MHZ · GPU_MEM_MHZ · GPU_PPT_W | GPU clock, memory clock and PPT |
| CPU_LOAD · GPU_LOAD | Utilisation in percent |
| VRAM_USED · VRAM_TOTAL | Used and total graphics memory in MiB |
| BOARD · CHIPSET | Motherboard and chipset |

</details>

## Updates, startup and recovery

Before upgrading, stop output, quit Studio and copy the entire data directory, including `StudioData`, `BG`, `layouts` and `trofeo.conf`. Setup asks before replacing a recognised installation. Portable copies remain separate.

- **Windows installed** · `%LOCALAPPDATA%\TrofeoStudio\Data` for the running account
- **Windows portable** · the extracted Studio folder
- **Linux** · `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio` or the path selected with `--data-dir`

Enable automatic Studio startup under **System** from the final installation folder. Sign in again and check the launch path. Studio resumes the previous output. A manual stop persists. To restore, stop output and choose a recovery point under **System**.

## Troubleshooting

| Symptom | First check |
|---|---|
| Blank window | Check WebView2 or WebKitGTK. Launch Studio with `--browser` for diagnosis. |
| No display output | Close TRCC and other display tools. Check USB, the Linux device rule and service status under System. |
| Missing or dark artwork | Check both GIF files and orientation. Extract the full package to a new folder. |
| Incorrect fan readings | Compare fan speeds with the sensor source. Channel numbers can differ between Windows and Linux. |
| USB rate below 30 FPS | 24 and 30 FPS are targets. USB rate measures frames transmitted per second. Pulse does not pass game FPS to the LCD. |

## Development

### Tests and documentation

Run these checks in the checkout on Linux. The UI test requires Playwright and Chromium. Set `CHROME` to the browser executable if needed. Use `--screenshots` only to intentionally replace the documentation images.

```sh
go test -race -count=1 ./...
cargo test --locked --release --manifest-path display/Cargo.toml
python3 tools/ci_package.py test
bash linux/build.sh
python3 tools/browser_test.py dist/TrofeoStudio/trofeo-studio
```

[Build](docs/RELEASE.en.md) · [Tests](docs/TESTING.en.md) · [GitHub Issues](https://github.com/aproof-git/TrofeoStudio/issues) · [Community](CONTRIBUTING.en.md) · [Credits](THIRD_PARTY.en.md)
