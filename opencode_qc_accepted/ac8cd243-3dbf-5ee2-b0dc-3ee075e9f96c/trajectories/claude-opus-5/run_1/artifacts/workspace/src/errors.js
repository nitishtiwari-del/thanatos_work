const MESSAGES = {
  BadTomlData: 'Bad TOML data',
  BadYamlData: 'Bad YAML data',
  BadRonData: 'Bad RON data',
  DirectoryCreationFailed: 'Failed to create directory',
  GeneralLoadError: 'Failed to load configuration file',
  SerializeTomlError: 'Failed to serialize configuration data into TOML',
  SerializeYamlError: 'Failed to serialize configuration data into YAML',
  SerializeRonError: 'Failed to serialize configuration data into RON',
  WriteConfigurationFileError: 'Failed to write configuration file',
  ReadConfigurationFileError: 'Failed to read configuration file',
  OpenConfigurationFileError: 'Failed to open configuration file',
  SetPermissionsFileError: 'Failed to set configuration file permissions',
};

/**
 * The errors confy can encounter.
 *
 * `kind` names the failure (the variant name of the original Rust enum) and
 * `source` holds the underlying error, except for `BadConfigDirectory`, which
 * carries all of its detail in the message.
 */
export class ConfyError extends Error {
  constructor(kind, message, source) {
    super(message, source === undefined ? undefined : { cause: source });
    this.name = 'ConfyError';
    this.kind = kind;
    if (source !== undefined) {
      this.source = source;
    }
  }
}

/** Build a `ConfyError` of `kind` wrapping the error that caused it. */
export function confyError(kind, source) {
  return new ConfyError(kind, MESSAGES[kind], source);
}

/** Build the `BadConfigDirectory` error, the only kind without a source. */
export function badConfigDirectory(detail) {
  return new ConfyError('BadConfigDirectory', `Bad configuration directory: ${detail}`);
}
