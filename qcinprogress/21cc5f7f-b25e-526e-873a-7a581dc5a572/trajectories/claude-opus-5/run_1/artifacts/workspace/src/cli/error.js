// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/** The kinds of failure pastel itself reports. */
export const PastelErrorKind = Object.freeze({
  UnknownColorMode: 'UnknownColorMode',
  ColorParseError: 'ColorParseError',
  ColorInvalidUTF8: 'ColorInvalidUTF8',
  CouldNotReadFromStdin: 'CouldNotReadFromStdin',
  ColorArgRequired: 'ColorArgRequired',
  CouldNotParseNumber: 'CouldNotParseNumber',
  StdoutClosed: 'StdoutClosed',
  GradientNumberMustBeLargerThanOne: 'GradientNumberMustBeLargerThanOne',
  GradientColorCountMustBeLargerThanOne: 'GradientColorCountMustBeLargerThanOne',
  DistinctColorCountMustBeLargerThanOne: 'DistinctColorCountMustBeLargerThanOne',
  DistinctColorFixedColorsCannotBeMoreThanCount:
    'DistinctColorFixedColorsCannotBeMoreThanCount',
  ColorPickerExecutionError: 'ColorPickerExecutionError',
  NoColorPickerFound: 'NoColorPickerFound',
  IoError: 'IoError',
});

/** An error raised by pastel itself, as opposed to by argument parsing. */
export class PastelError extends Error {
  /**
   * @param {string} kind one of the {@link PastelErrorKind} values
   * @param {string} [detail] the value the message interpolates
   */
  constructor(kind, detail = '') {
    super(kind);
    this.name = 'PastelError';
    /** @type {string} */
    this.kind = kind;
    /** @type {string} */
    this.detail = detail;
    this.message = this.describe();
  }

  /** @returns {string} the message shown to the user */
  describe() {
    switch (this.kind) {
      case PastelErrorKind.UnknownColorMode:
        return `Unknown PASTEL_COLOR_MODE value (${this.detail})`;
      case PastelErrorKind.ColorParseError:
        return `Could not parse color '${this.detail}'`;
      case PastelErrorKind.ColorInvalidUTF8:
        return 'Color input contains invalid UTF8';
      case PastelErrorKind.CouldNotReadFromStdin:
        return 'Could not read color from standard input';
      case PastelErrorKind.ColorArgRequired:
        return (
          'A color argument needs to be provided on the command line or via a pipe. ' +
          "Call this command again with '-h' or '--help' to get more information."
        );
      case PastelErrorKind.CouldNotParseNumber:
        return `Could not parse number '${this.detail}'`;
      case PastelErrorKind.StdoutClosed:
        return 'Output pipe has been closed';
      case PastelErrorKind.GradientNumberMustBeLargerThanOne:
        return 'The specified color count must be larger than one';
      case PastelErrorKind.GradientColorCountMustBeLargerThanOne:
        return 'The number of color arguments must be larger than one';
      case PastelErrorKind.DistinctColorCountMustBeLargerThanOne:
        return 'The number of colors must be larger than one';
      case PastelErrorKind.DistinctColorFixedColorsCannotBeMoreThanCount:
        return 'The number of fixed colors must be smaller than the total number of colors';
      case PastelErrorKind.ColorPickerExecutionError:
        return `Error while running color picker '${this.detail}'`;
      case PastelErrorKind.NoColorPickerFound:
        return (
          'Could not find any external color picker tool. ' +
          "See 'pastel pick --help' for more information."
        );
      default:
        return `I/O error: ${this.detail}`;
    }
  }
}
