# deej for Windows 11 v1.1.0

## ESP32-S3 controller

- Five sliders and four assignable buttons over native USB, with automatic reconnect after Windows sleep, USB replugging and controller resets.
- Landscape display with five views, custom colours and labels, 180° rotation, slider detail and a GIF screensaver with an adjustable idle timer.
- Button actions for mute, launching an app or website, Play/Pause, the next display page and switching between two Windows playback devices.
- Editable V6 enclosure with bolder flush lettering and a USB opening for the left connector as viewed from the rear.

## Install or upgrade

1. Extract `deej-windows-amd64.zip` into a writable folder and copy your existing `config.yaml` beside `deej.exe`.
2. Close the previous Deej mixer and run the new `deej.exe`. Use **Deej S3 (USB)** in Device settings for the ESP32-S3. Classic serial controllers use their existing COM port and baud rate.
3. Use `deej-esp32s3.zip` when setting up or updating the S3. On boards with the XMC recovery bootloader, flash the application image at `0x10000`. Follow the instructions in the firmware guide for your board.

The dashboard uses Microsoft Edge WebView2 Runtime, normally included with Windows 11.

## Validation

The Windows build, Go tests and vet, dashboard checks, race tests and ESP32-S3 firmware build run in GitHub Actions. The S3 recovered through repeated sleep/wake, USB port changes and resets on the bench setup without unintended volume or mute changes. Output switching has automated coverage and Windows device discovery was verified. The physical output-switch button and cable fit in the revised base remain bench checks.

[ESP32-S3 wiring and firmware guide](https://github.com/Nated4wgy/deej-updated/blob/master/docs/esp32s3.md) · [V6 enclosure source](https://github.com/Nated4wgy/deej-updated/tree/master/hardware/enclosure/fit-v6-usb-left) · [Validation details](https://github.com/Nated4wgy/deej-updated/blob/master/docs/validation.md)
