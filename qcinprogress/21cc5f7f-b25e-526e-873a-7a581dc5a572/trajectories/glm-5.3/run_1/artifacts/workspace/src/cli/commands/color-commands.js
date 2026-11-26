// The color modification commands, ported from
// `src/cli/commands/color_commands.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { numberArg, fromColorArg, PrintSpectrum } from './io.js';
import { getMixingFunction } from '../colorspace.js';
import { Fraction, Color } from '../../color.js';

/**
 * Clamp a value into the given range, ignoring `NaN` like the Rust runtime.
 *
 * @param {number} lower
 * @param {number} upper
 * @param {number} value
 * @returns {number}
 */
function clamp(lower, upper, value) {
  return Math.max(Math.min(upper, value), lower);
}

/**
 * @param {{ run(out: import('../output.js').Output, matches: import('../clap.js').Matches, config: import('../config.js').Config, color: Color): void }} command
 */
// (The individual commands are documented in the functions below.)

/**
 * Run a color command for a single color.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @param {(matches: import('../clap.js').Matches, config: import('../config.js').Config, color: Color) => Color} modify
 */
export function runColorCommand(out, matches, config, color, modify) {
  out.showColor(config, modify(matches, config, color));
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function saturate(matches, config, color) {
  return color.saturate(numberArg(matches.valueOfArg('amount')));
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function desaturate(matches, config, color) {
  return color.desaturate(numberArg(matches.valueOfArg('amount')));
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function lighten(matches, config, color) {
  return color.lighten(numberArg(matches.valueOfArg('amount')));
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function darken(matches, config, color) {
  return color.darken(numberArg(matches.valueOfArg('amount')));
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function rotate(matches, config, color) {
  return color.rotateHue(numberArg(matches.valueOfArg('degrees')));
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function complement(matches, config, color) {
  return color.complementary();
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function toGray(matches, config, color) {
  return color.toGray();
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function textColor(matches, config, color) {
  return color.textColor();
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function mix(matches, config, color) {
  const printSpectrum = new PrintSpectrum(true);
  const base = fromColorArg(config, matches.valueOfArg('base'), printSpectrum);
  const fraction = new Fraction(1.0 - numberArg(matches.valueOfArg('fraction')));
  const mixFunction = getMixingFunction(matches.valueOfArg('colorspace'));
  return mixFunction(base, color, fraction);
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function colorblind(matches, config, color) {
  const type = matches.valueOfArg('type').toLowerCase();
  return color.simulateColorblindness(type);
}

/**
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {Color} color
 * @returns {Color}
 */
export function set(matches, config, color) {
  const property = matches.valueOfArg('property').toLowerCase();
  const value = numberArg(matches.valueOfArg('value'));

  if (property === 'red' || property === 'green' || property === 'blue') {
    const rgba = color.toRgba();
    const clamped = toU8Clamped(clamp(0.0, 255.0, value));
    if (property === 'red') {
      rgba.r = clamped;
    } else if (property === 'green') {
      rgba.g = clamped;
    } else {
      rgba.b = clamped;
    }
    return Color.fromRgba(rgba.r, rgba.g, rgba.b, rgba.alpha);
  }

  if (
    property === 'hsl-hue' ||
    property === 'hsl-saturation' ||
    property === 'hsl-lightness'
  ) {
    const hsla = color.toHsla();
    if (property === 'hsl-hue') {
      hsla.h = value;
    } else if (property === 'hsl-saturation') {
      hsla.s = value;
    } else {
      hsla.l = value;
    }
    return Color.fromHsla(hsla.h, hsla.s, hsla.l, hsla.alpha);
  }

  if (property === 'oklab-l' || property === 'oklab-a' || property === 'oklab-b') {
    const oklab = color.toOkLab();
    if (property === 'oklab-l') {
      oklab.l = value;
    } else if (property === 'oklab-a') {
      oklab.a = value;
    } else {
      oklab.b = value;
    }
    return Color.fromOkLab(oklab.l, oklab.a, oklab.b, oklab.alpha);
  }

  if (property === 'lightness' || property === 'lab-a' || property === 'lab-b') {
    const lab = color.toLab();
    if (property === 'lightness') {
      lab.l = value;
    } else if (property === 'lab-a') {
      lab.a = value;
    } else {
      lab.b = value;
    }
    return Color.fromLab(lab.l, lab.a, lab.b, lab.alpha);
  }

  if (property === 'hue' || property === 'chroma') {
    const lch = color.toLch();
    if (property === 'hue') {
      lch.h = value;
    } else {
      lch.c = value;
    }
    return Color.fromLch(lch.l, lch.c, lch.h, lch.alpha);
  }

  if (property === 'alpha') {
    const hsla = color.toHsla();
    hsla.alpha = value;
    return Color.fromHsla(hsla.h, hsla.s, hsla.l, hsla.alpha);
  }

  throw new Error(`Unknown property: ${property}`);
}

/**
 * Clamp into the `u8` range, truncating toward zero.
 *
 * @param {number} value
 * @returns {number}
 */
function toU8Clamped(value) {
  if (Number.isNaN(value) || value <= 0) {
    return 0;
  }
  if (value >= 255) {
    return 255;
  }
  return Math.trunc(value);
}
