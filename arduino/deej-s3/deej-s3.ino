#include <Arduino.h>
#include <atomic>
#include <Adafruit_GFX.h>
#include <Adafruit_ST7789.h>
#include <AnimatedGIF.h>
#include "saver_gif.h"
#include "custom_saver.h"
#include "slider_history.h"
#include <SPI.h>
#include <USB.h>
#include <USBHID.h>
#include <esp_mac.h>
#include <tusb.h>

#if ARDUINO_USB_MODE != 0 || ARDUINO_USB_CDC_ON_BOOT
#error "Use USB-OTG (TinyUSB) with USB CDC On Boot disabled."
#endif

namespace {
constexpr uint8_t sliderPins[] = {4, 5, 6, 7, 8};
constexpr uint8_t buttonPins[] = {15, 16, 17, 18};
constexpr int tftSck = 12, tftMosi = 11, tftCs = 10, tftDc = 13, tftReset = 14;
constexpr uint8_t sliders = 5, buttons = 4;
constexpr uint8_t inputId = 1, outputId = 2, protocolVersion = 1;
constexpr size_t payloadSize = 63;
constexpr uint8_t noAudio = 255;
constexpr uint32_t heartbeatMs = 250, hostTimeoutMs = 1500;

// Report IDs add one byte on the wire. See docs/esp32s3.md.
constexpr uint8_t descriptor[] = {
    0x06, 0x48, 0xff, 0x09, 0x44, 0xa1, 0x01,
    0x15, 0x00, 0x26, 0xff, 0x00, 0x75, 0x08, 0x95, payloadSize,
    0x85, inputId, 0x09, 0x45, 0x81, 0x02,
    0x85, outputId, 0x09, 0x46, 0x91, 0x02,
    0xc0,
};

struct Feedback {
  uint32_t token = 0;
  uint32_t received = 0;
  uint8_t volume[sliders] = {noAudio, noAudio, noAudio, noAudio, noAudio};
  uint8_t muteMask = 0;
  uint8_t displayFlags = 0;
  uint8_t focus = 0;
  char label[sliders][11] = {};
};

struct DisplayStyle {
  uint16_t accent = 0xfde0, background = 0x1083, text = 0xef5d, muted = 0xfacb;
  uint16_t idleSeconds = 0;
};

struct PanelOptions {
  bool invert = false;
  uint16_t low[sliders] = {}, high[sliders] = {1000,1000,1000,1000,1000};
  char output[27] = {};
};

struct StyleReport {
  uint32_t token;
  PanelOptions panel;
  DisplayStyle style;
};

constexpr uint8_t shortcutWidth = 12;
struct PageReport {
  uint32_t token = 0;
  uint8_t micPeak = noAudio;
  bool micMuted = false;
  char shortcuts[buttons][shortcutWidth + 1] = {};
};

struct DisplayState {
  uint32_t animation = 0;
  char output[27] = {};
  uint32_t scaleVersion = 0;
  DisplayStyle style;
  PageReport pages;
  Feedback feedback;
  uint8_t position[sliders] = {};
  uint8_t held = 0;
  bool connected = false;
};

uint32_t get32(const uint8_t *data) {
  return uint32_t(data[0]) | (uint32_t(data[1]) << 8) |
         (uint32_t(data[2]) << 16) | (uint32_t(data[3]) << 24);
}

uint16_t get16(const uint8_t *data) {
  return uint16_t(data[0]) | (uint16_t(data[1]) << 8);
}

void put32(uint8_t *data, uint32_t value) {
  for (int i = 0; i < 4; ++i) data[i] = value >> (8 * i);
}

USBHID hid;
QueueHandle_t feedbackQueue;
QueueHandle_t displayQueue;
bool displayStarted = false;
QueueHandle_t styleQueue;
QueueHandle_t pageQueue, saverQueue;
SemaphoreHandle_t saverLock;
SemaphoreHandle_t scanLock;
SliderHistory history[sliders];
// Accessed only under scanLock. Give the analog inputs time to settle
// after a burst of display traffic, including the first frame.
bool pixelsWritten = false;
uint32_t lastPixels = 0;
CustomSaver custom;
uint32_t saverToken = 0;
std::atomic<uint32_t> saverStatus{0};
std::atomic<uint32_t> maxSaverFrameUs{0}, minHeapBytes{0};

class ControllerHID : public USBHIDDevice {
 public:
  uint16_t _onGetDescriptor(uint8_t *buffer) override {
    memcpy(buffer, descriptor, sizeof(descriptor));
    return sizeof(descriptor);
  }

  void _onOutput(uint8_t id, const uint8_t *data, uint16_t len) override {
    if (id != outputId || len != payloadSize) return;
    if (data[0] == 4 && saverQueue && saverLock) {
      SaverChunk chunk{get32(data + 1), get32(data + 5), get16(data + 9), get16(data + 11), {}};
      memcpy(chunk.data, data + 13, chunkBytes);
      xQueueOverwrite(saverQueue, &chunk);
      return;
    }
    if (data[0] == 2 && styleQueue) {
      StyleReport next;
      next.token = get32(data + 1);
      next.style = {get16(data + 5), get16(data + 7), get16(data + 9), get16(data + 11),
                    get16(data + 13)};
      // The host counts the HID ID as byte 0. Here data starts at byte 1.
      if (data[15] == 1) {
        next.panel.invert = data[16] == 1;
        for (int i = 0; i < sliders; ++i) {
          const int low = get16(data + 17 + 4*i);
          const int high = get16(data + 19 + 4*i);
          if (high > 1000 || high - low < 100) return;
          next.panel.low[i] = low;
          next.panel.high[i] = high;
        }
        for (int i = 0; i < 26 && data[37+i]; ++i) {
          const uint8_t ch = data[37+i];
          next.panel.output[i] = ch >= 32 && ch <= 126 ? char(ch) : '?';
        }
      }
      if (next.token && next.style.idleSeconds <= 600) xQueueOverwrite(styleQueue, &next);
      return;
    }
    if (data[0] == 3 && pageQueue) {
      PageReport next;
      next.token = get32(data + 1);
      next.micPeak = data[5] <= 100 ? data[5] : noAudio;
      next.micMuted = (data[6] & 1) != 0;
      for (int i = 0; i < buttons; ++i) {
        for (int j = 0; j < shortcutWidth; ++j) {
          const uint8_t ch = data[7 + i * shortcutWidth + j];
          if (!ch) break;
          next.shortcuts[i][j] = ch >= 32 && ch <= 126 ? char(ch) : '?';
        }
      }
      if (next.token) xQueueOverwrite(pageQueue, &next);
      return;
    }
    if (data[0] != protocolVersion) return;
    Feedback next;
    next.token = get32(data + 1);
    if (!next.token) return;
    next.received = millis();
    next.muteMask = data[10];
    next.displayFlags = data[61];
    next.focus = data[62];
    for (int i = 0; i < sliders; ++i) {
      next.volume[i] = data[5 + i];
      for (int j = 0; j < 10; ++j) {
        uint8_t ch = data[11 + i * 10 + j];
        if (ch == 0) break;
        next.label[i][j] = ch >= 32 && ch <= 126 ? char(ch) : '?';
      }
    }
    xQueueOverwrite(feedbackQueue, &next);
  }
} controller;

struct Button {
  bool sample = false;
  bool pressed = false;
  uint32_t since = 0;
  uint8_t count = 0;

  void scan(bool down, uint32_t now, bool online) {
    if (sample != down) {
      sample = down;
      since = now;
    }
    if (sample != pressed && now - since >= 20) {
      pressed = sample;
      if (pressed && online) ++count;
    }
  }
};

Button button[buttons];
uint16_t position[sliders] = {};
Feedback feedback;
DisplayStyle displayStyle;
PanelOptions panelOptions;
uint32_t panelToken = 0, scaleVersion = 0;
PageReport pageData;
uint32_t sequence = 0, lastSent = 0;
uint8_t sent[payloadSize] = {};

uint16_t readSlider(uint8_t pin) {
  // Median of three readings rejects isolated spikes without a long moving average.
  int a = analogRead(pin), b = analogRead(pin), c = analogRead(pin);
  int raw = a + b + c - min(a, min(b, c)) - max(a, max(b, c));
  // Small endpoint margins ensure the fader reaches 0 and 100%.
  return (constrain(raw, 24, 4071) - 24) * 1000 / (4071 - 24);
}

void sendInput(uint32_t now, uint8_t held) {
  uint8_t packet[payloadSize] = {protocolVersion};
  put32(packet + 1, feedback.token);
  put32(packet + 5, sequence);
  for (int i = 0; i < sliders; ++i) {
    packet[9 + i * 2] = position[i];
    packet[10 + i * 2] = position[i] >> 8;
  }
  for (int i = 0; i < buttons; ++i) packet[19 + i] = button[i].count;
  packet[23] = held;
  // Windows includes the report ID, so this is report[25] in s3.go.
  // Bit 4 explicitly signals startup failure. Older firmware leaves it clear.
  packet[24] = displayStarted ? (1 | 2 | 4 | ((saverQueue && saverLock) ? 8 : 0)) : 16;
  const uint32_t timer = saverStatus.load(std::memory_order_relaxed);
  packet[25] = timer;
  packet[26] = timer >> 8;
  packet[27] = timer >> 16;
  put32(packet + 28, maxSaverFrameUs.load(std::memory_order_relaxed));
  put32(packet + 32, minHeapBytes.load(std::memory_order_relaxed));
  put32(packet + 36, custom.id);
  packet[40] = custom.received;
  packet[41] = custom.received >> 8;
  bool changed = memcmp(packet + 19, sent + 19, 5) != 0 || get32(sent + 1) != feedback.token ||
                 memcmp(packet + 36, sent + 36, 6) != 0;
  for (int i = 0; i < sliders; ++i) {
    int previous = sent[9 + i * 2] | (sent[10 + i * 2] << 8);
    changed |= abs(previous - int(position[i])) >= 3 ||
               ((position[i] == 0 || position[i] == 1000) && previous != position[i]);
  }
  if ((changed || now - lastSent >= heartbeatMs) && hid.ready() &&
      hid.SendReport(inputId, packet, sizeof(packet), 2)) {
    memcpy(sent, packet, sizeof(sent));
    ++sequence;
    lastSent = now;
  }
}

#include "deej_display.h"
}  // namespace

void setup() {
  analogReadResolution(12);
  for (uint8_t pin : sliderPins) analogSetPinAttenuation(pin, ADC_11db);
  for (int i = 0; i < buttons; ++i) {
    pinMode(buttonPins[i], INPUT_PULLUP);
    button[i].sample = button[i].pressed = digitalRead(buttonPins[i]) == LOW;
  }
  feedbackQueue = xQueueCreate(1, sizeof(Feedback));
  displayQueue = xQueueCreate(1, sizeof(DisplayState));
  styleQueue = xQueueCreate(1, sizeof(StyleReport));
  pageQueue = xQueueCreate(1, sizeof(PageReport));
  saverQueue = xQueueCreate(1, sizeof(SaverChunk));
  saverLock = xSemaphoreCreateMutex();
  scanLock = xSemaphoreCreateMutex();
  // Keep HID input working even when the screen cannot start.
  displayStarted = displayQueue && scanLock && styleQueue && pageQueue &&
      xTaskCreate(runDisplay, "display", 4096, nullptr, 1, nullptr) == pdPASS;
  if (!feedbackQueue) return;

  uint8_t mac[6];
  if (esp_efuse_mac_get_default(mac) != ESP_OK) return;
  char deviceSerial[18];
  snprintf(deviceSerial, sizeof(deviceSerial), "DEEJ-%02X%02X%02X%02X%02X%02X",
           mac[0], mac[1], mac[2], mac[3], mac[4], mac[5]);
  USB.productName("Deej S3");
  USB.serialNumber(deviceSerial);
  USBHID::addDevice(&controller, sizeof(descriptor));
  hid.begin();
  USB.begin();
}

void loop() {
  if (feedbackQueue) xQueueReceive(feedbackQueue, &feedback, 0);
  uint32_t now = millis();
  bool online = feedback.token && now - feedback.received < hostTimeoutMs && tud_mounted() && !tud_suspended();
  uint8_t held = 0;
  if (!scanLock || xSemaphoreTake(scanLock, pdMS_TO_TICKS(3)) == pdTRUE) {
    if (pixelsWritten) {
      delayMicroseconds(150);
      pixelsWritten = false;
    }
    const bool protect = (saverStatus.load(std::memory_order_relaxed) & 0x010000) ||
                         (lastPixels && millis() - lastPixels < 150);
    for (int i = 0; i < sliders; ++i) {
      position[i] = history[i].accept(readSlider(sliderPins[i]), protect);
    }
    if (scanLock) xSemaphoreGive(scanLock);
  }
  for (int i = 0; i < buttons; ++i) {
    button[i].scan(digitalRead(buttonPins[i]) == LOW, now, online);
    if (button[i].pressed) held |= 1 << i;
  }
  // One bounded chunk per scan. A missing acknowledgement is retried by the host.
  if (online && saverQueue && saverLock && xSemaphoreTake(saverLock, 0) == pdTRUE) {
    if (saverToken != feedback.token) {
      saverToken = feedback.token;
      custom.clear();
    }
    SaverChunk chunk;
    if (xQueueReceive(saverQueue, &chunk, 0) && chunk.token == saverToken) custom.append(chunk);
    xSemaphoreGive(saverLock);
  }
  if (online) sendInput(now, held);
  StyleReport nextStyle;
  if (styleQueue && xQueueReceive(styleQueue, &nextStyle, 0) && online && nextStyle.token == feedback.token) {
    displayStyle = nextStyle.style;
    if (panelOptions.invert != nextStyle.panel.invert ||
        memcmp(panelOptions.low, nextStyle.panel.low, sizeof(panelOptions.low)) ||
        memcmp(panelOptions.high, nextStyle.panel.high, sizeof(panelOptions.high))) ++scaleVersion;
    panelOptions = nextStyle.panel;
    panelToken = nextStyle.token;
  }

  DisplayState state;
  state.feedback = feedback;
  state.animation = custom.active();
  state.style = displayStyle;
  state.scaleVersion = scaleVersion;
  PageReport nextPage;
  if (pageQueue && xQueueReceive(pageQueue, &nextPage, 0) && online && nextPage.token == feedback.token) {
    pageData = nextPage;
  }
  if (online && pageData.token == feedback.token) state.pages = pageData;
  state.connected = online;
  state.held = held;
  if (online && panelToken == feedback.token) {
    memcpy(state.output, panelOptions.output, sizeof(state.output));
  }
  for (int i = 0; i < sliders; ++i) {
    const int span = panelOptions.high[i] - panelOptions.low[i];
    int delta = constrain(int(position[i]) - panelOptions.low[i], 0, span);
    if (panelOptions.invert) delta = span - delta;
    state.position[i] = (delta * 100 + span / 2) / span;
  }
  if (displayStarted) xQueueOverwrite(displayQueue, &state);
  delay(5);
}
