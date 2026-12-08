# Deej for Windows 11 v1.1.1

This release packages the tested Windows mixer and ESP32-S3 firmware with the final V6 enclosure source, hardware parts list and wiring table. The V6 lid has smaller, aligned Barlow lettering with a flush two-colour inlay. The rear USB cutout lines up with the left connector when viewed from outside the case.

## Downloads

| File | Contents |
| --- | --- |
| `deej-windows-amd64.zip` | Portable `deej.exe`, starter configuration and checksums. |
| `deej-esp32s3.zip` | S3 firmware images, wiring and flashing guide, and checksums. |
| `deej-enclosure-v6-source.zip` | OpenSCAD source, bundled Barlow font, preview and instructions for the lid, base and fit tests. |

## Upgrading

Extract the Windows ZIP into a writable folder and copy your existing `config.yaml` beside `deej.exe`. Close the previous mixer before starting the new one. The firmware source matches v1.1.0, so an S3 already running that firmware can keep it. For a board using the XMC recovery bootloader, follow the application-only update instructions if you need to flash it.

## Verified

The tested S3 recovered through repeat sleep and wake, USB replugging across ports and controller resets. The 7 December overnight sleep test also passed and the device kept working afterwards. The final editable lid project sliced in two colours using the Bambu Lab A1 0.4 mm preset. The physical output-switch action still has a separate bench check.

[Hardware and wiring](https://github.com/Nated4wgy/deej-updated/blob/v1.1.1/README.md#esp32-s3-hardware) · [Full changelog](https://github.com/Nated4wgy/deej-updated/blob/v1.1.1/CHANGELOG.md) · [Roadmap](https://github.com/Nated4wgy/deej-updated/blob/v1.1.1/docs/roadmap.md)
