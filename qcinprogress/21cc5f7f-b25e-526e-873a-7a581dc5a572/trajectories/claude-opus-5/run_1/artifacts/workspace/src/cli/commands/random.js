// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { defaultRng, strategies } from '../../random.js';
import { countArg } from './io.js';

/**
 * Generate a list of random colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function randomCommand(out, matches, config) {
  const strategy = strategies[/** @type {string} */ (matches.getOne('strategy'))];
  const count = countArg(matches, 'number');

  for (let i = 0; i < count; i += 1) {
    out.showColor(config, strategy(defaultRng));
  }
}
