import { renderDiagnostics } from './diagnostics.js';
import { gifFrameSize, drawGIFFrame } from './frames.js';
import { snapshot, matchesProfile } from './profiles.js';
import { native } from './bridge.js';
import { faderRail, icons, renderPanel, refreshPanel, signalPercent } from './panel.js';
import { html, render } from 'lit';
const $ = (id) => document.getElementById(id);
let audioOutputs = [];
let model = null,
  revision = '',
  dirty = false,
  count = 5,
  expected = '',
  hasBackup = false,
  live = false,
  lastStatus = null,
  activeSlider = 0,
  available = [],
  targetFingerprint = null;
const builtins = [
  { key: 'master', label: 'Master volume', description: 'Default output device', icon: 'M' },
  {
    key: 'system',
    label: 'System sounds',
    description: 'Windows alerts and notifications',
    icon: 'S',
  },
  { key: 'mic', label: 'Microphone', description: 'Default recording device', icon: 'µ' },
  {
    key: 'deej.current',
    label: 'Active application',
    description: 'The app in front when you move the slider',
    icon: 'A',
  },
  {
    key: 'deej.unmapped',
    label: 'Other applications',
    description: 'All app sessions not assigned to a slider',
    icon: '+',
  },
];
function friendly(key) {
  const known = builtins.find((t) => t.key === key.toLowerCase());
  if (known) return known.label;
  const names = {
    'steam.exe': 'Steam',
    'discord.exe': 'Discord',
    'firefox.exe': 'Firefox',
    'chrome.exe': 'Chrome',
    'spotify.exe': 'Spotify',
    'msedge.exe': 'Microsoft Edge',
  };
  return names[key.toLowerCase()] || key;
}
function showError(error) {
  $('notice').textContent = error.message || String(error);
  $('notice').hidden = false;
}
function clearError() {
  $('notice').hidden = true;
}
function footer(title, detail) {
  $('save-title').textContent = title;
  $('save-detail').textContent = detail;
}
function markDirty(value = true) {
  if (!model) return;
  if (value) editNumber++;
  renderProfiles();
  const changed = dirty !== value;
  dirty = value;
  document.body.classList.toggle('edits', dirty);
  drawFace();
  $('save').disabled = !dirty || saving;
  $('revert').disabled = !dirty || saving;
  $('save-dot').className = 'dot ' + (dirty ? 'unsaved' : 'saved');
  if (changed) native('dirty', dirty).catch(showError);
  if (dirty) footer('Unsaved changes', 'The mixer is using the saved settings.');
}
function page(name) {
  if (name !== 'mixer') showFront(false);
  if (name !== 's3' && gifPlaying) showGIF(false);
  if (name === 'device') renderCalibration();
  document
    .querySelectorAll('.page')
    .forEach((el) => el.classList.toggle('active', el.id === 'page-' + name));
  document.querySelectorAll('[data-page]').forEach((el) => {
    el.classList.toggle('active', el.dataset.page === name);
    if (el.dataset.page === name) el.setAttribute('aria-current', 'page');
    else el.removeAttribute('aria-current');
  });
  document.querySelector('main').scrollTop = 0;
}
document
  .querySelectorAll('[data-page]')
  .forEach((button) => button.addEventListener('click', () => page(button.dataset.page)));
const panel = { name: 'GMT147SPI', width: 320, height: 172, shortcutLength: 12 };
let profileIndex = -1;
let editNumber = 0,
  saving = false;
function renderProfiles() {
  const profiles = model.profiles || [];
  const selected = profiles[profileIndex];
  const modified = selected && !matchesProfile(model, selected);
  const list = $('profiles');
  list.replaceChildren(new Option('Current settings', '-1'));
  list.options[0].disabled = true;
  profiles.forEach((p, i) =>
    list.add(new Option(p.name + (i === profileIndex && modified ? ' (edited)' : ''), String(i))),
  );
  list.value = String(profileIndex);
  list.disabled = !profiles.length;
  const mirror = $('panel-profile');
  mirror.replaceChildren(...Array.from(list.options, (o) => o.cloneNode(true)));
  mirror.value = list.value;
  mirror.disabled = list.disabled;
  $('unit').textContent = model.controller === 'esp32s3' ? 'Deej S3' : 'Deej USB';
  $('replace-profile').disabled = !modified;
  $('delete-profile').disabled = !selected;
  $('new-profile').disabled = profiles.length >= 32;
}
$('profiles').addEventListener('change', async (event) => {
  const next = Number(event.target.value);
  if (next < 0) return;
  const selected = model.profiles[next];
  if (
    dirty &&
    !model.profiles.some((profile) => matchesProfile(model, profile)) &&
    !(await ask(
      'Load ' + selected.name + '?',
      'This replaces the current slider targets, buttons and display edits.',
      'Load profile',
    ))
  ) {
    renderProfiles();
    return;
  }
  profileIndex = next;
  const { name, ...settings } = structuredClone(selected);
  Object.assign(model, settings);
  count = cardCount();
  endPreviewFocus();
  renderCards();
  renderDisplaySettings();
  markDirty();
});
$('new-profile').addEventListener('click', () => {
  const input = $('profile-name');
  input.value = '';
  input.setCustomValidity('');
  $('name-dialog').showModal();
  input.focus();
});
$('cancel-profile').addEventListener('click', () => $('name-dialog').close());
$('profile-name').addEventListener('input', (event) => event.target.setCustomValidity(''));
$('name-form').addEventListener('submit', (event) => {
  event.preventDefault();
  const input = $('profile-name');
  const name = input.value.trim();
  const profiles = (model.profiles ||= []);
  if (!name || profiles.some((p) => p.name.toLowerCase() === name.toLowerCase())) {
    input.setCustomValidity('Choose a unique profile name.');
    input.reportValidity();
    return;
  }
  profileIndex = profiles.push({ name, ...snapshot(model) }) - 1;
  $('name-dialog').close();
  markDirty();
});
$('replace-profile').addEventListener('click', async () => {
  const { name } = model.profiles[profileIndex];
  if (
    !(await ask(
      'Update ' + name + '?',
      'Replace the stored slider targets, buttons and display settings.',
      'Update profile',
    ))
  )
    return;
  model.profiles[profileIndex] = { name, ...snapshot(model) };
  markDirty();
});
$('delete-profile').addEventListener('click', async () => {
  const { name } = model.profiles[profileIndex];
  if (
    !(await ask(
      'Delete ' + name + '?',
      'The current settings will stay in place.',
      'Delete profile',
    ))
  )
    return;
  model.profiles.splice(profileIndex, 1);
  profileIndex = -1;
  markDirty();
});
$('pickup').addEventListener('change', (event) => {
  model.volume_pickup = event.target.checked;
  markDirty();
});

function rawReading(id) {
  const serial = lastStatus?.serial;
  if (
    !live ||
    !serial?.connected ||
    !serial.device_id ||
    !(Date.now() - Date.parse(serial.last_frame) < 3000)
  )
    return null;
  return serial.raw_positions?.[id] ?? null;
}
function captureEndpoint(id, key) {
  const value = rawReading(id);
  if (value === null) return;
  const ranges = (model.calibration ||= {});
  const range = { ...(ranges[id] || { low: 0, high: 1000 }), [key]: value };
  if (range.high - range.low < 100) {
    showError(
      new Error(
        'Slider ' +
          (id + 1) +
          ' needs at least 100 counts between endpoints. Reset it before capturing a new range.',
      ),
    );
    return;
  }
  ranges[id] = range;
  clearError();
  markDirty();
  renderCalibration();
}
function renderCalibration() {
  const enabled = model.controller === 'esp32s3';
  $('calibration').hidden = !enabled;
  if (!enabled) return;
  const online = rawReading(0) !== null;
  $('calibration-note').textContent = !online
    ? 'Connect the S3 and run the updated mixer to capture readings.'
    : !lastStatus.serial.panel_feedback
      ? 'Update the S3 firmware to show calibrated positions on the panel.'
      : '';
  $('calibration-note').hidden = !$('calibration-note').textContent;
  render(
    Array.from({ length: 5 }, (_, id) => {
      const range = model.calibration?.[id] || { low: 0, high: 1000 };
      const value = rawReading(id);
      return html`<div class="calibration-row">
        <strong>Slider ${id + 1}</strong>
        <span class="raw-value">Raw ${value ?? '—'}</span>
        ${['low', 'high'].map(
          (key) =>
            html`<button
              type="button"
              class="secondary"
              ?disabled=${value === null}
              aria-label=${'Capture ' + key + ' for slider ' + (id + 1)}
              @click=${() => captureEndpoint(id, key)}
            >
              ${key === 'low' ? 'Set low' : 'Set high'} · ${range[key]}
            </button>`,
        )}
        <button
          class="text-button"
          ?disabled=${!model.calibration?.[id]}
          aria-label=${'Reset slider ' + (id + 1)}
          @click=${() => {
            delete model.calibration[id];
            clearError();
            markDirty();
            renderCalibration();
          }}
        >
          Reset
        </button>
      </div>`;
    }),
    $('calibration-rows'),
  );
}
function showActiveOutput() {
  const output = $('active-output');
  output.hidden = !model.buttons.some((action) => action.kind === 'switch_output');
  const name = live && lastStatus?.audio?.default_output;
  output.textContent = name ? 'Playing through ' + name : 'Playback device unavailable';
  output.title = output.textContent;
}
function normalizeDisplay(display) {
  display ||= defaultDisplay();
  display.theme = Object.fromEntries(
    Object.entries(defaultTheme).map(([key, value]) => [key, display.theme?.[key] || value]),
  );
  display.screensaver_seconds ||= 0;
  display.view ||= 'mixer';
  return display;
}
function loadOptions() {
  model.display = normalizeDisplay(model.display);
  model.buttons ||= defaultButtons();
  for (const p of model.profiles || []) p.display = normalizeDisplay(p.display);
  profileIndex = (model.profiles || []).findIndex((profile) => matchesProfile(model, profile));
  $('pickup').checked = !!model.volume_pickup;
  $('panel-model').textContent = panel.name + ' · ' + panel.width + ' × ' + panel.height;
  $('lcd').style.aspectRatio = panel.width + ' / ' + panel.height;
  renderProfiles();
  renderCalibration();
}
function cardCount() {
  const ids = Object.keys(model.slider_mapping || {}).map(Number);
  return Math.max(5, ...ids.map((id) => id + 1));
}
function panelReady() {
  return !dirty && !saving && !!revision && lastStatus?.audio?.config_revision === revision;
}
// The front panel and settings faders share one stream. Keep the status
// snapshot as a fallback on reconnect, minimise or version mismatch.
let frame = null,
  frameTime = 0;
function metersVisible() {
  return !document.hidden && (document.body.classList.contains('front') ||
    $('page-mixer').classList.contains('active'));
}
async function readFrame() {
  const token = lastStatus?.audio?.panel?.token;
  if (!token || !live || !metersVisible()) {
    frame = null;
    setTimeout(readFrame, 400);
    return;
  }
  try {
    const data = await native('levels', token);
    if (data && data.panel?.token === token) {
      frame = data;
      frameTime = performance.now();
      if (document.body.classList.contains('front')) drawFace();
      else if ($('page-mixer').classList.contains('active')) updatePositions(lastStatus);
    }
  } catch {
    frame = null;
  }
  setTimeout(readFrame, 50);
}
function drawFace() {
  if (!model || !document.body.classList.contains('front')) return;
  let status = lastStatus || {};
  const snapshotPositions = status.serial?.positions;
  if (
    frame &&
    frame.panel.token === status.audio?.panel?.token &&
    performance.now() - frameTime < 300
  ) {
    status = { serial: frame, audio: { ...status.audio, panel: frame.panel } };
  }
  const serial = status.serial || {};
  refreshPanel(
    status,
    live,
    live && serial.connected && Date.now() - Date.parse(serial.last_frame) < 3000,
    panelReady(),
    snapshotPositions,
  );
}
function showFront(on) {
  document.body.classList.toggle('front', on);
  if (on) {
    page('mixer');
    drawFace();
    $('edit-mixer').focus({ preventScroll: true });
  } else {
    $('show-panel').focus({ preventScroll: true });
  }
}
$('show-panel').onclick = () => showFront(true);
$('edit-mixer').onclick = () => showFront(false);
$('panel-start').onclick = () => $('start-mixer').click();
$('panel-profile').onchange = () => {
  $('profiles').value = $('panel-profile').value;
  $('profiles').dispatchEvent(new Event('change'));
};
function panelAssignment(id) {
  openPicker(id);
  $('picker-title').textContent = 'Slider ' + (id + 1);
  const list = model.slider_mapping[id] || [];
  render(
    html`${list.map(
      (key, index) =>
        html`<button
          class="secondary"
          @click=${() => {
            list.splice(index, 1);
            if (!list.length) delete model.slider_mapping[id];
            markDirty();
            renderCards();
            panelAssignment(id);
          }}
        >
          ${friendly(key)} ×
        </button>`,
    )}`,
    $('assigned'),
  );
}
async function panelMute(id) {
  if (!panelReady() || !live) return;
  const button = document.querySelectorAll('.mute-key')[id];
  button.disabled = true;
  button.closest('.bay').dataset.pending = String(performance.now() + 200);
  try {
    await native('panel', { token: lastStatus.audio.panel.token, id });
  } catch (error) {
    showError(error);
  }
}

function renderCards() {
  const items = Array.from({ length: count }, (_, id) => {
    const targets = model.slider_mapping[id] || [];
    return html`<article class="slider-card" data-slider=${id}>
      <div class="card-heading">
        <h3 aria-label=${'Slider '+(id+1)}><span>Slider </span>${String(id + 1).padStart(2,'0')}</h3>
        <svg class="muted-symbol" viewBox="0 0 24 24" aria-label="Muted" role="img" hidden>
          <path d="M2 9h4l6-5v16l-6-5H2z" fill="currentColor" stroke="none"/>
          <path d="M16 9l6 6m0-6-6 6"/>
        </svg>
        <span class="position">—<small>%</small></span>
      </div>
      <div class="meter-group">
        <div
          class="meter"
          role="meter"
          aria-label=${'Slider ' + (id + 1) + ' physical position'}
          aria-valuemin="0"
          aria-valuemax="100"
        >
          <div class="meter-fill"></div>
          ${faderRail}
        </div>
        <small class="level" hidden></small>
      </div>
      <div class="target-chips">
        ${targets.length
          ? targets.map(
              (key, index) =>
                html` <span class="target-chip" title=${key}
                  >${Object.hasOwn(icons,key.toLowerCase()) ? html`<svg aria-hidden="true" viewBox="0 0 24 24">${icons[key.toLowerCase()]}</svg>` : null}
                  <span class="chip-label">${friendly(key)}</span>
                  <button
                    type="button"
                    aria-label=${'Remove ' + friendly(key) + ' from slider ' + (id + 1)}
                    @click=${() => {
                      model.slider_mapping[id].splice(index, 1);
                      if (!model.slider_mapping[id].length) delete model.slider_mapping[id];
                      markDirty();
                      renderCards();
                    }}
                  >
                    ×
                  </button>
                </span>`,
            )
          : html`<span class="empty-target">No targets</span>`}
      </div>
      <button
        type="button"
        class="add-target"
        aria-label=${'Add target to slider ' + (id + 1)}
        @click=${() => openPicker(id)}
      >
        <svg aria-hidden="true"><use href="#plus" /></svg>Add target
      </button>
    </article>`;
  });
  $('cards').classList.toggle('fader-bank', count === 5);
  render(items, $('cards'));
  // Reused Lit nodes may have changed channels or been rebuilt after editing.
  $('cards').querySelectorAll('.slider-card').forEach(card=>delete card.dataset.reading);
  renderPanel(model, friendly, panelAssignment, panelMute);
  drawFace();
  $('add-slider').disabled = count >= 32;
  if (lastStatus) updatePositions(lastStatus);
  if ($('preview-channel').options.length) {
    renderPreview();
    renderButtonTargets();
    updateSliderChoices();
  }
}
function updatePositions(status) {
  const snapshot = status.serial || {};
  const current = frame && frame.panel.token === status.audio?.panel?.token &&
    performance.now() - frameTime < 300 ? frame : null;
  const serial = current || snapshot;
  const channels = live && panelReady() ? (current?.panel || status.audio?.panel)?.channels : null;
  const positions = serial.positions || [];
  const fresh = live && serial.connected && Date.now() - Date.parse(serial.last_frame) < 3000;
  document.querySelectorAll('.slider-card').forEach((card) => {
    const id = Number(card.dataset.slider);
    const value = fresh && id < positions.length ? Math.round(positions[id] * 100) : null;
    const actual = Math.round(snapshot.positions?.[id]*100) === value
      ? status.audio?.windows_levels?.[id] : undefined;
    // The LED strip follows the audio signal. Never show the old routing's
    // signal on an unsaved assignment, even when the fader hasn't moved.
    const channel = channels?.[id];
    const muted = !!channel?.muted;
    const signal = signalPercent(channel);
    if (card.dataset.signal !== String(signal)) {
      card.dataset.signal = String(signal);
      card.style.setProperty('--signal', signal + '%');
    }
    const reading = [value,actual,muted].join('|');
    if (card.dataset.reading === reading) return;
    card.dataset.reading = reading;
    card.querySelector('.muted-symbol').toggleAttribute('hidden', !muted);
    card.querySelector('.position').firstChild.nodeValue = value === null ? '—' : String(value);
    card.style.setProperty('--position', (value || 0) + '%');
    const meter = card.querySelector('.meter');
    if (value === null) meter.removeAttribute('aria-valuenow');
    else meter.setAttribute('aria-valuenow', String(value));
    const level = card.querySelector('.level');
    level.hidden = value === null || !(actual <= 100) || actual === value;
    if (!level.hidden) level.textContent = 'Windows ' + actual + '%';
  });
}
function setPorts(ports) {
  $('ports').replaceChildren();
  (ports || []).forEach((port) => {
    const option = document.createElement('option');
    option.value = port;
    $('ports').append(option);
  });
}
function showControllerFields() {
  renderCalibration();
  const s3 = model.controller === 'esp32s3';
  $('controller-type').value = s3 ? 'esp32s3' : 'serial';
  $('serial-fields').hidden = s3;
  $('port').disabled = s3;
  $('baud').disabled = s3;
}
$('open-logs').onclick = () => native('logs').catch(showError);
$('dismiss-crashes').onclick = async () => {
  try {
    await native('dismiss-crashes');
    $('crash-available').hidden = true;
  } catch (error) {
    showError(error);
  }
};
async function load() {
  const state = await native('initial');
  $('crash-unavailable').hidden = !state.crash_log_unavailable;
  $('crash-read-failed').hidden = !state.crash_read_failed;
  $('crash-available').hidden = !state.has_crash;
  model = state.settings;
  audioOutputs = state.audio_outputs || [];
  loadOptions();
  endPreviewFocus();
  revision = state.revision;
  hasBackup = state.has_backup;
  count = cardCount();
  showControllerFields();
  $('port').value = model.com_port;
  $('baud').value = model.baud_rate;
  $('invert').checked = model.invert_sliders;
  $('startup').checked = state.startup;
  $('file-path').textContent = state.filename;
  $('version').textContent =
    'Deej · ' + (state.version.startsWith('dev-') ? state.version.slice(0, 11) : state.version);
  $('version').title = state.version;
  $('restore').disabled = !hasBackup;
  setPorts(state.ports);
  renderNoise();
  renderCards();
  renderDisplaySettings();
  markDirty(false);
  expected = '';
  clearError();
  if (state.config_error)
    showError(
      new Error(
        'The config could not be loaded: ' +
          state.config_error +
          '. Use Advanced YAML or restore a backup.',
      ),
    );
  footer('All changes saved', '');
  if (!revision) markDirty();
}

const defaultTheme = {
  accent: '#ffbf00',
  background: '#101018',
  text: '#efebef',
  muted: '#ff5958',
};
function updateThemeInputs() {
  for (const key of Object.keys(defaultTheme)) {
    const value = model.display.theme[key];
    $('display-' + key).value = value;
    $('hex-' + key).textContent = value.toUpperCase();
  }
}
function updateS3Status(serial = {}) {
  if (model.controller !== 'esp32s3') {
    $('s3-inactive').textContent =
      'Select Deej S3 (USB) in Device settings to send changes to the panel.';
  } else if (!live || !serial.connected) {
    $('s3-inactive').textContent =
      'Deej S3 is offline. The preview shows your edits and the panel updates when it reconnects.';
  } else if (serial.display_failed) {
    $('s3-inactive').textContent =
      'The S3 display task could not start. Reconnect the controller. Sliders and buttons are still available.';
  } else if (!serial.display_style) {
    $('s3-inactive').textContent =
      'Update the S3 firmware to use panel colours and the GIF screensaver.';
  } else if (!serial.display_pages) {
    $('s3-inactive').textContent =
      'Update the S3 firmware to use the new pages and live screensaver timer.';
  } else {
    $('s3-inactive').textContent =
      !serial.panel_feedback &&
      (model.buttons.some((b) => b.kind === 'switch_output') ||
        Object.keys(model.calibration || {}).length ||
        model.invert_sliders)
        ? 'Update the S3 firmware for calibrated positions and output names on the panel.'
        : '';
  }
  $('s3-inactive').hidden = !$('s3-inactive').textContent;
  updateScreensaverTimer(serial);
  updateGIFStatus(serial);
}
function updateScreensaverTimer(serial) {
  const timer = $('display-timer-status');
  timer.hidden =
    model.controller !== 'esp32s3' || !live || !serial.connected || !serial.display_pages;
  if (timer.hidden) return;
  const seconds = Number(serial.saver_seconds || 0);
  const clock = Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0');
  const text = serial.saver_active
    ? 'Screensaver active'
    : serial.saver_enabled
      ? 'Starts in ' + clock
      : 'Screensaver off on panel';
  if (timer.textContent !== text) timer.textContent = text;
}
for (const key of Object.keys(defaultTheme)) {
  $('display-' + key).addEventListener('input', (event) => {
    model.display.theme[key] = event.target.value;
    $('hex-' + key).textContent = event.target.value.toUpperCase();
    renderPreview();
    markDirty();
  });
}
$('display-reset').addEventListener('click', () => {
  model.display.theme = { ...defaultTheme };
  updateThemeInputs();
  renderPreview();
  markDirty();
});
$('display-idle').addEventListener('input', () => {
  model.display.screensaver_seconds = Number($('display-idle').value);
  updateGIFStatus(lastStatus?.serial);
  markDirty();
});

// Preview the packed panel frames, including its palette, padding and timing.

let gifData = null,
  gifPlaying = false,
  gifPaused = false,
  gifTimer = 0;
let gifFrame = 0,
  gifIssue = '',
  gifLoad = 0;
function updateGIFStatus(serial = {}) {
  const display = model.display;
  const status = $('gif-status');
  let text = gifIssue;
  if (display.saver_key && !text) {
    if (!display.screensaver_seconds) text = 'Set a delay above zero to enable the GIF.';
    else if (model.controller !== 'esp32s3' || !live || !serial.connected)
      text = 'The GIF will transfer when the S3 connects.';
    else if (serial.display_failed) text = 'Display unavailable. Reconnect the S3.';
    else if (!serial.custom_saver)
      text =
        'Update the S3 firmware for custom GIFs. The panel will use built-in meters until then.';
    else if (serial.saver_key !== display.saver_key)
      text = 'Save changes to send this GIF to the panel.';
    else if (serial.saver_error) text = serial.saver_error;
    else
      text =
        serial.saver_percent === 100
          ? 'GIF ready on panel'
          : 'Sending GIF · ' + (serial.saver_percent || 0) + '%';
  }
  status.hidden = !text;
  if (status.textContent !== text) status.textContent = text;
}
function playGIF() {
  clearTimeout(gifTimer);
  if (!gifPlaying || !gifData) return;
  drawGIFFrame(gifData, gifFrame, model.display);
  if (gifPaused || gifData.byteLength === gifFrameSize) return;
  const delay = gifData.getUint16(gifFrame * gifFrameSize, true);
  gifTimer = setTimeout(
    () => {
      gifFrame = (gifFrame + 1) % (gifData.byteLength / gifFrameSize);
      playGIF();
    },
    Math.max(80, delay),
  );
}
function showGIF(show) {
  gifPlaying = !!(show && gifData);
  gifFrame = 0;
  gifPaused = matchMedia('(prefers-reduced-motion: reduce)').matches;
  $('lcd').hidden = gifPlaying;
  $('gif-preview').hidden = !gifPlaying;
  $('toggle-gif').textContent = gifPlaying ? 'Show display' : 'Preview GIF';
  $('pause-gif').hidden = !gifPlaying || gifData.byteLength === gifFrameSize;
  $('pause-gif').textContent = gifPaused ? 'Play' : 'Pause';
  document.querySelector('.preview-controls').hidden = gifPlaying;
  playGIF();
}
async function loadGIFPreview(imported = null) {
  const request = ++gifLoad;
  gifIssue = '';
  gifData = null;
  showGIF(false);
  $('preview-actions').hidden = true;
  const key = model.display.saver_key;
  const name = key ? model.display.saver_name || 'Custom GIF' : 'Built-in meters';
  $('gif-name').textContent = name;
  $('gif-name').title = name;
  $('reset-gif').hidden = !key;
  updateGIFStatus(lastStatus?.serial);
  if (!key) return;
  try {
    const encoded = imported || (await native('preview_gif', key));
    if (request !== gifLoad) return;
    const bytes = Uint8Array.from(atob(encoded), (c) => c.charCodeAt(0));
    if (!bytes.length || bytes.length % gifFrameSize || bytes.length > gifFrameSize * 36)
      throw new Error('Invalid GIF preview');
    gifData = new DataView(bytes.buffer);
    let duration = 0;
    for (let i = 0; i < bytes.length; i += gifFrameSize) duration += gifData.getUint16(i, true);
    const frames = bytes.length / gifFrameSize;
    $('gif-details').textContent =
      frames + ' frame' + (frames === 1 ? '' : 's') + ' · ' + (duration / 1000).toFixed(1) + ' s';
    $('preview-actions').hidden = false;
    if (imported) showGIF(true);
  } catch (error) {
    if (request !== gifLoad) return;
    gifIssue = error.message;
    updateGIFStatus(lastStatus?.serial);
  }
}
$('toggle-gif').addEventListener('click', () => showGIF(!gifPlaying));
$('pause-gif').addEventListener('click', () => {
  gifPaused = !gifPaused;
  $('pause-gif').textContent = gifPaused ? 'Play' : 'Pause';
  playGIF();
});
$('choose-gif').addEventListener('click', async () => {
  if (pickingApplication) return;
  const display = model.display;
  pickingApplication = true;
  $('choose-gif').disabled = true;
  try {
    const imported = await native('browse_gif');
    if (!imported || display !== model.display) return;
    clearError();
    display.saver_key = imported.key;
    display.saver_name = imported.name;
    if (!display.screensaver_seconds) {
      display.screensaver_seconds = 30;
      $('display-idle').value = '30';
    }
    markDirty();
    await loadGIFPreview(imported.data);
  } catch (error) {
    showError(error);
  } finally {
    pickingApplication = false;
    $('choose-gif').disabled = false;
  }
});
$('reset-gif').addEventListener('click', () => {
  delete model.display.saver_key;
  delete model.display.saver_name;
  clearError();
  markDirty();
  loadGIFPreview();
});

const defaultDisplay = () => ({
  view: 'mixer',
  flip: false,
  focus_seconds: 2,
  labels: Array(5).fill(''),
});
const defaultButtons = () =>
  Array.from({ length: 4 }, (_, slider) => ({ kind: 'mute_slider', slider, value: '' }));
const buttonKinds = [
  ['none', 'Unassigned'],
  ['mute_slider', 'Mute / unmute a slider'],
  ['mute_target', 'Mute / unmute an audio target'],
  ['open_app', 'Open an application'],
  ['open_url', 'Open a website'],
  ['play_pause', 'Play / pause'],
  ['switch_output', 'Switch audio output'],
  ['next_screen', 'Next screen'],
];
let previewValues = [64, 38, 72, 55, 24];
let previewFocus = false,
  previewTimer = 0,
  pickingApplication = false;
function screenLabel(id) {
  const mapping = model.slider_mapping[id] || [];
  const name =
    model.display.labels[id].trim() ||
    (mapping.length > 1 ? 'Group' : (mapping[0] || '').replace(/^deej\.|\.exe$/gi, '')) ||
    'Slider ' + (id + 1);
  return Array.from(name, (char) => (/^[ -~]$/.test(char) ? char : '?'))
    .slice(0, 10)
    .join('');
}
function renderPreview() {
  if (gifPlaying) drawGIFFrame(gifData, gifFrame, model.display);
  const panel = $('lcd');
  const channel = Number($('preview-channel').value);
  const view = previewFocus ? 'detail' : model.display.view || 'mixer';
  const theme = model.display.theme;
  const title = {
    detail: 'SLIDER',
    status: 'STATUS',
    mixer: 'MIXER',
    shortcuts: 'SHORTCUTS',
    microphone: 'MICROPHONE',
  }[view];
  panel.classList.toggle('flipped', model.display.flip);
  for (const key of Object.keys(defaultTheme)) panel.style.setProperty('--lcd-' + key, theme[key]);
  const display =
    view === 'status'
      ? html` <div class="lcd-status">
          <strong>Deej S3 USB</strong><span>Windows mixer online</span>
          <div class="lcd-keys"><b>B1</b><b>B2</b><b>B3</b><b>B4</b></div>
          <small>Held buttons</small>
        </div>`
      : view === 'detail'
        ? html` <div class="lcd-detail">
            <strong>${screenLabel(channel)}</strong>
            <div class="lcd-value"><b>${previewValues[channel]}%</b><span>Input</span></div>
            <div class="lcd-horizontal">
              <i style=${'width:' + previewValues[channel] + '%'}></i>
            </div>
            <small>Slider ${channel + 1} of 5</small>
          </div>`
        : view === 'shortcuts'
          ? html`
              <div class="lcd-shortcuts">
                ${model.buttons.map(
                  (action, id) =>
                    html`<div>
                      <span>Button ${id + 1}</span
                      ><strong
                        >${Array.from(previewShortcut(action), (c) => (/^[ -~]$/.test(c) ? c : '?'))
                          .slice(0, panel.shortcutLength)
                          .join('')}</strong
                      >
                    </div>`,
                )}
              </div>
            `
          : view === 'microphone'
            ? html` <div class="lcd-detail">
                <strong>Default microphone</strong>
                <div class="lcd-value"><b>42%</b><span>Sample peak</span></div>
                <div class="lcd-horizontal"><i style="width:42%"></i></div>
                <small>Input peak</small>
              </div>`
            : previewValues.map(
                (level, id) =>
                  html` <div>
                    <span>${screenLabel(id)}</span><strong>${level}%</strong>
                    <div class=${'lcd-vertical' + (id === 4 ? ' muted-meter' : '')}>
                      <i style=${'height:' + level + '%'}></i>
                    </div>
                    <small>${id === 4 ? 'MUTE' : 'INPUT'}</small>
                  </div>`,
              );
  render(
    html`
      <div class="lcd-header"><span>${title}</span><span>Preview</span></div>
      <div class=${'lcd-body' + (view === 'mixer' ? ' lcd-columns' : '')}>${display}</div>
    `,
    panel,
  );
}
function previewShortcut(action) {
  switch (action.kind) {
    case 'mute_slider':
      return 'Mute S' + (action.slider + 1);
    case 'mute_target':
      return 'Mute ' + (action.value || 'target').replace(/\.exe$/i, '');
    case 'open_app':
      return 'Open ' + (action.value.split(/[\\/]/).pop() || 'app').replace(/\.exe$/i, '');
    case 'open_url':
      return action.value.replace(/^https?:\/\/(?:www\.)?/i, '').split('/')[0] || 'Open website';
    case 'play_pause':
      return 'Play / pause';
    case 'switch_output':
      return 'Swap output';
    case 'next_screen':
      return 'Next screen';
    default:
      return 'Unassigned';
  }
}
function updateShortcutPreview() {
  if (model.display.view === 'shortcuts') renderPreview();
}
function renderDisplaySettings() {
  loadGIFPreview();
  updateS3Status(lastStatus?.serial);
  $('preview-slider').value = previewValues[0];
  $('display-idle').value = String(model.display.screensaver_seconds);
  updateThemeInputs();
  $('display-view').value = model.display.view || 'mixer';
  $('display-focus').value = String(model.display.focus_seconds);
  $('display-flip').checked = model.display.flip;
  $('display-labels').replaceChildren();
  $('preview-channel').replaceChildren();
  model.display.labels.forEach((name, id) => {
    const label = document.createElement('label');
    label.textContent = 'Slider ' + (id + 1);
    const input = document.createElement('input');
    input.maxLength = 10;
    input.value = name;
    input.placeholder = 'Automatic';
    input.addEventListener('input', () => {
      model.display.labels[id] = input.value;
      updateSliderChoices();
      renderPreview();
      markDirty();
    });
    label.append(input);
    $('display-labels').append(label);
    $('preview-channel').add(new Option('Slider ' + (id + 1), String(id)));
  });
  renderPreview();
  renderButtons();
}
function updateSliderChoices() {
  document.querySelectorAll('.slider-choice').forEach((choice) => {
    Array.from(choice.options).forEach(
      (option, i) => (option.textContent = 'Slider ' + (i + 1) + ' · ' + screenLabel(i)),
    );
  });
}
function renderButtonTargets() {
  const keys = new Set([
    ...builtins.map((target) => target.key),
    ...Object.values(model.slider_mapping).flat(),
    ...available,
  ]);
  $('button-targets').replaceChildren(...[...keys].map((key) => new Option(friendly(key), key)));
}
function audioOutputPicker(action, key, caption, buttonID) {
  const label = document.createElement('label');
  label.textContent = caption;
  const choice = document.createElement('select');
  choice.setAttribute('aria-label', caption + ' for button ' + (buttonID + 1));
  choice.add(new Option('Choose an output', ''));
  for (const output of audioOutputs) {
    choice.add(new Option(output.name + (output.available ? '' : ' (unavailable)'), output.id));
  }
  const saved = action[key] || '';
  const matching = audioOutputs.find((output) => output.id.toLowerCase() === saved.toLowerCase());
  if (saved && !matching) choice.add(new Option('Saved output (unavailable)', saved));
  choice.value = matching?.id || saved;
  choice.addEventListener('change', () => {
    action[key] = choice.value;
    markDirty();
  });
  label.append(choice);
  return label;
}
$('refresh-audio-outputs').addEventListener('click', async (event) => {
  const button = event.currentTarget;
  button.disabled = true;
  try {
    audioOutputs = (await native('audio_outputs')) || [];
    clearError();
    renderButtons();
  } catch (error) {
    showError(error);
  } finally {
    button.disabled = false;
  }
});
function renderButtons() {
  const list = $('button-assignments');
  list.replaceChildren();
  showActiveOutput();
  $('refresh-audio-outputs').hidden = !model.buttons.some(
    (action) => action.kind === 'switch_output',
  );
  renderButtonTargets();
  model.buttons.forEach((action, id) => {
    const row = document.createElement('div');
    row.className = 'button-assignment';
    const label = document.createElement('label');
    label.className = 'action-picker';
    const number = document.createElement('span');
    number.textContent = 'B' + (id + 1);
    label.append(number);
    const select = document.createElement('select');
    select.setAttribute('aria-label', 'Button ' + (id + 1));
    buttonKinds.forEach(([value, text]) => select.add(new Option(text, value)));
    select.value = action.kind || 'none';
    select.addEventListener('change', () => {
      model.buttons[id] = { kind: select.value, slider: id, value: '' };
      markDirty();
      renderButtons();
      updateShortcutPreview();
      $('button-assignments').children[id].querySelector('select').focus();
    });
    label.append(select);
    row.append(label);
    const target = document.createElement('label');
    if (action.kind === 'switch_output') {
      row.classList.add('output-assignment');
      row.append(
        audioOutputPicker(action, 'output_a', 'First output', id),
        audioOutputPicker(action, 'output_b', 'Second output', id),
      );
    } else if (action.kind === 'mute_slider') {
      target.textContent = 'Slider';
      const choice = document.createElement('select');
      choice.setAttribute('aria-label', 'Slider for button ' + (id + 1));
      for (let slider = 0; slider < 5; slider++)
        choice.add(
          new Option('Slider ' + (slider + 1) + ' · ' + screenLabel(slider), String(slider)),
        );
      choice.className = 'slider-choice';
      choice.value = String(action.slider);
      choice.addEventListener('change', () => {
        action.slider = Number(choice.value);
        markDirty();
        updateShortcutPreview();
      });
      target.append(choice);
      row.append(target);
    } else if (['mute_target', 'open_app', 'open_url'].includes(action.kind)) {
      target.textContent = {
        mute_target: 'Audio target',
        open_app: 'Local executable path',
        open_url: 'URL',
      }[action.kind];
      const input = document.createElement('input');
      input.value = action.value || '';
      if (action.kind === 'mute_target') {
        input.setAttribute('list', 'button-targets');
        input.placeholder = 'Choose or type a target';
      } else if (action.kind === 'open_app') {
        input.placeholder = 'C:\\Program Files\\App\\App.exe';
      } else {
        input.placeholder = 'https://';
      }
      input.maxLength = { mute_target: 260, open_app: 1024, open_url: 2048 }[action.kind];
      input.addEventListener('input', () => {
        action.value = input.value;
        markDirty();
        updateShortcutPreview();
      });
      target.append(input);
      row.append(target);
      if (action.kind === 'open_app') {
        const browse = document.createElement('button');
        browse.type = 'button';
        browse.className = 'secondary';
        browse.textContent = 'Browse…';
        browse.setAttribute('aria-label', 'Browse for button ' + (id + 1) + ' executable');
        browse.addEventListener('click', async () => {
          if (pickingApplication) return;
          pickingApplication = true;
          try {
            const path = await native('browse_app');
            if (path && model.buttons[id] === action) {
              input.value = path;
              action.value = path;
              markDirty();
              updateShortcutPreview();
            }
          } catch (error) {
            showError(error);
          } finally {
            pickingApplication = false;
          }
        });
        row.append(browse);
      }
    }
    list.append(row);
  });
}
function endPreviewFocus() {
  clearTimeout(previewTimer);
  previewFocus = false;
}
$('calibration').addEventListener('toggle', renderCalibration);
$('display-view').addEventListener('change', () => {
  showGIF(false);
  model.display.view = $('display-view').value;
  endPreviewFocus();
  renderPreview();
  markDirty();
});
$('display-focus').addEventListener('change', () => {
  model.display.focus_seconds = Number($('display-focus').value);
  endPreviewFocus();
  renderPreview();
  markDirty();
});
$('display-flip').addEventListener('change', () => {
  model.display.flip = $('display-flip').checked;
  renderPreview();
  markDirty();
});
$('preview-channel').addEventListener('change', () => {
  $('preview-slider').value = previewValues[Number($('preview-channel').value)];
  renderPreview();
});
$('preview-slider').addEventListener('input', () => {
  previewValues[Number($('preview-channel').value)] = Number($('preview-slider').value);
  endPreviewFocus();
  if (model.display.focus_seconds) {
    previewFocus = true;
    previewTimer = setTimeout(() => {
      previewFocus = false;
      renderPreview();
    }, model.display.focus_seconds * 1000);
  }
  renderPreview();
});

function renderNoise() {
  document.querySelectorAll('[data-noise]').forEach((button) => {
    const selected = button.dataset.noise === model.noise_reduction;
    button.classList.toggle('active', selected);
    button.setAttribute('aria-pressed', String(selected));
  });
}
document.querySelectorAll('[data-noise]').forEach((button) =>
  button.addEventListener('click', () => {
    model.noise_reduction = button.dataset.noise;
    renderNoise();
    markDirty();
  }),
);
$('controller-type').addEventListener('change', () => {
  model.controller = $('controller-type').value;
  showControllerFields();
  updateS3Status(lastStatus?.serial);
  markDirty();
});
$('port').addEventListener('input', () => {
  model.com_port = $('port').value.trim();
  markDirty();
});
$('baud').addEventListener('input', () => {
  model.baud_rate = Number($('baud').value);
  markDirty();
});
$('invert').addEventListener('change', () => {
  model.invert_sliders = $('invert').checked;
  markDirty();
});
$('startup').addEventListener('change', () => markDirty());
$('refresh-ports').addEventListener('click', async () => {
  try {
    setPorts(await native('ports'));
  } catch (error) {
    showError(error);
  }
});
$('add-slider').addEventListener('click', () => {
  if (count >= 32) return;
  count++;
  renderCards();
  document
    .querySelector('.slider-card:last-child')
    .scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  openPicker(count - 1);
});
function openPicker(id) {
  render(null, $('assigned'));
  activeSlider = id;
  $('picker-title').textContent = 'Add to slider ' + (id + 1);
  $('target-search').value = '';
  renderOptions();
  if (!$('picker').open) $('picker').showModal();
  $('target-search').focus();
}
function addTarget(key) {
  key = key.trim();
  if (!key || key.length > 260) return;
  const existing = model.slider_mapping[activeSlider] || [];
  if (!existing.some((t) => t.toLowerCase() === key.toLowerCase())) {
    model.slider_mapping[activeSlider] = existing.concat([key]);
    markDirty();
    renderCards();
  }
  $('picker').close();
}
function renderOptions() {
  const query = $('target-search').value.trim().toLowerCase();
  const list = $('picker-options');
  list.replaceChildren();
  let matches = 0;
  const already = model.slider_mapping[activeSlider] || [];
  const used = new Set(already.map((t) => t.toLowerCase()));
  const groups = [
    ['SYSTEM CONTROLS', builtins],
    [
      'AUDIO APPS & DEVICES',
      available
        .filter((key) => !builtins.some((t) => t.key === key.toLowerCase()))
        .map((key) => ({
          key,
          label: friendly(key),
          description: key,
          icon: key.slice(0, 1).toUpperCase(),
        })),
    ],
  ];
  for (const [title, options] of groups) {
    const filtered = options.filter(
      (option) =>
        !used.has(option.key.toLowerCase()) &&
        [option.key, option.label, option.description].some((text) =>
          text.toLowerCase().includes(query),
        ),
    );
    if (!filtered.length) continue;
    const heading = document.createElement('div');
    heading.className = 'picker-group';
    heading.textContent = title;
    list.append(heading);
    for (const option of filtered) {
      matches++;
      const button = document.createElement('button');
      button.className = 'picker-option';
      button.innerHTML =
        '<span class="target-monogram"></span><span><strong></strong><small></small></span>';
      button.querySelector('.target-monogram').textContent = option.icon;
      button.querySelector('strong').textContent = option.label;
      button.querySelector('small').textContent = option.description;
      button.addEventListener('click', () => addTarget(option.key));
      list.append(button);
    }
  }
  if (!matches) {
    const empty = document.createElement('p');
    empty.className = 'caption';
    empty.textContent = query
      ? 'No matching audio targets. You can add the name below.'
      : 'No other targets are currently available.';
    list.append(empty);
  }
  $('manual-target').hidden = !query;
  $('add-manual').textContent = 'Add “' + $('target-search').value.trim() + '”';
}
$('target-search').addEventListener('input', renderOptions);
$('add-manual').addEventListener('click', () => addTarget($('target-search').value));
$('picker-close').addEventListener('click', () => $('picker').close());
function ask(title, message, action) {
  $('confirm-title').textContent = title;
  $('confirm-message').textContent = message;
  $('confirm-yes').textContent = action;
  return new Promise((resolve) => {
    const finish = (value) => {
      $('confirm').close();
      $('confirm-yes').onclick = null;
      $('confirm-cancel').onclick = null;
      resolve(value);
    };
    $('confirm-yes').onclick = () => finish(true);
    $('confirm-cancel').onclick = () => finish(false);
    $('confirm').oncancel = () => finish(false);
    $('confirm').showModal();
  });
}
$('revert').addEventListener('click', async () => {
  if (
    await ask(
      'Discard changes?',
      'Reload the saved settings and discard edits in this window.',
      'Discard changes',
    )
  ) {
    try {
      await load();
    } catch (error) {
      showError(error);
    }
  }
});
async function save() {
  if (!dirty || saving || document.querySelector('dialog[open]')) return;
  if (!$('display-idle').checkValidity()) {
    page('s3');
    $('display-idle').reportValidity();
    return;
  }
  if (!$('port').checkValidity() || !$('baud').checkValidity()) {
    page('device');
    $('port').reportValidity();
    $('baud').reportValidity();
    return;
  }
  clearError();
  const hadConfig = !!revision,
    submitted = editNumber;
  saving = true;
  for (const id of ['save', 'revert', 'restore', 'reload']) $(id).disabled = true;
  try {
    expected = await native('save', {
      settings: model,
      expected_revision: revision,
      startup: $('startup').checked,
    });
    revision = expected;
    hasBackup = hadConfig || hasBackup;
    if (submitted !== editNumber) return;
    markDirty(false);
    footer(
      live ? 'Applying settings…' : 'Saved locally',
      live ? 'Waiting for the mixer.' : 'Start the mixer to use these settings.',
    );
  } catch (error) {
    showError(error);
  } finally {
    saving = false;
    $('save').disabled = $('revert').disabled = !dirty;
    $('restore').disabled = !hasBackup;
    $('reload').disabled = false;
  }
}
$('save').addEventListener('click', save);
document.addEventListener('keydown', (event) => {
  if (event.ctrlKey && event.key.toLowerCase() === 's') {
    event.preventDefault();
    save();
  }
});
$('restore').addEventListener('click', async () => {
  if (
    await ask(
      'Restore previous settings?',
      'Your current file will be kept as config.yaml.before-restore. Unsaved edits in this window will be discarded.',
      'Restore backup',
    )
  ) {
    try {
      await native('restore', revision);
      await load();
      footer('Backup restored', 'The mixer will reload the restored settings.');
    } catch (error) {
      showError(error);
    }
  }
});
$('open-config').addEventListener('click', async () => {
  try {
    await native('config');
    footer(
      'Configuration opened',
      'After editing YAML, use Reload configuration to refresh this window.',
    );
  } catch (error) {
    showError(error);
  }
});
$('reload').addEventListener('click', async () => {
  if (
    dirty &&
    !(await ask('Discard changes?', 'Reload the file and discard unsaved edits.', 'Reload'))
  )
    return;
  try {
    await load();
  } catch (error) {
    showError(error);
  }
});
$('open-folder').addEventListener('click', () => native('folder').catch(showError));
$('start-mixer').addEventListener('click', async () => {
  try {
    await native('start');
    $('start-mixer').disabled = true;
    setTimeout(() => ($('start-mixer').disabled = false), 2000);
  } catch (error) {
    showError(error);
  }
});
function updateLive(state) {
  live = state.live;
  const status = state.status || {},
    serial = status.serial || {},
    audio = status.audio || {};
  lastStatus = status;
  const connected = live && serial.connected;
  const fresh = connected && Date.now() - Date.parse(serial.last_frame) < 3000;
  renderDiagnostics(live, connected, fresh, serial, audio);
  const targets = audio.targets || [];
  const fingerprint = targets.join('|');
  available = Array.from(new Set(targets));
  if (fingerprint !== targetFingerprint) {
    targetFingerprint = fingerprint;
    renderButtonTargets();
    $('diagnostic-targets').replaceChildren();
    if (!targets.length) {
      const empty = document.createElement('p');
      empty.className = 'caption';
      empty.textContent = live
        ? 'No audio targets found.'
        : 'Start the mixer to discover audio targets.';
      $('diagnostic-targets').append(empty);
    } else
      targets.forEach((target) => {
        const chip = document.createElement('span');
        chip.textContent = target;
        $('diagnostic-targets').append(chip);
      });
  }
  drawFace();
  if (live && audio.panel?.token && metersVisible())
    native('panel', { token: audio.panel.token, id: 5 }).catch(() => {});
  updateS3Status(serial);
  showActiveOutput();
  if ($('calibration').open) renderCalibration();
  $('button-error').hidden = !audio.button_error;
  $('button-error').textContent = audio.button_error || '';
  $('audio-error').hidden = !audio.error;
  $('audio-error').textContent = audio.error || '';
  const positions = serial.positions || [];
  if (positions.length > count && positions.length <= 32) {
    count = positions.length;
    renderCards();
  } else updatePositions(status);
  if (expected && !dirty) {
    if (live && audio.config_error) {
      showError(
        new Error('Settings were saved, but the mixer rejected them: ' + audio.config_error),
      );
    } else if (live && audio.config_revision === expected) {
      footer('Settings applied', '');
      expected = '';
    } else if (!live) {
      footer('Saved locally', 'Start the mixer to use these settings.');
    }
  }
}
async function poll() {
  if (pickingApplication) {
    setTimeout(poll, 500);
    return;
  }
  try {
    updateLive(await native('status'));
  } catch (error) {
    showError(error);
  }
  setTimeout(poll, 500);
}
// The native preference is shared with the tray. Migrate older WebView profiles once.
let theme = document.documentElement.dataset.theme;
if (!document.documentElement.hasAttribute('data-saved-theme')) {
  try {
    if (localStorage.getItem('deej-theme') === 'dark') theme = 'dark';
  } catch (_) {}
}
function renderTheme() {
  document.documentElement.dataset.theme = theme;
  const dark = theme === 'dark';
  const button = $('theme');
  button.querySelector('span').textContent = dark ? 'Silver · Light mode' : 'Graphite · Dark mode';
  button.querySelector('use').setAttribute('href', dark ? '#sun' : '#moon');
  native('theme', theme).catch(showError);
}
renderTheme();
$('theme').addEventListener('click', () => {
  theme = theme === 'light' ? 'dark' : 'light';
  renderTheme();
});
// Files and links are never navigation targets for this local privileged interface.
for (const type of ['dragover', 'drop'])
  document.addEventListener(type, (event) => event.preventDefault());
load()
  .then(() => {
    poll();
    readFrame();
  })
  .catch(showError);
