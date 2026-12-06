// Included after DisplayState and the display queue are declared.
constexpr uint8_t displayConfigured = 0x80;
constexpr uint8_t mixerView = 0, detailView = 1, statusView = 2;
constexpr uint16_t background = 0x1083, track = 0x2946;
constexpr uint16_t textColor = 0xef5d, dimText = 0xa514;
constexpr uint16_t amber = 0xfde0, red = 0xfacb, green = 0x6e97;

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
  tft.fillRect(0, 0, 320, 24, track);
  tft.setTextSize(1);
  tft.setTextColor(textColor);
  tft.setCursor(8, 9);
  tft.print(title);
  tft.fillCircle(232, 12, 2, state.connected ? green : amber);
  tft.setCursor(240, 9);
  tft.print(state.connected ? "Connected" : "Waiting for PC");
}

void drawMixerColumn(Adafruit_ST7789 &tft, const DisplayState &state, int id) {
  const int x = id * 64;
  const uint8_t level = shownLevel(state, id);
  const bool isMuted = muted(state, id);
  tft.fillRect(x, 24, 64, 148, background);
  if (id) tft.drawFastVLine(x, 30, 134, track);
  tft.setTextSize(1);
  tft.setCursor(x + 3, 34);
  tft.setTextColor(textColor);
  drawLabel(tft, state, id);
  tft.setTextSize(2);
  tft.setCursor(x + 8, 51);
  tft.printf("%u%%", level);
  constexpr int meterTop = 76, meterHeight = 70;
  const int fill = level * meterHeight / 100;
  tft.fillRect(x + 10, meterTop, 44, meterHeight, track);
  if (fill) tft.fillRect(x + 10, meterTop + meterHeight - fill, 44, fill, isMuted ? red : amber);
  tft.setTextSize(1);
  tft.setCursor(x + 10, 155);
  tft.setTextColor(isMuted ? red : dimText);
  tft.print(isMuted ? "MUTE" : (hasAudioLevel(state, id) ? "VOL" : "INPUT"));
}

void drawDetail(Adafruit_ST7789 &tft, const DisplayState &state, int id, bool liveInput, bool redraw) {
  const bool isMuted = muted(state, id);
  const bool showInput = liveInput || !hasAudioLevel(state, id);
  const uint8_t level = showInput ? state.position[id] : shownLevel(state, id);
  if (redraw) {
    tft.fillRect(0, 24, 320, 148, background);
    tft.setTextSize(2);
    tft.setCursor(12, 37);
    tft.setTextColor(textColor);
    drawLabel(tft, state, id);
  }
  char percent[5];
  snprintf(percent, sizeof(percent), "%u%%", unsigned(level));
  tft.setTextSize(5);
  tft.setTextColor(textColor, background);
  tft.setCursor(12, 66);
  tft.printf("%-4s", percent);
  tft.setTextSize(2);
  tft.setCursor(177, 83);
  tft.setTextColor(isMuted ? red : dimText, background);
  tft.printf("%-11s", isMuted ? (showInput ? "Muted input" : "Muted") : (showInput ? "Input" : "Volume"));
  const int fill = level * 296 / 100;
  if (fill) tft.fillRect(12, 116, fill, 14, isMuted ? red : amber);
  if (fill < 296) tft.fillRect(12 + fill, 116, 296 - fill, 14, track);
  tft.setTextSize(1);
  tft.setTextColor(dimText, background);
  tft.setCursor(12, 148);
  tft.printf("Slider %u of %u   Position %3u%%", id + 1, sliders, state.position[id]);
}

void drawStatus(Adafruit_ST7789 &tft, const DisplayState &state) {
  tft.fillRect(0, 24, 320, 148, background);
  tft.setTextSize(2);
  tft.setTextColor(textColor);
  tft.setCursor(12, 40);
  tft.print("Deej S3 USB");
  tft.setTextSize(1);
  tft.setCursor(12, 66);
  tft.print(state.connected ? "Windows mixer online" : "Waiting for the Windows mixer");
  for (int id = 0; id < buttons; ++id) {
    const int x = 12 + id * 75;
    const bool down = (state.held & (1 << id)) != 0;
    tft.fillRect(x, 98, 66, 45, down ? amber : track);
    tft.setTextSize(2);
    tft.setTextColor(down ? background : dimText);
    tft.setCursor(x + 20, 112);
    tft.printf("B%d", id + 1);
  }
  tft.setTextSize(1);
  tft.setTextColor(dimText);
  tft.setCursor(12, 155);
  tft.print("Held buttons");
}

bool audioDisplayChanged(const DisplayState &a, const DisplayState &b, int id) {
  return shownLevel(a, id) != shownLevel(b, id) ||
         hasAudioLevel(a, id) != hasAudioLevel(b, id) ||
         muted(a, id) != muted(b, id) ||
         strcmp(sliderLabel(a, id), sliderLabel(b, id)) != 0;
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
  uint32_t focusUntil = 0;
  bool focusPending = false, focusFromMotion = false, drawnLiveInput = false;
  for (;;) {
    DisplayState state;
    xQueueReceive(displayQueue, &state, portMAX_DELAY);
    const uint32_t now = millis();
    const uint8_t flags = state.feedback.displayFlags;
    const bool configured = flags & displayConfigured;
    const uint8_t rotation = configured && (flags & 4) ? 3 : 1;
    uint8_t view = configured ? flags & 3 : mixerView;
    if (view > statusView) view = mixerView;
    const uint32_t focusMs = (configured ? ((flags >> 3) & 7) : 2) * 1000;
    const bool newSession = state.connected != last.connected ||
                            state.feedback.token != last.feedback.token;
    if (previousView == 255 || newSession) {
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
    const bool redraw = rotated || previousView != view;
    if (redraw || newSession) {
      drawHeader(tft, state, view == mixerView ? "MIXER" : view == detailView ? "SLIDER" : "STATUS");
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
    } else if (redraw || newSession || last.held != state.held) {
      drawStatus(tft, state);
    }
    last = state;
    previousView = view;
    previousRotation = rotation;
    vTaskDelay(pdMS_TO_TICKS(50));
  }
}
