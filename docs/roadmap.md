# Roadmap

## 1. Larger display and optional touch (on hold)

Keep the GMT147SPI and the V6 enclosure for now. Check the visible area in millimetres before buying a replacement. For touch, identify the separate touch controller, pins and interrupt requirements and try the controls on a bench before changing the case.

1. Record the new module's controller, resolution, interface, pin labels, logic voltage and backlight requirements. Measure the active area, PCB, connector position and mounting holes.
2. Start with a bench test on the existing S3. Check the panel on its own, then run it with all five sliders and four buttons while observing audio response.
3. Add a display profile so the current GMT147SPI panel and the new module can share the same controls and USB protocol. Move screen dimensions and offsets into the profile, then size the Mixer and Slider detail pages for each panel.
4. Make a screen and mounting-post test print before widening the full lid. Use the accepted V6 as the reference for the slots, buttons and USB opening.
5. Repeat the unplug, reset, short sleep and overnight wake checks with the new screen running. Check for any change in slider response while the display redraws.

## 2. Refine Windows Settings

The development build retains the sidebar and adds compact assignments, the default playback device, the GMT147SPI preview and the Mixer profile controls. Edge tests cover keyboard shortcuts, light and dark themes, scaled layouts, saving, reverting and simulated reconnect. Check the actual WebView2 window at desktop scaling and with long device names.

## 3. Mixer controls and bench checks

Try the Windows build first with the current firmware. Keep a copy of the original config and run only one mixer. Quit the tray app to release the controller. The panel additions need the matching application firmware.

| Feature | Next check on the controller |
| --- | --- |
| Volume pickup | Enable pickup, save and set Windows master volume to a low level. Leave the fader below it for over five seconds. Move towards the level, then cross it. Repeat from above and after an output switch. Watch the other faders. |
| Per-slider calibration | With playback stopped, capture both endpoints of one slider, save and verify 0%, midpoint and 100%. Repeat for all five. Check the detail screen after updating firmware. |
| Named profiles | Store a baseline with **Save as…** and **Save changes**. Change a mapping, a button and the theme, then store a second profile. Switch back with one playback device unplugged. Check both profiles after reopening Settings. |
| Output feedback | Switch both ways. Confirm the Windows default in Settings and the name in the panel header. Unplug USB, reconnect, then repeat. A stale output name should never replay. |
| Custom idle animation | Try Dusk.gif with a 5-second timer. Check the upload reaches 100%, compare the preview to the panel, wake with a slider and button, then reconnect mid-upload. Check Diagnostics for frame time and minimum free heap. Restore the meters with Use built-in. |

Repeat the short sleep, reset with a button held, USB port change and overnight wake checks on this build. Record results separately from the v1.1.1 baseline.

[Release validation and remaining bench checks](validation.md).
