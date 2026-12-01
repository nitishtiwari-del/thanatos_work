// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Brush, ansiStyle } from '../../ansi.js';
import { Color, Fraction, HSLASpace } from '../../index.js';
import { fixedFloat } from '../../number.js';
import {
  DistanceMetric,
  colorDistance,
  distinctColors,
  rearrangeSequence,
} from '../../distinct.js';
import { PastelError, PastelErrorKind } from '../error.js';
import { colorFromArg, countArg, PrintSpectrum } from './io.js';

/**
 * @param {import('../streams.js').StreamWriter} out
 * @param {Brush} brush
 * @param {{iteration: number, temperature: number, distanceResult: import('../../distinct.js').DistanceResult, colors: Color[]}} stats
 */
function printIteration(out, brush, stats) {
  const result = stats.distanceResult;
  out.write(
    `[${String(stats.iteration).padStart(10)}] ` +
      `D_mean = ${fixedFloat(result.meanClosestDistance, 2).padEnd(6)}; ` +
      `D_min = ${fixedFloat(result.minClosestDistance, 2).padEnd(6)}; ` +
      `T = ${fixedFloat(stats.temperature, 6)} `,
  );
  printColors(out, brush, stats.colors, result.closestPair);
}

/**
 * @param {import('../streams.js').StreamWriter} out
 * @param {Brush} brush
 * @param {Color[]} colors
 * @param {number[]|null} closestPair
 */
function printColors(out, brush, colors, closestPair) {
  for (const [index, color] of colors.entries()) {
    const style = ansiStyle(color.textColor()).on(color);

    if (closestPair !== null && (closestPair[0] === index || closestPair[1] === index)) {
      style.bold(true);
      style.underline(true);
    }

    out.write(`${brush.paint(color.toRGBHexString(false), style)} `);
  }
  out.writeLine();
}

/**
 * @param {number} f
 * @returns {Color}
 */
function blueRedYellow(f) {
  const blue = Color.fromRGB(0, 0, 120);
  const red = Color.fromRGB(224, 0, 119);
  const yellow = Color.fromRGB(255, 255, 0);

  if (f < 0.5) {
    return blue.mix(HSLASpace, red, Fraction.from(2 * f));
  }
  return red.mix(HSLASpace, yellow, Fraction.from(2 * (f - 0.5)));
}

/**
 * @param {import('../streams.js').StreamWriter} out
 * @param {Brush} brush
 * @param {Color[]} colors
 * @param {string} metric
 */
function printDistanceMatrix(out, brush, colors, metric) {
  const count = colors.length;
  const distance = colorDistance(metric);

  let min = Number.MAX_VALUE;
  let max = 0;
  for (let i = 0; i < count; i += 1) {
    for (let j = 0; j < count; j += 1) {
      if (i !== j) {
        const dist = distance(colors[i], colors[j]);
        if (dist < min) {
          min = dist;
        }
        if (dist > max) {
          max = dist;
        }
      }
    }
  }

  /**
   * @param {Color} color
   * @returns {string}
   */
  const colorToString = (color) =>
    brush.paint(color.toRGBHexString(false), ansiStyle(color.textColor()).on(color));

  out.write(`\n\n${' '.repeat(6)}  `);
  for (const color of colors) {
    out.write(`${colorToString(color)} `);
  }
  out.writeLine('\n');

  for (const c1 of colors) {
    out.write(`${colorToString(c1)}  `);
    for (const c2 of colors) {
      if (c1.equals(c2)) {
        out.write(`${' '.repeat(6)} `);
      } else {
        const dist = distance(c1, c2);

        const magnitude = 1 - Math.pow((dist - min) / (max - min), 0.3);

        const bg = blueRedYellow(magnitude);
        const style = ansiStyle(bg.textColor()).on(bg);

        out.write(`${brush.paint(fixedFloat(dist, 2).padStart(6), style)} `);
      }
    }
    out.writeLine();
  }
  out.writeLine('\n');
}

/**
 * Generate a set of visually distinct colors.
 *
 * @param {import('../output.js').Output} out
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 */
export function distinctCommand(out, matches, config) {
  const brushStderr = Brush.fromEnvironment(false, config.env);
  const verboseOutput = matches.getFlag('verbose');

  const count = countArg(matches, 'number');

  if (count < 2) {
    throw new PastelError(PastelErrorKind.DistinctColorCountMustBeLargerThanOne);
  }

  const distanceMetric =
    matches.getOne('metric') === 'CIE76' ? DistanceMetric.CIE76 : DistanceMetric.CIEDE2000;

  /** @type {Color[]} */
  const fixedColors = [];
  const colorArgs = matches.getMany('color');
  if (colorArgs !== undefined) {
    const printSpectrum = new PrintSpectrum();
    for (const arg of colorArgs) {
      fixedColors.push(colorFromArg(config, arg, printSpectrum));
    }
  }

  if (fixedColors.length > count) {
    throw new PastelError(PastelErrorKind.DistinctColorFixedColorsCannotBeMoreThanCount);
  }

  const callback = verboseOutput
    ? /** @param {object} stats */ (stats) => printIteration(config.stderr, brushStderr, stats)
    : () => {};

  const { colors, distanceResult } = distinctColors(
    count,
    distanceMetric,
    fixedColors,
    callback,
  );

  if (matches.getFlag('print-minimal-distance')) {
    out.handle.writeLine(fixedFloat(distanceResult.minClosestDistance, 3));
  } else {
    rearrangeSequence(colors, distanceMetric);

    if (verboseOutput) {
      printDistanceMatrix(config.stderr, brushStderr, colors, distanceMetric);
    }

    for (const color of colors) {
      out.showColor(config, color);
    }
  }
}
