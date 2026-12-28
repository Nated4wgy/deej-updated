# Changelog

Notable user-facing changes to the Windows 11 edition of deej.

## [1.3.0] - 2026-12-28

- The front panel and Mixer settings now share five vertical faders in Silver and Graphite. Each orange line tracks a physical slider on a 0–100 scale.
- Segmented meters show audio activity. The front panel holds recent peaks briefly and marks muted channels even when the slider is up.
- Mixer settings show assignments under each fader and a separate Windows level when it differs. Narrow windows and other channel counts use a compact list.
- Settings keep the controller connection visible while you edit mappings, preview the S3 display or check diagnostics.

## [1.2.1] - 2026-12-27

### Windows

- Fixed a volume jump when a foreground fader and an unmapped fader both controlled the same app. The foreground binding now takes priority for volume, mute and meter readings until it changes or resets.
- Moved latency calculations off the audio thread and reduced status file writes from twice a second to once a second. The live meter stream keeps its existing update rate.
- Moved GIF conversion off the settings thread. Previewing a GIF keeps it in memory until you save a display or profile that uses it.
- Restricted application buttons to local drives and removed missing executable paths from button errors. Existing network assignments need a local replacement.
- Improved startup error reporting and single-instance checks. Dismissing a crash notice keeps the report and leaves newer reports pending.

### ESP32-S3

- Added a warning in Settings when the display task cannot start. The controller can still send slider and button input. This check cannot diagnose loose display wiring.

### Build and testing

- Added slider spike rejection tests to the Windows workflow and separated release publishing permissions from build and test jobs.
- Added regression tests for foreground routing, latency tracking, button privacy, GIF saves, startup diagnostics and display startup failure.

## [1.2.0] - 2026-12-15

### Windows

- Added a five-channel front panel with live peak and hold meters, mute buttons and target selection.
- Added Silver and Graphite themes across the mixer, Settings and the tray, with a saved preference.
- Improved foreground-app targeting during focus changes and profile reloads. Reused the Windows enumeration callback.
- Removed the settings copy from status reports, rejected stale snapshots and added local crash reports accessible from Diagnostics.
- Added a wiring diagram, parts list, setup checks and screenshots for the new interface.

- Added custom GIF import, converted playback preview, automatic transfer to compatible S3 firmware, and nine bundled animations.
- Added named mixer profiles, optional volume pickup and independent endpoint calibration for five S3 sliders.
- Updated Mixer and Display & buttons with compact assignments, Windows levels and playback device feedback.
- Added calibrated panel readouts, temporary output names and GIF timing and memory diagnostics on compatible firmware.
- Fixed percentage rounding, stale USB events after reconnect and edits being marked saved while an earlier save was pending.

### ESP32-S3

- Separated display writes from fader sampling and filtered isolated spikes during GIF playback. Added repeatable tests for spikes, endpoints and wake-up.
- Kept the five-fader, four-button GMT147SPI wiring unchanged.

## [1.1.1] - 2026-12-08

### Enclosure

- Published the accepted V6 model with smaller Barlow Semi Condensed Bold lettering, shared baselines and width limits for long labels. The lettering sits flush in a 0.6 mm inlay.
- Included the OpenSCAD source, font licence, lid preview and export instructions in a dedicated enclosure source ZIP.
- Documented the left rear USB-C opening, the separate lid and lettering exports, and the small label and rear USB fit tests.

### Documentation and validation

- Added the hardware parts list and full ESP32-S3 wiring table to the README, with separate guidance for native USB operation and UART flashing.
- Documented the display and button settings, classic serial support, and version-specific recovery steps.
- Recorded the successful 7 December overnight sleep/wake test and the two-colour slice of the final lid with the A1 0.4 mm nozzle preset.
- Updated the roadmap for the larger panel, Windows Settings and fader calibration.

The Windows mixer and firmware sources match v1.1.0.

## [1.1.0] - 2026-12-06

### ESP32-S3 support and recovery

- Added native USB HID firmware for five sliders and four momentary buttons on the ESP32-S3, alongside support for classic Arduino serial controllers.
- Added discovery by USB identity, heartbeat and timeout recovery, reconnect snapshots and exclusive USB access. Buttons held across a reset are baselined when the link returns.
- Added a chip-specific XMC flash bootloader recovery build and an application-only firmware update path for boards using it.

### Display and Windows Settings

- Added landscape support for the 172 × 320 ST7789 panel and a 180° flip control.
- Added Mixer, Slider detail, Connection status, Shortcuts and Microphone pages, plus editable channel labels and temporary large slider readings.
- Added configurable panel colours, a built-in GIF screensaver with an idle timer, and live countdown feedback in Settings.
- Restored the sidebar layout with the refreshed settings controls and corrected the Windows window and taskbar icon.
- Added configurable button actions for slider or target mute, executable and URL launch, Play/Pause, page cycling and toggling between two Windows playback devices.

### Enclosure and builds

- Added the V6 case revisions with display clearance, adjustable label geometry and the left rear USB opening.
- Added separate Windows and S3 firmware release ZIPs and checksums. GitHub Actions builds the firmware and runs Windows, dashboard and race checks.

## [1.0.0] - 2026-11-21

### Added
- Modern unified Settings dashboard inside `deej.exe`, with live physical slider positions, searchable targets, device preferences, diagnostics, and light/dark themes.
- Single-app startup modes (`--background`, `--settings`, `--check-config`) and per-user Windows startup support.
- Windows 11 USB serial sleep/wake notifications, deferred reconnect and recovery of stalled serial frames.
- **Reconnect controller** tray action and automatic retry of unavailable COM ports.
- Atomic configuration writes, backups, restore and external-edit conflict detection.
- Branded Windows icon matching the dark/teal dashboard and refreshed project visuals.

### Improved
- Low-latency slider handling that keeps only the newest pending slider value.
- Dedicated Windows audio-session ownership to avoid conflicting volume updates and session teardown.
- More resilient session discovery, configuration reload and process mapping.
- Developer test suite, Windows CI build, dashboard regression tests and race detection.
- Portable release packaging with SHA-256 checksums and build provenance.

### Kept compatible
- Existing `config.yaml` scalar or list slider mappings and supported deej controller firmware.
- Master, system, mic, current-window, unmapped and application session mappings.
- Original upstream project attribution and MIT license.

### Upgrade notes
- This release uses **one `deej.exe`**; the separate legacy `deej-settings.exe` is no longer required.
- Extract into a new folder, copy your existing `config.yaml`, and test the COM port, slider mappings, sleep/wake recovery and Settings before replacing your old installation.
- Microsoft Edge WebView2 Runtime is required for the embedded dashboard (not for background mixer operation).
- Windows USB devices that re-enumerate under a new COM number still require a port selection update.

## Earlier development builds

Initial Windows 11 compatibility and separate Settings companion application were followed by unified WebView2 settings, responsive audio and serial recovery. Earlier development tags remain in GitHub Releases for reference.
