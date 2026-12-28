# Deej for Windows 11 v1.3.0

Download **deej-windows-amd64.zip** to update the mixer. If you already run v1.2.1, keep your S3 firmware and existing configuration.

![Graphite front panel with five physical fader positions](https://raw.githubusercontent.com/Nated4wgy/deej-updated/v1.3.0/assets/deej-graphite.jpg)

## Changes

- The front panel and Mixer settings now share five vertical faders in Silver and Graphite. Each orange line tracks a physical slider on a 0–100 scale.
- Segmented meters show audio activity. The front panel holds recent peaks briefly and marks muted channels even when the slider is up.
- Mixer settings show assignments under each fader and a separate Windows level when it differs. Narrow windows and other channel counts use a compact list.
- Settings keep the controller connection visible while you edit mappings, preview the S3 display or check diagnostics.

[See the mixer and display settings](https://github.com/Nated4wgy/deej-updated/blob/v1.3.0/README.md#using-the-mixer)

## Downloads

| Archive | Use |
| --- | --- |
| `deej-windows-amd64.zip` | Portable app, starter configuration, nine GIFs and checksums |
| `deej-esp32s3.zip` | Firmware, checksums and instructions for the S3 build |
| `deej-screensavers.zip` | Just the nine original animations |
| `deej-enclosure-v6-source.zip` | Editable OpenSCAD case, font and fit tests |

## Upgrade

Quit the old mixer. Extract the Windows archive into a new folder and copy over your existing `config.yaml`, `savers` folder and `.deej-theme` if present. Check Start with Windows after moving the executable.

Classic Arduino controllers continue to use the serial setting. **If your board uses the XMC recovery bootloader, flash only the application at 0x10000.** [S3 flash guide](https://github.com/Nated4wgy/deej-updated/blob/v1.3.0/docs/esp32s3.md#build-and-upload)

[Setup and parts list](https://github.com/Nated4wgy/deej-updated/blob/v1.3.0/README.md#bill-of-materials) · [S3 wiring diagram](https://github.com/Nated4wgy/deej-updated/blob/v1.3.0/assets/deej-s3-wiring.svg) · [Original Arduino diagram](https://github.com/omriharel/deej/blob/master/assets/schematic.png) · [Full changelog](https://github.com/Nated4wgy/deej-updated/blob/v1.3.0/CHANGELOG.md)

[Compare all changes since v1.2.1](https://github.com/Nated4wgy/deej-updated/compare/v1.2.1...v1.3.0)
