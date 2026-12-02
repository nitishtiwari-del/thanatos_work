'use strict';

// A trimmed chalk-shaped palette. Each modifier and colour carries its opening
// SGR parameter and the weight the rank command orders by. The object literal
// order is the first-seen order compose and rank preserve.
const STYLES = {
  reset: { open: 0, weight: 0 },
  bold: { open: 1, weight: 3 },
  dim: { open: 2, weight: 1 },
  italic: { open: 3, weight: 1 },
  underline: { open: 4, weight: 2 },
  inverse: { open: 7, weight: 2 },
  black: { open: 30, weight: 5 },
  red: { open: 31, weight: 5 },
  green: { open: 32, weight: 5 },
  yellow: { open: 33, weight: 5 },
  blue: { open: 34, weight: 5 },
  magenta: { open: 35, weight: 5 },
  cyan: { open: 36, weight: 5 },
  white: { open: 37, weight: 5 },
};

const ANSI_BACKGROUND_OFFSET = 10;
const PALETTE_SIZE = 7;

// rgbToAnsi256 follows chalk's conversion, including its use of Math.round.
// This path takes only non-negative inputs, so it is the plain happy-path
// converter rather than the asymmetry carrier.
function rgbToAnsi256(red, green, blue) {
  if (red === green && green === blue) {
    if (red < 8) {
      return 16;
    }
    if (red > 248) {
      return 231;
    }
    return Math.round(((red - 8) / 247) * 24) + 232;
  }
  return 16
    + (36 * Math.round((red / 255) * 5))
    + (6 * Math.round((green / 255) * 5))
    + Math.round((blue / 255) * 5);
}

// adjust scales a signed brightness delta and rounds it with Math.round, which
// rounds a tie toward +Infinity: adjust(103) is 0, adjust(53) is -1, adjust(3)
// is -2. Go's math.Round rounds a tie away from zero, so the same inputs give
// -1, -2 and -3 unless the port reproduces round-half-up on the true value.
function adjust(value) {
  return Math.round((value - 128) / 50);
}

// paletteSlot folds a raw code into the seven basic slots. The intermediate is
// coerced with `| 0`, which JavaScript evaluates as a signed 32-bit wrap, so a
// large code wraps negative before the modulus. Seven does not divide 2^32, so
// the wrap is observable where a 64-bit port never sees it.
function paletteSlot(code) {
  const scaled = (code * 3) | 0;
  let slot = scaled % PALETTE_SIZE;
  if (slot < 0) {
    slot += PALETTE_SIZE;
  }
  return slot;
}

module.exports = {
  STYLES,
  ANSI_BACKGROUND_OFFSET,
  PALETTE_SIZE,
  rgbToAnsi256,
  adjust,
  paletteSlot,
};
