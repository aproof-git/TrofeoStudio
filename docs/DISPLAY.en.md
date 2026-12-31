[Deutsch](DISPLAY.md) · **English**

# Native display control · Trofeo Vision 9.16

In 1.8 test builds with a bundled display module, open **System → Native display control**. Close TRCC and stop the regular LCD driver first. Choose one of the 13 Atlas templates, orientation, frame rate and JPEG sampling. Start output only with one Trofeo Vision 9.16 connected. The standard renderer remains available.

The session uses the selected profile’s sensor mappings at startup. Restart output to pick up changes. The template uses its bundled GIF and layout. Custom editor layers, audio and game FPS are not included. Missing readings appear as dashes. The USB rate in the header measures completed transfers. The game FPS field remains separate.

Start with 24 FPS and JPEG Q75 at 4:2:0. Try 4:2:2 to assess colored text. The 30 FPS option sets an experimental target. Under Linux the tested panel completed about 24 transfers per second. Actual refresh rate remains unverified.

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

Windows Setup registers **TrofeoStudioDisplay** as an on-demand Windows service running as LocalService. Linux creates **trofeo-display.service** on demand in the systemd user session. Check with `Get-Service TrofeoStudioDisplay` or `systemctl --user status trofeo-display.service`. The transient Linux unit disappears when stopped. The service does not start automatically after reboot. Portable copies continue using the background process.

Studio resumes the last native output when launched. An explicit stop stays in effect. Apply stock Atlas profiles directly while the service is running. Studio switches output automatically. Classic profiles and custom layouts require confirmation before Studio starts trofeo_lcd. Disable any separate renderer autostart to avoid competing for USB.

## Standalone USB test

Use the matching PR artifact `display-lab-windows` or `display-lab-linux`. Alternatively, run `cargo build --release --locked` in `display` with Rust 1.91.1 and a C compiler. Look in `target/release`. On Linux, run `chmod +x ./trofeo-display` after extraction and use `./trofeo-display` below.

1. Run `./trofeo-display.exe probe` to enumerate candidates without sending a frame or protocol request. USB IDs alone cannot confirm the model.
2. Proceed only with a physical **9.16** panel. Close TRCC and stop the LCD driver or service in Studio. Keep other display controls closed throughout the test.
3. Run `./trofeo-display.exe test trofeo-9.16 portrait`. Use `landscape` for horizontal mounting. Look for an upward white arrow, a complete white border and six bars from cyan to green across the middle. A USB response alone cannot confirm the picture.
4. Even after an error, restart your usual profile using **Apply to LCD** in Studio. Save any access error output. Leave existing drivers in place.

For offline testing, `./trofeo-display.exe preview portrait panel.jpg` creates a new native 1920 × 462 JPEG. Rotate it 90° counterclockwise to check portrait orientation.

Candidates are 0416:5408 and 0416:5409. Only model bytes 1 through 3 are allowed for this test. Other responses, multiple candidates or ambiguous bulk endpoints block image transfer. Process checks recognize common names and cannot replace coordination with other applications.

Protocol reference [haven80’s trofeo-lcd-rs](../linux/renderer/src/lib.rs) credits thermalright-trcc-linux. The prototype uses rusb, libusb and jpeg-encoder. See [Cargo.lock](../display/Cargo.lock) for versions.

## Live test on the 9.16

After the single frame succeeds, keep the renderer stopped and run `./trofeo-display.exe live trofeo-9.16 portrait`. Use `landscape` for horizontal mounting. The tool starts up to 300 frames in 30 seconds at up to 10 fps. A pending transfer may take longer. USB errors stop the test. Apply your profile again afterwards.

The tool polls `http://127.0.0.1:8085/data.json` locally every two seconds. It uses the highest recognized Celsius reading in each category, CPU Package or Core (Tctl/Tdie) for CPU and GPU Core for GPU. Dashes indicate missing or stale data. Without LibreHardwareMonitor, for example on Linux, the counter and progress bar still run. This test does not use Studio mappings or Linux hwmon.

## Test Atlas on the LCD

The standalone test embeds all 13 stock Atlas layouts in both orientations. The asset directory contains the original GIFs. Run from the repository root and adjust the executable path as needed. Omit the .exe extension on Linux.

```sh
./trofeo-display.exe atlas-preview portrait Duel artwork/Atlas duel.jpg
./trofeo-display.exe atlas trofeo-9.16 portrait Duel artwork/Atlas
```

The first command creates a still image without USB access. Before the second, close TRCC and stop the regular LCD renderer. The test runs for up to 30 seconds with at most 300 frames. Reapply your Studio profile afterwards. Use `landscape` for a horizontal panel. Replace `Duel` with any folder name from [Atlas](../artwork/Atlas).

- The FPS field shows test output throughput. The audio spectrum stays off.
- Windows reads LibreHardwareMonitor at 127.0.0.1:8085. Linux reads CPU, memory and available sensors via procfs and hwmon. GPU data depends on the driver. Unavailable readings use dashes and empty bars.
- This tool uses stock layouts, Poppins Medium and the repository GIFs. It does not import personal sensor mappings, media or editor changes and does not guess fan assignments.
- From `display`, run `cargo test --release --locked` offline. For an additional 30-second simulated USB test run `cargo test --release --locked endurance -- --ignored --nocapture`.
