// Port of src/error.rs: the user-facing runtime error messages, in one place.

// The original's crash paths (panics) are mapped to errors; `fatal` marks
// them so that `preview`, which swallows regular style errors, still fails.
export class VividError {
  constructor(kind, ...args) {
    this.name = 'VividError';
    this.kind = kind;
    this.args = args;
    this.fatal = false;
  }

  // `impl Display for VividError`
  message() {
    switch (this.kind) {
      case 'IoError':
      case 'YamlParsingError':
        return this.args[0];
      case 'UnexpectedYamlType':
        return 'Unexpected type in YAML file.';
      case 'ColorParseError':
        return `Could not parse color string '${this.args[0]}'.`;
      case 'DuplicateFileType':
        return `Duplicate file type '${this.args[0]}'.`;
      case 'CouldNotLoadDatabaseFrom':
        return `Could not load filetypes database from '${this.args[0]}'.`;
      case 'CouldNotFindTheme':
        return `Could not find theme '${this.args[0]}'.`;
      case 'CouldNotLoadTheme':
        return `Could not load theme '${this.args[0]}'.`;
      case 'NoThemeProvided':
        return 'Argument not optional: [theme]. Try `vivid themes` for a list';
      case 'EmptyThemeFile':
        return 'Theme file is empty';
      case 'CouldNotFindStyleFor':
        return `Could not find style for category '${this.args[0]}'`;
      case 'UnknownColor':
        return `Unknown color '${this.args[0]}'`;
      case 'UnknownFontStyle':
        return `Unknown font style '${this.args[0]}'`;
      case 'InvalidFileName':
        return `Invalid file name '${this.args[0]}'`;
      case 'CouldNotGetHomeDirectory':
        return 'Could not get home directory';
      default:
        return `Unknown error: ${this.kind}`;
    }
  }
}

// The errors the original produces by panicking.
export function fatalVividError(kind, ...args) {
  const err = new VividError(kind, ...args);
  err.fatal = true;
  return err;
}
