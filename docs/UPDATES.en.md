[Deutsch](UPDATES.md)

# Pulse updates

In **System → Updates**, click to request the selected catalog and its signature from GitHub. Stable is selected by default. Preview also allows beta releases. Development builds marked `dev-` and offline mode disable online checks.

Studio verifies the Ed25519 signature with the embedded public key. An offer shows release notes, package name and size. Downloading checks the catalog again and stops if the offer changed. Only files matching the expected size and SHA-256 digest receive their final name in the user cache. Studio displays the path. Downloading never installs software or stops LCD output. Catalog signing is separate from Windows application signing.

## Moving from 1.8.0 through 1.8.3

Download the helper for your platform and `SHA256SUMS.txt` from a stable Pulse release starting with 1.8.4. Compare the digest against the helper entry before running it.

- Windows x64 · Run `Get-FileHash .\pulse-update.exe -Algorithm SHA256` in PowerShell. Use `.\pulse-update.exe` to start the local file.
- Linux x86_64 · Run `sha256sum pulse-update`, then `chmod +x pulse-update` after verification.

Use `--version` to view the platform and build commit offline. The catalog signature covers the Studio packages. It does not sign the helper itself. Until the signed catalog is available, install the full package from the release manually.

The standalone downloader expects your installed version and package type. Examples for Windows Setup, portable Windows and Linux with 1.8.2:

```text
.\pulse-update.exe 1.8.2 windows
.\pulse-update.exe 1.8.2 portable
./pulse-update 1.8.2 linux
```

Use one command with your actual version. The tool relies on your version input. Once confirmed it downloads the latest full stable Pulse package offered. It does not migrate data. Before installing, close Studio, stop LCD output and back up your data. [Installation guide](INSTALL.en.md)

## Guided update

Download remains the default. Append `--install` to install. Stop LCD output and exit Studio before the second confirmation. The helper assumes default data locations. For a custom `--data-dir`, use download mode and back up your data separately.

- Windows Setup starts the installer with a Windows elevation prompt after backing up data.
- Windows Portable requires the full existing application directory in `$env:PULSE_PORTABLE`. Run the helper from outside that directory. It carries over user files and stops on name collisions.
- Linux with `linux` uses the existing per-user installation and Python 3 without sudo. Use `linux-portable` for a separate copy beside the data directory. Start the displayed executable manually. Existing launchers stay unchanged.

The helper prints the backup path. Use `pulse-update restore "backup path"` only with your own unmodified local backup. The original destination directory must exist. The displaced directory is retained. Windows Portable backs up the whole application directory. Other modes back up local Studio data. Use the previous package to revert the application version in those modes. External media and system services are outside the data backup. Keep backups private.

## Preparing a catalog

For maintainers only. Use a verified release folder containing all three original packages and SHA256SUMS.txt. Keep the private key outside the repository. Store an encrypted backup and its password separately.

```sh
python tools/update_catalog.py stable 1.8.4 /path/to/packages /path/to/updates --de "Versionshinweise" --en "Release notes"
```

This creates local files only. After verifying the published release assets, publish the pair `updates/stable.json` and `updates/stable.json.sig` together on the separate `update-channel` branch. Use `preview` for beta releases. The channel remains inactive until a catalog is published.
