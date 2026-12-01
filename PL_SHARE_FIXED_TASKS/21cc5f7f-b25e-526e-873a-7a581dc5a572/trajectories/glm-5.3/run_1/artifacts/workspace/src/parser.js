// Color string parsing, ported from the original `pastel` library
// (`src/parser.rs`), which uses the `nom` parser combinator library.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.
import { trim } from './helper.js';

import { Color } from './color.js';
import { NAMED_COLORS } from './named.js';

/**
 * The result of a parser: the remaining input and the parsed value, or null to
 * signal failure (the `nom` `IResult` type).
 *
 * @template T
 * @typedef {[string, T] | null} ParseResult
 */

/**
 * Parse zero or more spaces (nom's `space0`).
 *
 * @param {string} input
 * @returns {ParseResult<string>}
 */
function space0(input) {
  const match = /^[ ]*/.exec(input);
  return [input.slice(match[0].length), match[0]];
}

/**
 * Parse one or more spaces (nom's `space1`).
 *
 * @param {string} input
 * @returns {ParseResult<string>}
 */
function space1(input) {
  const match = /^[ ]+/.exec(input);
  if (match === null) {
    return null;
  }
  return [input.slice(match[0].length), match[0]];
}

/**
 * Parse a single expected character (nom's `char`).
 *
 * @param {string} input
 * @param {string} c
 * @returns {ParseResult<string>}
 */
function character(input, c) {
  if (input.startsWith(c)) {
    return [input.slice(c.length), c];
  }
  return null;
}

/**
 * Match a literal, case-insensitively (nom's `tag_no_case`).
 *
 * @param {string} input
 * @param {string} tag
 * @returns {ParseResult<string>}
 */
function tagNoCase(input, tag) {
  if (input.slice(0, tag.length).toLowerCase() === tag.toLowerCase()) {
    return [input.slice(tag.length), input.slice(0, tag.length)];
  }
  return null;
}

/**
 * Match a case-sensitive literal (nom's `tag`).
 *
 * @param {string} input
 * @param {string} tag
 * @returns {ParseResult<string>}
 */
function tag(input, tagValue) {
  if (input.startsWith(tagValue)) {
    return [input.slice(tagValue.length), tagValue];
  }
  return null;
}

/**
 * Parse one or more ASCII letters (nom's `alpha1`).
 *
 * @param {string} input
 * @returns {ParseResult<string>}
 */
function alpha1(input) {
  const match = /^[a-zA-Z]+/.exec(input);
  if (match === null) {
    return null;
  }
  return [input.slice(match[0].length), match[0]];
}

/**
 * Parse one or more ASCII hex digits (nom's `hex_digit1`).
 *
 * @param {string} input
 * @returns {ParseResult<string>}
 */
function hexDigit1(input) {
  const match = /^[0-9a-fA-F]+/.exec(input);
  if (match === null) {
    return null;
  }
  return [input.slice(match[0].length), match[0]];
}

/**
 * The special values that nom's `double` recognizes in addition to the decimal
 * number grammar: `inf` and `nan`, in any case, but only without a sign.
 */
const DOUBLE_SPECIAL = /^(?:[iI][nN][fF]|[nN][aA][nN])/;

/**
 * A decimal number as recognized by nom's `double`: an optional sign, then
 * digits with an optional fraction and exponent.
 */
const DOUBLE_NUMBER = /^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?/;

/**
 * Parse a floating point number, like nom's `number::complete::double`: a
 * decimal number with an optional sign, or one of the special values `inf` and
 * `nan` (in any case, without a sign).
 *
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function double(input) {
  const special = DOUBLE_SPECIAL.exec(input);
  if (special !== null) {
    const text = special[0];
    const value = text.toLowerCase() === 'nan' ? Number.NaN : Number.POSITIVE_INFINITY;
    return [input.slice(text.length), value];
  }

  const match = DOUBLE_NUMBER.exec(input);
  if (match === null) {
    return null;
  }
  const text = match[0];
  const value = Number.parseFloat(text);
  if (Number.isNaN(value)) {
    return null;
  }
  return [input.slice(text.length), value];
}

/**
 * Parse a comma with optional surrounding spaces (nom's `comma_separated`).
 *
 * @param {string} input
 * @returns {ParseResult<string>}
 */
function commaSeparated(input) {
  let rest = space0(input);
  rest = character(rest[0], ',');
  if (rest === null) {
    return null;
  }
  return space0(rest[0]);
}

/**
 * Parse a separator between numbers: either a comma or one or more spaces.
 *
 * @param {string} input
 * @returns {ParseResult<string>}
 */
function parseSeparator(input) {
  const comma = commaSeparated(input);
  if (comma !== null) {
    return comma;
  }
  return space1(input);
}

/**
 * Parse a percentage value, divided by 100.
 *
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parsePercentage(input) {
  const value = double(input);
  if (value === null) {
    return null;
  }
  const percent = character(value[0], '%');
  if (percent === null) {
    return null;
  }
  return [percent[0], value[1] / 100.0];
}

/**
 * Parse an angle in degrees, radians, gradians or turns.
 *
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parseAngle(input) {
  let parsed = parseTurns(input);
  if (parsed !== null) {
    return parsed;
  }
  parsed = parseGrads(input);
  if (parsed !== null) {
    return parsed;
  }
  parsed = parseRads(input);
  if (parsed !== null) {
    return parsed;
  }
  return parseDegrees(input);
}

/**
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parseDegrees(input) {
  const value = double(input);
  if (value === null) {
    return null;
  }
  for (const unit of ['°', 'deg', '']) {
    const matched = tag(value[0], unit);
    if (matched !== null) {
      return [matched[0], value[1]];
    }
  }
  return null;
}

/**
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parseRads(input) {
  const value = double(input);
  if (value === null) {
    return null;
  }
  const matched = tag(value[0], 'rad');
  if (matched === null) {
    return null;
  }
  return [matched[0], value[1] * (180.0 / Math.PI)];
}

/**
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parseGrads(input) {
  const value = double(input);
  if (value === null) {
    return null;
  }
  const matched = tag(value[0], 'grad');
  if (matched === null) {
    return null;
  }
  return [matched[0], value[1] * (360.0 / 400.0)];
}

/**
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parseTurns(input) {
  const value = double(input);
  if (value === null) {
    return null;
  }
  const matched = tag(value[0], 'turn');
  if (matched === null) {
    return null;
  }
  return [matched[0], value[1] * 360.0];
}

/**
 * Parse an optional alpha channel, separated like the other components.
 *
 * @param {string} input
 * @returns {ParseResult<number>}
 */
function parseAlpha(input) {
  const rest = space0(input);
  if (rest === null) {
    return null;
  }
  const separator = parseSeparator(rest[0]);
  if (separator === null) {
    return [input, 1.0];
  }
  const value = parsePercentage(separator[0]);
  if (value !== null) {
    return value;
  }
  const plain = double(separator[0]);
  if (plain !== null) {
    return plain;
  }
  return [input, 1.0];
}

/**
 * @param {string} hexChars
 * @returns {number}
 */
function hexToU8(hexChars) {
  return Number.parseInt(hexChars, 16);
}

/**
 * Parse a hexadecimal color string (`#RGB`, `#RRGGBB`, `#RGBA`, `#RRGGBBAA`).
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseHex(input) {
  let rest = input;
  if (rest.startsWith('#')) {
    rest = rest.slice(1);
  }
  const hex = hexDigit1(rest);
  if (hex === null) {
    return null;
  }
  const hexChars = hex[1];
  const after = hex[0];

  switch (hexChars.length) {
    // RRGGBB
    case 6: {
      const r = hexToU8(hexChars.slice(0, 2));
      const g = hexToU8(hexChars.slice(2, 4));
      const b = hexToU8(hexChars.slice(4, 6));
      return [after, Color.fromRgb(r, g, b)];
    }
    // RGB
    case 3: {
      const r = hexToU8(hexChars.slice(0, 1));
      const g = hexToU8(hexChars.slice(1, 2));
      const b = hexToU8(hexChars.slice(2, 3));
      return [after, Color.fromRgb(r * 16 + r, g * 16 + g, b * 16 + b)];
    }
    // RRGGBBAA
    case 8: {
      const r = hexToU8(hexChars.slice(0, 2));
      const g = hexToU8(hexChars.slice(2, 4));
      const b = hexToU8(hexChars.slice(4, 6));
      const a = hexToU8(hexChars.slice(6, 8)) / 255.0;
      return [after, Color.fromRgba(r, g, b, a)];
    }
    // RGBA
    case 4: {
      const r = hexToU8(hexChars.slice(0, 1));
      const g = hexToU8(hexChars.slice(1, 2));
      const b = hexToU8(hexChars.slice(2, 3));
      const a = hexToU8(hexChars.slice(3, 4));
      return [
        after,
        Color.fromRgba(r * 16 + r, g * 16 + g, b * 16 + b, (a * 16 + a) / 255.0),
      ];
    }
    default:
      return null;
  }
}

/**
 * Parse an `rgb()`/`rgba()` function with numeric components.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseNumericRgb(input) {
  let rest = input;
  let isPrefixed = false;
  const rgbTag = tagStartsWith(rest, 'rgb(');
  const rgbaTag = tagStartsWith(rest, 'rgba(');
  if (rgbaTag !== null) {
    rest = rgbaTag;
    isPrefixed = true;
  } else if (rgbTag !== null) {
    rest = rgbTag;
    isPrefixed = true;
  }

  const spaced = space0(rest);
  if (spaced === null) {
    return null;
  }
  rest = spaced[0];

  const r = double(rest);
  if (r === null) {
    return null;
  }
  const sepR = parseSeparator(r[0]);
  if (sepR === null) {
    return null;
  }
  const g = double(sepR[0]);
  if (g === null) {
    return null;
  }
  const sepG = parseSeparator(g[0]);
  if (sepG === null) {
    return null;
  }
  const b = double(sepG[0]);
  if (b === null) {
    return null;
  }
  const alpha = parseAlpha(b[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  if (isPrefixed) {
    const close = character(rest, ')');
    if (close === null) {
      return null;
    }
    rest = close[0];
  }

  return [rest, Color.fromRgbaFloat(r[1] / 255.0, g[1] / 255.0, b[1] / 255.0, alpha[1])];
}

/**
 * Case-sensitive prefix check for the two rgb prefixes.
 *
 * @param {string} input
 * @param {string} prefix
 * @returns {string|null}
 */
function tagStartsWith(input, prefix) {
  if (input.startsWith(prefix)) {
    return input.slice(prefix.length);
  }
  return null;
}

function tagNoCaseStartsWith(input, prefix) {
  if (input.slice(0, prefix.length).toLowerCase() === prefix.toLowerCase()) {
    return input.slice(prefix.length);
  }
  return null;
}

/**
 * Match a case-insensitive tag if possible, otherwise return the input itself,
 * like the original's `opt(tag_no_case(..))`.
 *
 * @param {string} input
 * @param {string} prefix
 * @returns {string}
 */
function optTagNoCase(input, prefix) {
  const rest = tagNoCaseStartsWith(input, prefix);
  return rest === null ? input : rest;
}

/**
 * Parse an `rgb()`/`rgba()` function with percentage components.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parsePercentageRgb(input) {
  let rest = input;
  let isPrefixed = false;
  const rgbaTag = tagStartsWith(rest, 'rgba(');
  const rgbTag = tagStartsWith(rest, 'rgb(');
  if (rgbaTag !== null) {
    rest = rgbaTag;
    isPrefixed = true;
  } else if (rgbTag !== null) {
    rest = rgbTag;
    isPrefixed = true;
  }

  const spaced = space0(rest);
  if (spaced === null) {
    return null;
  }
  rest = spaced[0];

  const r = parsePercentage(rest);
  if (r === null) {
    return null;
  }
  const sepR = parseSeparator(r[0]);
  if (sepR === null) {
    return null;
  }
  const g = parsePercentage(sepR[0]);
  if (g === null) {
    return null;
  }
  const sepG = parseSeparator(g[0]);
  if (sepG === null) {
    return null;
  }
  const b = parsePercentage(sepG[0]);
  if (b === null) {
    return null;
  }
  const alpha = parseAlpha(b[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  if (isPrefixed) {
    const close = character(rest, ')');
    if (close === null) {
      return null;
    }
    rest = close[0];
  }

  return [rest, Color.fromRgbaFloat(r[1], g[1], b[1], alpha[1])];
}

/**
 * Parse an `hsl()`/`hsla()` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseHsl(input) {
  let rest = tagStartsWith(input, 'hsla(');
  if (rest === null) {
    rest = tagStartsWith(input, 'hsl(');
  }
  if (rest === null) {
    return null;
  }

  rest = space0(rest)[0];

  const h = parseAngle(rest);
  if (h === null) {
    return null;
  }
  const sepH = parseSeparator(h[0]);
  if (sepH === null) {
    return null;
  }
  const s = parsePercentage(sepH[0]);
  if (s === null) {
    return null;
  }
  const sepS = parseSeparator(s[0]);
  if (sepS === null) {
    return null;
  }
  const l = parsePercentage(sepS[0]);
  if (l === null) {
    return null;
  }
  const alpha = parseAlpha(l[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromHsla(h[1], s[1], l[1], alpha[1])];
}

/**
 * Parse an `hsv()`/`hsva()` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseHsv(input) {
  let rest = tagStartsWith(input, 'hsva(');
  if (rest === null) {
    rest = tagStartsWith(input, 'hsv(');
  }
  if (rest === null) {
    return null;
  }

  rest = space0(rest)[0];

  const h = parseAngle(rest);
  if (h === null) {
    return null;
  }
  const sepH = parseSeparator(h[0]);
  if (sepH === null) {
    return null;
  }
  const s = parsePercentage(sepH[0]);
  if (s === null) {
    return null;
  }
  const sepS = parseSeparator(s[0]);
  if (sepS === null) {
    return null;
  }
  const v = parsePercentage(sepS[0]);
  if (v === null) {
    return null;
  }
  const alpha = parseAlpha(v[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromHsva(h[1], s[1], v[1], alpha[1])];
}

/**
 * Parse a `gray(…)` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseGray(input) {
  let rest = tagStartsWith(input, 'gray(');
  if (rest === null) {
    return null;
  }
  rest = space0(rest)[0];

  // The lightness has to be at least zero, which excludes NaN.
  let value = parsePercentage(rest);
  if (value === null || !(value[1] >= 0.0)) {
    value = null;
  }
  if (value === null) {
    value = double(rest);
    if (value === null || !(value[1] >= 0.0)) {
      return null;
    }
  }

  rest = space0(value[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromRgbFloat(value[1], value[1], value[1])];
}

/**
 * Parse a `lab()`/`cielab()` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseLab(input) {
  let rest = input;
  if (tagNoCaseStartsWith(rest, 'cie') !== null) {
    rest = tagNoCaseStartsWith(rest, 'cie');
  }
  rest = tagNoCaseStartsWith(rest, 'lab(');
  if (rest === null) {
    return null;
  }

  rest = space0(rest)[0];

  const l = double(rest);
  if (l === null) {
    return null;
  }
  const sepL = parseSeparator(l[0]);
  if (sepL === null) {
    return null;
  }
  const a = double(sepL[0]);
  if (a === null) {
    return null;
  }
  const sepA = parseSeparator(a[0]);
  if (sepA === null) {
    return null;
  }
  const b = double(sepA[0]);
  if (b === null) {
    return null;
  }
  const alpha = parseAlpha(b[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromLab(l[1], a[1], b[1], alpha[1])];
}

/**
 * Parse an `oklab()` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseOkLab(input) {
  let rest = tagNoCaseStartsWith(input, 'oklab(');
  if (rest === null) {
    return null;
  }

  rest = space0(rest)[0];

  const l = double(rest);
  if (l === null) {
    return null;
  }
  const sepL = parseSeparator(l[0]);
  if (sepL === null) {
    return null;
  }
  const a = double(sepL[0]);
  if (a === null) {
    return null;
  }
  const sepA = parseSeparator(a[0]);
  if (sepA === null) {
    return null;
  }
  const b = double(sepA[0]);
  if (b === null) {
    return null;
  }
  const alpha = parseAlpha(b[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromOkLab(l[1], a[1], b[1], alpha[1])];
}

/**
 * Parse an `lch()`/`cielch()` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseLch(input) {
  let rest = optTagNoCase(input, 'cie');
  rest = tagNoCaseStartsWith(rest, 'lch(');
  if (rest === null) {
    return null;
  }

  rest = space0(rest)[0];

  const l = double(rest);
  if (l === null) {
    return null;
  }
  const sepL = parseSeparator(l[0]);
  if (sepL === null) {
    return null;
  }
  const c = double(sepL[0]);
  if (c === null) {
    return null;
  }
  const sepC = parseSeparator(c[0]);
  if (sepC === null) {
    return null;
  }
  const h = parseAngle(sepC[0]);
  if (h === null) {
    return null;
  }
  const alpha = parseAlpha(h[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromLch(l[1], c[1], h[1], alpha[1])];
}

/**
 * Parse an `oklch()` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseOkLch(input) {
  let rest = tagNoCaseStartsWith(input, 'oklch(');
  if (rest === null) {
    return null;
  }

  rest = space0(rest)[0];

  const l = double(rest);
  if (l === null) {
    return null;
  }
  const sepL = parseSeparator(l[0]);
  if (sepL === null) {
    return null;
  }
  const c = double(sepL[0]);
  if (c === null) {
    return null;
  }
  const sepC = parseSeparator(c[0]);
  if (sepC === null) {
    return null;
  }
  const h = parseAngle(sepC[0]);
  if (h === null) {
    return null;
  }
  const alpha = parseAlpha(h[0]);
  if (alpha === null) {
    return null;
  }
  rest = space0(alpha[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  return [close[0], Color.fromOkLch(l[1], c[1], h[1], alpha[1])];
}

/**
 * Parse an `ansi_8bit(…)` function.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseAnsi8bit(input) {
  let rest = tagNoCaseStartsWith(input, 'ansi_8bit(');
  if (rest === null) {
    return null;
  }
  rest = space0(rest)[0];

  const code = double(rest);
  if (code === null) {
    return null;
  }
  rest = space0(code[0])[0];
  const close = character(rest, ')');
  if (close === null) {
    return null;
  }

  // `code as i64` saturates for non-finite values
  const codeValue = Number.isFinite(code[1]) ? Math.trunc(code[1]) : code[1] > 0 ? 2 ** 63 - 1 : -(2 ** 63);
  if (codeValue < 0 || codeValue > 255) {
    return null;
  }

  return [close[0], Color.fromAnsi8bit(codeValue)];
}

/**
 * Parse a color by its name.
 *
 * @param {string} input
 * @returns {ParseResult<Color>}
 */
function parseNamed(input) {
  const name = alpha1(input);
  if (name === null) {
    return null;
  }
  const lower = name[1].toLowerCase();
  const named = NAMED_COLORS.find((nc) => nc.name === lower);
  if (named === undefined) {
    return null;
  }
  return [name[0], named.color];
}

/**
 * The parse alternatives in the same order as the original.
 *
 * @type {(input: string) => ParseResult<Color>[]}
 */
const ALL_PARSERS = [
  parseHex,
  parseNumericRgb,
  parsePercentageRgb,
  parseHsl,
  parseHsv,
  parseGray,
  parseLab,
  parseOkLab,
  parseLch,
  parseOkLch,
  parseAnsi8bit,
  parseNamed,
];

/**
 * Parse a color string, returning null if it does not describe a color. All
 * input has to be consumed by the parser (nom's `all_consuming`).
 *
 * @param {string} input
 * @returns {Color | null}
 */
export function parseColor(input) {
  const trimmed = trim(input);
  for (const parser of ALL_PARSERS) {
    const result = parser(trimmed);
    if (result === null) {
      continue;
    }
    if (result[0] === '') {
      return result[1];
    }
  }
  return null;
}
