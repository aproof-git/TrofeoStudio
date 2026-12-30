[Deutsch](ATLAS.md) · **English**

# Atlas Edition · 1.6.0

## Use a profile

Extract the entire [package for your platform](../README.en.md#stable-downloads--160) into a new folder. Open Studio and choose a profile on the left. The download includes all 13 Atlas profiles and 26 GIFs.

1. Select **Portrait** or **Landscape** above the preview. Check that the artwork and readings match the way your panel is mounted.
2. Open **Templates** to create an editable copy. **Classic templates** also lists the ten earlier designs. Classic **Horizon Pro** and Atlas **Horizon** are separate templates.
3. Check your [sensor assignments](SENSORS.en.md). To show the audio spectrum, enable it under **Profile → Performance & Audio**. The setting applies to both orientations.
4. **Save** keeps your draft. Select **Apply to LCD** to send it to the display.

![Studio with Atlas in portrait](screenshots/atlas-en.png)

## Artwork and orientation

Each design has two files. For Duel, Studio loads `BG/Atlas/Duel/portrait.gif` (462 × 1920) in portrait and `BG/Atlas/Duel/landscape.gif` (1920 × 462) in landscape. Automatic switching applies to the matching Atlas pair. A custom image remains a separate media choice.

![Studio with Atlas in landscape](screenshots/atlas-wide-en.png)

## Upgrade from an earlier version

Stop Studio and the renderer. Back up the entire data directory, including `BG`. A [profile backup](SYSTEM.en.md) excludes media. When you use a separate data directory, Studio copies missing Atlas files and leaves existing files intact.

For a previous default library with Duel first, Studio inserts Atlas profiles before the existing entries. It saves the previous library to `StudioData/Backup/*-pre-1.6.json` before making changes. Earlier built-in profiles carry the “· Classic” suffix. Upgrading does not send a draft to the LCD.

**Only classic profiles visible?** Check that you extracted the entire package. Verify both files for each design in your data directory, including letter case on Linux. Back up custom files before replacing them and restart Studio. An incomplete collection can cause a new library to start with classic profiles.
