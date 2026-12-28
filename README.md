<p align="center"><img src="assets/deej-wordmark.svg" alt="deej" width="225"></p>

# Deej for Windows 11

Control Windows audio from your desk. Give a game, a voice call and a music player their own physical faders, then switch from speakers to headphones with a button. One portable Windows app runs the mixer and opens Settings.

[Download the latest release](https://github.com/Nated4wgy/deej-updated/releases/latest) · [Get started](#get-started) · [Bill of materials](#bill-of-materials) · [S3 wiring](#wiring) · [Original Arduino diagram](https://github.com/omriharel/deej/blob/master/assets/schematic.png) · [Changelog](CHANGELOG.md)

| Silver · Light mode | Graphite · Dark mode |
| --- | --- |
| [![Silver mixer](assets/deej-silver.jpg)](assets/deej-silver.jpg) | [![Graphite mixer](assets/deej-graphite.jpg)](assets/deej-graphite.jpg) |

Both themes show the same sample mix. Discord is muted on channel 3 while its slider stays at 38%.

**Upgrading from v1.2.1?** Only the Windows app needs updating for the new faders. Keep your existing S3 firmware.

## Get started

1. Extract **`deej-windows-amd64.zip`** to a writable folder such as `Documents\deej`. Keep the files together. Windows needs the [WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) for Settings.
2. **Upgrading?** Quit the old mixer from its tray menu. Back up the old folder, then copy `config.yaml`, `savers\` and `.deej-theme` if present into the new folder. Keep the new executable. If you use **Start with Windows**, check it again after moving folders.
3. Plug in your controller and run `deej.exe`. Open the gear and select **Device settings**. For a new board, [wire and flash it first](#esp32-s3-hardware).
   - **Deej S3 (USB)** uses the board's native USB connector and discovers the controller by USB identity.
   - **Serial (COM port)** supports original Arduino builds. Select the COM port and baud rate used by the sketch. Check the port again if Windows reassigns it.
4. In **Mixer**, select **Add target** for each slider. Try **Master volume** on the first and a playing application on the second. Select **Save changes**, then move each slider separately.
5. Return to **Front panel**. Closing the window leaves the mixer in the tray. From the tray you can reopen Settings, re-scan audio sessions, reconnect the controller or quit.

## Using the mixer

Move a slider on the controller to change volume. The five on-screen faders are read-only. Each orange line and percentage follows the physical position. The segmented meter beside it follows the sound, so it can fall to zero while the fader stays up. The front panel holds recent peaks briefly.

Select the speaker to mute or unmute a channel. Use the app selector to change its targets, or open the gear and choose **Mixer** to edit several channels together.

![Silver Mixer settings with five faders and app assignments](assets/silver-mixer.png)

In this example, channel 3 is at 38% and Windows reports 12%. With **Volume pickup** enabled, move the slider down to 12% to take control without a jump. If the window is narrow or your controller has a different channel count, Mixer uses a compact list.

Switch between **Silver** and **Graphite** at the top right of Settings. The tray follows on its next opening. The S3 has separate colour controls.

| Control | What it does |
| --- | --- |
| Targets | Control master volume, microphone, system sounds, a named audio device, one or more apps, the foreground app or sessions without their own assignment. |
| Profiles | **Save as…** captures mappings, buttons and display settings. Choose a profile to load it, **Update** to replace it and **Save changes** to apply edits. **Revert** discards pending changes. |
| Volume pickup | Wait until a fader reaches or crosses the current Windows volume before taking control. Grouped sessions pick up independently. Off by default. With pickup off, session refreshes can restore the physical fader position after a Windows volume change. |
| Foreground and unmapped | Moving a foreground fader reserves its app until the fader targets another app or the binding resets. Unmapped faders exclude reserved apps. Changing windows alone does not move the binding. |
| Slider calibration | In **Device settings**, move each S3 fader to both stops. Wait for stable readings, then capture **Set low** and **Set high**. **Reset** returns to 0–1000. Calibration, pickup and connection settings stay with the controller across profiles. |
| Behaviour | Invert the fader bank, adjust noise reduction and choose whether Deej starts with Windows. |
| Diagnostics | Check the connection, audio targets, recent apply times and, with compatible firmware, GIF timing and free memory. Apply time excludes the controller, USB and audible playback delay. |

## Display and buttons

Open **Display & buttons** with the S3 selected. Pick Mixer, Slider detail, Connection status, Shortcuts or Microphone. Set labels, colours, screen rotation and how long the large value appears after moving a slider. Use **Flip screen 180°** for an upside-down landscape panel.

![Graphite display settings with a landscape S3 preview and button assignments](assets/graphite-s3.png)

Use **Channel** and **Preview level** to try the colours with sample levels. Select **Save changes** to apply the settings to the connected S3.

Assign each of the four buttons independently. A button can mute a fader group or a single target, open a local application or an HTTP(S) URL, send Play/Pause, cycle display pages, or toggle between two Windows playback devices. For headphones and speakers, choose both outputs while connected and save.

Application buttons check the drive at press time. Network shares and mapped network drives are blocked. Review button assignments before using a shared configuration.

### GIF screensaver

1. Select **Choose GIF…** and open a file from the bundled [Screensavers](assets/screensavers) folder or choose your own. Try [Gravity Test](assets/screensavers/Gravity%20Test.gif) or [Five More Minutes](assets/screensavers/Five%20More%20Minutes.gif).
2. Check the converted preview. Short loops with simple shapes work best. Deej fits the animation into 80 × 42 pixels and scales it up on the panel.
3. Set the delay in seconds and **Save changes**. Zero disables the screensaver. The app transfers the converted loop to compatible S3 firmware. The nine originals are also available in `deej-screensavers.zip`.

GIFs are converted in the background. Previews stay in memory until you save the display or a profile using that animation. Revert discards unsaved previews.

Keep the converted `savers\` folder with your config. The separate `Screensavers\` folder contains the GIF originals. [Conversion limits and storage](docs/esp32s3.md#custom-gifs)

## ESP32-S3 hardware

This is the five-fader, four-button build with the 1.47-inch GMT147SPI display. For the classic Nano/Uno design, use [Omri Harel’s original wiring diagram](https://github.com/omriharel/deej/blob/master/assets/schematic.png) or the [local copy](assets/schematic.png). **The classic 5 V fader rail must be disconnected before connecting faders to the S3.**

### Bill of materials

| Qty | Part | Specification and fit |
| ---: | --- | --- |
| 1 | ESP32-S3 development board | [Hailege DevKitC-style N16R8](https://www.amazon.co.uk/dp/B0CJY4HNGL), 16 MB flash, native USB and separate USB-to-UART. Check the labels and board revision. |
| 5 | [B103 linear faders](https://www.aliexpress.com/item/1005012483628294.html) | 10 kΩ linear, 60 mm travel, 75 mm body and **71 mm threaded hole centres** for V6. The 70 mm dimension on the drawing is terminal spacing. |
| 5 | Fader caps | Match the stem dimensions of your faders. |
| 1 | [GMT147SPI display](https://www.amazon.co.uk/dp/B07VQCVKWC) | ST7789 SPI, 172 × 320 pixels, mounted landscape for 320 × 172. Check the PCB outline and header clearance. |
| 4 | Normally open momentary switches | V6 models a 6 × 6 mm body and 4.3 mm unpressed height. Check the actual plunger reach and mounting arrangement. |
| 1 set | Hook-up wire, connectors and insulation | Allow for shared 3V3 and GND connections, five wipers, four switch inputs and five SPI control/data lines. |
| 1 | USB data cable | Match the native USB connector. A charge-only cable cannot carry mixer data. |
| Optional | [V6 enclosure](hardware/enclosure/fit-v6-final/README.md) and fasteners | Printed lid, base and button parts. Ten M2 × 0.4 fader screws if using both mounts. Check screw length, switch supports and case fixings on your parts. |

Product links identify the build references. Confirm the selected variant before ordering. The [OpenSCAD model](hardware/enclosure/fit-v6-final/deej-2-case.scad) uses an estimated display PCB footprint. Print the USB fit test and check that the cable, screen, screw posts and switches clear before printing the full case. The editable lettering uses a flush 0.6 mm inlay.

### Wiring

Unplug USB and any other supply first. Read **GPIO numbers** from the board silkscreen. All GND connections below are electrically common. Use **3V3** for the fader tracks and the tested display. Leave GPIO19 and GPIO20 free for native USB.

[![S3 circuit diagram with five faders, four switches and the SPI display](assets/deej-s3-wiring.svg)](assets/deej-s3-wiring.svg)

[Open the scalable diagram](assets/deej-s3-wiring.svg) · [Firmware pin definitions](arduino/deej-s3/deej-s3.ino) · [Espressif header reference](https://documentation.espressif.com/esp-dev-kits/en/latest/esp32s3/esp32-s3-devkitc-1/user_guide_v1.1.html)

| Part | Terminal | ESP32-S3 connection |
| --- | --- | --- |
| Faders S1, S2, S3, S4, S5 | Wipers, in order | GPIO4, GPIO5, GPIO6, GPIO7, GPIO8 |
| Each fader | Two ends of the same resistive track | 3V3 and GND |
| Buttons B1, B2, B3, B4 | One contact, in order | GPIO15, GPIO16, GPIO17, GPIO18 |
| Each button | Other contact | GND |
| TFT | VCC / VDD and GND | 3V3 and common GND |
| TFT | SCL / SCK / CLK | GPIO12 |
| TFT | SDA / DIN / MOSI | GPIO11 |
| TFT | CS | GPIO10 |
| TFT | DC / A0 | GPIO13 |
| TFT | RES / RST | GPIO14 |
| TFT | BL / BLK | No firmware GPIO. Leave open until the module’s backlight requirements are confirmed. |

**Faders.** With power disconnected, find the two terminals that stay near 10 kΩ throughout travel. The wiper varies in resistance to each end. On a dual-track part, use all three contacts from one track and leave the second track isolated. Swap the track ends if one fader reads backwards.

**Buttons.** The firmware enables internal pull-ups and reads a press when the input goes low. On four-leg switches, choose two pins that show continuity only while pressed. A permanently connected pair will hold the input low.

**Display.** SDA carries SPI data. No MISO connection is needed. Check the [module markings](https://manuals.plus/ae/1005008102726341) against your PCB. BL can vary between modules. Follow the exact board specification and keep a raw LED off the GPIOs. For a blank screen, check the common ground first.

### Flash and check the build

1. With power off, check for a short between 3V3 and GND and verify each wire against the diagram.
2. Use the matching `deej-esp32s3.zip` and [build and upload instructions](docs/esp32s3.md#build-and-upload). If the board already has the XMC recovery bootloader, [update only the application at 0x10000](docs/esp32s3.md#updating-a-board-with-the-xmc-recovery-bootloader). Preserve the working bootloader and partition table. [XMC recovery guide](hardware/esp32s3-xmc-207018/README.md)
3. Connect native USB with BOOT released. Confirm that Diagnostics reports a connected controller. Move S1 through S5 one at a time and check both endpoints. Calibrate as needed.
4. Assign an easy-to-observe action such as cycling display pages to each button while testing. Check one action per press, then save your preferred assignments.
5. Check the display orientation, run a GIF with the faders still and verify stable levels. Test USB reconnection and sleep/wake before closing the case.

## Settings and recovery

Settings writes `config.yaml` beside the executable and preserves the previous valid configuration as `config.yaml.bak`. The desktop theme lives in `.deej-theme`. [Running modes and recovery](docs/unified-app.md) · [Sleep and wake](docs/windows11-sleep-wake.md) · [Test history](docs/validation.md)

The mixer writes a live snapshot to `logs/status.json` beside the configuration. It includes audio session names, device identifiers, slider positions, meter readings and diagnostic messages. The settings window ignores snapshots older than three seconds. The tray mixer removes the file on a clean exit and clears any leftover copy when it next starts. Check log files for personal information before sharing them.

To remove the portable app, turn off **Device settings → Start with Windows**, save, then quit Deej from the tray. This clears the current user's `DeejUpdated` startup entry. Keep `config.yaml`, its backups and the `savers` directory if you plan to restore your setup. The `Screensavers` folder contains the original GIFs.

**Diagnostics → Open logs folder** opens the local logs. If the mixer or Settings encounters an unhandled Go panic, look in `logs/crashes` for its stack trace. The filename records the component, UTC launch time and version. Each component keeps the last three nonempty reports on its next start and removes unused empty files. An empty file for the running process is normal. These logs stay on your PC and can contain file paths or other private details. Clean launches do not count towards the three-report limit. **Dismiss** acknowledges the reports already shown without deleting them. A new report appears on the next load of Settings. The file `logs/crashes/.deej-seen` records acknowledged filenames.

On Windows, access to new logs depends on [permissions inherited from the containing folder](https://learn.microsoft.com/en-us/windows/win32/fileio/file-security-and-access-rights). Keep Deej in a folder private to your account. Review stack traces for paths and configuration values before sharing. Diagnostics warns if Settings could not enable crash logging or read existing reports. Failures before the instance lock, power loss and forced termination can leave no report.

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
