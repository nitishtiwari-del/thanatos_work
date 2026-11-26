// The `show` command: display information about a color, ported from
// `src/cli/commands/show.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { Color } from '../../color.js';

/**
 * The `show` command: display information about a color.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 * @param {Color} color
 */
export function show(out, matches, config, color) {
  out.showColor(config, color);
}
