// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Mode, ansiStyle, toAnsi8Bit, toAnsiSequence } from '../../ansi.js';
import { Format } from '../../index.js';
import { fixedFloat } from '../../number.js';
import { similarColors } from '../utility.js';

/**
 * The output format types, keyed by their command-line name.
 *
 * @type {Record<string, (color: import('../../index.js').Color) => string>}
 */
const FORMATTERS = {
  rgb: (color) => color.toRGBString(Format.Spaces),
  'rgb-float': (color) => color.toRGBFloatString(Format.Spaces),
  'rgb-r': (color) => `${color.toRGBA().r}`,
  'rgb-g': (color) => `${color.toRGBA().g}`,
  'rgb-b': (color) => `${color.toRGBA().b}`,
  hex: (color) => color.toRGBHexString(true),
  hsl: (color) => color.toHSLString(Format.Spaces),
  'hsl-hue': (color) => fixedFloat(color.toHSLA().h, 0),
  'hsl-saturation': (color) => fixedFloat(color.toHSLA().s, 4),
  'hsl-lightness': (color) => fixedFloat(color.toHSLA().l, 4),
  hsv: (color) => color.toHSVString(Format.Spaces),
  'hsv-hue': (color) => fixedFloat(color.toHSVA().h, 0),
  'hsv-saturation': (color) => fixedFloat(color.toHSVA().s, 4),
  'hsv-value': (color) => fixedFloat(color.toHSVA().v, 4),
  lch: (color) => color.toLChString(Format.Spaces),
  'lch-lightness': (color) => fixedFloat(color.toLCh().l, 2),
  'lch-chroma': (color) => fixedFloat(color.toLCh().c, 2),
  'lch-hue': (color) => fixedFloat(color.toLCh().h, 2),
  lab: (color) => color.toLabString(Format.Spaces),
  'lab-a': (color) => fixedFloat(color.toLab().a, 2),
  'lab-b': (color) => fixedFloat(color.toLab().b, 2),
  oklch: (color) => color.toOkLChString(Format.Spaces),
  'oklch-lightness': (color) => fixedFloat(color.toOkLCh().l, 4),
  'oklch-chroma': (color) => fixedFloat(color.toOkLCh().c, 4),
  'oklch-hue': (color) => fixedFloat(color.toOkLCh().h, 4),
  oklab: (color) => color.toOkLabString(Format.Spaces),
  'oklab-l': (color) => fixedFloat(color.toOkLab().l, 4),
  'oklab-a': (color) => fixedFloat(color.toOkLab().a, 4),
  'oklab-b': (color) => fixedFloat(color.toOkLab().b, 4),
  luminance: (color) => fixedFloat(color.luminance(), 3),
  brightness: (color) => fixedFloat(color.brightness(), 3),
  'ansi-8bit': (color) => replaceEscape(toAnsiSequence(color, Mode.Ansi8Bit)),
  'ansi-24bit': (color) => replaceEscape(toAnsiSequence(color, Mode.TrueColor)),
  'ansi-8bit-value': (color) => `${toAnsi8Bit(color)}\n`,
  'ansi-8bit-escapecode': (color) => toAnsiSequence(color, Mode.Ansi8Bit),
  'ansi-24bit-escapecode': (color) => toAnsiSequence(color, Mode.TrueColor),
  cmyk: (color) => color.toCMYKString(Format.Spaces),
  name: (color) => similarColors(color)[0].name,
};

/** The format types that are written without a trailing newline or color. */
const RAW_FORMATS = new Set([
  'ansi-8bit-escapecode',
  'ansi-24bit-escapecode',
  'ansi-8bit-value',
]);

/**
 * @param {string} code
 * @returns {string}
 */
function replaceEscape(code) {
  return code.replaceAll('\x1b', '\\x1b');
}

/**
 * Print a color in the requested format.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 * @param {import('../../index.js').Color} color
 */
export function formatCommand(out, matches, config, color) {
  const formatType = /** @type {string} */ (matches.getOne('type')).toLowerCase();
  const output = FORMATTERS[formatType](color);

  if (RAW_FORMATS.has(formatType)) {
    out.handle.write(output);
  } else {
    out.handle.writeLine(config.brush.paint(output, ansiStyle(color.textColor()).on(color)));
  }
}
