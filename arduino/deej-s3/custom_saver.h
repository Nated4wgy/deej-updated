#pragma once

// One buffer, written by loop() and copied one frame at a time by the
// display task. No flash writes and no GIF parser in the USB callback.
constexpr size_t frameBytes = 1714, maxFrames = 36, chunkBytes = 50;
struct SaverChunk {
  uint32_t token, id;
  uint16_t length, offset;
  uint8_t data[chunkBytes];
};

struct CustomSaver {
  uint8_t bytes[maxFrames * frameBytes];
  uint32_t id = 0, crc = 0;
  uint16_t received = 0, length = 0;

  void clear() {
    id = crc = received = length = 0;
  }

  uint32_t active() const {
    return received == length ? id : 0;
  }

  void append(const SaverChunk &chunk) {
    if (chunk.offset == 0 && chunk.id == 0 && chunk.length == 0) {
      clear();
      return;
    }
    if (!chunk.id || !chunk.length || chunk.length > sizeof(bytes) ||
        chunk.length % frameBytes || chunk.offset >= chunk.length) return;
    if (!chunk.offset) {
      clear();
      id = chunk.id;
      length = chunk.length;
    }
    if (chunk.id != id || chunk.length != length || chunk.offset != received) return;
    // Incremental IEEE CRC-32, matching crc32.ChecksumIEEE on Windows.
    uint32_t c = ~crc;
    for (size_t i = 0; i < chunkBytes && received < length; ++i) {
      bytes[received++] = chunk.data[i];
      c ^= chunk.data[i];
      for (int bit = 0; bit < 8; ++bit) c = (c >> 1) ^ ((c & 1) ? 0xedb88320u : 0u);
    }
    crc = ~c;
    if (received == length && crc != id) clear();
  }
};
