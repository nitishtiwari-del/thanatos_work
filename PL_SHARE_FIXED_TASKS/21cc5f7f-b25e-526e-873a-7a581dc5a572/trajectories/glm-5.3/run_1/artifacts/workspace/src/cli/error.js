// The error type of the `pastel` command, ported from `src/cli/error.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { UnknownColorModeError } from '../ansi.js';

/** Error raised when the output pipe has been closed. */
export class StdoutClosedError extends Error {
  constructor() {
    super('Output pipe has been closed');
    this.name = 'StdoutClosedError';
  }
}

/** The errors that the `pastel` command can report. */
export class PastelError extends Error {
  /**
   * @param {string} kind
   * @param {object} [data]
   */
  constructor(kind, data = {}) {
    super(kind);
    this.name = 'PastelError';
    this.kind = kind;
    this.data = data;
    this.message = errorMessage(kind, data);
  }
}

/**
 * The message shown to the user for an error of the given kind.
 *
 * @param {string} kind
 * @param {object} data
 * @returns {string}
 */
function errorMessage(kind, data) {
  switch (kind) {
    case 'unknown-color-mode':
      return `Unknown PASTEL_COLOR_MODE value (${data.mode})`;
    case 'color-parse-error':
      return `Could not parse color '${data.color}'`;
    case 'color-invalid-utf8':
      return 'Color input contains invalid UTF8';
    case 'could-not-read-from-stdin':
      return 'Could not read color from standard input';
    case 'color-arg-required':
      return (
        "A color argument needs to be provided on the command line or via a pipe. " +
        "Call this command again with '-h' or '--help' to get more information."
      );
    case 'could-not-parse-number':
      return `Could not parse number '${data.number}'`;
    case 'stdout-closed':
      return 'Output pipe has been closed';
    case 'gradient-number-must-be-larger-than-one':
      return 'The specified color count must be larger than one';
    case 'gradient-color-count-must-be-larger-than-one':
      return 'The number of color arguments must be larger than one';
    case 'distinct-color-count-must-be-larger-than-one':
      return 'The number of colors must be larger than one';
    case 'distinct-color-fixed-colors-cannot-be-more-than-count':
      return 'The number of fixed colors must be smaller than the total number of colors';
    case 'color-picker-execution-error':
      return `Error while running color picker '${data.name}'`;
    case 'no-color-picker-found':
      return (
        "Could not find any external color picker tool. See 'pastel pick --help' for more information."
      );
    case 'io-error':
      return `I/O error: ${data.error}`;
    default:
    return kind;
  }
}

/**
 * Convert an exception raised by a color mode check into a `PastelError`.
 *
 * @param {unknown} error
 * @returns {PastelError}
 */
export function toPastelError(error) {
  if (error instanceof UnknownColorModeError) {
    return new PastelError('unknown-color-mode', { mode: error.mode });
  }
  // A write to a closed pipe is not an error, like the original's
  // `From<io::Error>` maps `BrokenPipe` to `StdoutClosed`.
  if (error instanceof Error && error.code === 'EPIPE') {
    return new PastelError('stdout-closed');
  }
  const message = error instanceof Error ? error.message : String(error);
  return new PastelError('io-error', { error: message });
}
