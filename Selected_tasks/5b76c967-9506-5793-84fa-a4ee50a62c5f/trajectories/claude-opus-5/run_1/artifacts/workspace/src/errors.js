// Every user-facing runtime error message lives here.
//
// `recoverable` errors are the ones the Rust version modelled as `VividError`; `preview` replaces
// the style of an entry that fails with one of them by "0".  `fatal` errors are the ones the Rust
// version reached through `panic!`: they always abort the run.

export const RECOVERABLE = 'recoverable';
export const FATAL = 'fatal';

export class VividError extends Error {
  constructor(message, kind = RECOVERABLE) {
    super(message);
    this.name = 'VividError';
    this.kind = kind;
  }

  isRecoverable() {
    return this.kind === RECOVERABLE;
  }
}

export function ioError(message) {
  return new VividError(message);
}

export function yamlParsingError(info, line, column) {
  return new VividError(`${info} at line ${line} column ${column + 1}`);
}

export function unexpectedYamlType() {
  return new VividError('Unexpected type in YAML file.');
}

// Reached by `panic!` in the Rust version: a 'foreground', 'background' or 'font-style' value of
// an unsupported YAML type.
export function unexpectedYamlTypeFatal() {
  return new VividError('Unexpected type in YAML file.', FATAL);
}

export function colorParseError(colorString) {
  return new VividError(`Could not parse color string '${colorString}'.`);
}

export function duplicateFileType(fileType) {
  return new VividError(`Duplicate file type '${fileType}'.`);
}

export function couldNotLoadDatabaseFrom(path) {
  return new VividError(`Could not load filetypes database from '${path}'.`);
}

export function couldNotFindTheme(name) {
  return new VividError(`Could not find theme '${name}'.`);
}

export function couldNotLoadTheme(path) {
  return new VividError(`Could not load theme '${path}'.`);
}

export function noThemeProvided() {
  return new VividError('Argument not optional: [theme]. Try `vivid themes` for a list');
}

export function emptyThemeFile() {
  return new VividError('Theme file is empty');
}

export function couldNotFindStyleFor(category) {
  return new VividError(`Could not find style for category '${category}'`);
}

export function unknownColor(color) {
  return new VividError(`Unknown color '${color}'`);
}

export function invalidFileName(fileName) {
  return new VividError(`Invalid file name '${fileName}'`);
}

// Reached by `panic!` in the Rust version: indexing the table of ANSI font styles.
export function unknownFontStyle(name) {
  return new VividError(`Unknown font style '${name}'`, FATAL);
}
