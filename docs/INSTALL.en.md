[Deutsch](INSTALL.md) · **English**

# Installation from 1.8.0-beta.1

With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

Development packages are test builds. The 1.7 downloads remain portable. Before updating, stop the LCD driver in Studio and choose **Quit Studio**. Closing the window keeps Studio running. Back up your data before switching.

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
