const $ = (id) => document.getElementById(id);
export function renderDiagnostics(live, connected, fresh, serial, audio) {
  $('engine-dot').className = 'dot ' + (live ? 'online' : '');
  $('engine-state').textContent = live ? 'Mixer running' : 'Mixer offline';
  $('offline-note').hidden = live;
  $('connection').className = 'connection-pill ' + (fresh ? 'online' : '');
  $('connection').querySelector('.dot').className = 'dot ' + (fresh ? 'online' : '');
  $('connection-label').textContent = !live
    ? 'Mixer offline'
    : fresh
      ? 'Connected · ' + serial.port
      : connected
        ? 'Waiting for sliders'
        : 'Device disconnected';
  const response =
    live && audio.p95_apply_ms > 0 ? audio.p95_apply_ms.toFixed(1) + ' ms' : 'Not measured yet';
  $('diagnostic-p95').textContent = audio.p95_apply_ms > 0 ? response : '—';
  $('diagnostic-engine').textContent = live ? 'Running in tray' : 'Offline';
  $('diagnostic-serial').textContent =
    serial.error ||
    (fresh && serial.device_id
      ? 'Deej S3 · ' +
        serial.device_id +
        ' · Buttons ' +
        Array.from({ length: 4 }, (_, i) => (serial.buttons & (1 << i) ? i + 1 : '–')).join(' ')
      : fresh
        ? 'Receiving slider positions'
        : connected
          ? 'Connected, waiting for controller data'
          : 'No active controller connection');
  $('panel-stats').hidden = !fresh || !serial.panel_feedback;
  if (!$('panel-stats').hidden) {
    const frame = serial.max_saver_us
      ? (serial.max_saver_us / 1000).toFixed(1) + ' ms'
      : 'Waiting for first frame';
    const heap = serial.min_heap_bytes
      ? Math.floor(serial.min_heap_bytes / 1024) + ' KiB'
      : 'Waiting for sample';
    $('panel-timing').textContent =
      'Slowest GIF frame since boot · ' + frame + '     /     Minimum free heap · ' + heap;
  }
}
