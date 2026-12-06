# Deej S3 recovery for flash ID 0x207018

Use this bootloader only for an ESP32-S3 with JEDEC manufacturer `0x20`, device `0x7018`, and 16 MB flash that repeatedly logs `XMC flash startup fail`. The stock bootloader resets before the Deej application starts. A board with another flash ID should use the normal release.

This is the chip-specific experimental workaround described in [Espressif IDFGH-18657](https://github.com/espressif/esp-idf/issues/19396). It adds this one ID to the bootloader's flash check, keeping the stock XMC handling for other chips. The recovery bootloader uses DIO at 40 MHz, 16 MB flash and the stock Deej partition table offset of `0x8000`. No eFuse operation is needed.

## Recover an already flashed Deej S3

1. Connect the S3 by USB and close any serial monitor/flash utility. If auto-reset cannot enter download mode, hold BOOT, tap RESET, then release BOOT. Check the COM port again.
2. Confirm the chip using `esptool --chip esp32s3 --port COM9 flash-id`. Substitute the actual COM port in every command.
3. Save the original bootloader and its reserved region with `esptool --chip esp32s3 --port COM9 read-flash 0x0 0x8000 bootloader-before-recovery.bin`.
4. Write the recovery bootloader to `0x0` with `esptool --chip esp32s3 --port COM9 write-flash 0x0 deej-s3-xmc-207018.bootloader.bin`. This leaves the partition table and installed application in place.
5. Use the native USB connector and look for **Deej S3** in Windows. Test a full unplug and reconnect before relying on it. Reapplying the original merged image also reinstalls the original bootloader.

## Rebuild from source

Activate a dedicated ESP-IDF **v5.5.5** checkout with its ESP32-S3 tools and Git submodules installed. From the Deej repo run `./scripts/build_xmc_recovery.ps1`. It applies the patch to that dedicated checkout and builds the bootloader. The binary and its checksum go into `bin/esp32s3-xmc-207018`.
