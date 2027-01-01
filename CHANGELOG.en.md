[Deutsch](CHANGELOG.md) · **English**

## 1.8.3 · Pulse

Fix default rings, GPU hotspot and CPU clock in MHz. Layouts accept font sizes up to 80 and up to 200 lines within 9000 bytes. Preserve custom labels and correct the built-in Duell captions. Keep opacity settings out of the Canopy clock. Match Classic template names and summaries to the displayed readings. Show Atlas backgrounds in all seven Classic designs.

## 1.8.2 · Pulse

The 180° setting rotates the LCD and Pulse PNG in portrait and landscape. The live preview and editor stay upright, with normal drag and resize controls.

## 1.8.1 · Pulse

Windows sends long LCD layouts in short service arguments. Identical retries no longer create duplicate automatic backups. Setup and System detect the old Windows driver trofeo_lcd.exe.

## 1.8.0 · Pulse · 2027-01-01

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently.

Choose **Templates → Happy New 2027**. Fireworks light up a midnight skyline. The animation changes with orientation. CPU, GPU, clock and RAM stay clear of the lettering. Save it as a personal profile.

LCD output supports the bundled GIF pairs and simple layouts with text, rectangles, bars and rings. Custom media, audio spectrum, game and music screens and older tile layouts cannot be sent to the LCD in this version. Existing drafts are retained.

# Changelog

## 1.8.0-beta.2

The installed app includes a dedicated display service for the Trofeo Vision 9.16. Start it under **System → Native display control**. Exiting Studio keeps the LCD and sensor polling active. Reopen Studio and select **Stop display service** to release USB.

Before updating, stop LCD output and exit Studio. Back up your data folder. Setup detects an existing managed installation and asks whether to replace it. Declining keeps the previous installation. Portable folders are never removed automatically.

## 1.8.0-beta.1

The public beta includes Windows Setup, per-user Linux installation, profile management, seven Classic templates and the visual editor. Direct USB output for the Trofeo Vision 9.16 is optional. The existing renderer remains the default.

With LCD output active, **Quit Studio** closes the editor. The background process keeps updating sensors and the display. Launch Studio again to reopen the editor. To exit completely, stop LCD output first, then quit Studio.

Under **Sensors → Map sensors**, select the RPM reading for the radiator, case, pump and top fan. Set the labels shown on the LCD in the editor.

[Editor](docs/EDITOR.en.md) · Pick elements visually and edit them in the preview. The previous tools are available under **Expert**.

[Manage profiles](docs/PROFILES.en.md) · Search, rename and archive profiles. After backing up the library, Studio removes unchanged, inactive Classic defaults. Customized and active legacy profiles become personal profiles.

[Install and update](docs/INSTALL.en.md) · Windows Setup and Linux installation with optional desktop shortcuts.

## Trofeo Studio 1.7.0 · Desktop Edition

- [Desktop mode](docs/DESKTOP.en.md) for Windows and Linux with optional browser launch, window restoration and a tray menu.
- Windows checks editor readiness, offers Edge app mode and restarts the renderer for a valid active profile. Seven Classic choices preserve earlier libraries.
- Studio removes decorative dashes from unchanged Atlas layouts in both orientations. It compares each orientation separately, including copies. Custom layouts stay intact. Before updating, Studio saves the library to `StudioData/Backup/*-pre-1.7.json`. Use **Apply to LCD** to update the active display.

## Trofeo Studio 1.6.0 · Atlas Edition

- Atlas adds 13 editable templates with separate portrait and landscape layouts. The complete artwork pack loads automatically and switches GIFs with the display orientation.
- Template schema with a bilingual Aurora example. Studio backs up the existing library before adding Atlas profiles.
- Custom spectrum layers are optional per profile. Hiding them preserves both layouts.
- The header adapts to narrow windows. Keyboard focus is easier to see and switches use the selected language.

## Trofeo Studio 1.5.0

- [Setup and System](docs/SYSTEM.en.md) guide you through your first profile and check USB, renderer, media, sensors and autostart. Stop the LCD renderer independently.
- Versioned snapshots with configurable retention and rollback. Back up media separately.
- German and English Studio and manuals. Additional Intel and Radeon readings where supported, automatic DIMM and NVMe mapping and rounded GPU delta in previews.

## Trofeo Studio 1.3.0

- Native Linux support alongside Windows. Shared sensor defaults per source with profile overrides, live mappings, duplicate warnings and up to two decimal places for current and peak readings.
- Back up your data before upgrading. Existing mappings remain available. Apply your chosen profile again.
- Known issues include missing preview effects and backgrounds hiding effects. Some hardware needs manual mapping.

## Trofeo Studio 1.3.0-beta.2

Live sensor selection, technical details, duplicate detection and JSON diagnostics. Optional Linux NVML dual fan readings, CPU load and package power with an optional [power service](docs/Linux.en.md). Added VRAM_USED, VRAM_TOTAL, BOARD and CHIPSET to CSV and layouts. Manual assignments remain intact.

## Trofeo Studio 1.3.0-beta.1

Linux x86_64 renderer, udev access, XDG startup, per-user storage, hwmon and optional nvidia-smi, external FPS file and preview tests for all ten profiles in both orientations. Windows 1.2.0 remained unchanged.

## Trofeo Studio 1.2.0

All ten profiles now have individual 1920 × 462 and 462 × 1920 layouts ([issue 1](https://github.com/aproof-git/TrofeoStudio/issues/1)). Landscape preview appears above the editor. Layers, tile arrangement and background positions follow orientation. Media, sensor bindings and logs remain shared.

Thermal uses two rows of eight tiles. Horizon Pro groups readings into four sections. Batch validation covers both orientations and checks PNG dimensions. Branding is now Trofeo Studio. Profile 10 is Neon.

On first launch Studio backs up the 1.1.0 library and adds the second orientation. Adjust custom layouts and reapply. This unsigned Windows x64 build uses renderer 3.20.0. Automated tests covered profiles, migration and the browser. These automated checks excluded the physical panel.
