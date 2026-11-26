// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { ColorScale, Fraction } from '../../index.js';
import { getMixingFunction } from '../colorspace.js';
import { PastelError, PastelErrorKind } from '../error.js';
import { colorFromArg, countArg, PrintSpectrum } from './io.js';

/**
 * Generate a sequence of colors that interpolates between the given colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function gradientCommand(out, matches, config) {
  const count = countArg(matches, 'number');
  if (count < 2) {
    throw new PastelError(PastelErrorKind.GradientNumberMustBeLargerThanOne);
  }

  const printSpectrum = new PrintSpectrum();

  const mix = getMixingFunction(/** @type {string} */ (matches.getOne('colorspace')));

  const colorArgs = /** @type {string[]} */ (matches.getMany('color'));

  const colorCount = colorArgs.length;
  if (colorCount < 2) {
    throw new PastelError(PastelErrorKind.GradientColorCountMustBeLargerThanOne);
  }

  const colorScale = ColorScale.empty();

  for (const [i, arg] of colorArgs.entries()) {
    const position = Fraction.from(i / (colorCount - 1));
    colorScale.addStop(colorFromArg(config, arg, printSpectrum), position);
  }

  for (let i = 0; i < count; i += 1) {
    const position = Fraction.from(i / (count - 1));
    const color = /** @type {import('../../index.js').Color} */ (
      colorScale.sample(position, mix)
    );
    out.showColor(config, color);
  }
}
