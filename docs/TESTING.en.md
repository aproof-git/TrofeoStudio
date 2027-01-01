[Deutsch](TESTING.md) · **English**

# Testing and acceptance

## 1.7 · Desktop window acceptance criteria

The Windows CI job launches the packaged editor if WebView2 is available and checks its readiness signal. Screenshots use example data. USB output requires physical hardware.

| Scenario | Expected behavior |
|---|---|
| First launch | One window opens without a separate browser tab. Setup works in German and English. |
| Second launch | The existing window gains focus. Only one Studio instance runs. |
| Silent launch | Autostart with `--silent` opens neither a window nor a tab. |
| Browser mode | Both interfaces share profiles, media and backups. |
| Upgrade | A copy of the 1.6 library retains sensor mappings, custom media and both Atlas orientations. |
| Usability | Keyboard focus stays visible. Save and Apply remain accessible at 1280 × 720 with scaling up to 150%. |
| Shutdown | Studio and the LCD renderer can be stopped independently. |
| External links | Documentation opens in the default browser. The local session address stays inside Studio. |

## 1.6 · Atlas

Extract to a new folder. Use an empty data directory to check all 13 designs in both orientations and languages. Switch to custom media. Use a copy of an earlier library to verify the backup and restart twice to check for duplicates. Compare preview, PNG and physical LCD separately.

## 1.6 · Audio spectrum

Horizon starts with the spectrum hidden in a fresh library. Enable it, change orientation and save. Reopening retains the setting. Hiding it again and applying the profile removes the bars from the output while keeping the editor layer. Compare the preview, renderer PNG and physical LCD separately. A still image cannot confirm audio response or USB output.

## 1.5 acceptance on Windows and Linux

1. Skip [Setup](SYSTEM.en.md) in an empty test directory, reopen it and create a profile. Restart and verify the language and draft.
2. Under **System**, check USB detection and service status separately. Disable the sensor source and check again.
3. Back up, change a mapping, save, stop the renderer and restore. Verify both orientations and the rollback copy.
4. Enable autostart, sign in again and check the launch path. Remove autostart and test the next login.

### Language checks

Switch German → English, visit every tab, reload and verify the preference. Edit a profile and switch back. Verify the draft, LCD language, bindings and configuration keys. Repeat on Windows and Linux.

## 1.3.0

### Automated tests

[PR 6](https://github.com/aproof-git/TrofeoStudio/pull/6) at c7a7ed3 passed test, windows and linux. Local Go race tests, static checks and JavaScript syntax checks passed before the documentation update. Linux rendered 40 PNGs across ten profiles at 462 × 1920 and 1920 × 462. Browser tests with simulated data covered global activation, overrides, reset, profile management and layouts. PNG tests exclude animation and USB.

### Development hardware checks

Development checks used Ryzen and RTX 4080 SUPER with Windows LHM and CachyOS hwmon plus NVIDIA drivers. Fans reported RPM under load. Linux CPU power and game FPS worked after fixes. Windows FPS passed a retest. Global activation was checked in a Windows test build.

### Repeatable acceptance

1. Back up data. Save a global mapping and open another profile.
2. Save an override, restart and compare both profiles.
3. Check both orientations on the panel. Compare idle and loaded fan RPM with a reference.
4. Check USB throughput during output. The live preview includes sample data.

## 1.3.0-beta.1

Linux x86_64 with Go 1.25.4, Rust 1.91.1 and Chromium passed local race, editor and syntax checks. Fan and NVIDIA inputs were simulated. Process tests used a substitute. tools/linux_smoke.py rendered all 40 PNGs, checked second launch, sensors, a GIF path, configuration stability after preview and shutdown. Repeat USB access as a regular user, compare temperatures and cooling, verify CSV, audio and GIF playback under load and check login recovery.

## 1.2.0

### Completed checks

Linux Go 1.25.4 race tests passed. Checks covered empty startup, ten profiles, 94 templates, migration, backups, PNG dimensions, landscape text, mock LHM and CSV, decimal parsing, stopped fans, duplicate names, IDs, missing hardware, temperature differences, invalid paths, origins and stale drafts. Chromium tested GIF import, mood selection, mapping, layer edits and profile changes. Go vet, JS syntax and Windows cross-build passed. Use the isolated [browser test](../README.en.md#tests-and-documentation) with --screenshots to refresh images.

## 1.8 · [Installation](INSTALL.en.md)

CI checks installation, reinstallation and removal. On hardware, also save a profile, reopen it after updating and apply it to the LCD.

[Manage profiles](PROFILES.en.md) · Archive a profile, restart and restore it. After an upgrade, check that only Atlas and personal profiles are listed. Verify seven Classic choices under Templates.

## Pulse

LCD output supports the bundled GIF pairs and simple layouts with text, rectangles, bars and rings. Custom media, audio spectrum, game and music screens and older tile layouts cannot be sent to the LCD in this version. Existing drafts are retained. [Display](DISPLAY.en.md)
## Pulse template checks

Check 13 starter profiles, Happy New 2027 and seven Classic designs in both orientations using Pulse PNG. On hardware switch profiles, close Studio, verify the installed service stays active, then reopen Studio and stop output.
