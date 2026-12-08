# Roadmap

## 1. Bring up the larger display

1. Record the new module's controller, resolution, interface, pin labels, logic voltage and backlight requirements. Measure the active area, PCB, connector position and mounting holes.
2. Start with a bench test on the existing S3. Check the panel on its own, then run it with all five sliders and four buttons while observing audio response.
3. Add a display profile so the current GMT147SPI panel and the new module can share the same controls and USB protocol. Move screen dimensions and offsets into the profile, then size the Mixer and Slider detail pages for each panel.
4. Make a screen and mounting-post test print before widening the full lid. Use the accepted V6 as the reference for the slots, buttons and USB opening.
5. Repeat the unplug, reset, short sleep and overnight wake checks with the new screen running. Check for any change in slider response while the display redraws.

## 2. Refine Windows Settings

Keep the current sidebar and page layout. Prototype the changes in the existing Lit and WebView2 app so they can be tried on the working mixer.

- Tighten the spacing on Mixer and Display & buttons. Keep the target names, physical positions and save state easy to scan on smaller windows.
- Give each hardware button a compact assignment row with its action and current target. Show the active Windows playback device beside a configured output switch.
- Make the display preview use the selected hardware profile and show how each page fits. Keep colour editing and the screensaver timer together.
- Check light and dark modes, keyboard navigation and Windows scaling at 125% and 150%. Include save, revert and reconnect checks with any layout change.

## 3. Add controls as the need becomes clear

| Idea | What to test first |
| --- | --- |
| Per-slider calibration | Record the low and high travel for each physical fader, and check whether the endpoints reach 0% and 100% consistently. |
| Volume pickup | After you change an output or adjust volume in Windows, let the physical slider take control when it reaches the current volume. Test that moving one slider produces no jump in another target. |
| Named profiles | Save slider mappings, button actions and display settings together. Check switching and restoring them with a disconnected output device. |
| Output feedback on the panel | Show the new device name briefly when the headphone/speaker button is pressed. Check the same feedback after USB recovery. |
| User-supplied idle animation | Measure memory use and screen redraw time with the larger panel before choosing GIF limits. |

[Release validation and remaining bench checks](validation.md).
