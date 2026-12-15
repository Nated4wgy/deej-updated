#include <initializer_list>
#include "../arduino/deej-s3/slider_history.h"
#include <cassert>
#include <cstdio>

int main() {
  // Firefox, Game and Wallpaper. Include excursions past the ordinary
  // 3-point volume threshold and a one-scan drop all the way to zero.
  for (uint16_t base : {uint16_t(64), uint16_t(27), uint16_t(0)}) {
    SliderHistory h;
    assert(h.accept(base, false) == base);
    for (uint16_t glitch : {uint16_t(0), uint16_t(10), uint16_t(15), uint16_t(34),
                            uint16_t(76), uint16_t(1000)}) {
      assert(h.accept(glitch, true) == base);
      assert(h.accept(base, true) == base);
      assert(h.accept(base, true) == base);
    }
    assert(h.accept(800, true) == base);
    assert(h.accept(900, true) == 800);
    assert(h.accept(1000, true) == 900);
    assert(h.accept(1000, true) == 1000);
    assert(h.accept(0, true) == 1000);
    assert(h.accept(0, true) == 0);
    assert(h.accept(730, false) == 730);
    assert(h.accept(0, false) == 0);
  }
  SliderHistory fresh;
  assert(fresh.accept(712, true) == 712);
  std::puts("PASS: isolated spikes, wake, full travel, endpoint snap, normal bypass and startup");
}
