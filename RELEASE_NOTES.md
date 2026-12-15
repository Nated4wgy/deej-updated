# Deej for Windows 11 v1.2.0

The front panel shows all five faders, peak and hold meters, mute controls and app assignments. Switch between Silver and Graphite from the gear menu. The Windows tray follows the same theme.

- Save named profiles, calibrate individual S3 sliders and enable volume pickup to avoid sudden changes when taking control.
- Import and preview a GIF, then transfer it to the S3. Nine animations are included.
- The matching firmware separates SPI writes from fader sampling and rejects isolated input spikes during GIF playback.
- Foreground app switching and reconnect handling have been updated. Diagnostics now links to local crash reports.

## Downloads

| Archive | Use |
| --- | --- |
| `deej-windows-amd64.zip` | Portable app, starter configuration, nine GIFs and checksums |
| `deej-esp32s3.zip` | Firmware, checksums and instructions for the S3 build |
| `deej-screensavers.zip` | Just the nine original animations |
| `deej-enclosure-v6-source.zip` | Editable OpenSCAD case, font and fit tests |

## Upgrade

Quit the old mixer. Extract the Windows archive into a new folder and copy over your existing `config.yaml`, `savers` folder and `.deej-theme` if present. Check Start with Windows after moving the executable.

Desktop themes work without reflashing. Use the matching S3 firmware for custom GIF playback, panel feedback and the fader fix. Classic Arduino controllers continue to use the serial setting. **If your board uses the XMC recovery bootloader, flash only the application at 0x10000.** [S3 flash guide](https://github.com/Nated4wgy/deej-updated/blob/v1.2.0/docs/esp32s3.md#build-and-upload)

[Setup and parts list](https://github.com/Nated4wgy/deej-updated/blob/v1.2.0/README.md#bill-of-materials) · [S3 wiring diagram](https://github.com/Nated4wgy/deej-updated/blob/v1.2.0/assets/deej-s3-wiring.svg) · [Original Arduino diagram](https://github.com/omriharel/deej/blob/master/assets/schematic.png) · [Full changelog](https://github.com/Nated4wgy/deej-updated/blob/v1.2.0/CHANGELOG.md)
