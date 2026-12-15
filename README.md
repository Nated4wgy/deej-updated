<p align="center"><img src="assets/deej-wordmark.svg" alt="deej" width="225"></p>

# Deej for Windows 11

Deej lets you control Windows audio with physical sliders. The portable Windows app includes the tray mixer and Settings in one `deej.exe`. It supports the five-slider ESP32-S3 controller below and classic Arduino serial controllers. [Based on Omri Harel's Deej](https://github.com/omriharel/deej).

[Download the latest release](https://github.com/Nated4wgy/deej-updated/releases/latest) · [Hardware and wiring](#esp32-s3-hardware) · [Changelog](CHANGELOG.md) · [Roadmap](docs/roadmap.md)

## Desktop themes

| Silver · Light mode | Graphite · Dark mode |
| --- | --- |
| ![Silver mixer with five channels](assets/deej-silver.jpg) | ![Graphite mixer with five channels](assets/deej-graphite.jpg) |

Open the gear on the front panel and use the button at the top right of Settings to switch themes. The choice applies to the front panel, Settings and the Windows tray menu. Deej saves it in `.deej-theme` beside `config.yaml`. The controller display has its own colours under **Display & buttons**.

These screenshots show the development build with sample levels. The latest published release may look different.

## Get started

1. Download `deej-windows-amd64.zip` and extract it to a writable folder such as `Documents\deej`. To upgrade, copy your existing `config.yaml` beside the new `deej.exe`.
2. Close the previous mixer, plug in your controller with a USB data cable, and run `deej.exe`. The mixer runs in the Windows tray.
3. In **Device settings**, choose **Deej S3 (USB)** for the ESP32-S3 or **Serial (COM port)** for a classic controller. Serial users also enter their COM port and firmware baud rate.
4. Assign Windows audio targets to the sliders, select **Save changes**, and move each slider to check its direction and range.

Settings uses Microsoft Edge WebView2, normally included with Windows 11. The mixer can run in the background while Settings is closed. [WebView2 download](https://developer.microsoft.com/en-us/microsoft-edge/webview2/).

## ESP32-S3 hardware

| Quantity | Part | What to look for |
| ---: | --- | --- |
| 1 | ESP32-S3 development board | The tested build uses a Hailege DevKitC-style board sold as N16R8, with native USB and a separate USB-to-UART connector. Match the GPIO names on your board. |
| 5 | Linear slide potentiometers | B103-style faders, 60 mm travel. The V6 source uses 71 mm mounting centres. Check your faders before printing. |
| 4 | Momentary tactile switches | Normally open switches with caps that reach the plungers when the lid is fitted. |
| 1 | GMT147SPI TFT display | 1.47-inch ST7789 SPI module. The panel is 172 × 320 pixels and Deej renders at 320 × 172 in landscape. |
| 1 | USB data cable | Connect to native USB during normal use. Use USB-to-UART to flash over a COM port. |
| 1 | Enclosure | V6 printed lid and base with the cable opening on the left when seen from outside the rear. The lid uses editable Barlow lettering with a flush 0.6 mm inlay. |

The pin map below follows the [Deej S3 firmware](arduino/deej-s3/deej-s3.ino). Check the [Espressif board pinout](https://documentation.espressif.com/esp-dev-kits/en/latest/esp32s3/esp32-s3-devkitc-1/user_guide_v1.1.html) for your board layout and the [GMT147SPI pinout](https://manuals.plus/ae/1005008102726341) for the display markings.

### Wiring

Unplug USB before wiring. Connect the board, display, every fader and every switch to a common ground. Use the S3 board's **3V3** supply for the faders. Read the GPIO number printed on the board when connecting each wire.

| Part | Signal or terminal | Connect to |
| --- | --- | --- |
| Sliders 1–5 | Wipers in order | GPIO4, GPIO5, GPIO6, GPIO7, GPIO8 |
| Every slider | Outer terminals | 3V3 and GND |
| TFT | VCC / VDD | 3V3 on the tested module |
| TFT | GND | GND |
| TFT | SCL / SCK / CLK | GPIO12 |
| TFT | SDA / DIN / MOSI | GPIO11 |
| TFT | CS | GPIO10 |
| TFT | DC / A0 | GPIO13 |
| TFT | RES / RST | GPIO14 |
| TFT | BL / BLK | Follow the module's backlight specification |
| Buttons 1–4 | One contact in order | GPIO15, GPIO16, GPIO17, GPIO18 |
| Every button | Other contact | GND |

- The slider wiper is the moving contact. Swap its two outer connections if a single slider reads backwards. For a reversed bank, use **Invert sliders** in Settings.
- The button inputs use internal pull-ups. On four-leg switches, use a contact from each electrically separate pair.
- The TFT uses SDA as SPI data. When a supported module documents BL as an active-high input or a current-limited backlight supply, follow its specified connection. The firmware has no backlight GPIO assignment. Check shared GND first if the panel stays blank.
- GPIO19 and GPIO20 carry native USB. Keep them free for the controller connection. [Wiring and first-test guide](docs/esp32s3.md).

### Flash and first test

Download `deej-esp32s3.zip` from the release. Use the [S3 firmware guide](docs/esp32s3.md#build-and-upload) to choose the image for your board. Boards with the XMC recovery bootloader use the application image at `0x10000` over USB-to-UART. The [XMC recovery guide](hardware/esp32s3-xmc-207018/README.md) covers the affected flash chip and its boot-loop symptom.

After flashing, connect the native USB port and select **Deej S3 (USB)** in Settings. Check the five sliders and four buttons individually, then run a sleep/wake check. The classic serial option uses the [Arduino example sketch](arduino/deej-5-sliders-vanilla) and its configured COM port and baud rate.

### Print the enclosure

![V6 lid showing five slider slots, four button openings and the landscape display window](hardware/enclosure/fit-v6-final/lid-preview.png)

The final V6 OpenSCAD source includes the font and outputs for the lid, lettering, base, rear USB fit test and label sample. Check the board, TFT PCB, fader holes and switch heights against the model before printing a full case. [Enclosure source and print guide](hardware/enclosure/fit-v6-final/README.md).

## Mixer, display and buttons

Map a slider to master volume, the microphone, Windows sounds, one or more apps, the foreground app or unmapped audio sessions. The mixer shows live positions. Use the Diagnostics page for connection details and recent audio-apply timing.

On the S3, **Display & buttons** lets you choose the Mixer, Slider detail, Connection status, Shortcuts or Microphone page. You can set colours and labels, flip the panel 180°, choose how long slider detail stays up, and set the idle timer for the GIF screensaver.

In the development build, use **Display & buttons → Choose GIF…** to preview your own animation. Open the **Screensavers** folder next to deej.exe and choose one of the [nine included loops](assets/screensavers), then set the delay and select **Save changes**. Try [Gravity Test](assets/screensavers/Gravity%20Test.gif) for the mischievous cat or [Five More Minutes](assets/screensavers/Five%20More%20Minutes.gif) for the sleepy one. Custom playback needs matching firmware. Copy the **savers** folder with your configuration when moving the app. [GIF limits and storage](docs/esp32s3.md#custom-gifs).

Each button can mute a slider or individual target, open an app or website, send Play/Pause, cycle display pages or switch between two Windows playback devices.

### Mixer profiles and calibration (development build)

- In **Mixer**, use **Save as…** to capture slider targets, buttons and display settings. Choose a profile to load it into the editor. **Update** replaces the selected snapshot. **Save changes** applies the edits and writes the profiles to disk. **Revert** discards pending edits.
- **Volume pickup** is optional and off by default. When enabled, a slider must reach or cross the current Windows level before taking control. Grouped sessions pick up independently. When a single shared level is available, Mixer shows it alongside a different physical position.
- Under **Device settings → Slider calibration**, move each S3 fader to its stops and use **Set low** and **Set high** for the lower and higher raw readings. Wait for the number to settle before capturing it. Save and check both ends. **Reset** restores the full 0–1000 range. Calibration, pickup and connection settings stay with the controller across profiles.
- The matching S3 firmware uses the same calibration for the detail view, briefly shows the new Windows playback name and reports GIF timing and free heap in **Diagnostics**. The current firmware can still use the Windows mixer features. [Test checklist](docs/roadmap.md#3-mixer-controls-and-bench-checks).

## Settings and recovery

Settings writes `config.yaml` alongside the executable. Existing scalar and list slider mappings work, and the app backs up the previous valid config in `config.yaml.bak`. [Settings and running modes](docs/unified-app.md).

The S3 reconnects by its USB identity. Classic serial controllers use their configured COM port. For a classic controller that reappears under a different COM number, select its new port in Settings. [Sleep/wake guide](docs/windows11-sleep-wake.md) · [Validation and hardware test results](docs/validation.md).

## Build from source

Windows amd64 is the packaged target. Install Git, the Go version in [Windows CI](.github/workflows/windows.yml), and Node.js 22 with npm.

```powershell
git clone https://github.com/Nated4wgy/deej-updated.git
cd deej-updated
.\scripts\build_windows.ps1
npm test
```

The build puts the Windows executable, starter config and checksums in `bin`. The firmware build uses Arduino CLI and pinned dependencies. [Build the ESP32-S3 firmware](docs/esp32s3.md#build-and-upload) · [Build and test runs](https://github.com/Nated4wgy/deej-updated/actions).

## License

Deej is based on [Omri Harel's original project](https://github.com/omriharel/deej) and distributed under the [MIT License](LICENSE). The enclosure includes a [SIL Open Font License](hardware/enclosure/fit-v6-final/fonts/OFL.txt) for Barlow. Other dependencies are listed in [Third-party notices](THIRD-PARTY-NOTICES.txt).

## Local data and removal

The mixer writes a live snapshot to `logs/status.json` beside the configuration. It includes audio session names, device identifiers, slider positions, meter readings and diagnostic messages. The settings window ignores snapshots older than three seconds. The tray mixer removes the file on a clean exit and clears any leftover copy when it next starts. Check log files for personal information before sharing them.

To remove the portable app, turn off **Device settings → Start with Windows**, save, then quit Deej from the tray. This clears the current user's `DeejUpdated` startup entry. Keep `config.yaml`, its backups and the `savers` directory if you plan to restore your setup. The `Screensavers` folder contains the original GIFs.

**Diagnostics → Open logs folder** opens the local logs. If the mixer or Settings encounters an unhandled Go panic, look in `logs/crashes` for its stack trace. The filename records the component, UTC launch time and version. Each component keeps the last three nonempty reports on its next start and removes unused empty files. An empty file for the running process is normal. These logs stay on your PC and can contain file paths or other private details. Power loss and forced termination may leave no report.
