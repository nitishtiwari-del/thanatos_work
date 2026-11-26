// The `list` command: list the named colors, ported from
// `src/cli/commands/list.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { keyFunction } from './sort.js';
import { NAMED_COLORS } from '../../named.js';

/**
 * The `list` command: list the named colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function list(out, matches, config) {
  const sortOrder = matches.valueOfArg('sort-order');

  const colors = NAMED_COLORS.map((nc) => ({ ...nc }));
  colors.sort((a, b) => keyFunction(sortOrder, a.color) - keyFunction(sortOrder, b.color));

  // Remove consecutive duplicates, like `dedup_by`.
  const unique = [];
  for (const nc of colors) {
    const last = unique[unique.length - 1];
    if (last === undefined || !last.color.equals(nc.color)) {
      unique.push(nc);
    }
  }

  if (config.interactiveMode) {
    for (const nc of unique) {
      const bg = nc.color;
      const fg = bg.textColor();
      out.handle.write(
        `${config.brush.paint(` ${nc.name}`.padEnd(24), fg.ansiStyle().on(bg))}\n`,
      );
    }
  } else {
    for (const nc of unique) {
      out.handle.write(`${nc.name}\n`);
    }
  }
}
