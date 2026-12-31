[Deutsch](DESKTOP.md) · **English**

# Trofeo Studio 1.8 Public Beta 2 · Desktop Edition

Launch `TrofeoStudio.exe` on Windows or `./trofeo-studio` on Linux. Studio opens in its own window on Windows and Linux. Close the window to keep Studio running.  With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

On Windows 11 the embedded window follows the Windows app theme. Windows controls the title bar accent color. The editor keeps its own colors.

## First launch

Quit any earlier Studio instance and back up your profiles and media. Extract the package to a separate directory. On Windows, keep `TrofeoStudio.exe`, `trofeo_lcd.exe` and `BG` together. On Linux, test without an LCD and with a separate library.

```bash
./trofeo-studio --offline --data-dir "$HOME/.local/share/trofeo-desktop-test"
```

| Feature | How to use it |
|---|---|
| Reopen | Launch Studio again from the same directory with the same data folder. |
| Run in the background | Close or minimize the window. It hides in the tray if available, otherwise it stays minimized. |
| Tray menu | Show Studio, open the browser or request the quit dialog. |
| Browser mode | Use `TrofeoStudio.exe --browser` or `./trofeo-studio --browser`. Save before switching views and reload the other view. |
| Background launch | Use `--silent` for autostart. On Linux, `--no-browser` prints the private session URL. Keep that URL confidential. |
| Exit | With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio. |

## If the window does not appear

Windows requires the Microsoft Edge WebView2 Runtime. Linux uses GTK 3 and WebKitGTK 4.1 (Debian and Ubuntu `libwebkit2gtk-4.1-0`, Arch and CachyOS `webkit2gtk-4.1`). On Linux a missing runtime triggers the default browser. Without a graphical session Linux prints the local address.

The Linux tray requires an active StatusNotifier host. Studio stores window size and position in `StudioData/window.json`. On Wayland, the compositor controls positioning. To reset window settings, rename only this file while Studio is stopped.

## Check Windows startup
Studio resumes the last native output when launched. An explicit stop stays in effect. Apply stock Atlas profiles directly while the service is running. Studio switches output automatically. Classic profiles and custom layouts require confirmation before Studio starts trofeo_lcd. Disable any separate renderer autostart to avoid competing for USB.

If the editor does not confirm startup within 20 seconds of WebView2 initialization, Studio tries an Edge app window, then the default browser if Edge cannot be launched. To bypass WebView2, quit Studio completely and run `TrofeoStudio.exe --app-window`. Use `--browser` for direct browser access. The Edge app window uses a separate browser profile. Closing it leaves the local server running. Use **Quit Studio** to exit. The tray controls described above apply to the embedded window.

Check `%LOCALAPPDATA%\TrofeoStudio\startup.log` for window, navigation and renderer events. A running process does not confirm USB output.

## 1.8 · Display service

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

Windows Setup registers **TrofeoStudioDisplay** as an on-demand Windows service running as LocalService. Linux creates **trofeo-display.service** on demand in the systemd user session. Check with `Get-Service TrofeoStudioDisplay` or `systemctl --user status trofeo-display.service`. The transient Linux unit disappears when stopped. The service does not start automatically after reboot. Portable copies continue using the background process.
