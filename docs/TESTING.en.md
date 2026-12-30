[Deutsch](TESTING.md) · **English**

# Testing and acceptance

## 1.5 acceptance on Windows and Linux

1. Skip [Setup](SYSTEM.en.md) in an empty test directory, reopen it and create a profile. Restart and verify the language and draft.
2. Check **System** with and without a display. Disable the sensor source and recheck. Compare LCD FPS and game FPS separately.
3. Back up, change a mapping, save, stop the renderer and restore. Verify both orientations and the rollback copy.
4. Enable autostart, sign in again and check the launch path. Remove autostart and test the next login.

### Language checks

Switch German → English, visit every tab, reload and verify the preference. Edit a profile and switch back. Verify the draft, LCD language, bindings and configuration keys. Repeat on Windows and Linux.

## 1.3.0

### Automated tests

[PR 6](https://github.com/aproof-git/TrofeoStudio/pull/6) at c7a7ed3 passed test, windows and linux. Local Go race tests, static checks and JavaScript syntax checks passed before the documentation update. Linux rendered 20 PNGs across ten profiles at 462 × 1920 and 1920 × 462. Browser tests with simulated data covered global activation, overrides, reset, profile management and layouts. PNG tests exclude animation and USB.

### Development hardware checks

Development checks used Ryzen and RTX 4080 SUPER with Windows LHM and CachyOS hwmon plus NVIDIA drivers. Fans reported RPM under load. Linux CPU power and game FPS worked after fixes. Windows FPS passed a retest. Global activation was checked in a Windows test build.

### Repeatable acceptance

1. Back up data. Save a global mapping and open another profile.
2. Save an override, restart and compare both profiles.
3. Check both orientations on the panel. Compare idle and loaded fan RPM with a reference.
4. Test a foreground game. Check the [Linux FPS source](Linux.en.md) and assess the browser separately.
5. Record outstanding effects issues against the [roadmap](ROADMAP.en.md).

## 1.3.0-beta.1

Linux x86_64 with Go 1.25.4, Rust 1.91.1 and Chromium passed local race, editor and syntax checks. Fan and NVIDIA inputs were simulated. Process tests used a substitute. tools/linux_smoke.py rendered all 20 PNGs, checked second launch, sensors, a GIF path, configuration stability after preview and shutdown. Repeat USB access as a regular user, compare temperatures and cooling, verify CSV, audio and GIF playback under load and check login recovery.

## 1.2.0

### Completed checks

Linux Go 1.25.4 race tests passed. Checks covered empty startup, ten profiles, 94 templates, migration, backups, PNG dimensions, landscape text, mock LHM and CSV, decimal parsing, stopped fans, duplicate names, IDs, missing hardware, temperature differences, invalid paths, origins and stale drafts. Chromium tested GIF import, mood selection, mapping, layer edits and profile changes. Go vet, JS syntax and Windows cross-build passed. Use the isolated [browser test](../README.en.md#tests-and-documentation) with --screenshots to refresh images.

### Outstanding target-hardware checks

Pending at that stage were Windows UAC and relaunch, native rendering, USB switching between Duel, Thermal and Horizon, animation, music, CPU load and login tasks. Compare LHM with wiring and --lhm-list. Stop LHM during capture, check status, then disable CSV and apply again to verify logging stops.

The historical 1.2.0 test scope covered Linux and Chromium. Windows execution, physical USB output and CPU load on the target system were still open at that stage.
