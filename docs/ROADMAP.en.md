[Deutsch](ROADMAP.md) · **English** · [Back to Studio](../README.en.md)

# Trofeo Studio · Roadmap

## 1.8 · Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently.

Installation, profile management, visual editor, seven Classic templates and Happy New 2027. [Display](DISPLAY.en.md)

## 1.9 · Nexus → 2.0

The focus is on additional media formats, more editor layers and testing across more hardware configurations. No release date has been set for these features.

## Hardware

**Which devices have been tested?** Display tests so far used AMD Ryzen and NVIDIA GeForce. Studio has included sensor mappings for Intel CPUs and Radeon GPUs since 1.5. These mappings still need confirmation on physical hardware.

| Component | Windows | Linux | Validation |
|---|---|---|---|
| AMD Ryzen | LibreHardwareMonitor | hwmon | Hardware tested |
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
| [1.8.0](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.0) | **Pulse** · Trofeo Display · Happy New 2027 |
| [1.8.1](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.1) | Windows sends long layouts. Identical automatic backups are deduplicated. |
| [1.8.2](https://github.com/aproof-git/TrofeoStudio/releases/tag/v1.8.2) | 180° rotation for LCD and Pulse PNG with upright editing. |

[Full changelog](../CHANGELOG.en.md) · [Releases](https://github.com/aproof-git/TrofeoStudio/releases) · [Contribute](../CONTRIBUTING.en.md)
