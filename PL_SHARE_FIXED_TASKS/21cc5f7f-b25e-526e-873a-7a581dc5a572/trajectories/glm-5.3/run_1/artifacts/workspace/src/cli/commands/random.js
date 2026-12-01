// The `random` command: generate random colors, ported from
// `src/cli/commands/random.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { usizeArg } from './io.js';
import { randomStrategies } from '../../random.js';

/**
 * The `random` command: generate random colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function random(out, matches, config) {
  const strategyArg = matches.valueOfArg('strategy');
  const count = usizeArg(matches.valueOfArg('number'));

  const strategy = randomStrategies[strategyArg];
  if (strategy === undefined) {
    throw new Error(`Unknown randomization strategy: ${strategyArg}`);
  }

  for (let i = 0; i < count; i += 1) {
    out.showColor(config, strategy());
  }
}
