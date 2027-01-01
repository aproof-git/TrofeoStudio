[Deutsch](DISPLAY.md) · **English**

# Trofeo Display · Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently.

Back up the data folder before upgrading. Stop previous LCD output and disable previous display startup tasks. Close TRCC.

## USB · 0416:5408

Open **Setup**, select the sensor source and check assignments. Open a template, choose portrait or landscape and click **Apply to LCD**. Stop the display service to release USB.

Under **System**, start a stock template with current sensor mappings. For custom layers use **Apply to LCD**. 24 or 30 FPS is a target. USB throughput measures transmitted frames per second, not panel refresh rate.

LCD output supports the bundled GIF pairs and simple layouts with text, rectangles, bars and rings. Custom media, audio spectrum, game and music screens and older tile layouts cannot be sent to the LCD in this version. Existing drafts are retained.

Use 462 × 1920 or 1920 × 462, contain scaling, no effects, zero offset and dimming. The 180° option in **Profile** rotates the entire image including GIF and sensors in portrait and landscape. Select **Apply to LCD** to send it. Pulse PNG checks the layout without USB. Missing values appear as dashes. If busy, check other display software, cables and USB permissions. No second output engine starts automatically.

Studio resumes the last output on launch. A manual stop persists. Portable Studio may remain in the background to keep output alive.

[Installation](INSTALL.en.md) · [Linux](Linux.en.md)

The 180° setting rotates the LCD and Pulse PNG in portrait and landscape. The live preview and editor stay upright, with normal drag and resize controls.
