// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { ciede2000 } from './delta-e.js';
import { Color } from './index.js';
import { asI32 } from './number.js';

/** The terminal color modes pastel can emit. */
export const Mode = Object.freeze({
  Ansi8Bit: 'Ansi8Bit',
  TrueColor: 'TrueColor',
});

/** Raised when `PASTEL_COLOR_MODE` holds a value that is not understood. */
export class UnknownColorModeError extends Error {
  /**
   * @param {string} mode
   */
  constructor(mode) {
    super(`Unknown color mode: ${mode}`);
    this.name = 'UnknownColorModeError';
    /** @type {string} */
    this.mode = mode;
  }
}

/**
 * Translate a color mode name into a {@link Mode}.
 *
 * @param {string} modeStr
 * @returns {string|null} the mode, or `null` for `off`
 * @throws {UnknownColorModeError} for unknown names
 */
export function modeFromStr(modeStr) {
  switch (modeStr) {
    case '24bit':
    case 'truecolor':
      return Mode.TrueColor;
    case '8bit':
      return Mode.Ansi8Bit;
    case 'off':
      return null;
    default:
      throw new UnknownColorModeError(modeStr);
  }
}

/**
 * @param {number} code a value below 6
 * @returns {number}
 */
function cubeTo8Bit(code) {
  return code === 0 ? 0 : 55 + 40 * code;
}

/**
 * Create a color from an 8-bit ANSI escape code.
 *
 * See: https://en.wikipedia.org/wiki/ANSI_escape_code
 *
 * @param {number} code
 * @returns {Color}
 */
export function fromAnsi8Bit(code) {
  switch (code) {
    case 0:
      return Color.black();
    case 1:
      return Color.maroon();
    case 2:
      return Color.green();
    case 3:
      return Color.olive();
    case 4:
      return Color.navy();
    case 5:
      return Color.purple();
    case 6:
      return Color.teal();
    case 7:
      return Color.silver();
    case 8:
      return Color.gray();
    case 9:
      return Color.red();
    case 10:
      return Color.lime();
    case 11:
      return Color.yellow();
    case 12:
      return Color.blue();
    case 13:
      return Color.fuchsia();
    case 14:
      return Color.aqua();
    case 15:
      return Color.white();
    default:
      break;
  }

  if (code <= 231) {
    // 6 x 6 x 6 cube of 216 colors. We need to decode from
    //    code = 16 + 36 × r + 6 × g + b
    const codeRgb = code - 16;
    const blue = codeRgb % 6;

    const codeRg = (codeRgb - blue) / 6;
    const green = codeRg % 6;

    const red = (codeRg - green) / 6;

    return Color.fromRGB(cubeTo8Bit(red), cubeTo8Bit(green), cubeTo8Bit(blue));
  }

  // Grayscale from (almost) black to (almost) white in 24 steps.
  const grayValue = 10 * (code - 232) + 8;
  return Color.fromRGB(grayValue, grayValue, grayValue);
}

/** @type {{code: number, lab: {l: number, a: number, b: number}}[]|null} */
let ansiLabRepresentations = null;

/**
 * @returns {{code: number, lab: {l: number, a: number, b: number}}[]}
 */
function labRepresentations() {
  if (ansiLabRepresentations === null) {
    ansiLabRepresentations = [];
    for (let code = 16; code <= 255; code += 1) {
      ansiLabRepresentations.push({ code, lab: fromAnsi8Bit(code).toLab() });
    }
  }
  return ansiLabRepresentations;
}

/**
 * Approximate a color by its closest 8-bit ANSI color (as measured by the
 * perceived color distance).
 *
 * @param {Color} color
 * @returns {number}
 */
export function toAnsi8Bit(color) {
  const selfLab = color.toLab();
  let best = null;
  let bestKey = 0;
  for (const { code, lab } of labRepresentations()) {
    const key = asI32(ciede2000(selfLab, lab));
    if (best === null || key < bestKey) {
      best = code;
      bestKey = key;
    }
  }
  return /** @type {number} */ (best);
}

/**
 * Return an ANSI escape sequence in 8-bit or 24-bit representation:
 * - 8-bit: `ESC[38;5;CODEm`, where CODE represents the color.
 * - 24-bit: `ESC[38;2;R;G;Bm`, where R, G, B represent 8-bit RGB values.
 *
 * @param {Color} color
 * @param {string} mode one of the {@link Mode} values
 * @returns {string}
 */
export function toAnsiSequence(color, mode) {
  if (mode === Mode.Ansi8Bit) {
    return `\x1b[38;5;${toAnsi8Bit(color)}m`;
  }
  const rgba = color.toRGBA();
  return `\x1b[38;2;${rgba.r};${rgba.g};${rgba.b}m`;
}

/** A text style made up of an optional foreground, background and attributes. */
export class Style {
  constructor() {
    /** @type {Color|null} */
    this.fg = null;
    /** @type {Color|null} */
    this.bg = null;
    /** @type {boolean} */
    this.isBold = false;
    /** @type {boolean} */
    this.isItalic = false;
    /** @type {boolean} */
    this.isUnderline = false;
  }

  /**
   * @param {Color} color
   * @returns {Style}
   */
  static fromColor(color) {
    const style = new Style();
    style.fg = color.clone();
    return style;
  }

  /**
   * @param {Color} color
   * @returns {Style} this style, for chaining
   */
  foreground(color) {
    this.fg = color.clone();
    return this;
  }

  /**
   * @param {Color} color
   * @returns {Style} this style, for chaining
   */
  on(color) {
    this.bg = color.clone();
    return this;
  }

  /**
   * @param {boolean} on
   * @returns {Style} this style, for chaining
   */
  bold(on) {
    this.isBold = on;
    return this;
  }

  /**
   * @param {boolean} on
   * @returns {Style} this style, for chaining
   */
  italic(on) {
    this.isItalic = on;
    return this;
  }

  /**
   * @param {boolean} on
   * @returns {Style} this style, for chaining
   */
  underline(on) {
    this.isUnderline = on;
    return this;
  }

  /**
   * @param {string} mode one of the {@link Mode} values
   * @returns {string}
   */
  escapeSequence(mode) {
    /** @type {number[]} */
    const codes = [];

    if (this.fg !== null) {
      if (mode === Mode.Ansi8Bit) {
        codes.push(38, 5, toAnsi8Bit(this.fg));
      } else {
        const rgb = this.fg.toRGBA();
        codes.push(38, 2, rgb.r, rgb.g, rgb.b);
      }
    }
    if (this.bg !== null) {
      if (mode === Mode.Ansi8Bit) {
        codes.push(48, 5, toAnsi8Bit(this.bg));
      } else {
        const rgb = this.bg.toRGBA();
        codes.push(48, 2, rgb.r, rgb.g, rgb.b);
      }
    }

    if (this.isBold) {
      codes.push(1);
    }
    if (this.isItalic) {
      codes.push(3);
    }
    if (this.isUnderline) {
      codes.push(4);
    }

    if (codes.length === 0) {
      codes.push(0);
    }

    return `\x1b[${codes.join(';')}m`;
  }
}

/**
 * Create a {@link Style} with the given color as foreground.
 *
 * @param {Color} color
 * @returns {Style}
 */
export function ansiStyle(color) {
  return Style.fromColor(color);
}

/**
 * Determine the color mode from the environment, as the original does on
 * non-Windows platforms.
 *
 * @param {Record<string, string|undefined>} env
 * @returns {string|null}
 */
export function getColormode(env) {
  if (env.NO_COLOR !== undefined) {
    return null;
  }

  const colorterm = env.COLORTERM;
  if (colorterm === 'truecolor' || colorterm === '24bit') {
    return Mode.TrueColor;
  }
  return Mode.Ansi8Bit;
}

/** Paints text with ANSI escape sequences, or leaves it alone when disabled. */
export class Brush {
  /**
   * @param {string|null} mode
   */
  constructor(mode) {
    /** @type {string|null} */
    this.mode = mode;
  }

  /**
   * @param {string|null} mode
   * @returns {Brush}
   */
  static fromMode(mode) {
    return new Brush(mode);
  }

  /**
   * The brush used for a stream: colors are only emitted for terminals, so a
   * piped stream always yields a brush that paints nothing.
   *
   * @param {boolean} isTerminal
   * @param {Record<string, string|undefined>} env
   * @returns {Brush}
   */
  static fromEnvironment(isTerminal, env) {
    if (!isTerminal) {
      return new Brush(null);
    }
    const envColorMode = env.PASTEL_COLOR_MODE;
    if (envColorMode !== undefined) {
      return new Brush(modeFromStr(envColorMode));
    }
    return new Brush(getColormode(env));
  }

  /**
   * @param {string} text
   * @param {Style|Color} style
   * @returns {string}
   */
  paint(text, style) {
    if (this.mode === null) {
      return text;
    }
    const resolved = style instanceof Style ? style : Style.fromColor(style);
    return `${resolved.escapeSequence(this.mode)}${text}\x1b[0m`;
  }
}
