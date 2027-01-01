[Deutsch](INSTALL.md) · **English**

# Installation from 1.8.0

Before updating, stop LCD output and exit Studio. Back up your data folder. Setup detects an existing managed installation and asks whether to replace it. Declining keeps the previous installation. Portable folders are never removed automatically.

Windows Setup registers **TrofeoStudioDisplay** as an on-demand Windows service running as LocalService. Linux creates **trofeo-display.service** on demand in the systemd user session. Check with `Get-Service TrofeoStudioDisplay` or `systemctl --user status trofeo-display.service`. The transient Linux unit disappears when stopped. The service does not start automatically after reboot. Portable copies continue using the background process.

On Windows, setup runs the registered uninstaller in the default folder after confirmation and stops on failure. Unattended upgrades require `/REPLACEOLD=1`. Reinstall the previous package if installation fails after removal. Linux checks the new package before switching folders. Use `python3 install.py --replace` for pre-approved unattended upgrades.

## Windows x64

Open the file ending in `-Windows-x64-Setup.exe`. Select the language and optional desktop shortcut. Setup requires administrator privileges, installs to `Program Files\Trofeo Studio` and creates a Start menu entry. This test build is unsigned. The ZIP remains portable.

The installed app uses the running account’s `%LOCALAPPDATA%\TrofeoStudio\Data`. To migrate before first launch, close Studio and copy your existing `StudioData`, `BG`, `layouts` and `trofeo.conf` from the portable folder into the empty data directory, where present. Skip program files. Check media paths and autostart afterwards. Without migration, Studio starts a fresh setup.

Run the new installer to update. To remove Studio, first disable autostart in Studio, then choose **Windows Settings → Apps → Installed apps → Trofeo Studio**. User data is preserved.

## Linux x86_64

Extract the TAR.GZ into a separate directory. Run the following command next to `trofeo-studio` with Python 3.8 or later, without sudo.

```sh
python3 install.py --desktop
```

Omit `--desktop` for a menu entry only. Some desktops require marking the launcher as trusted. The application lives in `~/.local/opt/trofeo-studio`. Data defaults to `~/.local/share/trofeo-studio` or `$XDG_DATA_HOME/trofeo-studio`. Keep personal files in the data directory. Updates replace program files. Run the same command from a freshly extracted package to update.

To uninstall, disable autostart, quit Studio and the driver, then run the following command.

```sh
python3 ~/.local/opt/trofeo-studio/install.py --uninstall
```

User data, USB rules and the optional power service remain in place. See [Linux](Linux.en.md) for portable use and USB setup.

## Pulse

Back up the data folder before upgrading. Stop previous LCD output and disable previous display startup tasks. Close TRCC. [Display](DISPLAY.en.md)
