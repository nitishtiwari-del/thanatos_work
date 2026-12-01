// The `distinct` command: generate visually distinct colors, ported from
// `src/cli/commands/distinct.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Config } from '../config.js';
import { usizeArg, ColorArgIterator } from './io.js';
import { PastelError } from '../error.js';
import { Brush } from '../../ansi.js';
import { Color } from '../../color.js';
import { distinctColors, rearrangeSequence, DistanceMetric } from '../../distinct.js';
import { formatFixed } from '../../numbers.js';

/**
 * Print a line of colors of a simulated annealing iteration, like the
 * original's `print_colors`.
 *
 * @param {Brush} brush
 * @param {import('../../distinct.js').IterationStatistics} stats
 */
function printIterationColors(brush, stats) {
  const chunks = [];
  stats.colors.forEach((color, index) => {
    const style = color.textColor().ansiStyle();
    style.on(color);
    if (
      stats.distanceResult.closestPair[0] === index ||
      stats.distanceResult.closestPair[1] === index
    ) {
      style.bold(true);
      style.underline(true);
    }
    chunks.push(`${brush.paint(color.toRgbHexString(false), style)} `);
  });
  chunks.push('\n');
  process.stderr.write(chunks.join(''));
}

/**
 * The `distinct` command: generate visually distinct colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function distinct(out, matches, config) {
  const verboseOutput = matches.has('verbose');

  const count = usizeArg(matches.valueOfArg('number'));
  if (count < 2) {
    throw new PastelError('distinct-color-count-must-be-larger-than-one');
  }

  const distanceMetric =
    matches.valueOfArg('metric') === 'CIEDE2000' ? DistanceMetric.CIEDE2000 : DistanceMetric.CIE76;

  // Fixed colors only come from the command line, never from standard input.
  const colorArgs = matches.has('color') ? matches.valuesOfArg('color') : null;
  const fixedColors =
    colorArgs === null ? [] : [...new ColorArgIterator('args', config, colorArgs)];

  if (fixedColors.length > count) {
    throw new PastelError('distinct-color-fixed-colors-cannot-be-more-than-count');
  }

  /** @param {import('../../distinct.js').IterationStatistics} stats */
  const callback = (stats) => {
    if (!verboseOutput) {
      return;
    }
    const brush = Brush.fromEnvironment(process.stderr.isTTY === true);
    const iteration = `[${stats.iteration.toString().padStart(10)}]`;
    process.stderr.write(
      `${iteration} D_mean = ${formatFixed(stats.distanceResult.meanClosestDistance, 2).padEnd(6)}; ` +
        `D_min = ${formatFixed(stats.distanceResult.minClosestDistance, 2).padEnd(6)}; ` +
        `T = ${formatFixed(stats.temperature, 6)} `,
    );
    printIterationColors(brush, stats);
  };

  const { colors, distanceResult } = distinctColors(count, distanceMetric, fixedColors, callback);

  if (matches.has('print-minimal-distance')) {
    out.handle.write(`${formatFixed(distanceResult.minClosestDistance, 3)}\n`);
  } else {
    rearrangeSequence(colors, distanceMetric);
    for (const color of colors) {
      out.showColor(config, color);
    }
  }
}
