/**
 * The `confy/basic-toml` entry point: boilerplate-free configuration management in the
 * basic TOML format.
 * @module basic-toml
 */

import { createApi } from './core.js';
import {
  EXTENSION as formatExtension,
  badDataKind,
  badDataMessage,
  parse,
  serialize,
  serializeErrorKind,
  serializeErrorMessage,
} from './formats/basic-toml.js';

export { ConfyError } from './errors.js';
export { ConfigStrategy, changeConfigStrategy } from './strategy.js';
export { t } from './schema.js';

/**
 * The ready-made API of this entry point.
 */
const api = createApi({
  EXTENSION: formatExtension,
  badDataKind,
  badDataMessage,
  serializeErrorKind,
  serializeErrorMessage,
  parse,
  serialize,
});

/**
 * The file extension the entry point stores its documents with.
 * @type {string}
 */
export const EXTENSION = formatExtension;

/**
 * Load an application configuration from disk.
 * @param {string} appName - The application name.
 * @param {string | null | undefined} configName - The configuration name.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The configuration value.
 */
export const load = api.load;

/**
 * Load an application configuration from a specified path.
 * @param {string} path - The file to load.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The configuration value.
 */
export const loadPath = api.loadPath;

/**
 * Load a configuration, storing `op`'s result when the file is missing or
 * cannot be decoded.
 * @param {string} path - The file to load.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @param {() => unknown} op - The provider of a fallback value.
 * @returns {unknown} The configuration value.
 */
export const loadOrElse = api.loadOrElse;

/**
 * Save changes made to a configuration object.
 * @param {string} appName - The application name.
 * @param {string | null | undefined} configName - The configuration name.
 * @param {unknown} value - The value to store.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @returns {void}
 */
export const store = api.store;

/**
 * Save changes made to a configuration object with file permissions.
 * @param {string} appName - The application name.
 * @param {string | null | undefined} configName - The configuration name.
 * @param {unknown} value - The value to store.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @param {number} mode - The numeric file mode to apply.
 * @returns {void}
 */
export const storePerms = api.storePerms;

/**
 * Save changes made to a configuration object at a specified path.
 * @param {string} path - The file to write.
 * @param {unknown} value - The value to store.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @returns {void}
 */
export const storePath = api.storePath;

/**
 * Save changes made to a configuration object at a specified path with file
 * permissions.
 * @param {string} path - The file to write.
 * @param {unknown} value - The value to store.
 * @param {import('./schema.js').Schema} schema - The schema of the value.
 * @param {number} mode - The numeric file mode to apply.
 * @returns {void}
 */
export const storePathPerms = api.storePathPerms;

/**
 * Get the configuration file path used by `load` and `store`.
 * @param {string} appName - The application name.
 * @param {string | null | undefined} configName - The configuration name.
 * @returns {string} The configuration file path.
 */
export const getConfigurationFilePath = api.getConfigurationFilePath;
