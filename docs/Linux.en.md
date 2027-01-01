[Deutsch](Linux.md) · **English**

# Trofeo Studio on Linux · 1.8

Manage autostart under [System](SYSTEM.en.md).

## Start

On Debian-based systems install the runtime libraries and extract the package. Verify all hashes before starting.

Start in a directory containing only the [Linux archive](https://github.com/aproof-git/TrofeoStudio/releases/latest) and its matching `SHA256SUMS.txt`. Run these commands in Bash on Debian or Ubuntu.

```bash
sudo apt install libudev1 xdg-utils libwebkit2gtk-4.1-0
(
  set -e
  mkdir -p "$HOME/.local/opt"
  archives=(./TrofeoStudio-*-Linux-x86_64.tar.gz)
  [ "${#archives[@]}" -eq 1 ] && [ -f "${archives[0]}" ] || { echo "Place exactly one Linux archive in this folder."; exit 1; }
  grep -F " ${archives[0]#./}" SHA256SUMS.txt | sha256sum -c -
  tar -xzf "${archives[0]}" -C "$HOME/.local/opt"
  cd "$HOME/.local/opt/TrofeoStudio"
  sha256sum -c SHA256SUMS.txt
  ./trofeo-studio
)
```

[Desktop mode](DESKTOP.en.md) · Desktop Edition uses WebKitGTK 4.1. Use `--browser` to open a browser or `--no-browser` to print the private session URL only. Launch again with the same data directory to activate the running session.

## USB access

Install the included udev rule for the active local user. Run Studio itself without sudo.

```bash
sudo install -m 0644 70-trofeo-studio.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger --action=add --subsystem-match=usb --attr-match=idVendor=0416
```

Reconnect the device to activate the rule. The rule covers several USB IDs. Pulse supports one Trofeo Vision 9.16 with 0416:5408. Close other LCD software, verify orientation with Pulse PNG and apply. Check service status under System if necessary.

## Data

The data directory is `${XDG_DATA_HOME:-$HOME/.local/share}/trofeo-studio`. Use `--data-dir` to change it. Test with `--offline` and an empty directory. Studio verifies the hash of `trofeo-display`. Keep both programs together and back up your data directory before updates. Review media and sensor IDs after switching systems.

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

Studio loads NVIDIA NVML through `libnvidia-ml.so.1` when available and falls back to `nvidia-smi` on PATH. The single fan readout uses the higher RPM of the first two available channels. Use `@GPU1@` and `@GPU2@` separately in custom layouts. Reset old motherboard assignments for these roles to automatic. Percentages stay separate from RPM.

[Build](RELEASE.en.md)

## Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently. [Display](DISPLAY.en.md)
## Optional power service

Studio first reads the energy counter for CPU_W. The optional service can help if `/sys/class/powercap/intel-rapl:0/energy_uj` exists but is unreadable by your user. It runs separately from the display service. Review both files in the extracted Linux package before installing system-wide.

```sh
sudo install -D -m 0644 trofeo-power.py /usr/local/lib/trofeo-power.py
sudo install -m 0644 trofeo-power.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now trofeo-power.service
systemctl status trofeo-power.service
cat /run/trofeo-power/watts
```

Allow a few seconds for the first reading. Run `sudo systemctl disable --now trofeo-power.service` to stop and disable this service.
