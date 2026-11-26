// Colors and their ANSI representation (`src/color.rs` of the original).

import { VividErrors } from './errors.js';
import { ansi256FromRgb } from './ansi256.js';

export const ColorMode = {
  BitDepth24: 'BitDepth24',
  BitDepth8: 'BitDepth8',
};

export const ColorType = {
  Foreground: 'Foreground',
  Background: 'Background',
};

const ANSI_3BIT = {
  'ansi:black': 30,
  'ansi:red': 31,
  'ansi:green': 32,
  'ansi:yellow': 33,
  'ansi:blue': 34,
  'ansi:magenta': 35,
  'ansi:cyan': 36,
  'ansi:white': 37,
  'ansi:bright_black': 90,
  'ansi:bright_red': 91,
  'ansi:bright_green': 92,
  'ansi:bright_yellow': 93,
  'ansi:bright_blue': 94,
  'ansi:bright_magenta': 95,
  'ansi:bright_cyan': 96,
  'ansi:bright_white': 97,
};

export const rgb = (r, g, b) => ({ kind: 'Rgb', r, g, b });
const ansi3Bit = (code) => ({ kind: 'Ansi3Bit', code });

const typeCode = (colorType) => (colorType === ColorType.Background ? '48' : '38');
const backgroundAddition = (colorType) => (colorType === ColorType.Background ? 10 : 0);

/**
 * `u8::from_str_radix(.., 16)` of the Rust standard library, applied to a byte
 * slice of the color string. Bytes outside ASCII can never be digits.
 */
function parseHexByte(bytes, start, end) {
  let text = '';
  for (let i = start; i < end; i += 1) {
    const byte = bytes[i];
    if (byte >= 0x80) return null;
    text += String.fromCharCode(byte);
  }
  const digits = text.startsWith('+') ? text.slice(1) : text;
  if (digits.length === 0 || !/^[0-9a-fA-F]+$/.test(digits)) return null;
  const value = Number.parseInt(digits, 16);
  return value > 255 ? null : value;
}

function hexStrToColor(hexString) {
  const bytes = Buffer.from(hexString, 'utf8');
  if (bytes.length === 6) {
    const r = parseHexByte(bytes, 0, 2);
    const g = parseHexByte(bytes, 2, 4);
    const b = parseHexByte(bytes, 4, 6);
    if (r === null || g === null || b === null) return null;
    return rgb(r, g, b);
  }
  if (bytes.length === 3) {
    const r = parseHexByte(bytes, 0, 1);
    const g = parseHexByte(bytes, 1, 2);
    const b = parseHexByte(bytes, 2, 3);
    if (r === null || g === null || b === null) return null;
    return rgb((r << 4) + r, (g << 4) + g, (b << 4) + b);
  }
  return null;
}

/** `Color::from_hex_str()`: `rrggbb` and `rgb` hexadecimal colors. */
export function fromHexStr(hexString) {
  const color = hexStrToColor(hexString);
  if (color === null) throw VividErrors.colorParse(hexString);
  return color;
}

/** `<Color as FromStr>::from_str()` as an option: a hexadecimal color or an `ansi:` name. */
export function tryParseColor(text) {
  const color = hexStrToColor(text);
  if (color !== null) return color;
  return Object.hasOwn(ANSI_3BIT, text) ? ansi3Bit(ANSI_3BIT[text]) : null;
}

/** `<Color as FromStr>::from_str()`: a hexadecimal color or an `ansi:` name. */
export function parseColor(text) {
  const color = tryParseColor(text);
  if (color === null) throw VividErrors.colorParse(text);
  return color;
}

/** The ANSI style code of a color, for the given usage and color depth. */
export function getColorStyle(color, colorType, colorMode) {
  if (color.kind === 'Rgb') {
    if (colorMode === ColorMode.BitDepth8) {
      return `${typeCode(colorType)};5;${ansi256FromRgb(color.r, color.g, color.b)}`;
    }
    return `${typeCode(colorType)};2;${color.r};${color.g};${color.b}`;
  }
  return `${color.code + backgroundAddition(colorType)}`;
}
