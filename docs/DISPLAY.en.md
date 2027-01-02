[Deutsch](DISPLAY.md) · **English**

# Trofeo Display · Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently.

Back up the data folder before upgrading. Stop previous LCD output and disable previous display startup tasks. Close TRCC.

## USB · 0416:5408

Open **Setup**, select the sensor source and check assignments. Open a template, choose portrait or landscape and click **Apply to LCD**. Stop the display service to release USB.

Under **System**, start a stock template with current sensor mappings. For custom layers use **Apply to LCD**. 24 or 30 FPS is a target. USB throughput measures transmitted frames per second, not panel refresh rate.

LCD output supports the bundled GIF pairs and simple layouts with text, rectangles, bars and rings. Audio spectrum, game and music screens and older tile layouts cannot be sent to the LCD in this version. Existing drafts are retained.

Use 462 × 1920 or 1920 × 462, contain scaling, no effects, zero offset and dimming.

Is the display mounted upside down? Enable **Profile → Rotate 180°** and select **Apply to LCD**. The background and layers rotate together in portrait and landscape. **Pulse PNG** shows the rotated output without USB. The live preview and editor stay upright. Drag and resize as usual.

Missing values appear as dashes. If busy, check other display software, cables and USB permissions. No second output engine starts automatically.

Studio resumes the last output on launch. A manual stop persists. Portable Studio may remain in the background to keep output alive.

[Installation](INSTALL.en.md) · [Linux](Linux.en.md)

## Update the running display

While output is running, **System → Native display control** defaults to **Current output**. **Update output** applies the frame rate and JPEG chroma subsampling. The LCD keeps its layout, background, orientation, rotation and sensor assignments even when a different profile is open in the editor.

Choose a template explicitly to switch to its stock layout. Use **Apply to LCD** to send an edited profile or a different profile orientation.

## Background only

Choose an image or GIF in your profile and enable **Background only**.
Apply the profile to the LCD to hide its layers. You can still edit them.
Turn the option off and apply again to restore the overlays.

Dimming affects the GIF. Text and readings keep their brightness.
Without a GIF you can select a solid colour. Change the frame rate and JPEG settings for the
running display under **System**.

## Personal media

Drop one file into **Media** or choose **Import**. Pick Fit or Fill and drag the image in the preview to reposition it. Select **Apply to LCD**. GIF animations loop automatically. Static WebP files are converted to PNG on import. Reimport older WebP files for LCD output.

Use GIF up to 4,194,304 pixels or PNG and JPEG up to 16,777,216 pixels. Each dimension is limited to 8192 pixels and the file to 64 MiB. Keep the imported copy in the library for restarts. On startup the renderer receives the image once over loopback. The installed service can continue playback when Studio closes.

**Parameters** lists native display and sensor settings. The editor offers text, rectangles, bars and rings. Existing legacy fields stay in saved profiles. Animated WebP and video are unsupported.
