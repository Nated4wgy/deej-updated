// Included after DisplayState and the display queue are declared.
constexpr uint8_t displayConfigured = 0x80;
constexpr uint8_t mixerView = 0, detailView = 1, statusView = 2;
constexpr uint8_t shortcutsView = 3, microphoneView = 4, saverView = 254;
constexpr const char *pageTitle[] = {"MIXER", "SLIDER", "STATUS", "SHORTCUTS", "MICROPHONE"};
constexpr uint16_t green = 0x6e97;

uint16_t mix565(uint16_t from, uint16_t to, unsigned amount) {
  const unsigned remaining = 8 - amount;
  const unsigned r = (((from >> 11) * remaining + (to >> 11) * amount) / 8) << 11;
  const unsigned g = ((((from >> 5) & 63) * remaining + ((to >> 5) & 63) * amount) / 8) << 5;
  const unsigned b = ((from & 31) * remaining + (to & 31) * amount) / 8;
  return r | g | b;
}

struct DisplayPalette {
  const DisplayStyle &style;
  const uint16_t track = mix565(style.background, style.text, 1);
  const uint16_t dimText = mix565(style.background, style.text, 6);
};

// Bound the shared interval to one small stripe. Never hold the scan
// mutex for a full frame, while decoding, or while waiting for USB.
struct SaverStripe {
  SaverStripe() { xSemaphoreTake(scanLock, portMAX_DELAY); }
  ~SaverStripe() {
    pixelsWritten = true;
    lastPixels = millis();
    xSemaphoreGive(scanLock);
    taskYIELD();
  }
};

void clearSaver(Adafruit_ST7789 &tft, uint16_t color) {
  for (int y = 0; y < 172; y += 4) {
    SaverStripe stripe;
    tft.fillRect(0, y, 320, 4, color);
  }
}

struct SaverFrame {
  Adafruit_ST7789 &screen;
  const DisplayStyle &style;
};

void drawSaverLine(GIFDRAW *line) {
  if (!line->pUser || line->iWidth != 80 || line->iX != 0) return;
  auto &frame = *static_cast<SaverFrame *>(line->pUser);
  uint16_t pixels[160];
  for (int x = 0; x < 80; ++x) {
    pixels[x * 2] = pixels[x * 2 + 1] = line->pPixels[x] ? frame.style.accent : frame.style.background;
  }
  const int y = 54 + (line->iY + line->y) * 2;
  SaverStripe stripe;
  frame.screen.drawRGBBitmap(80, y, pixels, 160, 1);
  frame.screen.drawRGBBitmap(80, y + 1, pixels, 160, 1);
}

bool muted(const DisplayState &state, int id) {
  return state.connected && (state.feedback.muteMask & (1 << id));
}

bool hasAudioLevel(const DisplayState &state, int id) {
  return state.connected && state.feedback.volume[id] <= 100;
}

uint8_t shownLevel(const DisplayState &state, int id) {
  return hasAudioLevel(state, id) ? state.feedback.volume[id] : state.position[id];
}

const char *sliderLabel(const DisplayState &state, int id) {
  return state.connected ? state.feedback.label[id] : "";
}

void drawLabel(Adafruit_ST7789 &tft, const DisplayState &state, int id) {
  const char *label = sliderLabel(state, id);
  if (*label) tft.print(label);
  else tft.printf("Slider %d", id + 1);
}

void drawHeader(Adafruit_ST7789 &tft, const DisplayState &state, const char *title) {
  const DisplayPalette palette{state.style};
  tft.fillRect(0, 0, 320, 24, palette.track);
  tft.setTextSize(1);
  tft.setTextColor(state.style.text);
  if (state.output[0]) {
    tft.setCursor(8, 9);
    tft.print("OUTPUT");
    tft.setCursor(62, 5);
    tft.setTextSize(strlen(state.output) <= 21 ? 2 : 1);
    tft.print(state.output);
    return;
  }
  tft.setCursor(8, 9);
  tft.print(title);
  tft.fillCircle(232, 12, 2, state.connected ? green : state.style.accent);
  tft.setCursor(240, 9);
  tft.print(state.connected ? "Connected" : "Waiting for PC");
}

void drawMixerColumn(Adafruit_ST7789 &tft, const DisplayState &state, int id) {
  const DisplayPalette palette{state.style};
  const int x = id * 64;
  const uint8_t level = shownLevel(state, id);
  const bool isMuted = muted(state, id);
  tft.fillRect(x, 24, 64, 148, state.style.background);
  if (id) tft.drawFastVLine(x, 30, 134, palette.track);
  tft.setTextSize(1);
  tft.setCursor(x + 3, 34);
  tft.setTextColor(state.style.text);
  drawLabel(tft, state, id);
  tft.setTextSize(2);
  tft.setCursor(x + 8, 51);
  tft.printf("%u%%", level);
  constexpr int meterTop = 76, meterHeight = 70;
  const int fill = level * meterHeight / 100;
  tft.fillRect(x + 10, meterTop, 44, meterHeight, palette.track);
  if (fill) tft.fillRect(x + 10, meterTop + meterHeight - fill, 44, fill, isMuted ? state.style.muted : state.style.accent);
  tft.setTextSize(1);
  tft.setCursor(x + 10, 155);
  tft.setTextColor(isMuted ? state.style.muted : palette.dimText);
  tft.print(isMuted ? "MUTE" : (hasAudioLevel(state, id) ? "VOL" : "INPUT"));
}

void drawDetail(Adafruit_ST7789 &tft, const DisplayState &state, int id, bool liveInput, bool redraw) {
  const DisplayPalette palette{state.style};
  const bool isMuted = muted(state, id);
  const bool showInput = liveInput || !hasAudioLevel(state, id);
  const uint8_t level = showInput ? state.position[id] : shownLevel(state, id);
  if (redraw) {
    tft.fillRect(0, 24, 320, 148, state.style.background);
    tft.setTextSize(2);
    tft.setCursor(12, 37);
    tft.setTextColor(state.style.text);
    drawLabel(tft, state, id);
  }
  char percent[5];
  snprintf(percent, sizeof(percent), "%u%%", unsigned(level));
  tft.setTextSize(5);
  tft.setTextColor(state.style.text, state.style.background);
  tft.setCursor(12, 66);
  tft.printf("%-4s", percent);
  tft.setTextSize(2);
  tft.setCursor(177, 83);
  tft.setTextColor(isMuted ? state.style.muted : palette.dimText, state.style.background);
  tft.printf("%-11s", isMuted ? (showInput ? "Muted input" : "Muted") : (showInput ? "Input" : "Volume"));
  const int fill = level * 296 / 100;
  if (fill) tft.fillRect(12, 116, fill, 14, isMuted ? state.style.muted : state.style.accent);
  if (fill < 296) tft.fillRect(12 + fill, 116, 296 - fill, 14, palette.track);
  tft.setTextSize(1);
  tft.setTextColor(palette.dimText, state.style.background);
  tft.setCursor(12, 148);
  tft.printf("Slider %u of %u   Position %3u%%", id + 1, sliders, state.position[id]);
}

void drawStatus(Adafruit_ST7789 &tft, const DisplayState &state) {
  const DisplayPalette palette{state.style};
  tft.fillRect(0, 24, 320, 148, state.style.background);
  tft.setTextSize(2);
  tft.setTextColor(state.style.text);
  tft.setCursor(12, 40);
  tft.print("Deej S3 USB");
  tft.setTextSize(1);
  tft.setCursor(12, 66);
  tft.print(state.connected ? "Windows mixer online" : "Waiting for the Windows mixer");
  for (int id = 0; id < buttons; ++id) {
    const int x = 12 + id * 75;
    const bool down = (state.held & (1 << id)) != 0;
    tft.fillRect(x, 98, 66, 45, down ? state.style.accent : palette.track);
    tft.setTextSize(2);
    tft.setTextColor(down ? state.style.background : palette.dimText);
    tft.setCursor(x + 20, 112);
    tft.printf("B%d", id + 1);
  }
  tft.setTextSize(1);
  tft.setTextColor(palette.dimText);
  tft.setCursor(12, 155);
  tft.print("Held buttons");
}

void drawShortcuts(Adafruit_ST7789 &tft, const DisplayState &state) {
  const DisplayPalette palette{state.style};
  tft.fillRect(0, 24, 320, 148, state.style.background);
  for (int id = 0; id < buttons; ++id) {
    const int x = 7 + 156 * (id % 2);
    const int y = 32 + 68 * (id / 2);
    const bool down = (state.held & (1 << id)) != 0;
    tft.fillRect(x, y, 150, 62, palette.track);
    tft.setTextColor(down ? state.style.accent : palette.dimText);
    tft.setTextSize(1);
    tft.setCursor(x + 5, y + 9);
    tft.printf("BUTTON %u", id + 1);
    tft.setTextColor(state.style.text);
    tft.setTextSize(2);
    tft.setCursor(x + 4, y + 32);
    tft.print(state.pages.shortcuts[id][0] ? state.pages.shortcuts[id] : "Unassigned");
  }
}

void drawMicrophone(Adafruit_ST7789 &tft, const DisplayState &state, bool redraw) {
  const DisplayPalette palette{state.style};
  const bool available = state.connected && state.pages.micPeak <= 100;
  const uint8_t level = available && !state.pages.micMuted ? state.pages.micPeak : 0;
  if (redraw) {
    tft.fillRect(0, 24, 320, 148, state.style.background);
    tft.setTextSize(2);
    tft.setTextColor(state.style.text);
    tft.setCursor(12, 39);
    tft.print("Default microphone");
    tft.setTextSize(1);
    tft.setCursor(12, 148);
    tft.print("Input peak");
  }
  char value[5] = "--";
  if (available) snprintf(value, sizeof(value), "%u%%", unsigned(level));
  tft.setCursor(12, 71);
  tft.setTextSize(4);
  tft.setTextColor(state.style.text, state.style.background);
  tft.printf("%-4s", value);
  tft.setCursor(143, 82);
  tft.setTextSize(2);
  tft.setTextColor(state.pages.micMuted ? state.style.muted : palette.dimText, state.style.background);
  tft.printf("%-14s", state.pages.micMuted ? "Muted" : available ? "Unmuted" : "Unavailable");
  const int fill = level * 296 / 100;
  if (fill) tft.fillRect(12, 120, fill, 14, state.style.accent);
  if (fill < 296) tft.fillRect(12 + fill, 120, 296 - fill, 14, palette.track);
}

bool audioDisplayChanged(const DisplayState &a, const DisplayState &b, int id) {
  return shownLevel(a, id) != shownLevel(b, id) ||
         hasAudioLevel(a, id) != hasAudioLevel(b, id) ||
         muted(a, id) != muted(b, id) ||
         strcmp(sliderLabel(a, id), sliderLabel(b, id)) != 0;
}

// Palette entry zero follows the panel background. Only hold the mutex
// while copying a frame, never during SPI I/O.
uint16_t drawCustomFrame(Adafruit_ST7789 &tft, const DisplayState &state, size_t &index) {
  static uint8_t frame[frameBytes];
  if (xSemaphoreTake(saverLock, pdMS_TO_TICKS(5)) != pdTRUE) return 0;
  const bool ready = state.animation && state.animation == custom.active();
  if (ready) {
    const size_t count = custom.length / frameBytes;
    memcpy(frame, custom.bytes + (index % count) * frameBytes, frameBytes);
    index = (index + 1) % count;
  }
  xSemaphoreGive(saverLock);
  if (!ready) return 0;

  uint16_t palette[16] = {state.style.background};
  for (int i = 1; i < 16; ++i) palette[i] = get16(frame + 2 + i * 2);
  static uint16_t row[320];
  for (int y = 0; y < 42; ++y) {
    for (int x = 0; x < 80; ++x) {
      const uint8_t packed = frame[34 + y * 40 + x / 2];
      const uint16_t color = palette[(x & 1) ? (packed & 15) : (packed >> 4)];
      for (int n = 0; n < 4; ++n) row[x * 4 + n] = color;
    }
    SaverStripe stripe;
    tft.startWrite();
    tft.setAddrWindow(0, 2 + y * 4, 320, 4);
    for (int n = 0; n < 4; ++n) tft.writePixels(row, 320);
    tft.endWrite();
  }
  return max(80, int(get16(frame)));
}

void runDisplay(void *) {
  Adafruit_ST7789 tft(&SPI, tftCs, tftDc, tftReset);
  SPI.begin(tftSck, -1, tftMosi, tftCs);
  tft.init(172, 320);
  tft.setSPISpeed(20000000);
  tft.setTextWrap(false);

  DisplayState last;
  uint8_t previousView = 255, previousRotation = 255;
  uint8_t motionBaseline[sliders] = {};
  int activeSlider = 0, drawnSlider = -1;
  uint32_t focusUntil = 0, lastActivity = millis(), nextFrame = 0;
  uint32_t lastHeapCheck = 0;
  static AnimatedGIF saver;
  saver.begin();
  bool saverOpen = false;
  size_t frameIndex = 0;
  bool focusPending = false, focusFromMotion = false, drawnLiveInput = false;
  for (;;) {
    DisplayState state;
    xQueueReceive(displayQueue, &state, portMAX_DELAY);
    const uint32_t now = millis();
    if (now - lastHeapCheck >= 1000) {
      minHeapBytes.store(ESP.getMinFreeHeap(), std::memory_order_relaxed);
      lastHeapCheck = now;
    }
    const uint8_t flags = state.feedback.displayFlags;
    const bool configured = flags & displayConfigured;
    const uint8_t rotation = configured && (flags & 4) ? 3 : 1;
    uint8_t view = configured ? (flags & 3) | ((flags & 0x40) >> 4) : mixerView;
    if (view > microphoneView) view = mixerView;
    const uint32_t focusMs = (configured ? ((flags >> 3) & 7) : 2) * 1000;
    const bool newSession = state.connected != last.connected ||
                            state.feedback.token != last.feedback.token;
    const bool outputChanged = strcmp(last.output, state.output) != 0;
    const bool styleChanged = memcmp(&state.style, &last.style, sizeof(state.style)) != 0;
    if ((outputChanged && state.output[0]) || previousView == 255 || newSession || styleChanged || state.held || last.held != state.held ||
        last.feedback.displayFlags != flags || last.feedback.focus != state.feedback.focus) lastActivity = now;
    if (previousView == 255 || newSession || state.scaleVersion != last.scaleVersion) {
      memcpy(motionBaseline, state.position, sizeof(motionBaseline));
      focusPending = false;
    } else {
      int moved = -1, distance = 1;
      for (int id = 0; id < sliders; ++id) {
        const int change = abs(int(state.position[id]) - motionBaseline[id]);
        if (change >= 2) motionBaseline[id] = state.position[id];
        if (change > distance) {
          moved = id;
          distance = change;
        }
      }
      if (moved >= 0) {
        lastActivity = now;
        activeSlider = moved;
        focusUntil = now + focusMs;
        focusPending = focusMs > 0;
        focusFromMotion = true;
      }
      if (configured && state.connected && state.feedback.focus != last.feedback.focus) {
        const int slider = (state.feedback.focus & 7) - 1;
        focusPending = slider >= 0 && slider < sliders && focusMs > 0;
        focusFromMotion = false;
        if (slider >= 0 && slider < sliders) {
          activeSlider = slider;
          focusUntil = now + focusMs;
        }
      }
    }
    focusPending = focusPending && focusMs > 0 && int32_t(focusUntil - now) > 0;
    const bool overlay = focusPending && view != detailView;
    if (overlay) view = detailView;

    const bool rotated = previousRotation != rotation;
    if (rotated) tft.setRotation(rotation);
    const uint32_t idleMs = uint32_t(state.style.idleSeconds) * 1000;
    const uint32_t elapsed = now - lastActivity;
    const uint32_t remaining = elapsed < idleMs ? (idleMs - elapsed + 999) / 1000 : 0;
    const bool idle = idleMs && !state.output[0] && !state.held && !focusPending && elapsed >= idleMs;
    if (idle && state.animation) {
      if (saverOpen) {
        saver.close();
        saverOpen = false;
      }
      if (previousView != saverView || last.animation != state.animation || styleChanged || rotated) {
        clearSaver(tft, state.style.background);
        frameIndex = 0;
        nextFrame = now;
      }
      if (int32_t(now - nextFrame) >= 0) {
        const uint32_t startUs = micros();
        const uint16_t delayMs = drawCustomFrame(tft, state, frameIndex);
        const uint32_t frameUs = micros() - startUs;
        if (delayMs && frameUs > maxSaverFrameUs.load(std::memory_order_relaxed)) {
          maxSaverFrameUs.store(frameUs, std::memory_order_relaxed);
        }
        nextFrame = now + delayMs;
      }
      last = state;
      previousView = saverView;
      previousRotation = rotation;
      saverStatus.store(0x030000, std::memory_order_relaxed);
      vTaskDelay(pdMS_TO_TICKS(10));
      continue;
    }
    if (idle) {
      if (!saverOpen) {
        saverOpen = saver.openFLASH(const_cast<uint8_t *>(meterGIF), sizeof(meterGIF), drawSaverLine);
        if (saverOpen) {
          clearSaver(tft, state.style.background);
          nextFrame = now;
        }
      }
      if (saverOpen) {
        if (int32_t(now - nextFrame) >= 0) {
          SaverFrame frame{tft, state.style};
          int delayMs = 0;
          const uint32_t startUs = micros();
          const int result = saver.playFrame(false, &delayMs, &frame);
          const uint32_t frameUs = micros() - startUs;
          if (result >= 0 && frameUs > maxSaverFrameUs.load(std::memory_order_relaxed)) {
            maxSaverFrameUs.store(frameUs, std::memory_order_relaxed);
          }
          if (result < 0) {
            saver.close();
            saverOpen = false;
            lastActivity = now;
          } else {
            nextFrame = now + max(delayMs, 50);
          }
        }
        last = state;
        previousView = saverView;
        saverStatus.store(saverOpen ? 0x030000 : (0x020000 | state.style.idleSeconds), std::memory_order_relaxed);
        previousRotation = rotation;
        vTaskDelay(pdMS_TO_TICKS(20));
        continue;
      }
      lastActivity = now;
    }
    if (saverOpen) {
      saver.close();
      saverOpen = false;
    }
    saverStatus.store(idleMs ? (0x020000 | (idle ? state.style.idleSeconds : remaining)) : 0, std::memory_order_relaxed);
    const bool redraw = rotated || styleChanged || previousView != view;
    if (redraw || newSession || outputChanged) {
      drawHeader(tft, state, pageTitle[view]);
    }
    if (view == mixerView) {
      for (int id = 0; id < sliders; ++id) {
        if (redraw || audioDisplayChanged(last, state, id)) drawMixerColumn(tft, state, id);
      }
    } else if (view == detailView) {
      const bool liveInput = focusPending && focusFromMotion;
      const bool redrawDetail = redraw || activeSlider != drawnSlider ||
                                strcmp(sliderLabel(last, activeSlider), sliderLabel(state, activeSlider)) != 0;
      if (redrawDetail || drawnLiveInput != liveInput || audioDisplayChanged(last, state, activeSlider) ||
          last.position[activeSlider] != state.position[activeSlider]) {
        drawDetail(tft, state, activeSlider, liveInput, redrawDetail);
      }
      drawnSlider = activeSlider;
      drawnLiveInput = liveInput;
    } else if (view == shortcutsView) {
      if (redraw || newSession || last.held != state.held ||
          memcmp(last.pages.shortcuts, state.pages.shortcuts, sizeof(state.pages.shortcuts)) != 0) {
        drawShortcuts(tft, state);
      }
    } else if (view == microphoneView) {
      if (redraw || newSession || last.pages.micPeak != state.pages.micPeak || last.pages.micMuted != state.pages.micMuted) {
        drawMicrophone(tft, state, redraw);
      }
    } else if (redraw || newSession || last.held != state.held) {
      drawStatus(tft, state);
    }
    last = state;
    previousView = view;
    previousRotation = rotation;
    vTaskDelay(pdMS_TO_TICKS(50));
  }
}
