[Deutsch](UPDATES.md)

# Pulse updates

In **System → Updates**, click to request the selected catalog and its signature from GitHub. Stable is selected by default. Preview also allows beta releases. Development builds marked `dev-` and offline mode disable online checks.

Studio verifies the Ed25519 signature with the embedded public key. An offer shows release notes, package name and size. Downloading checks the catalog again and stops if the offer changed. Only files matching the expected size and SHA-256 digest receive their final name in the user cache. Studio displays the path. Downloading never installs software or stops LCD output. Catalog signing is separate from Windows application signing.

## Moving from 1.8.0 through 1.8.3

The standalone downloader expects your installed version and package type. Examples for Windows Setup, portable Windows and Linux with 1.8.2:

```text
pulse-update.exe 1.8.2 windows
pulse-update.exe 1.8.2 portable
./pulse-update 1.8.2 linux
```

Use one command with your actual version. The tool relies on your version input. Once confirmed it downloads the latest full stable Pulse package offered. It does not migrate data. Before installing, close Studio, stop LCD output and back up your data. [Installation guide](INSTALL.en.md)

## Preparing a catalog

For maintainers only. Use a verified release folder containing all three original packages and SHA256SUMS.txt. Keep the private key outside the repository. Store an encrypted backup and its password separately.

```sh
python tools/update_catalog.py stable 1.8.4 /path/to/packages /path/to/updates --de "Versionshinweise" --en "Release notes"
```

This creates local files only. After verifying the published release assets, publish the pair `updates/stable.json` and `updates/stable.json.sig` together on the separate `update-channel` branch. Use `preview` for beta releases. The channel remains inactive until a catalog is published.
