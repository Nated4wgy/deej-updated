# Deej dashboard design

Use the `design-taste-frontend` skill for visual changes when available. The [Taste Skill project](https://github.com/Leonxlnx/taste-skill) supplies design guidance only. Deej builds and runs independently of it.

- Start from a working mixer with representative readings. Preserve the five faders, Silver and Graphite themes, orange wordmark and offline WebView2 support.
- Keep the physical fader value central. Show mute and differing Windows levels beside the affected channel. Avoid decorative indicators and explanatory taglines.
- Keep keyboard focus visible, preserve focus when returning from Settings and respect reduced motion.
- From the repository root, set `UI_SCREENSHOT_DIR` to a local output folder under `bin/ui-checks` and run `npm test` before and after changes. Review both themes in the generated Edge screenshots and check narrow windows, scaling, offline mode and pending edits.
- Edit the source modules and styles. The build generates `dist/app.js`.
