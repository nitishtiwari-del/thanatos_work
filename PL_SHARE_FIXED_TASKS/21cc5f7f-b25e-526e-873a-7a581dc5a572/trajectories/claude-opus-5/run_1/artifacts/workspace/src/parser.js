// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The color string parser.
 *
 * The original is written with the `nom` parser combinator library. The
 * combinators below mirror the ones it uses closely enough to keep the quirks
 * of the original grammar, in particular:
 *
 * - `nom`'s `double` also accepts `nan`, `inf` and `infinity` (case
 *   insensitively) but only recognises a sign in front of ordinary numbers.
 * - the exponent of a float is parsed with `cut`, so `1e` turns a recoverable
 *   error into a failure that aborts the whole alternation.
 */

import { fromAnsi8Bit } from './ansi.js';
import { Color } from './index.js';
import { NAMED_COLORS } from './named.js';
import { asI64, parseFloatStrict } from './number.js';

/** Thrown for `nom`'s `Err::Failure`, which aborts every enclosing `alt`. */
class ParseFailure extends Error {}

/**
 * @typedef {{pos: number, value: any}} Success
 * @typedef {Success|null} ParseResult
 */

/**
 * @param {number} pos
 * @param {any} [value]
 * @returns {Success}
 */
function ok(pos, value) {
  return { pos, value };
}

/**
 * @param {string} ch
 * @returns {boolean}
 */
function isSpaceChar(ch) {
  return ch === ' ' || ch === '\t';
}

/**
 * @param {string} ch
 * @returns {boolean}
 */
function isDigit(ch) {
  return ch >= '0' && ch <= '9';
}

/**
 * @param {string} ch
 * @returns {boolean}
 */
function isHexDigit(ch) {
  return isDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F');
}

/**
 * @param {string} ch
 * @returns {boolean}
 */
function isAlphaChar(ch) {
  return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z');
}

/**
 * `nom::character::complete::space0`
 *
 * @param {string} input
 * @param {number} pos
 * @returns {Success}
 */
function space0(input, pos) {
  let i = pos;
  while (i < input.length && isSpaceChar(input[i])) {
    i += 1;
  }
  return ok(i);
}

/**
 * `nom::character::complete::space1`
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function space1(input, pos) {
  const next = space0(input, pos);
  return next.pos === pos ? null : next;
}

/**
 * `nom::character::complete::char`
 *
 * @param {string} input
 * @param {number} pos
 * @param {string} ch
 * @returns {ParseResult}
 */
function char_(input, pos, ch) {
  return input[pos] === ch ? ok(pos + 1, ch) : null;
}

/**
 * `nom::bytes::complete::tag`
 *
 * @param {string} input
 * @param {number} pos
 * @param {string} text
 * @returns {ParseResult}
 */
function tag(input, pos, text) {
  return input.startsWith(text, pos) ? ok(pos + text.length, text) : null;
}

/**
 * `nom::bytes::complete::tag_no_case`, which compares ASCII case insensitively.
 *
 * @param {string} input
 * @param {number} pos
 * @param {string} text
 * @returns {ParseResult}
 */
function tagNoCase(input, pos, text) {
  const slice = input.slice(pos, pos + text.length);
  if (slice.length !== text.length) {
    return null;
  }
  return slice.toLowerCase() === text.toLowerCase() ? ok(pos + text.length, slice) : null;
}

/**
 * Match one or more characters accepted by `predicate`.
 *
 * @param {string} input
 * @param {number} pos
 * @param {(ch: string) => boolean} predicate
 * @returns {ParseResult}
 */
function takeWhile1(input, pos, predicate) {
  let i = pos;
  while (i < input.length && predicate(input[i])) {
    i += 1;
  }
  return i === pos ? null : ok(i, input.slice(pos, i));
}

/**
 * `nom::number::complete::recognize_float`, including the `cut` on the
 * exponent's digits.
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function recognizeFloat(input, pos) {
  let i = pos;
  if (input[i] === '+' || input[i] === '-') {
    i += 1;
  }
  if (isDigit(input[i])) {
    i = takeWhile1(input, i, isDigit).pos;
    if (input[i] === '.') {
      i += 1;
      const digits = takeWhile1(input, i, isDigit);
      if (digits !== null) {
        i = digits.pos;
      }
    }
  } else if (input[i] === '.') {
    const digits = takeWhile1(input, i + 1, isDigit);
    if (digits === null) {
      return null;
    }
    i = digits.pos;
  } else {
    return null;
  }
  if (input[i] === 'e' || input[i] === 'E') {
    let j = i + 1;
    if (input[j] === '+' || input[j] === '-') {
      j += 1;
    }
    const digits = takeWhile1(input, j, isDigit);
    if (digits === null) {
      throw new ParseFailure('expected exponent digits');
    }
    i = digits.pos;
  }
  return ok(i, input.slice(pos, i));
}

/**
 * `nom::number::complete::double`
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function double(input, pos) {
  // `inf` is tried before `infinity`, so `infinity` only ever contributes its
  // first three characters and leaves the rest of the input unconsumed.
  const recognized =
    recognizeFloat(input, pos) ??
    tagNoCase(input, pos, 'nan') ??
    tagNoCase(input, pos, 'inf') ??
    tagNoCase(input, pos, 'infinity');
  if (recognized === null) {
    return null;
  }
  const value = parseFloatStrict(recognized.value);
  return value === null ? null : ok(recognized.pos, value);
}

/**
 * A comma surrounded by optional spaces.
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function commaSeparated(input, pos) {
  let i = space0(input, pos).pos;
  const comma = char_(input, i, ',');
  if (comma === null) {
    return null;
  }
  i = comma.pos;
  return space0(input, i);
}

/**
 * Either a comma or at least one space.
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseSeparator(input, pos) {
  return commaSeparated(input, pos) ?? space1(input, pos);
}

/**
 * A number followed by a percent sign, scaled to the range [0, 1].
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parsePercentage(input, pos) {
  const percent = double(input, pos);
  if (percent === null) {
    return null;
  }
  const sign = char_(input, percent.pos, '%');
  return sign === null ? null : ok(sign.pos, percent.value / 100);
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseDegrees(input, pos) {
  const degrees = double(input, pos);
  if (degrees === null) {
    return null;
  }
  const suffix =
    tag(input, degrees.pos, '°') ?? tag(input, degrees.pos, 'deg') ?? ok(degrees.pos, '');
  return ok(suffix.pos, degrees.value);
}

/**
 * @param {string} input
 * @param {number} pos
 * @param {string} unit
 * @param {number} factor
 * @returns {ParseResult}
 */
function parseScaledAngle(input, pos, unit, factor) {
  const value = double(input, pos);
  if (value === null) {
    return null;
  }
  const suffix = tag(input, value.pos, unit);
  return suffix === null ? null : ok(suffix.pos, value.value * factor);
}

/**
 * An angle in turns, gradians, radians or degrees.
 *
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseAngle(input, pos) {
  return (
    parseScaledAngle(input, pos, 'turn', 360) ??
    parseScaledAngle(input, pos, 'grad', 360 / 400) ??
    parseScaledAngle(input, pos, 'rad', 180 / Math.PI) ??
    parseDegrees(input, pos)
  );
}

/**
 * An optional alpha component, defaulting to 1.0.
 *
 * @param {string} input
 * @param {number} pos
 * @returns {Success}
 */
function parseAlpha(input, pos) {
  const separator = parseSeparator(input, pos);
  if (separator !== null) {
    const alpha = parsePercentage(input, separator.pos) ?? double(input, separator.pos);
    if (alpha !== null) {
      return alpha;
    }
  }
  return ok(pos, 1.0);
}

/**
 * @param {string} text
 * @returns {number}
 */
function hexToU8(text) {
  return Number.parseInt(text, 16);
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseHex(input, pos) {
  let i = pos;
  const hash = char_(input, i, '#');
  if (hash !== null) {
    i = hash.pos;
  }
  const digits = takeWhile1(input, i, isHexDigit);
  if (digits === null) {
    return null;
  }
  const chars = digits.value;
  switch (chars.length) {
    case 6:
      return ok(
        digits.pos,
        Color.fromRGB(
          hexToU8(chars.slice(0, 2)),
          hexToU8(chars.slice(2, 4)),
          hexToU8(chars.slice(4, 6)),
        ),
      );
    case 3: {
      const r = hexToU8(chars[0]);
      const g = hexToU8(chars[1]);
      const b = hexToU8(chars[2]);
      return ok(digits.pos, Color.fromRGB(r * 16 + r, g * 16 + g, b * 16 + b));
    }
    case 8:
      return ok(
        digits.pos,
        Color.fromRGBA(
          hexToU8(chars.slice(0, 2)),
          hexToU8(chars.slice(2, 4)),
          hexToU8(chars.slice(4, 6)),
          hexToU8(chars.slice(6, 8)) / 255,
        ),
      );
    case 4: {
      const r = hexToU8(chars[0]);
      const g = hexToU8(chars[1]);
      const b = hexToU8(chars[2]);
      const a = hexToU8(chars[3]);
      return ok(
        digits.pos,
        Color.fromRGBA(r * 16 + r, g * 16 + g, b * 16 + b, (a * 16 + a) / 255),
      );
    }
    default:
      return null;
  }
}

/**
 * Parse three components separated by commas or spaces, optionally wrapped in
 * `rgb(`…`)` or `rgba(`…`)`.
 *
 * @param {string} input
 * @param {number} pos
 * @param {(input: string, pos: number) => ParseResult} component
 * @returns {ParseResult} the three components and the alpha value
 */
function parseRgbLike(input, pos, component) {
  let i = pos;
  const prefix = tag(input, i, 'rgb(') ?? tag(input, i, 'rgba(');
  const isPrefixed = prefix !== null;
  if (isPrefixed) {
    i = prefix.pos;
  }
  i = space0(input, i).pos;
  const r = component(input, i);
  if (r === null) {
    return null;
  }
  const sep1 = parseSeparator(input, r.pos);
  if (sep1 === null) {
    return null;
  }
  const g = component(input, sep1.pos);
  if (g === null) {
    return null;
  }
  const sep2 = parseSeparator(input, g.pos);
  if (sep2 === null) {
    return null;
  }
  const b = component(input, sep2.pos);
  if (b === null) {
    return null;
  }
  const alpha = parseAlpha(input, b.pos);
  i = space0(input, alpha.pos).pos;
  if (isPrefixed) {
    const close = char_(input, i, ')');
    if (close === null) {
      return null;
    }
    i = close.pos;
  }
  return ok(i, [r.value, g.value, b.value, alpha.value]);
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseNumericRgb(input, pos) {
  const parsed = parseRgbLike(input, pos, double);
  if (parsed === null) {
    return null;
  }
  const [r, g, b, alpha] = parsed.value;
  return ok(parsed.pos, Color.fromRGBAFloat(r / 255, g / 255, b / 255, alpha));
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parsePercentageRgb(input, pos) {
  const parsed = parseRgbLike(input, pos, parsePercentage);
  if (parsed === null) {
    return null;
  }
  const [r, g, b, alpha] = parsed.value;
  return ok(parsed.pos, Color.fromRGBAFloat(r, g, b, alpha));
}

/**
 * Parse a function with an angle, two percentages and an optional alpha value.
 *
 * @param {string} input
 * @param {number} pos
 * @param {string[]} prefixes
 * @param {(h: number, s: number, l: number, alpha: number) => Color} build
 * @returns {ParseResult}
 */
function parseAnglePercentPercent(input, pos, prefixes, build) {
  let i = pos;
  let prefix = null;
  for (const candidate of prefixes) {
    prefix = tag(input, i, candidate);
    if (prefix !== null) {
      break;
    }
  }
  if (prefix === null) {
    return null;
  }
  i = space0(input, prefix.pos).pos;
  const h = parseAngle(input, i);
  if (h === null) {
    return null;
  }
  const sep1 = parseSeparator(input, h.pos);
  if (sep1 === null) {
    return null;
  }
  const s = parsePercentage(input, sep1.pos);
  if (s === null) {
    return null;
  }
  const sep2 = parseSeparator(input, s.pos);
  if (sep2 === null) {
    return null;
  }
  const l = parsePercentage(input, sep2.pos);
  if (l === null) {
    return null;
  }
  const alpha = parseAlpha(input, l.pos);
  i = space0(input, alpha.pos).pos;
  const close = char_(input, i, ')');
  if (close === null) {
    return null;
  }
  return ok(close.pos, build(h.value, s.value, l.value, alpha.value));
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseHsl(input, pos) {
  return parseAnglePercentPercent(input, pos, ['hsl(', 'hsla('], Color.fromHSLA);
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseHsv(input, pos) {
  return parseAnglePercentPercent(input, pos, ['hsv(', 'hsva('], Color.fromHSVA);
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseGray(input, pos) {
  let i = pos;
  const prefix = tag(input, i, 'gray(');
  if (prefix === null) {
    return null;
  }
  i = space0(input, prefix.pos).pos;
  const value = parsePercentage(input, i) ?? double(input, i);
  if (value === null || !(value.value >= 0)) {
    return null;
  }
  i = space0(input, value.pos).pos;
  const close = char_(input, i, ')');
  if (close === null) {
    return null;
  }
  return ok(close.pos, Color.fromRGBFloat(value.value, value.value, value.value));
}

/**
 * Parse a function with three plain numbers and an optional alpha value, where
 * the third component may be an angle.
 *
 * @param {string} input
 * @param {number} pos
 * @param {{cie: boolean, name: string, angle: boolean}} options
 * @param {(a: number, b: number, c: number, alpha: number) => Color} build
 * @returns {ParseResult}
 */
function parseThreeComponents(input, pos, options, build) {
  let i = pos;
  if (options.cie) {
    const cie = tagNoCase(input, i, 'cie');
    if (cie !== null) {
      i = cie.pos;
    }
  }
  const prefix = tagNoCase(input, i, options.name);
  if (prefix === null) {
    return null;
  }
  i = space0(input, prefix.pos).pos;
  const first = double(input, i);
  if (first === null) {
    return null;
  }
  const sep1 = parseSeparator(input, first.pos);
  if (sep1 === null) {
    return null;
  }
  const second = double(input, sep1.pos);
  if (second === null) {
    return null;
  }
  const sep2 = parseSeparator(input, second.pos);
  if (sep2 === null) {
    return null;
  }
  const third = options.angle ? parseAngle(input, sep2.pos) : double(input, sep2.pos);
  if (third === null) {
    return null;
  }
  const alpha = parseAlpha(input, third.pos);
  i = space0(input, alpha.pos).pos;
  const close = char_(input, i, ')');
  if (close === null) {
    return null;
  }
  return ok(close.pos, build(first.value, second.value, third.value, alpha.value));
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseLab(input, pos) {
  return parseThreeComponents(
    input,
    pos,
    { cie: true, name: 'lab(', angle: false },
    Color.fromLab,
  );
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseOkLab(input, pos) {
  return parseThreeComponents(
    input,
    pos,
    { cie: false, name: 'oklab(', angle: false },
    Color.fromOkLab,
  );
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseLch(input, pos) {
  return parseThreeComponents(input, pos, { cie: true, name: 'lch(', angle: true }, Color.fromLCh);
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseOkLch(input, pos) {
  return parseThreeComponents(
    input,
    pos,
    { cie: false, name: 'oklch(', angle: true },
    Color.fromOkLCh,
  );
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseAnsi8Bit(input, pos) {
  let i = pos;
  const prefix = tagNoCase(input, i, 'ansi_8bit(');
  if (prefix === null) {
    return null;
  }
  i = space0(input, prefix.pos).pos;
  const value = double(input, i);
  if (value === null) {
    return null;
  }
  i = space0(input, value.pos).pos;
  const close = char_(input, i, ')');
  if (close === null) {
    return null;
  }

  const code = asI64(value.value);
  if (code < 0 || code > 255) {
    return null;
  }

  return ok(close.pos, fromAnsi8Bit(code));
}

/**
 * @param {string} input
 * @param {number} pos
 * @returns {ParseResult}
 */
function parseNamed(input, pos) {
  const letters = takeWhile1(input, pos, isAlphaChar);
  if (letters === null || letters.pos !== input.length) {
    return null;
  }
  const name = letters.value.toLowerCase();
  const found = NAMED_COLORS.find((namedColor) => namedColor.name === name);
  return found === undefined ? null : ok(letters.pos, found.color.clone());
}

const COLOR_PARSERS = [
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
  parseAnsi8Bit,
  parseNamed,
];

/** The characters Rust's `str::trim` considers whitespace. */
const RUST_WHITESPACE =
  /^[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+|[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+$/g;

/**
 * Trim a string the way Rust's `str::trim` does, which uses the Unicode
 * `White_Space` property.
 *
 * @param {string} text
 * @returns {string}
 */
export function rustTrim(text) {
  return text.replace(RUST_WHITESPACE, '');
}

/**
 * Parse a color string in any of the notations pastel understands.
 *
 * @param {string} input
 * @returns {Color|null} the parsed color, or `null` when nothing matched
 */
export function parseColor(input) {
  const trimmed = rustTrim(input);
  try {
    for (const parser of COLOR_PARSERS) {
      const result = parser(trimmed, 0);
      if (result !== null && result.pos === trimmed.length) {
        return result.value;
      }
    }
  } catch (error) {
    if (error instanceof ParseFailure) {
      return null;
    }
    throw error;
  }
  return null;
}
