# Validation and known limits

Run `scripts/build_windows.ps1` for module verification, tests, vet and the portable Windows executable. Run `npm test` for dashboard checks and `scripts/build_firmware.ps1` for the ESP32-S3 image. Hardware acceptance measures recovery and changes you can see or hear on the actual controller.

Automated regression coverage includes scalar/list config compatibility; invalid indexes/values; preserved unrelated YAML and backups; last-good reload and independent snapshots; atomic replacement watching; partial/oversized/malformed frames; out-of-range samples on every slider; 100,000 synthetic moves without waiting for audio; a blocked audio call followed by 10,000 moves and refresh; and discovery failure retaining working targets.

## Mixer profiles development build

- Windows unit tests cover calibrated and inverted endpoints, invalid ranges, profile backups, stale USB sessions, output notifications, separate levels in a group and movement during audio discovery. The optional read-only Windows integration check found 14 audio targets and a default playback name on the development PC.
- Edge tests simulate the native bridge, device disconnects and delayed saves. They check profile switching with a missing output, raw endpoint capture, light and dark themes and 125% and 150% device scale factors. These checks do not replace physical panel and Windows desktop tests.
- The S3 build uses 437,951 bytes of program storage and 69,432 bytes of static RAM with the pinned toolchain. Runtime memory and redraw figures require the new firmware on a connected S3. See the [bench checklist](roadmap.md#3-mixer-controls-and-bench-checks).

## ESP32-S3 validation for v1.1.0

- On one Windows 11 bench setup, the S3 recovered through repeated sleep and wake, USB replugging across different ports and controller resets. The user observed no unintended volume or mute changes. A button held through reset kept its mute state when released and worked normally on the next press.
- On 7 December 2026, the user reported that the Windows 11 PC woke after sleeping overnight. The ESP32-S3 resumed normally and continued working.
- The user verified slider input, working buttons and a working display. The panel turned when the saved 180° flip was applied.
- Automated tests cover output action configuration, switching in both directions, disconnected outputs and rollback after a partial failure. Windows device enumeration was checked on the bench PC. Switching audio with the physical button still needs a bench check.
- The bolder lettering and lid exported as watertight parts with matching faces. Bambu Studio opened the 3MF as one lid with two parts. The rear opening position was verified in the updated base and fit-test meshes. Cable fit in the revised print still needs a bench check.

- The final V6 project retained all nine editable text modifiers and sliced with both colours using the Bambu Lab A1 0.4 mm nozzle preset. The verified OpenSCAD model and font are bundled in the enclosure source ZIP.

See release notes for checks performed on a particular commit. Each portable bundle records its source commit and binary checksums. The UI reads live mixer state from the status snapshot and enumerates playback choices when opened or refreshed. The old installation and firmware need not change for a separate-folder trial.

Windows amd64 is the release target. Binaries are unsigned. The UI uses Walk. Full enumeration can still pause the audio worker, while serial ingestion continues draining and retaining current values. Periodic refresh reapplies physical positions by default. Volume pickup suppresses that replay and reads each session level on movement. Named-device mappings may need updating after a driver reinstall or rename. Foreground targeting is experimental. The original 9600-baud Arduino firmware remains available alongside the ESP32-S3 USB firmware.
