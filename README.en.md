[Deutsch](README.md) · **English**

![Trofeo Studio](docs/branding/banner.svg)

# Trofeo Studio 1.8.0 · Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently.

[**Download 1.8.0 · Pulse**](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.0) · [Changelog](CHANGELOG.en.md) · [GPL-3.0-or-later](LICENSE)

[Install](docs/INSTALL.en.md) · [Display](docs/DISPLAY.en.md) · [Linux](docs/Linux.en.md) · [Desktop](docs/DESKTOP.en.md) · [Profiles](docs/PROFILES.en.md) · [Editor](docs/EDITOR.en.md) · [Sensors](docs/SENSORS.en.md) · [System](docs/SYSTEM.en.md) · [Roadmap](docs/ROADMAP.en.md) · [Build](docs/RELEASE.en.md) · [Tests](docs/TESTING.en.md)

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
