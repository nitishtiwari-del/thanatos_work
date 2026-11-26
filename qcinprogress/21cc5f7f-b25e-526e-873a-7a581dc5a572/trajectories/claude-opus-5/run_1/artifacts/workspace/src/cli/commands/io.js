// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { parseColor, rustTrim } from '../../parser.js';
import { parseFloatStrict, parseUsize } from '../../number.js';
import { printColorSpectrum, runExternalColorPicker } from '../colorpicker.js';
import { PastelError, PastelErrorKind } from '../error.js';

/**
 * Read a floating point argument.
 *
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {string} name
 * @returns {number}
 */
export function numberArg(matches, name) {
  const valueStr = /** @type {string} */ (matches.getOne(name));
  const value = parseFloatStrict(valueStr);
  if (value === null) {
    throw new PastelError(PastelErrorKind.CouldNotParseNumber, valueStr);
  }
  return value;
}

/**
 * Read a count argument.
 *
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {string} name
 * @returns {number}
 */
export function countArg(matches, name) {
  const valueStr = /** @type {string} */ (matches.getOne(name));
  const value = parseUsize(valueStr);
  if (value === null) {
    throw new PastelError(PastelErrorKind.CouldNotParseNumber, valueStr);
  }
  return value;
}

/** Whether the color spectrum still has to be printed before picking a color. */
export class PrintSpectrum {
  constructor() {
    /** @type {boolean} */
    this.pending = true;
  }
}

/**
 * Read a single color from standard input.
 *
 * @param {import('../config.js').Config} config
 * @returns {import('../../index.js').Color}
 */
export function colorFromStdin(config) {
  const line = config.stdin.readLine();

  if (line === null) {
    throw new PastelError(PastelErrorKind.CouldNotReadFromStdin);
  }

  const trimmed = rustTrim(line);
  const color = parseColor(trimmed);
  if (color === null) {
    throw new PastelError(PastelErrorKind.ColorParseError, trimmed);
  }
  return color;
}

/**
 * Turn a single color argument into a color, handling the special identifiers
 * `-` (standard input) and `pick` (external color picker).
 *
 * @param {import('../config.js').Config} config
 * @param {string} arg
 * @param {PrintSpectrum} printSpectrum
 * @returns {import('../../index.js').Color}
 */
export function colorFromArg(config, arg, printSpectrum) {
  if (arg === '-') {
    return colorFromStdin(config);
  }
  if (arg === 'pick') {
    if (printSpectrum.pending) {
      printColorSpectrum(config);
      printSpectrum.pending = false;
    }
    const colorStr = runExternalColorPicker(config.colorpicker);
    return colorFromArg(config, colorStr, printSpectrum);
  }
  const color = parseColor(arg);
  if (color === null) {
    throw new PastelError(PastelErrorKind.ColorParseError, arg);
  }
  return color;
}

/**
 * Iterate over the colors given as positional arguments, or over the colors on
 * standard input when no argument was provided.
 *
 * @param {import('../config.js').Config} config
 * @param {string[]|undefined} args
 * @returns {Generator<import('../../index.js').Color>}
 */
export function* colorArgs(config, args) {
  if (args !== undefined) {
    const printSpectrum = new PrintSpectrum();
    for (const arg of args) {
      yield colorFromArg(config, arg, printSpectrum);
    }
    return;
  }

  if (config.stdinIsTerminal) {
    throw new PastelError(PastelErrorKind.ColorArgRequired);
  }

  for (;;) {
    try {
      yield colorFromStdin(config);
    } catch (error) {
      if (
        error instanceof PastelError &&
        error.kind === PastelErrorKind.CouldNotReadFromStdin
      ) {
        return;
      }
      throw error;
    }
  }
}
