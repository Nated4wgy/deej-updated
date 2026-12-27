# Deej for Windows 11 v1.2.1

Download **deej-windows-amd64.zip** for the portable Silver and Graphite mixer. This update fixes a volume jump that could occur when the foreground and unmapped faders both controlled the same app.

## Changes

- The foreground fader keeps control of its assigned app across audio refreshes. Unmapped volume, mute and meter readings follow the same rule.
- The mixer spends less time calculating latency during slider movements and writes its status file half as often.
- GIF previews run in the background. Only animations used by the display or a profile are stored when you save.
- Diagnostics can acknowledge crash reports without deleting them. Startup errors are easier to identify.
- Application buttons require a local executable. Replace any network paths or mapped network drives in your assignments.
- The matching S3 firmware reports display task startup failures while keeping the controls available.

## Downloads

| Archive | Use |
| --- | --- |
| `deej-windows-amd64.zip` | Portable app, starter configuration, nine GIFs and checksums |
| `deej-esp32s3.zip` | Firmware, checksums and instructions for the S3 build |
| `deej-screensavers.zip` | Just the nine original animations |
| `deej-enclosure-v6-source.zip` | Editable OpenSCAD case, font and fit tests |

## Upgrade

Quit the old mixer. Extract the Windows archive into a new folder and copy over your existing `config.yaml`, `savers` folder and `.deej-theme` if present. Check Start with Windows after moving the executable.

The Windows fixes work with the v1.2.0 S3 firmware. Update the firmware to enable the new display startup warning. Classic Arduino controllers continue to use the serial setting. **If your board uses the XMC recovery bootloader, flash only the application at 0x10000.** [S3 flash guide](https://github.com/Nated4wgy/deej-updated/blob/v1.2.1/docs/esp32s3.md#build-and-upload)

[Setup and parts list](https://github.com/Nated4wgy/deej-updated/blob/v1.2.1/README.md#bill-of-materials) · [S3 wiring diagram](https://github.com/Nated4wgy/deej-updated/blob/v1.2.1/assets/deej-s3-wiring.svg) · [Original Arduino diagram](https://github.com/omriharel/deej/blob/master/assets/schematic.png) · [Full changelog](https://github.com/Nated4wgy/deej-updated/blob/v1.2.1/CHANGELOG.md)

[Compare all changes since v1.2.0](https://github.com/Nated4wgy/deej-updated/compare/v1.2.0...v1.2.1)
