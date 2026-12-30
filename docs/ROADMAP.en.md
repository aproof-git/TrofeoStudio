[Deutsch](ROADMAP.md) · **English**

# Roadmap

## Windows and Linux · ongoing validation

- Check Intel temperatures and load against a reference. Report package power only with a source.
- Validate Radeon temperature, clocks, load, VRAM and fan RPM. Keep missing readings visible.
- Detect CPU package power, non-consecutive DIMMs and multiple NVMe drives. Preserve manual choices.
- Switch between German and English without changing profiles. Keep both manuals current.
- FX01 — Compare moving effects in the live preview with both LCD orientations.
- FX02 — Keep effects visible over a background image across profile changes and restarts.

## 1.5 · Regression tests

Validate [Setup and System](SYSTEM.en.md) on both platforms. Test autostart after signing in again, recovery with custom profiles and independent renderer shutdown. FX01 and FX02 remain open pending visual comparison.

## Future plans

| Version | Planned focus |
|---|---|
| 1.6 | Rework ten distinct templates, animated GIF backgrounds, configurable colour themes and more dynamic editor fields. |
| 1.7 | Evaluate native USB communication through HID or WinUSB on Windows and a suitable Linux interface. |
| 1.8 | Develop rendering and sensor integration. |
| 1.9 | Standalone operation, hardening and integration tests. |
| 2.0 | Independent operation on Windows and Linux after hardware validation; target Windows code signing. |

These are planning targets, not released features. USB backend selection and signing feasibility remain subject to validation.

Reports with OS, driver version, hardware and reproducible steps help with validation. [Report an issue](https://github.com/aproof-git/TrofeoStudio/issues/new/choose) · [Contribute](../CONTRIBUTING.en.md)
