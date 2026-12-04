#include <Arduino.h>
#include <Adafruit_GFX.h>
#include <Adafruit_ST7789.h>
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
  char label[sliders][11] = {};
};

struct DisplayState {
  Feedback feedback;
  uint8_t position[sliders] = {};
  uint8_t held = 0;
  bool connected = false;
};

uint32_t get32(const uint8_t *data) {
  return uint32_t(data[0]) | (uint32_t(data[1]) << 8) |
         (uint32_t(data[2]) << 16) | (uint32_t(data[3]) << 24);
}

void put32(uint8_t *data, uint32_t value) {
  for (int i = 0; i < 4; ++i) data[i] = value >> (8 * i);
}

USBHID hid;
QueueHandle_t feedbackQueue;
QueueHandle_t displayQueue;

class ControllerHID : public USBHIDDevice {
 public:
  uint16_t _onGetDescriptor(uint8_t *buffer) override {
    memcpy(buffer, descriptor, sizeof(descriptor));
    return sizeof(descriptor);
  }

  void _onOutput(uint8_t id, const uint8_t *data, uint16_t len) override {
    if (id != outputId || len != payloadSize || data[0] != protocolVersion) return;
    Feedback next;
    next.token = get32(data + 1);
    if (!next.token) return;
    next.received = millis();
    next.muteMask = data[10];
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
  bool changed = memcmp(packet + 19, sent + 19, 5) != 0 || get32(sent + 1) != feedback.token;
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

void runDisplay(void *) {
  Adafruit_ST7789 tft(&SPI, tftCs, tftDc, tftReset);
  SPI.begin(tftSck, -1, tftMosi, tftCs);
  tft.init(172, 320);
  tft.setSPISpeed(20000000);
  tft.setRotation(0);
  tft.fillScreen(ST77XX_BLACK);
  tft.setTextWrap(false);
  DisplayState last;
  bool first = true;
  for (;;) {
    DisplayState state;
    xQueueReceive(displayQueue, &state, portMAX_DELAY);
    if (first || last.connected != state.connected || last.held != state.held) {
      tft.fillRect(0, 0, 172, 45, ST77XX_BLACK);
      tft.setTextSize(2);
      tft.setTextColor(ST77XX_WHITE);
      tft.setCursor(8, 5);
      tft.print(state.connected ? "Connected" : "Waiting for PC");
      tft.setTextSize(1);
      tft.setCursor(8, 30);
      for (int i = 0; i < buttons; ++i) {
        tft.setTextColor((state.held & (1 << i)) ? ST77XX_GREEN : ST77XX_WHITE);
        tft.printf("B%d  ", i + 1);
      }
    }

    for (int i = 0; i < sliders; ++i) {
      bool muted = state.connected && (state.feedback.muteMask & (1 << i));
      bool lastMuted = last.connected && (last.feedback.muteMask & (1 << i));
      uint8_t volume = state.connected ? state.feedback.volume[i] : noAudio;
      uint8_t lastVolume = last.connected ? last.feedback.volume[i] : noAudio;
      const char *label = state.connected ? state.feedback.label[i] : "";
      const char *lastLabel = last.connected ? last.feedback.label[i] : "";
      if (!first && muted == lastMuted && volume == lastVolume &&
          state.position[i] == last.position[i] && strcmp(label, lastLabel) == 0) continue;

      int y = 48 + 54 * i;
      tft.fillRect(4, y, 164, 49, ST77XX_BLACK);
      tft.setTextColor(ST77XX_WHITE);
      tft.setTextSize(2);
      tft.setCursor(8, y + 2);
      if (*label) tft.printf("%d %s", i + 1, label);
      else tft.printf("Slider %d", i + 1);
      tft.setTextSize(1);
      tft.setCursor(8, y + 22);
      if (volume <= 100) tft.printf("Input %u%%   PC %u%%%s", state.position[i], volume, muted ? " MUTE" : "");
      else tft.printf("Input %u%%   PC --%s", state.position[i], muted ? " MUTE" : "");
      tft.drawRect(8, y + 36, 156, 6, ST77XX_WHITE);
      tft.fillRect(9, y + 37, state.position[i] * 154 / 100, 4, muted ? ST77XX_RED : ST77XX_CYAN);
    }
    last = state;
    first = false;
    vTaskDelay(pdMS_TO_TICKS(50));
  }
}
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
  if (displayQueue) xTaskCreate(runDisplay, "display", 4096, nullptr, 1, nullptr);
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
  for (int i = 0; i < sliders; ++i) position[i] = readSlider(sliderPins[i]);
  for (int i = 0; i < buttons; ++i) {
    button[i].scan(digitalRead(buttonPins[i]) == LOW, now, online);
    if (button[i].pressed) held |= 1 << i;
  }
  if (online) sendInput(now, held);

  DisplayState state;
  state.feedback = feedback;
  state.connected = online;
  state.held = held;
  for (int i = 0; i < sliders; ++i) state.position[i] = (position[i] + 5) / 10;
  if (displayQueue) xQueueOverwrite(displayQueue, &state);
  delay(5);
}
