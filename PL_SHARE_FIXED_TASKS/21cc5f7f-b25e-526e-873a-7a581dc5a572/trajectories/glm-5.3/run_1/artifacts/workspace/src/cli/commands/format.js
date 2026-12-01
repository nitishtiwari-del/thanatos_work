// The `format` command, ported from `src/cli/commands/format.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { similarColors } from '../utility.js';
import { Mode } from '../../ansi.js';
import { Format } from '../../color.js';
import { formatFixed } from '../../numbers.js';

/**
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {import('../config.js').Config} config
 * @param {import('../../color.js').Color} color
 */
export function run(out, matches, config, color) {
  const formatType = matches.valueOfArg('type').toLowerCase();

  const replaceEscape = (code) => code.replaceAll('\x1b', '\\x1b');

  const output = formatColor(formatType, color, replaceEscape);

  const plainFormats = [
    'ansi-8bit-escapecode',
    'ansi-24bit-escapecode',
    'ansi-8bit-value',
  ];
  if (!plainFormats.includes(formatType)) {
    out.handle.write(
      `${config.brush.paint(
        output,
        color.textColor().ansiStyle().on(color),
      )}\n`,
    );
  } else {
    out.handle.write(output);
  }
}

/**
 * Render a color in the given format.
 *
 * @param {string} formatType
 * @param {import('../../color.js').Color} color
 * @param {(code: string) => string} replaceEscape
 * @returns {string}
 */
export function formatColor(formatType, color, replaceEscape) {
  switch (formatType) {
    case 'rgb':
      return color.toRgbString(Format.Spaces);
    case 'rgb-float':
      return color.toRgbFloatString(Format.Spaces);
    case 'rgb-r':
      return formatNumber('d', color.toRgba().r);
    case 'rgb-g':
      return formatNumber('d', color.toRgba().g);
    case 'rgb-b':
      return formatNumber('d', color.toRgba().b);
    case 'hex':
      return color.toRgbHexString(true);
    case 'hsl':
      return color.toHslString(Format.Spaces);
    case 'hsl-hue':
      return formatNumber('.0', color.toHsla().h);
    case 'hsl-saturation':
      return formatNumber('.4', color.toHsla().s);
    case 'hsl-lightness':
      return formatNumber('.4', color.toHsla().l);
    case 'hsv':
      return color.toHsvString(Format.Spaces);
    case 'hsv-hue':
      return formatNumber('.0', color.toHsva().h);
    case 'hsv-saturation':
      return formatNumber('.4', color.toHsva().s);
    case 'hsv-value':
      return formatNumber('.4', color.toHsva().v);
    case 'lch':
      return color.toLchString(Format.Spaces);
    case 'lch-lightness':
      return formatNumber('.2', color.toLch().l);
    case 'lch-chroma':
      return formatNumber('.2', color.toLch().c);
    case 'lch-hue':
      return formatNumber('.2', color.toLch().h);
    case 'lab':
      return color.toLabString(Format.Spaces);
    case 'lab-a':
      return formatNumber('.2', color.toLab().a);
    case 'lab-b':
      return formatNumber('.2', color.toLab().b);
    case 'oklch':
      return color.toOkLchString(Format.Spaces);
    case 'oklch-lightness':
      return formatNumber('.4', color.toOkLch().l);
    case 'oklch-chroma':
      return formatNumber('.4', color.toOkLch().c);
    case 'oklch-hue':
      return formatNumber('.4', color.toOkLch().h);
    case 'oklab':
      return color.toOkLabString(Format.Spaces);
    case 'oklab-l':
      return formatNumber('.4', color.toOkLab().l);
    case 'oklab-a':
      return formatNumber('.4', color.toOkLab().a);
    case 'oklab-b':
      return formatNumber('.4', color.toOkLab().b);
    case 'luminance':
      return formatNumber('.3', color.luminance());
    case 'brightness':
      return formatNumber('.3', color.brightness());
    case 'ansi-8bit':
      return replaceEscape(color.toAnsiSequence(Mode.Ansi8Bit));
    case 'ansi-24bit':
      return replaceEscape(color.toAnsiSequence(Mode.TrueColor));
    case 'ansi-8bit-value':
      return `${color.toAnsi8bit()}\n`;
    case 'ansi-8bit-escapecode':
      return color.toAnsiSequence(Mode.Ansi8Bit);
    case 'ansi-24bit-escapecode':
      return color.toAnsiSequence(Mode.TrueColor);
    case 'cmyk':
      return color.toCmykString(Format.Spaces);
    case 'name':
      return similarColors(color)[0].name;
    default:
      throw new Error(`Unknown format type: ${formatType}`);
  }
}

/**
 * Format a number like the Rust format specifiers used by the `format`
 * command: `{}` for integers and `{:.N}` for a fixed number of decimals.
 *
 * @param {'d'|'.0'|'.2'|'.3'|'.4'} spec
 * @param {number} value
 * @returns {string}
 */
function formatNumber(spec, value) {
  if (spec === 'd') {
    return String(value);
  }
  return formatFixed(value, Number(spec.slice(1)));
}
