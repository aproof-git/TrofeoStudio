[Deutsch](ATLAS.md) · **English**

# Atlas · Desktop Edition 1.7.0

Studio removes decorative dashes from unchanged Atlas layouts in both orientations. It compares each orientation separately, including copies. Custom layouts stay intact. Before updating, Studio saves the library to `StudioData/Backup/*-pre-1.7.json`. Use **Apply to LCD** to update the active display.

## Use a profile

Extract the entire [package for your platform](../README.en.md#stable-downloads--170) into a new folder. Open Studio and choose a profile on the left. The download includes all 13 Atlas profiles and 26 GIFs.

1. Select **Portrait** or **Landscape** above the preview. Check that the artwork and readings match the way your panel is mounted.
2. The seven Classic designs appear only under **Templates → Classic templates**. Save a draft to create a personal profile.
3. Check your [sensor assignments](SENSORS.en.md). To show the audio spectrum, enable it under **Profile → Performance & Audio**. The setting applies to both orientations.
4. **Save** keeps your draft. Select **Apply to LCD** to send it to the display.

![Studio with Atlas in portrait](screenshots/atlas-en.png)

## Artwork and orientation

Each design has two files. For Duel, Studio loads `BG/Atlas/Duel/portrait.gif` (462 × 1920) in portrait and `BG/Atlas/Duel/landscape.gif` (1920 × 462) in landscape. Automatic switching applies to the matching Atlas pair. A custom image remains a separate media choice.

![Studio with Atlas in landscape](screenshots/atlas-wide-en.png)

## Upgrade from an earlier version

Stop Studio and the renderer. Back up the entire data directory, including `BG`. A [profile backup](SYSTEM.en.md) excludes media. When you use a separate data directory, Studio copies missing Atlas files and leaves existing files intact.

After backing up the library, Studio removes unchanged, inactive Classic defaults. Customized and active legacy profiles become personal profiles.

**Missing artwork?** Check both GIF files in the design folder and verify letter case on Linux. Select the design again under Templates.
