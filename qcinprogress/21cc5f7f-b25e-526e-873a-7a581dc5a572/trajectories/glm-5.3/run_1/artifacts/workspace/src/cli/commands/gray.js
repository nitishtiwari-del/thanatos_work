// The `gray` command: create a gray tone, ported from
// `src/cli/commands/gray.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { numberArg } from './io.js';
import { Color } from '../../color.js';

/**
 * The `gray` command: create a gray tone.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function gray(out, matches, config) {
  const lightness = numberArg(matches.valueOfArg('lightness'));
  out.showColor(config, Color.graytone(lightness));
}
