[Deutsch](ROADMAP.md) · **English**

# Roadmap

## 1.6 · Templates and editor

1. **16-01** Validate the draft in the source directory `design/1.6`. Preserve existing profiles. Test migration on copies, including rollback. The example uses placeholder paths and is not loaded by Studio.
2. **16-02–04** Add theme colours, widget overrides, searchable sensor bindings and visual editing. Enforce unique IDs and keep widgets inside the canvas in both orientations.
3. **16-05–07** Build Aurora, Tiles, Gaming, Benchmark, Focus, Reactor, Matrix, Cosmos, Liquid and Showcase. Each needs its own licensed GIF and static fallback. Test FX01 and FX02, DE/EN, performance and LCD output under Windows and Linux.
4. **Later** Add undo, snapping and template exchange. Reject paths outside the package and executable content before import.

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

1.6 focuses on templates and media. From 1.7 we plan to evaluate direct USB communication using HID or WinUSB on Windows and a suitable Linux interface. 1.8 targets rendering and sensors, followed by standalone operation and hardening in 1.9. The goal for 2.0 is independent operation after hardware testing.

[Report an issue](https://github.com/aproof-git/TrofeoStudio/issues/new/choose) · [Contribute](../CONTRIBUTING.en.md)
