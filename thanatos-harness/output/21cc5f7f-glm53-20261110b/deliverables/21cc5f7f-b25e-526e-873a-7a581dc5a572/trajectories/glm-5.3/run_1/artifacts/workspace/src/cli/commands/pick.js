// The `pick` command: pick colors with an external tool, ported from
// `src/cli/commands/pick.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { usizeArg, fromColorArg, PrintSpectrum } from './io.js';
import { printColorspectrum, runExternalColorpicker } from '../colorpicker.js';

/**
 * The `pick` command: pick colors with an external tool.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function pick(out, matches, config) {
  const count = usizeArg(matches.valueOfArg('count'));

  printColorspectrum(config);

  const colorStrings = [];
  for (let i = 0; i < count; i += 1) {
    colorStrings.push(runExternalColorpicker(config.colorpicker));
  }

  const printSpectrum = new PrintSpectrum(false);
  for (const colorStr of colorStrings) {
    const color = fromColorArg(config, colorStr, printSpectrum);
    out.showColor(config, color);
  }
}
