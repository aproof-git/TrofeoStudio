[Deutsch](SYSTEM.md) · **English**

# System and setup in Trofeo Studio 1.8 Pulse

With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

[Desktop mode](DESKTOP.en.md) · In 1.7, closing the window leaves Studio running in the background.

[Home](../README.en.md) · [Sensors](SENSORS.en.md) · [Linux](Linux.en.md) · [Testing](TESTING.en.md)

## Create your first profile

![First setup screen in English](screenshots/setup-en.png)

1. Open **Setup** in the sidebar. It opens automatically for a new library. **Skip** keeps the current display unchanged.
2. Choose languages for Studio and the LCD independently. Match the orientation to the physical panel.
3. Check local LHM on Windows or hwmon on Linux. You can [map sensors](SENSORS.en.md) later if readings are unavailable. Compare fan channels with the actual wiring.
4. Name and review the starter profile. Enable autostart only if you want Studio to launch at login.
5. Finish setup and review the draft. Choose **Apply to LCD** when you are ready to replace the current display.

## Check system health

![System Health Center with simulated readings](screenshots/system-en.png)

The screenshot uses sample data. Open **System** and select **Recheck** after making changes.

| Reading | What to check |
|---|---|
| USB and renderer | USB detection and process status are separate signals. Model and orientation come from the active profile. Verify the image on the physical panel. |
| Configuration and media | Check for external edits to `trofeo.conf`, errors in either orientation and missing media. |
| Sensors and mapping | Studio queries the selected draft. The timestamp and latency describe the query. Individual hardware readings may have no source timestamp. Review missing or duplicate roles under **Sensors**. |
| USB rate | During output Studio shows transmitted frames per second when the service reports them. |

## Manage autostart

Open **System → Studio autostart** to check the current entry. After moving Studio, check the path and replace the entry if necessary. Test installations can share the same entry. Offline mode disables changes.

- **Windows** checks the `TrofeoStudio` and `TrofeoStudioX3D` tasks. If both exist, review them in Task Scheduler. The LCD task remains independent.
- **Linux** checks the [XDG entry](Linux.en.md#desktop-login) against the program and data paths. The optional power service remains independent.

## Restore a profile library

1. Save pending drafts and choose **System → Back up now**. Studio also backs up the previous state before applying a profile, completing setup or restoring a backup.
2. Stop the LCD renderer. Preserve any external edits to `trofeo.conf` separately. Restore missing media first.
3. Under **System**, select the timestamp and check the profile count and active profile. **Restore** replaces the entire library, including mappings and saved preferences.
4. Studio checks the checksum, format and profiles. It regenerates the LCD configuration from the saved active profile. With no active profile it leaves `trofeo.conf` unchanged. Review and reapply your profile.
5. To undo, select **Before restore**. After an interruption Studio attempts to recover the previous state at startup. If recovery fails, preserve the full data directory including `StudioData/restore.pending`.

**Retention** covers 3 to 50 points in `StudioData/Backup/`, with a default of 15. Reducing the limit can delete older points immediately. Legacy backup files are preserved. New JSON snapshots use a versioned wrapper. Never copy them directly over `profiles.json`.

**Before upgrading**, quit Studio and the renderer and copy the entire data directory separately. Recovery leaves media, logs, startup settings and the retention limit unchanged. The matching `.conf` file is a separate reference copy. Protect backups because they may contain credentials.

## Atlas

[Atlas and upgrades](ATLAS.en.md) · Extract the entire `BG/Atlas` folder. Before upgrading, back up your complete data directory including media.

[Manage profiles](PROFILES.en.md) · Profile management also uses System backups and retention settings.

## 1.8 · Display service

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

Windows Setup registers **TrofeoStudioDisplay** as an on-demand Windows service running as LocalService. Linux creates **trofeo-display.service** on demand in the systemd user session. Check with `Get-Service TrofeoStudioDisplay` or `systemctl --user status trofeo-display.service`. The transient Linux unit disappears when stopped. The service does not start automatically after reboot. Portable copies continue using the background process.

## Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently. [Display](DISPLAY.en.md)

When the library and configuration are unchanged, clicking **Apply to LCD** again creates no extra restore point. **Back up now** remains available. Windows checks running processes, enabled tasks in the Task Scheduler root and common installation directories for trofeo_lcd.exe. Old files and tasks are preserved.

### Disable a previous LCD task on Windows

If Studio reports an enabled startup task for `trofeo_lcd.exe`, select **System → Open Task Scheduler**. Select the task in **Task Scheduler Library** and check its program path on the **Actions** tab. Disable only the task that launches `trofeo_lcd.exe`. Leave Studio startup unchanged. Select **Recheck task** in Studio. Close any running legacy process separately.
