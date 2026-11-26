// ANSI escape sequence generation, ported from the original `pastel` library
// (`src/ansi.rs`).
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

/** ANSI color modes. */
export const Mode = {
  Ansi8Bit: 'Ansi8Bit',
  TrueColor: 'TrueColor',
};

/**
 * Error raised for an unknown value of the `PASTEL_COLOR_MODE` environment
 * variable.
 */
export class UnknownColorModeError extends Error {
  /**
   * @param {string} mode
   */
  constructor(mode) {
    super(`Unknown PASTEL_COLOR_MODE value (${mode})`);
    this.name = 'UnknownColorModeError';
    this.mode = mode;
  }
}

/**
 * Parse the value of the `PASTEL_COLOR_MODE` environment variable.
 *
 * @param {string} modeStr
 * @returns {string|null} one of the `Mode` values, or null for "off"
 * @throws {UnknownColorModeError}
 */
export function modeFromModeStr(modeStr) {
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
 * A text style: optional foreground and background colors plus bold, italic
 * and underline attributes.
 */
export class Style {
  constructor() {
    /** @type {import('./color.js').Color | null} */
    this.foregroundColor = null;
    /** @type {import('./color.js').Color | null} */
    this.backgroundColor = null;
    this.boldFlag = false;
    this.italicFlag = false;
    this.underlineFlag = false;
  }

  /**
   * Set the foreground color.
   *
   * @param {import('./color.js').Color} color
   * @returns {Style}
   */
  foreground(color) {
    this.foregroundColor = color;
    return this;
  }

  /**
   * Set the background color.
   *
   * @param {import('./color.js').Color} color
   * @returns {Style}
   */
  on(color) {
    this.backgroundColor = color;
    return this;
  }

  /**
   * @param {boolean} on
   * @returns {Style}
   */
  bold(on) {
    this.boldFlag = on;
    return this;
  }

  /**
   * @param {boolean} on
   * @returns {Style}
   */
  italic(on) {
    this.italicFlag = on;
    return this;
  }

  /**
   * @param {boolean} on
   * @returns {Style}
   */
  underline(on) {
    this.underlineFlag = on;
    return this;
  }

  /**
   * The escape sequence that switches the terminal to this style.
   *
   * @param {string} mode - one of the `Mode` values
   * @returns {string}
   */
  escapeSequence(mode) {
    /** @type {number[]} */
    const codes = [];

    if (this.foregroundColor !== null) {
      if (mode === Mode.Ansi8Bit) {
        codes.push(38, 5, this.foregroundColor.toAnsi8bit());
      } else {
        const rgb = this.foregroundColor.toRgba();
        codes.push(38, 2, rgb.r, rgb.g, rgb.b);
      }
    }
    if (this.backgroundColor !== null) {
      if (mode === Mode.Ansi8Bit) {
        codes.push(48, 5, this.backgroundColor.toAnsi8bit());
      } else {
        const rgb = this.backgroundColor.toRgba();
        codes.push(48, 2, rgb.r, rgb.g, rgb.b);
      }
    }

    if (this.boldFlag) {
      codes.push(1);
    }
    if (this.italicFlag) {
      codes.push(3);
    }
    if (this.underlineFlag) {
      codes.push(4);
    }

    if (codes.length === 0) {
      codes.push(0);
    }

    return `\x1b[${codes.join(';')}m`;
  }
}

/**
 * A brush that paints text with a given style, or leaves it untouched when no
 * color mode is active.
 */
export class Brush {
  /**
   * @param {string|null} mode - one of the `Mode` values, or null for no colors
   */
  constructor(mode) {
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
   * Build the brush from the environment: colors are only emitted if the
   * stream is a terminal.
   *
   * @param {boolean} isTerminal - whether the stream is a terminal
   * @returns {Brush}
   * @throws {UnknownColorModeError}
   */
  static fromEnvironment(isTerminal) {
    if (!isTerminal) {
      return new Brush(null);
    }
    const envColorMode = process.env.PASTEL_COLOR_MODE;
    if (envColorMode !== undefined) {
      return new Brush(modeFromModeStr(envColorMode));
    }
    return new Brush(getColormode());
  }

  /**
   * Paint the given text with the given style.
   *
   * @param {string} text
   * @param {Style} style
   * @returns {string}
   */
  paint(text, style) {
    if (this.mode !== null) {
      return `${style.escapeSequence(this.mode)}${text}\x1b[0m`;
    }
    return text;
  }
}

/**
 * The default color mode: 24-bit if `COLORTERM` advertises it, 8-bit otherwise,
 * and no colors at all if `NO_COLOR` is set to any value.
 *
 * @returns {string|null}
 */
export function getColormode() {
  if (process.env.NO_COLOR !== undefined) {
    return null;
  }
  const colorTerm = process.env.COLORTERM;
  if (colorTerm === 'truecolor' || colorTerm === '24bit') {
    return Mode.TrueColor;
  }
  return Mode.Ansi8Bit;
}
