[Deutsch](Linux.md) · **English**

# Trofeo Studio on Linux · 1.8

Manage autostart under [System](SYSTEM.en.md).



## Start

On Debian-based systems install the runtime libraries and extract the package. Verify all hashes before starting.

```bash
sudo apt install libudev1 xdg-utils libwebkit2gtk-4.1-0
mkdir -p "$HOME/.local/opt"
tar -xzf TrofeoStudio-1.8.0-Linux-x86_64.tar.gz -C "$HOME/.local/opt"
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


```bash
cat "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/trofeo-studio.desktop"
```

Check the `Exec=` line for `--silent` and `--data-dir`. Repeat setup if either path changes. A test installation can replace the same per-user entry. **Remove Studio autostart** affects future logins. With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

## Sensors

The default hwmon source reads `/sys/class/hwmon` and supplies data through a local session bridge. Compare values with `sensors` from lm-sensors or UEFI. Verify fan wiring and load response before saving. A pump tachometer only measures RPM. Missing channels may require kernel or driver support.

Open **Sensors → Map sensors · per profile → Load local sensors**. The list refreshes at the sampling interval. Save global defaults to share mappings and fan names for a source. Use profile overrides for exceptions. Apply to update the LCD. See [sensor setup](SENSORS.en.md).

Studio loads NVIDIA NVML through `libnvidia-ml.so.1` when available and falls back to `nvidia-smi` on PATH. The single fan readout uses the higher RPM of the first two available channels. Use `@GPU1@` and `@GPU2@` separately in custom layouts. Reset old motherboard assignments for these roles to automatic. Percentages stay separate from RPM. Built-in tiles use their own filters.



[Build](RELEASE.en.md)

## Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently. [Display](DISPLAY.en.md)
