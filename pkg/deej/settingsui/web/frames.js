// Matches SaverFrameSize in saver.go. Two delay bytes, 16 RGB565 colours, packed pixels.
export const gifFrameSize = 2 + 16 * 2 + (80 * 42) / 2;
const $ = (id) => document.getElementById(id);
export function drawGIFFrame(gifData, gifFrame, display) {
  if (!gifData) return;
  const preview = $('gif-preview');
  preview.classList.toggle('flipped', display.flip);
  preview.style.backgroundColor = display.theme.background;
  const context = $('gif-canvas').getContext('2d');
  const pixels = context.createImageData(80, 42);
  const base = gifFrame * gifFrameSize;
  for (let i = 0; i < 80 * 42; i++) {
    const pair = gifData.getUint8(base + 34 + (i >> 1));
    const index = i & 1 ? pair & 15 : pair >> 4;
    if (!index) continue;
    const rgb = gifData.getUint16(base + 2 + index * 2, true);
    pixels.data.set(
      [((rgb >> 11) * 255) / 31, (((rgb >> 5) & 63) * 255) / 63, ((rgb & 31) * 255) / 31, 255],
      i * 4,
    );
  }
  context.putImageData(pixels, 0, 0);
}
