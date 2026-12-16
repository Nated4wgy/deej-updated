# Deej S3 wiring and first test

[Open the S3 circuit diagram](https://github.com/Nated4wgy/deej-updated/blob/v1.2.0/assets/deej-s3-wiring.svg) · [Bill of materials](https://github.com/Nated4wgy/deej-updated/blob/v1.2.0/README.md#bill-of-materials)

This build is for the Hailege ESP32-S3 DevKitC-style board (listed as N16R8), five passive sliders, four normally open momentary buttons and a 172 × 320 ST7789 SPI module. Confirm the GPIO and display labels on the delivered boards. The numbers here are **GPIO numbers**, not header pin positions.

| Part | Signal | ESP32-S3 |
| --- | --- | --- |
| Slider 1 | Wiper | GPIO4 |
| Slider 2 | Wiper | GPIO5 |
| Slider 3 | Wiper | GPIO6 |
| Slider 4 | Wiper | GPIO7 |
| Slider 5 | Wiper | GPIO8 |
| All sliders | Outer terminals | 3V3 and GND |
| Display | SCL / SCK / CLK | GPIO12 |
| Display | SDA / DIN / MOSI | GPIO11 |
| Display | CS | GPIO10 |
| Display | DC / A0 | GPIO13 |
| Display | RES / RST | GPIO14 |
| Display | GND | GND |
| Display | VCC | 3V3 (verify the module rating) |
| Display | BL / BLK | Follow the module rating. See below. |
| Button 1 | Switch to GND | GPIO15 |
| Button 2 | Switch to GND | GPIO16 |
| Button 3 | Switch to GND | GPIO17 |
| Button 4 | Switch to GND | GPIO18 |

- Disconnect USB before wiring. Share ground across the board, sliders, display and buttons. Disconnect the sliders from the old Arduino and its 5 V rail. For each passive fader, connect the wiper to its GPIO and the two ends to 3V3 and GND. Swap the two outer wires if one slider operates backwards, or use Invert sliders in Deej if all five need reversing.
- The buttons use internal pull-ups. On a four-leg tactile switch, use one contact from each electrically separate side. Use a continuity meter if the pin pairs are unclear.
- If the display documents BL/BLK as an active-high logic input or a 3.3 V backlight supply with on-module current limiting, connect it to 3V3. If it exposes the raw LED or the rating is unclear, leave BL disconnected until the module pinout is confirmed. Avoid driving a raw backlight from a GPIO. The controller can be tested with the entire display disconnected.
- Display SDA is SPI data on this module. No MISO wire is needed. The firmware initializes the panel at its native 172 × 320 and draws a 320 × 172 landscape interface. Use **Display & buttons → Flip screen 180°** if the panel is mounted the other way. Screen offsets and inversion depend on the module.
- GPIO19 and GPIO20 remain reserved for native USB. Refer to the [Espressif DevKitC-1 pin table](https://documentation.espressif.com/esp-dev-kits/en/latest/esp32s3/esp32-s3-devkitc-1/user_guide_v1.1.html) when matching the board labels.

## Build and upload

Firmware source is in `arduino/deej-s3`. Run `scripts/build_firmware.ps1 -InstallDependencies` with Arduino CLI on PATH for the first build. It pins ESP32 Arduino core 3.3.5, Adafruit BusIO 1.17.4, GFX 1.12.4 ST7735/ST7789 1.11.0 and AnimatedGIF 2.2.0. It compiles only, with output in `bin/esp32s3`.

For a board already using the XMC recovery bootloader, follow the [application-only update](#updating-a-board-with-the-xmc-recovery-bootloader) below.

For a stock-loader Arduino IDE upload, open `deej-s3.ino` and select **ESP32S3 Dev Module**, **16 MB flash** for the N16R8, and **PSRAM disabled**. Use **USB-OTG (TinyUSB)**, with **USB CDC On Boot**, **USB MSC On Boot** and **USB DFU On Boot** all disabled. Upload over the **USB-to-UART** connector with the board's COM port selected. If it needs manual download mode, hold BOOT, tap RESET, then release BOOT. For normal use move the data cable to the **native USB** connector. Confirm connector markings on this clone before using them.

Run the matching `deej.exe`. In **Device → Controller**, choose **Deej S3 (USB)** and save. Windows should discover the controller without a COM port. A single controller is supported for bring-up. The running mixer keeps its USB serial identity when reconnecting. Restart Deej if intentionally swapping to another S3.

## Display and buttons

Open **Display & buttons** in the Windows app. Set the default screen, optional custom labels (up to 10 characters), and the time to show slider detail after moving a slider or pressing its assigned mute button. Move **Try slider** in the preview to see that behaviour without changing audio. Save changes to send them to a connected Deej S3.

- **Mixer** shows all five channels. **VOL** means Windows reported a common level for the mapped targets. **INPUT** means the screen is showing the physical position instead. A muted channel is marked **MUTE**.
- **Slider detail** shows a large reading for the last slider moved or muted using a button. During a movement popup, the reading follows the physical slider immediately.
- **Connection status** shows whether the mixer is online and which buttons are held.
- **Shortcuts** shows the four assigned button actions.
- **Microphone** shows the default Windows microphone’s peak meter and mute state. It uses the endpoint meter, so an idle input may read zero.

Each of the four buttons can mute a mapped slider or an individual target, open an executable, open an HTTP or HTTPS URL, send the Windows Play/Pause key, or cycle through the available screens. Next screen changes the current view. The default screen is read from settings when the Windows mixer starts.

To alternate between headphones and speakers, choose **Switch audio output** under **Display & buttons → Button assignments**, select the two playback devices, and save. If a third device is currently active, the first press selects the first configured output. Deej switches the Windows defaults for regular playback. Apps assigned to a specific output and the separate default communications device use their own settings. If a device is disconnected, reconnect it before switching to it.

The **Panel colours** controls set the meter, background, text and mute colours. The **GIF screensaver** defaults to animated meters. To change it, click **Choose GIF…** under **Display & buttons**. Preview or pause the converted animation, then click **Save changes**. Windows shows upload progress and waits for the controller to confirm the checksum. **Use built-in** restores the meters after saving. Choosing a GIF while the delay is zero sets a 30-second delay in the editor. Set its idle delay from 1 to 600 seconds, or enter 0 to turn it off. The Windows page shows the controller’s countdown. Moving a slider or pressing a button wakes the panel. Colour and screensaver settings require the matching firmware.

## Updating a board with the XMC recovery bootloader

Use the USB-to-UART connector and write only the application image. Substitute the actual COM port and file path.

```powershell
esptool --chip esp32s3 --port COM9 write-flash 0x10000 deej-s3.ino.bin
```

This keeps the installed XMC bootloader and partition table. The merged image includes a stock bootloader and is for a stock-loader install.

## Boot loop before USB connects

If the serial log repeats `XMC flash startup fail`, check the flash ID with esptool. For the 16 MB chip reporting manufacturer `0x20` and device `0x7018`, see the [chip-specific recovery bootloader](../hardware/esp32s3-xmc-207018/README.md).

## Bench checks

1. Confirm **Connected** in Windows and on the display. Move sliders one at a time and check direction, full travel and jitter. Check all five columns, rotate the view with the flip setting, and verify that moving a slider shows detail and then returns to the default screen.
2. Try each button assignment. Slider mute mutes a whole group unless all targets are already muted. A foreground slider controls the app selected on its last movement. Confirm two quick presses are handled separately and that holding through a disconnect triggers no action on reconnect.
3. Close Settings and put the PC to sleep. After wake, check that the controller and audio recover without a restart. Repeat with a long sleep, unplug/replug, and board reset. Check that holding a button through a reconnect does not cause a new toggle and that reconnection does not change the foreground app's volume until you move its slider.
4. Repeat across the usual USB ports and headset changes. Record wake-to-connected time and first successful volume change. The app logs connection transitions and displays the controller ID and held buttons under Diagnostics.

## Custom GIFs

Try the bundled Dusk.gif first. The desktop app fits the entire image into 80 × 42 pixels and the S3 draws each pixel as a 4 × 4 block, centred on the 320 × 172 screen. Each frame has 15 colours plus the selected background for transparency. Short loops and pixel art work best. The converter keeps up to 36 frames, samples the full timeline for longer animations and uses a minimum frame interval of 80 ms. Source limits are 8 MiB, 2048 pixels per side, 500 frames, 48 million decoded frame pixels and two minutes.

Windows stores converted animations in the **savers** directory next to config.yaml, keyed by SHA-256. Copy both when moving the app. Imported files survive reverting edits and switching profiles so backups can still reference them. Missing or damaged files fall back to meters. Select the original again to restore a missing copy. The transfer runs once per USB session or animation change. The S3 uses RAM, so changing GIFs needs no further flashing after installing compatible firmware.

## USB report layout

Vendor HID application collection usage page `0xFF48`, usage `0x44`. Windows handles 64-byte reports including the report ID. Integers are little endian. Byte 1 is protocol version 1 and bytes 2–5 carry the Windows-generated session token in both directions.

| Direction | ID | Remaining fields |
| --- | --- | --- |
| S3 → Windows | 1 | Bytes 6–9 sequence, 10–19 five unsigned slider readings (0–1000), 20–23 four wrapping press counters, 24 held button mask, 25 display capabilities, 26–27 seconds until screensaver, 28 screensaver flags (bit 0 active, bit 1 enabled) |
| Windows → S3 | 2 | Bytes 6–10 five Windows volume percentages (255 if unavailable), 11 mute mask, 12–61 five 10-byte labels, 62 display settings, 63 focus command |

Byte 62 uses bit 7 to indicate display settings, bits 0–1 and bit 6 for the page (0 Mixer, 1 Detail, 2 Status, 3 Shortcuts, 4 Microphone), bit 2 for flip, and bits 3–5 for focus duration in seconds. Byte 63 uses bits 0–2 for the focus slider (1–5, 0 dismiss) and bits 3–7 as a changing command counter. A new USB session baselines the focus command. Older firmware ignores those bytes and a zero byte 62 gives newer firmware its landscape defaults. When bit 0 of input byte 25 is set, the host can send display settings using output ID 2 with type 2 in byte 1. Bytes 2–5 carry the same token as the mixer reports. Bytes 6–13 contain four RGB565 colours (accent, background, text, mute) and bytes 14–15 contain the screensaver timeout in seconds, with zero meaning off. Input byte 25 bit 1 advertises the extra pages and timer. Output type 3 then carries the mic peak in byte 6 (255 if unavailable), mic mute in byte 7 bit 0, and four 12-byte shortcut labels in bytes 8–55. Only the regular version-1 feedback refreshes the USB watchdog. Input byte 25 bit 2 advertises the panel extension. With this bit set, input bytes 29–32 carry the slowest GIF frame in microseconds and 33–36 the minimum free heap in bytes since boot (uint32, zero before sampling). Output type 2 then uses byte 16 for extension version 1, byte 17 for inversion (0 or 1), bytes 18–37 for five low/high uint16 pairs (0–1000, minimum span 100), and bytes 38–63 for a temporary output name in up to 26 printable ASCII characters. An empty name restores the normal header. Calibration only affects the device display. The S3 always reports its original readings and Windows maps them once for audio. Input byte 25 bit 3 enables GIF upload. Input bytes 37–40 acknowledge the file CRC32 and 41–42 the next expected offset. Output type 4 carries the session token, IEEE CRC32 (6–9), length (10–11), offset (12–13) and up to 50 bytes of data (14–63). Zero ID and length clear the file. Each 1714-byte frame consists of a uint16 delay in milliseconds, 16 RGB565 colours and 1680 bytes of packed indices, high nibble first. Index zero uses the panel background. Only a full checksum match activates playback. Input byte 25 bit 4 indicates that the display task failed to start. In this case the board clears bits 0–3 and continues sending slider and button reports. An unset bit 4 is compatible with earlier firmware and does not confirm panel wiring. Other reserved bytes are zero. Both sides send a heartbeat every 250 ms and expire a silent peer after 1.5 seconds. The initial input report establishes a fresh slider snapshot and button count baseline. The board stops sending if the host goes silent and waits for fresh feedback. It keeps scanning the controls and never resets solely because Windows is asleep.
