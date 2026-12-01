// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { printColorSpectrum, runExternalColorPicker } from '../colorpicker.js';
import { colorFromArg, countArg, PrintSpectrum } from './io.js';

/**
 * Interactively pick colors from the screen.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function pickCommand(out, matches, config) {
  const count = countArg(matches, 'count');

  printColorSpectrum(config);

  /** @type {string[]} */
  const colorStrings = [];
  for (let i = 0; i < count; i += 1) {
    colorStrings.push(runExternalColorPicker(config.colorpicker));
  }

  const printSpectrum = new PrintSpectrum();
  printSpectrum.pending = false;

  for (const colorStr of colorStrings) {
    out.showColor(config, colorFromArg(config, colorStr, printSpectrum));
  }
}
