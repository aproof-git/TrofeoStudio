[Deutsch](DISPLAY.md) · **English**

# USB test pattern for the Trofeo Vision 9.16

This standalone tool sends one image directly via USB. It is separate from the installer and autostart. It leaves profiles, driver bindings and services unchanged. Regular operation still uses `trofeo_lcd`.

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
