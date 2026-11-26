/**
 * The error type of the confy package.
 * @module errors
 */

/**
 * The kinds of failure the package can encounter, mirroring the Rust
 * `ConfyError` variants. The value is the Rust variant name.
 * @enum {string}
 */
export const kinds = {
  BAD_TOML_DATA: 'BadTomlData',
  BAD_YAML_DATA: 'BadYamlData',
  BAD_RON_DATA: 'BadRonData',
  DIRECTORY_CREATION_FAILED: 'DirectoryCreationFailed',
  GENERAL_LOAD_ERROR: 'GeneralLoadError',
  BAD_CONFIG_DIRECTORY: 'BadConfigDirectory',
  SERIALIZE_TOML_ERROR: 'SerializeTomlError',
  SERIALIZE_YAML_ERROR: 'SerializeYamlError',
  SERIALIZE_RON_ERROR: 'SerializeRonError',
  WRITE_CONFIGURATION_FILE_ERROR: 'WriteConfigurationFileError',
  READ_CONFIGURATION_FILE_ERROR: 'ReadConfigurationFileError',
  OPEN_CONFIGURATION_FILE_ERROR: 'OpenConfigurationFileError',
  SET_PERMISSIONS_FILE_ERROR: 'SetPermissionsFileError',
};

/**
 * The errors the confy package can encounter.
 *
 * The `kind` is the name of the Rust `ConfyError` variant and `message` its
 * `Display` text. Every kind except `BadConfigDirectory` carries the underlying
 * failure as `source`.
 * @extends Error
 */
export class ConfyError extends Error {
  /**
   * Create a confy error.
   * @param {string} kind - One of the variant names in `kinds`.
   * @param {string} message - The `Display` text of the Rust variant.
   * @param {Error | null} [source] - The underlying failure, if any.
   */
  constructor(kind, message, source = null) {
    super(message);
    this.name = 'ConfyError';
    this.kind = kind;
    this.source = source;
  }
}

/**
 * Create an error whose message is prefixed like the Rust
 * `Bad configuration directory: <detail>` variant.
 * @param {string} detail - The detail of the bad directory.
 * @returns {ConfyError} The ready-made error.
 */
export function badConfigDirectory(detail) {
  return new ConfyError(
    kinds.BAD_CONFIG_DIRECTORY,
    `Bad configuration directory: ${detail}`,
    null,
  );
}
