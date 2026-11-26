/**
 * The load and store logic shared by every entry point of the package.
 * @module core
 */

import { badConfigDirectory, ConfyError, kinds } from './errors.js';
import * as io from './io.js';
import { configurationFilePath } from './paths.js';
import { defaultValue, requireSchema } from './schema.js';
import { debugStr, pathParent } from './rust.js';

/**
 * The behaviour every entry point needs from its format module.
 * @typedef {Object} FormatModule
 * @property {string} EXTENSION - The file extension of the format.
 * @property {(value: unknown, schema: import('./schema.js').Schema) => string} serialize
 *           Encode a value as the format's text.
 * @property {(text: string, schema: import('./schema.js').Schema) => unknown} parse
 *           Decode a document into a value checked against the schema.
 * @property {string} badDataKind - The `ConfyError` kind of a decoding error.
 * @property {string} badDataMessage - The `Display` text of a decoding error.
 * @property {string} serializeErrorKind - The `ConfyError` kind of an encoding
 * error.
 * @property {string} serializeErrorMessage - The `Display` text of an encoding
 * error.
 */

/**
 * Wrap a thrown value that is not an `Error`, so every `source` is one.
 * @param {unknown} error - The value the format threw.
 * @returns {Error} The error to carry as `source`.
 */
function wrapError(error) {
  if (error instanceof Error) {
    return error;
  }
  return new Error(String(error));
}

/**
 * Build the API of one entry point around a format module.
 *
 * The entry points re-export these as their own named functions.
 * @param {FormatModule} format - The format the entry point uses.
 * @returns {Object} The API of the entry point.
 */
export function createApi(format) {
  return {
    /** @type {string} The file extension of the format. */
    EXTENSION: format.EXTENSION,

    /**
     * Load an application configuration from disk.
     * @param {string} appName - The application name.
     * @param {string | null | undefined} configName - The configuration name.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @returns {unknown} The configuration value.
     */
    load(appName, configName, schema) {
      return loadPath(configurationFilePath(format.EXTENSION, appName, configName), schema);
    },

    /**
     * Load an application configuration from a specified path.
     * @param {string} path - The file to load.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @returns {unknown} The configuration value.
     */
    loadPath,

    /**
     * Load a configuration, storing `op`'s result when the file is missing or
     * cannot be decoded.
     * @param {string} path - The file to load.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @param {() => unknown} op - The provider of a fallback value.
     * @returns {unknown} The configuration value.
     */
    loadOrElse,

    /**
     * Save changes made to a configuration object.
     * @param {string} appName - The application name.
     * @param {string | null | undefined} configName - The configuration name.
     * @param {unknown} value - The value to store.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @returns {void}
     */
    store(appName, configName, value, schema) {
      storePath(configurationFilePath(format.EXTENSION, appName, configName), value, schema);
    },

    /**
     * Save changes made to a configuration object with file permissions.
     * @param {string} appName - The application name.
     * @param {string | null | undefined} configName - The configuration name.
     * @param {unknown} value - The value to store.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @param {number} mode - The numeric file mode to apply.
     * @returns {void}
     */
    storePerms(appName, configName, value, schema, mode) {
      storePathPerms(
        configurationFilePath(format.EXTENSION, appName, configName),
        value,
        schema,
        mode,
      );
    },

    /**
     * Save changes made to a configuration object at a specified path.
     * @param {string} path - The file to write.
     * @param {unknown} value - The value to store.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @returns {void}
     */
    storePath,

    /**
     * Save changes made to a configuration object at a specified path with
     * file permissions.
     * @param {string} path - The file to write.
     * @param {unknown} value - The value to store.
     * @param {import('./schema.js').Schema} schema - The schema of the value.
     * @param {number} mode - The numeric file mode to apply.
     * @returns {void}
     */
    storePathPerms,

    /**
     * Get the configuration file path used by `load` and `store`.
     * @param {string} appName - The application name.
     * @param {string | null | undefined} configName - The configuration name.
     * @returns {string} The configuration file path.
     */
    getConfigurationFilePath(appName, configName) {
      return configurationFilePath(format.EXTENSION, appName, configName);
    },
  };

  /**
   * Load a configuration from a path, storing the default when it is missing.
   * @param {string} path - The file to load.
   * @param {import('./schema.js').Schema} schemaArg - The schema of the value.
   * @returns {unknown} The configuration value.
   */
  function loadPath(path, schemaArg) {
    const schema = requireSchema(schemaArg);
    let fd;
    try {
      fd = io.openRead(path);
    } catch (error) {
      if (io.isNotFound(error)) {
        const parent = pathParent(path);
        if (parent !== null) {
          io.createDirAll(parent);
        }
        const value = defaultValue(schema);
        storePath(path, value, schema);
        return value;
      }
      if (error instanceof ConfyError) {
        throw error;
      }
      throw new ConfyError(kinds.GENERAL_LOAD_ERROR, 'Failed to load configuration file', error);
    }
    const text = readOpenedFile(fd);
    return decodeText(text, schema);
  }

  /**
   * Read the whole contents of an open file, or fail the way reading a
   * configuration file does.
   * @param {number} fd - The open file descriptor.
   * @returns {string} The contents of the file.
   */
  function readOpenedFile(fd) {
    try {
      return io.readAll(fd);
    } catch (error) {
      if (error instanceof ConfyError) {
        throw error;
      }
      throw new ConfyError(kinds.READ_CONFIGURATION_FILE_ERROR, 'Failed to read configuration file', error);
    } finally {
      io.close(fd);
    }
  }

  /**
   * Load a configuration, falling back to `op` when the file cannot be read
   * or decoded.
   * @param {string} path - The file to load.
   * @param {import('./schema.js').Schema} schemaArg - The schema of the value.
   * @param {() => unknown} op - The provider of a fallback value.
   * @returns {unknown} The configuration value.
   */
  function loadOrElse(path, schemaArg, op) {
    const schema = requireSchema(schemaArg);
    let text = null;
    let missing = false;
    let fd;
    try {
      fd = io.openRead(path);
    } catch (error) {
      if (io.isNotFound(error)) {
        missing = true;
      } else if (error instanceof ConfyError) {
        throw error;
      } else {
        throw new ConfyError(kinds.GENERAL_LOAD_ERROR, 'Failed to load configuration file', error);
      }
    }
    if (!missing) {
      try {
        text = io.readAll(fd);
      } catch {
        // A file that cannot be read falls back to `op`, like the crate does.
      } finally {
        io.close(fd);
      }
      try {
        return decodeText(text, schema);
      } catch (error) {
        if (error instanceof ConfyError && error.kind !== format.badDataKind) {
          throw error;
        }
        // The file exists but cannot be decoded: fall back to `op`.
      }
    }
    const value = op();
    const parent = pathParent(path);
    if (parent !== null) {
      io.createDirAll(parent);
    }
    storePath(path, value, schema);
    return value;
  }

  /**
   * Decode a document against a schema.
   * @param {string} text - The document to decode.
   * @param {import('./schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   */
  function decodeText(text, schema) {
    try {
      return format.parse(text, schema);
    } catch (error) {
      if (error instanceof ConfyError) {
        throw error;
      }
      throw new ConfyError(format.badDataKind, format.badDataMessage, wrapError(error));
    }
  }

  /**
   * Save a configuration at a path.
   * @param {string} path - The file to write.
   * @param {unknown} value - The value to store.
   * @param {import('./schema.js').Schema} schemaArg - The schema of the value.
   * @returns {void}
   */
  function storePath(path, value, schemaArg) {
    return doStore(path, value, schemaArg, undefined);
  }

  /**
   * Save a configuration at a path, applying file permissions.
   * @param {string} path - The file to write.
   * @param {unknown} value - The value to store.
   * @param {import('./schema.js').Schema} schemaArg - The schema of the value.
   * @param {number} mode - The numeric file mode to apply.
   * @returns {void}
   */
  function storePathPerms(path, value, schemaArg, mode) {
    return doStore(path, value, schemaArg, mode);
  }

  /**
   * The shared store implementation: resolve the directory, create it, encode
   * the value, then open, permission and write the file.
   * @param {string} path - The file to write.
   * @param {unknown} value - The value to store.
   * @param {import('./schema.js').Schema} schemaArg - The schema of the value.
   * @param {number | undefined} mode - The numeric file mode to apply.
   * @returns {void}
   */
  function doStore(path, value, schemaArg, mode) {
    const schema = requireSchema(schemaArg);
    const configDir = pathParent(path);
    if (configDir === null) {
      throw badConfigDirectory(`${debugStr(path)} is a root or prefix`);
    }
    io.createDirAll(configDir);

    let text;
    try {
      text = format.serialize(value, schema);
    } catch (error) {
      if (error instanceof ConfyError) {
        throw error;
      }
      throw new ConfyError(format.serializeErrorKind, format.serializeErrorMessage, wrapError(error));
    }

    let fd;
    try {
      fd = io.openWrite(path);
    } catch (error) {
      throw new ConfyError(kinds.OPEN_CONFIGURATION_FILE_ERROR, 'Failed to open configuration file', error);
    }
    try {
      if (mode !== undefined) {
        try {
          io.setPermissions(fd, mode);
        } catch (error) {
          throw new ConfyError(
            kinds.SET_PERMISSIONS_FILE_ERROR,
            'Failed to set configuration file permissions',
            error,
          );
        }
      }
      try {
        io.writeAll(fd, text);
      } catch (error) {
        throw new ConfyError(
          kinds.WRITE_CONFIGURATION_FILE_ERROR,
          'Failed to write configuration file',
          error,
        );
      }
    } finally {
      io.close(fd);
    }
  }
}
