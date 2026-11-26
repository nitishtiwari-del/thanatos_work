// Colors and the ANSI codes they turn into.

import { colorParseError } from './errors.js';

export const BIT_DEPTH_24 = '24-bit';
export const BIT_DEPTH_8 = '8-bit';

export const FOREGROUND = 'foreground';
export const BACKGROUND = 'background';

const ANSI_3BIT = new Map([
  ['ansi:black', 30],
  ['ansi:red', 31],
  ['ansi:green', 32],
  ['ansi:yellow', 33],
  ['ansi:blue', 34],
  ['ansi:magenta', 35],
  ['ansi:cyan', 36],
  ['ansi:white', 37],
  ['ansi:bright_black', 90],
  ['ansi:bright_red', 91],
  ['ansi:bright_green', 92],
  ['ansi:bright_yellow', 93],
  ['ansi:bright_blue', 94],
  ['ansi:bright_magenta', 95],
  ['ansi:bright_cyan', 96],
  ['ansi:bright_white', 97],
]);

export function rgb(r, g, b) {
  return { r, g, b, ansi: null };
}

export function ansi3bit(code) {
  return { r: 0, g: 0, b: 0, ansi: code };
}

function hexDigit(byte) {
  if (byte >= 0x30 && byte <= 0x39) {
    return byte - 0x30;
  }
  if (byte >= 0x61 && byte <= 0x66) {
    return byte - 0x61 + 10;
  }
  if (byte >= 0x41 && byte <= 0x46) {
    return byte - 0x41 + 10;
  }
  return null;
}

// `u8::from_str_radix(.., 16)`, which accepts a single leading '+'.
function hexByte(bytes) {
  if (bytes.length === 0) {
    return null;
  }
  let start = 0;
  if (bytes[0] === 0x2b) {
    if (bytes.length === 1) {
      return null;
    }
    start = 1;
  }
  let value = 0;
  for (let i = start; i < bytes.length; i += 1) {
    const digit = hexDigit(bytes[i]);
    if (digit === null) {
      return null;
    }
    value = value * 16 + digit;
    if (value > 255) {
      return null;
    }
  }
  return value;
}

// The body of `Color::from_hex_str`, answering `null` where that returns an error.  The Rust
// version measures and slices the string in bytes; bytes that are not hexadecimal digits simply
// fail to parse here, which also covers the slices the Rust version panicked on.
function hexColor(text) {
  const bytes = Buffer.from(text, 'utf8');
  if (bytes.length === 6) {
    const r = hexByte(bytes.subarray(0, 2));
    const g = hexByte(bytes.subarray(2, 4));
    const b = hexByte(bytes.subarray(4, 6));
    return r === null || g === null || b === null ? null : rgb(r, g, b);
  }
  if (bytes.length === 3) {
    const r = hexByte(bytes.subarray(0, 1));
    const g = hexByte(bytes.subarray(1, 2));
    const b = hexByte(bytes.subarray(2, 3));
    if (r === null || g === null || b === null) {
      return null;
    }
    return rgb((r << 4) + r, (g << 4) + g, (b << 4) + b);
  }
  return null;
}

export function fromHexString(text) {
  const color = hexColor(text);
  if (color === null) {
    throw colorParseError(text);
  }
  return color;
}

// `impl FromStr for Color`: a hexadecimal string, or one of the ANSI color names.
export function tryParseColor(text) {
  const color = hexColor(text);
  if (color !== null) {
    return color;
  }
  const code = ANSI_3BIT.get(text);
  return code === undefined ? null : ansi3bit(code);
}

export function parseColor(text) {
  const color = tryParseColor(text);
  if (color === null) {
    throw colorParseError(text);
  }
  return color;
}

const CUBE_LEVELS = [0, 95, 135, 175, 215, 255];
const RED_THRESHOLDS = [38, 115, 155, 196, 235];
const GREEN_THRESHOLDS = [36, 116, 154, 195, 235];
const BLUE_THRESHOLDS = [35, 115, 155, 195, 235];

const GREYS = buildGreys();
// Luminances at which the lighter of two equally distant greys wins.
const LIGHTER_GREY_LUMINANCES = new Set([123, 143, 153, 163, 183, 193, 203, 223, 233]);

function buildGreys() {
  const greys = [];
  const cubeGreyIndices = [16, 59, 102, 145, 188, 231];
  for (let i = 0; i < cubeGreyIndices.length; i += 1) {
    greys.push({ index: cubeGreyIndices[i], level: CUBE_LEVELS[i] });
  }
  for (let i = 0; i < 24; i += 1) {
    greys.push({ index: 232 + i, level: 8 + 10 * i });
  }
  greys.sort((left, right) => left.level - right.level || left.index - right.index);
  return greys;
}

function levelIndex(value, thresholds) {
  let count = 0;
  for (const threshold of thresholds) {
    if (value >= threshold) {
      count += 1;
    }
  }
  return count;
}

function luminance(r, g, b) {
  return Math.floor((3567664 * r + 11998547 * g + 1211005 * b + 2 ** 23) / 2 ** 24);
}

function nearestGrey(y) {
  let best = GREYS[0];
  let bestDistance = Math.abs(GREYS[0].level - y);
  const preferLighter = LIGHTER_GREY_LUMINANCES.has(y);
  for (const grey of GREYS.slice(1)) {
    const distance = Math.abs(grey.level - y);
    if (distance < bestDistance || (distance === bestDistance && preferLighter)) {
      best = grey;
      bestDistance = distance;
    }
  }
  return best;
}

function colorDistance(color, candidate) {
  const dr = color[0] - candidate[0];
  const dg = color[1] - candidate[1];
  const db = color[2] - candidate[2];
  return (
    (1024 + color[0] + candidate[0]) * dr * dr +
    2048 * dg * dg +
    (1534 - color[0] - candidate[0]) * db * db
  );
}

// The rule of `ansi_colours::ansi256_from_rgb`.
export function ansi256FromRgb(r, g, b) {
  const kr = levelIndex(r, RED_THRESHOLDS);
  const kg = levelIndex(g, GREEN_THRESHOLDS);
  const kb = levelIndex(b, BLUE_THRESHOLDS);
  const cubeIndex = 16 + 36 * kr + 6 * kg + kb;
  const cubeColor = [CUBE_LEVELS[kr], CUBE_LEVELS[kg], CUBE_LEVELS[kb]];

  const grey = nearestGrey(luminance(r, g, b));
  const greyColor = [grey.level, grey.level, grey.level];

  const color = [r, g, b];
  return colorDistance(color, cubeColor) < colorDistance(color, greyColor) ? cubeIndex : grey.index;
}

export function colorStyle(color, colorType, colorMode) {
  if (color.ansi !== null) {
    return String(color.ansi + (colorType === BACKGROUND ? 10 : 0));
  }
  const code = colorType === BACKGROUND ? '48' : '38';
  if (colorMode === BIT_DEPTH_8) {
    return `${code};5;${ansi256FromRgb(color.r, color.g, color.b)}`;
  }
  return `${code};2;${color.r};${color.g};${color.b}`;
}
