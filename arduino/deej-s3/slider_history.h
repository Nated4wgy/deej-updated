#pragma once
#include <stdint.h>

// A median across scans rejects short glitches that survive the three
// back-to-back conversions on one pin. Raw history follows real movement
// even during normal operation, so the first GIF frame has a baseline.
struct SliderHistory {
  uint16_t older = 0, previous = 0;
  bool ready = false;

  uint16_t accept(uint16_t sample, bool protect) {
    uint16_t result = sample;
    if (protect && ready) {
      const uint16_t low = older < previous ? older : previous;
      const uint16_t high = older > previous ? older : previous;
      result = sample < low ? low : (sample > high ? high : sample);
    }
    older = ready ? previous : sample;
    previous = sample;
    ready = true;
    return result;
  }
};
