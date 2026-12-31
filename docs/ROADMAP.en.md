[Deutsch](ROADMAP.md) · **English** · [Back to Studio](../README.en.md)

# Trofeo Studio · Roadmap

**[Download 1.7](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.7.0)** · [Development](#development) · [Hardware](#hardware) · [Version history](#version-history)

Desktop Edition 1.7 runs in its own window. A separate renderer, `trofeo_lcd`, draws the image and sends it to the Trofeo Vision 9.16 over USB. The goal for 2.0 is to move both tasks into Studio in stages.

## Development

### 1.8 Public Beta 1 · Installation and usability

| Status | What changes for you |
|---|---|
| **Tested** | Windows Setup and Linux installation offer an optional desktop shortcut. Installation and autostart have been tested on both systems. Portable packages remain available. |
| **Tested** | Rename, archive and restore personal profiles. Seven Classic designs are available as templates. Migration backs up the library and preserves customized and active profiles. |
| **In development** | Pick elements visually and edit them in the preview in Standard mode. Expert mode retains precise layout controls. |
| **Planned** | Sign the Windows application and installer. Test direct USB output on Windows and Linux while keeping the existing renderer available. |

The public beta includes Windows Setup, per-user Linux installation, profile management, seven Classic templates and the visual editor. Direct USB output for the Trofeo Vision 9.16 is optional. The existing renderer remains the default. [Native display output](DISPLAY.en.md)

### 1.9 to 2.0 · Direct display output

**1.9 · Rendering and sensors**

Studio will combine layouts with live readings and send frames through the new USB interface. Both orientations need testing on the display.

**2.0 · Standalone operation**

Retiring the separate renderer depends on reliable direct output to a physical Trofeo Vision 9.16 on both Windows and Linux. Version targets may change.

## Hardware

**Which devices have been tested?** Display tests so far used AMD Ryzen and NVIDIA GeForce. Studio has included sensor mappings for Intel CPUs and Radeon GPUs since 1.5. These mappings still need confirmation on physical hardware.

| Component | Windows | Linux | Validation |
|---|---|---|---|
| AMD Ryzen | LibreHardwareMonitor, plus PawnIO in the renderer on supported models | hwmon | Hardware tested |
| NVIDIA GeForce | LibreHardwareMonitor | NVML or nvidia-smi | Hardware tested |
| Intel Core | LibreHardwareMonitor for CPU package and available P/E cores | coretemp and cpufreq | Implemented |
| AMD Radeon | LibreHardwareMonitor for GPU, hot spot, memory and fans | amdgpu via hwmon and DRM | Implemented |

Available readings depend on the model, driver and sensor source. On systems with multiple GPUs, use core and hot spot temperatures from the same card for a meaningful delta.

[**Set up Intel and Radeon sensors**](SENSORS.en.md#intel-and-radeon) · [Testing guide](TESTING.en.md) · [Report hardware results](https://github.com/aproof-git/TrofeoStudio/issues/new/choose)

## Version history

| Version | Milestone |
|---|---|
| [1.1.0](https://github.com/aproof-git/TrofeoStudio/tree/v1.1.0) | **Windows** · The early profile library laid the groundwork for separate portrait and landscape layouts. |
| [1.2.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.2.0) | **Landscape** · Separate layouts for 462 × 1920 and 1920 × 462 pixels. The Trofeo Studio name became consistent across the project. |
| [1.3.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.3.0) | **Linux** · Native Linux display output, shared sensor mappings, live readings and automated builds for both systems. |
| [1.4 · Development phase](https://github.com/aproof-git/TrofeoStudio/pull/15) | **Hardware** · Intel and Radeon sensor work shipped with 1.5. |
| [1.5.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.5.0) | **Setup** · German and English, guided setup, system checks, backups and recovery. |
| [1.6.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.6.0) | **Atlas Edition** · 13 profiles with 26 animated backgrounds. Artwork follows the orientation. The audio spectrum is optional. |
| [1.7.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.7.0) | **Desktop Edition** · Dedicated window, tray menu, window position recovery and optional browser launch. |

[Full changelog](../CHANGELOG.en.md) · [Releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Contribute](../CONTRIBUTING.en.md)
