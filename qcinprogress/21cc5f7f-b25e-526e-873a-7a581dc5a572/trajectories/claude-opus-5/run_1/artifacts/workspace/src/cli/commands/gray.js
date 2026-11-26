// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Color } from '../../index.js';
import { numberArg } from './io.js';

/**
 * Create a gray tone from a given lightness.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function grayCommand(out, matches, config) {
  const lightness = numberArg(matches, 'lightness');
  out.showColor(config, Color.graytone(lightness));
}
