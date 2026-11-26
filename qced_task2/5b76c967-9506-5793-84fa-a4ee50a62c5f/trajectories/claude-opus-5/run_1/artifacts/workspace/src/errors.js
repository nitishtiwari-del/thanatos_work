// All user-facing runtime error messages of vivid (`src/error.rs` of the original).

import { describeOsError } from './os-error.js';

export class VividError extends Error {
  /**
   * `fatal` marks the errors that replace a crash of the original: `preview`
   * falls back to the style `0` for the other ones, but not for these.
   */
  constructor(message, fatal = false) {
    super(message);
    this.name = 'VividError';
    this.fatal = fatal;
  }
}

export const VividErrors = {
  /** An error of the operating system, rendered like Rust's `io::Error`. */
  io: (cause) => new VividError(describeOsError(cause)),

  /** A YAML scanner or parser error, rendered like yaml-rust's `ScanError`. */
  yamlParsing: (scanError) => new VividError(scanError.message),

  unexpectedYamlType: () => new VividError('Unexpected type in YAML file.'),

  /** A `font-style`, `foreground` or `background` value of the wrong type. */
  invalidStyleValue: () => new VividError('Unexpected type in YAML file.', true),

  colorParse: (colorString) => new VividError(`Could not parse color string '${colorString}'.`),

  duplicateFileType: (filetype) => new VividError(`Duplicate file type '${filetype}'.`),

  couldNotLoadDatabaseFrom: (path) =>
    new VividError(`Could not load filetypes database from '${path}'.`),

  couldNotFindTheme: (name) => new VividError(`Could not find theme '${name}'.`),

  couldNotLoadTheme: (path) => new VividError(`Could not load theme '${path}'.`),

  noThemeProvided: () =>
    new VividError('Argument not optional: [theme]. Try `vivid themes` for a list'),

  emptyThemeFile: () => new VividError('Theme file is empty'),

  couldNotFindStyleFor: (category) =>
    new VividError(`Could not find style for category '${category}'`),

  unknownColor: (color) => new VividError(`Unknown color '${color}'`),

  invalidFileName: (fileName) => new VividError(`Invalid file name '${fileName}'`),

  unknownFontStyle: (name) => new VividError(`Unknown font style '${name}'`, true),
};
