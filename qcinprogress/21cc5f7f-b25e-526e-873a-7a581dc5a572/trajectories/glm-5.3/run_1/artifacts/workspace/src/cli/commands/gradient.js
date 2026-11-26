// The `gradient` command: interpolate between colors, ported from
// `src/cli/commands/gradient.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { usizeArg, fromColorArg, PrintSpectrum } from './io.js';
import { getMixingFunction } from '../colorspace.js';
import { PastelError } from '../error.js';
import { Color, ColorScale, Fraction } from '../../color.js';

/**
 * The `gradient` command: interpolate between colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function gradient(out, matches, config) {
  const count = usizeArg(matches.valueOfArg('number'));
  if (count < 2) {
    throw new PastelError('gradient-number-must-be-larger-than-one');
  }

  const printSpectrum = new PrintSpectrum(true);
  const mix = getMixingFunction(matches.valueOfArg('colorspace'));

  const colorArgs = matches.valuesOfArg('color');
  const colorCount = colorArgs.length;
  if (colorCount < 2) {
    throw new PastelError('gradient-color-count-must-be-larger-than-one');
  }

  const colorScale = new ColorScale();
  for (const [i, arg] of colorArgs.entries()) {
    const position = new Fraction(i / (colorCount - 1));
    colorScale.addStop(fromColorArg(config, arg, printSpectrum), position);
  }

  for (let i = 0; i < count; i += 1) {
    const position = new Fraction(i / (count - 1));
    const color = colorScale.sample(position, mix);
    if (color === null) {
      throw new Error('gradient color');
    }
    out.showColor(config, color);
  }
}
