[Deutsch](Linux.md) · **English**

# Trofeo Studio on Linux · 1.7

Manage autostart under [System](SYSTEM.en.md).

The 1.7.0 binaries target x86_64 with glibc 2.39 or later. Check with `ldd --version`. Build locally for older libraries. Use a graphical session with logind. For audio use PulseAudio or the PulseAudio interface of PipeWire. FFmpeg handles video and playerctl supplies optional media information.

## Start

On Debian-based systems install the runtime libraries and extract the package. Verify all hashes before starting.

```bash
sudo apt install libudev1 libpulse0 xdg-utils libwebkit2gtk-4.1-0
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.7.0-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
cd "$HOME/.local/opt/TrofeoStudio"
sha256sum -c SHA256SUMS.txt
./trofeo-studio
```

[Desktop mode](DESKTOP.en.md) · Desktop Edition uses WebKitGTK 4.1. Use `--browser` to open a browser or `--no-browser` to print the private session URL only. Launch again with the same data directory to activate the running session.

## USB access

Install the included udev rule for the active local user. Run Studio itself without sudo.

```bash
sudo install -m 0644 70-trofeo-studio.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=usb --attr-match=idVendor=0416
```

The rule covers 0416:5408, 0416:5409 and 0416:5302. Reconnect the device or reboot if access has not updated. Close other LCD software. Verify orientation and the PNG preview, then apply the profile. Check `StudioData/renderer.log` if the display stays blank.

## Data

Studio stores `BG`, `layouts`, `StudioData` and `trofeo.conf` under `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio`. Use `--data-dir "/your/path"` for a different private directory. Test with `--offline` and a separate folder to avoid USB output. Studio checks the bundled renderer hash. Keep the programs together and back up your data before updates. Windows profiles do not import automatically. Copy media into BG, reselect it and review paths and sensor IDs.

## Desktop login

1. Start Studio normally from its permanent location without `--offline`. Apply a profile and check the LCD.
2. Select **System → Enable Studio autostart**. In German use **System → Studio-Autostart einrichten**. Studio stores absolute program and data paths.
3. Sign out and back in. Studio starts without a browser. An active profile and accessible display let it start the renderer automatically. Avoid a second autostart entry for `trofeo_lcd`.

```bash
cat "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/trofeo-studio.desktop"
```

Check the `Exec=` line for `--silent` and `--data-dir`. Repeat setup if either path changes. A test installation can replace the same per-user entry. **Remove Studio autostart** affects future logins. With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

## Sensors

The default hwmon source reads `/sys/class/hwmon` and supplies data through a local session bridge. Compare values with `sensors` from lm-sensors or UEFI. Verify fan wiring and load response before saving. A pump tachometer only measures RPM. Missing channels may require kernel or driver support.

Open **Sensors → Map sensors · per profile → Load local sensors**. The list refreshes at the sampling interval. Save global defaults to share mappings and fan names for a source. Use profile overrides for exceptions. Apply to update the LCD. See [sensor setup](SENSORS.en.md).

Studio loads NVIDIA NVML through `libnvidia-ml.so.1` when available and falls back to `nvidia-smi` on PATH. The single fan readout uses the higher RPM of the first two available channels. Use `@GPU1@` and `@GPU2@` separately in custom layouts. Reset old motherboard assignments for these roles to automatic. Percentages stay separate from RPM. Built-in tiles use their own filters.

## Build from source

Use Go 1.25.4, Rust/Cargo 1.91.1, a C compiler and Python 3.

```bash
sudo apt install build-essential pkg-config libudev-dev libpulse-dev python3
bash linux/build.sh
./dist/TrofeoStudio/trofeo-studio
```

The build downloads locked Rust dependencies, embeds the renderer digest and tests 20 PNG previews without USB.

## Optional power service

If package-0 is unreadable, inspect the supplied files before installing the Python 3 system service. It reads the energy counter as root and exposes one-second average power to all local users. The raw counter permissions remain unchanged. Run these commands in the extracted package.

```bash
sudo install -D -m 0644 trofeo-power.py /usr/local/lib/trofeo-power.py
sudo install -m 0644 trofeo-power.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now trofeo-power.service
```

After a few seconds check `cat /run/trofeo-power/watts` and `systemctl status trofeo-power.service`. Studio updates do not require reinstalling the service. To uninstall only the files installed above, run the following commands.

```bash
sudo systemctl disable --now trofeo-power.service
sudo rm /etc/systemd/system/trofeo-power.service /usr/local/lib/trofeo-power.py
sudo systemctl daemon-reload
```

The renderer tries a readable energy counter, then a recent service reading, then the sensor bridge. An unreadable counter should leave a missing reading.

## Game FPS

Enable FPS monitoring and apply a layout with FPS such as Duel. Keep Studio running. The LCD refresh rate is a separate setting. The editor uses samples. Wayland may restrict foreground window detection.

### Steam and MangoHud

1. Install MangoHud for your Steam distribution. Check native installations with `command -v mangohud`. Flatpak needs MangoHud and access to the output directory inside the sandbox.
2. Under **Sensors → Game FPS on Linux**, copy the launch option. Studio normally creates `$XDG_RUNTIME_DIR/trofeo-fps` in a logind session.
3. Save your existing Steam launch options. Combine them with the copied option, using `%command%` once. Restart the game. Use this only where overlays are permitted.
4. While playing, run `./trofeo_lcd --studio-metrics` from the package directory to check the external FPS source and power service independently of USB. Readings appear after the first complete row and expire after five seconds.

MangoHud logs every 500 ms. Files include system information and grow during play. The most recent valid file wins. After playing, remove your logs as needed and restore the previous launch options to stop logging.

### External file

An explicit `TROFEO_FPS_FILE` takes precedence. Otherwise the renderer checks `$XDG_RUNTIME_DIR/trofeo.fps` for one fresh number before checking MangoHud. An external application must update the file during play.

## Atlas

[Atlas and upgrades](ATLAS.en.md) · Extract the entire `BG/Atlas` folder. Before upgrading, back up your complete data directory including media.

## 1.8 · Display service

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

Windows Setup registers **TrofeoStudioDisplay** as an on-demand Windows service running as LocalService. Linux creates **trofeo-display.service** on demand in the systemd user session. Check with `Get-Service TrofeoStudioDisplay` or `systemctl --user status trofeo-display.service`. The transient Linux unit disappears when stopped. The service does not start automatically after reboot. Portable copies continue using the background process.
