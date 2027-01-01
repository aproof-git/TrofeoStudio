[Deutsch](SENSORS.md) · **English**

# Sensor setup

[Overview](../README.en.md) · [Linux and USB](Linux.en.md) · [Tests](TESTING.en.md)

## Set defaults once

1. Open Horizon Pro · Classic and choose **Sensors**. On Windows run LibreHardwareMonitor as administrator and enable its local Remote Web Server. Enter `http://127.0.0.1:8085`. On Linux select **Use Linux sensors**.
2. Open **Map sensors · per profile → Load local sensors**. Compare the device, unit and live reading at idle and under load.
3. Under **Sensors → Map sensors**, select the RPM reading for the radiator, case, pump and top fan. Set the labels shown on the LCD in the editor.
4. Choose **Save as global defaults**. This saves the draft too. Profiles with the same source inherit activation, mappings and fan names. Existing overrides take precedence.
5. Check **Global · On** in another profile. To opt out, choose **Off · this profile only** and disable sensor CSV. **Save** updates the draft. **Apply to LCD** updates the display.

![Global activation with simulated Linux data](screenshots/global-en.png)

## Overrides

| Choice | Effect |
|---|---|
| Specific reading | Overrides that role for this profile |
| Automatic in this profile | Overrides a fixed global ID with automatic detection. Fan names can still apply. |
| Not installed | Excludes the role from core sensor checks |
| Reset profile to defaults | Clears local mappings, fan names and activation override in the draft |
| Remove global defaults | Saves the draft and removes defaults for this source |

Intervals, logging and warning thresholds belong to individual profiles. Defaults belong to the Studio data folder. LHM and hwmon IDs differ.

## Ryzen and GeForce example

| Role | Windows with LHM | Linux |
|---|---|---|
| CPU / CCD | Core (Tctl/Tdie), CCD1 (Tdie) | k10temp Tctl and Tccd1 |
| CPU_W | CPU Package or Package under CPU, watts | RAPL or [power service](Linux.en.md#optional-power-service) |
| DIMM1 / DIMM2 | Populated slots such as DIMM #1 and #3 | Separate spd5118 devices |
| SSD1 / SSD2 | Composite Temperature per drive | Composite per NVMe |
| GPU1 / GPU2 | GPU Fan 1 and 2 | NVML where RPM is available |
| VRAM | GPU Memory Junction in °C | Memory temperature where available |
| VRAM_USED / VRAM_TOTAL | Used and total memory in MiB | NVIDIA memory readings in MiB |

On the test system fans #1, #2, #3 and #6 correspond to radiator, rear, top and pump. Verify your wiring. Zero RPM is valid for a stopped fan. Dashes mean unavailable. BOARD and CHIPSET are optional, so their absence can coexist with OK status.

For FPS, enable monitoring and choose a layout containing `{fps}`. Restart the Windows renderer after configuration and keep the game in the foreground. On Linux follow [MangoHud setup](Linux.en.md#steam-and-mangohud). The preview uses sample values.

For support, record the source, profile, OS and Studio version. Load sensors and choose **Export diagnostics**. Review sensor names for private information before sharing.

## Intel and Radeon

Studio 1.7 extends Studio, custom layouts and CSV. Built-in renderer tiles have independent sources.

- **Windows** — Check Intel CPU Package, P/E cores, GPU Core, Hot Spot, memory and fans in LHM. Mark CCD as **Not installed** for Intel.
- **Linux** — Use hwmon with coretemp and cpufreq for Intel. Radeon uses amdgpu and available DRM values. CPU package power requires a readable counter or the optional service.
- **Multiple GPUs** — Bind GPU to the selected card’s core temperature. Automatic roles follow that card. Manual selections prevail. DELTA stays blank if GPU and HOT identify different cards.

Compare temperatures, clocks, memory, RPM and power under load against a reference. CPU_MAX tracks the hottest current core. GPU_PPT_W requires an explicit PPT reading. Missing data stays blank. Four new CSV columns follow the existing columns.

Automatic mapping orders detected DIMM temperatures by slot, including gaps such as #1 and #3. Studio uses Composite Temperature under LHM and the first NVMe temperature channel under Linux. Fixed mappings take precedence. Check device IDs when using several drives. Identify motherboard fan channels by their wiring.

## Atlas

Check global assignments and profile overrides when using a new template. Rotating the layout preserves sensor assignments. [Atlas and upgrades](ATLAS.en.md)

## Pulse

**Trofeo Display** handles USB output for a single Thermalright Trofeo Vision 9.16 on Windows and Linux. Studio and the display service run independently. [Display](DISPLAY.en.md)
