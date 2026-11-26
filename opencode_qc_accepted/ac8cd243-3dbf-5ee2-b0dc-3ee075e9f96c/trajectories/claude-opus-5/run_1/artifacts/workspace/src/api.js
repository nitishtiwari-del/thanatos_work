import { badConfigDirectory, confyError } from './errors.js';
import { FormatError } from './formats/encode.js';
import {
  closeFile,
  createDirAll,
  openRead,
  openWrite,
  readToString,
  setMode,
  writeAll,
} from './fsops.js';
import { RustIoError } from './ioerror.js';
import { applicationConfigDirectory } from './paths.js';
import { parentOf, joinPath, rustDebugString } from './rustpath.js';
import { defaultValue, requireSchema } from './schema.js';

const DEFAULT_CONFIG_NAME = 'default-config';

/**
 * Build the load and store functions of an entry point.
 *
 * All four entry points share this logic; they only differ in the format they
 * hand in.
 */
export function createApi(format) {
  function decodeFile(path, schema) {
    const file = openRead(path);
    try {
      let text;
      try {
        text = readToString(file);
      } catch (error) {
        throw confyError('ReadConfigurationFileError', error);
      }
      try {
        return format.deserialize(text, schema);
      } catch (error) {
        if (error instanceof FormatError) {
          throw confyError(format.badDataKind, error);
        }
        throw error;
      }
    } finally {
      closeFile(file);
    }
  }

  function createParentDirectories(path) {
    const parent = parentOf(path);
    if (parent === null) {
      return;
    }
    try {
      createDirAll(parent);
    } catch (error) {
      throw confyError('DirectoryCreationFailed', error);
    }
  }

  function doStore(path, cfg, schema, mode) {
    requireSchema(schema);
    if (typeof path !== 'string') {
      throw new TypeError('a configuration file path must be a string');
    }
    if (parentOf(path) === null) {
      throw badConfigDirectory(`${rustDebugString(path)} is a root or prefix`);
    }
    createParentDirectories(path);

    let text;
    try {
      text = format.serialize(cfg, schema);
    } catch (error) {
      if (error instanceof FormatError) {
        throw confyError(format.serializeErrorKind, error);
      }
      throw error;
    }

    let file;
    try {
      file = openWrite(path);
    } catch (error) {
      throw confyError('OpenConfigurationFileError', error);
    }
    try {
      if (mode !== undefined) {
        try {
          setMode(file, mode);
        } catch (error) {
          throw confyError('SetPermissionsFileError', error);
        }
      }
      try {
        writeAll(file, text);
      } catch (error) {
        throw confyError('WriteConfigurationFileError', error);
      }
    } finally {
      closeFile(file);
    }
  }

  /**
   * Get the configuration file path used by `load` and `store`.
   *
   * This is useful if you want to show where the configuration file is to your
   * user.
   */
  function getConfigurationFilePath(appName, configName) {
    const name = configName === null || configName === undefined ? DEFAULT_CONFIG_NAME : configName;
    return joinPath(applicationConfigDirectory(appName), `${name}.${format.extension}`);
  }

  /**
   * Load an application configuration from a specified path.
   *
   * A new configuration file is created with the schema's default value if none
   * exists.
   */
  function loadPath(path, schema) {
    requireSchema(schema);
    try {
      return decodeFile(path, schema);
    } catch (error) {
      if (error instanceof RustIoError && error.kind === 'ENOENT') {
        createParentDirectories(path);
        const cfg = defaultValue(schema);
        storePath(path, cfg, schema);
        return cfg;
      }
      if (error instanceof RustIoError) {
        throw confyError('GeneralLoadError', error);
      }
      throw error;
    }
  }

  /**
   * Load an application configuration from disk.
   *
   * A new configuration file is created with the schema's default value if none
   * exists.
   */
  function load(appName, configName, schema) {
    requireSchema(schema);
    return loadPath(getConfigurationFilePath(appName, configName), schema);
  }

  /**
   * Load an application configuration from a specified path.
   *
   * A new configuration file is created with `op`'s result if none exists or if
   * the file content cannot be read or decoded.
   */
  function loadOrElse(path, schema, op) {
    requireSchema(schema);
    if (typeof op !== 'function') {
      throw new TypeError('loadOrElse needs a function to build the fallback configuration');
    }
    const loadValue = () => {
      const cfg = op();
      createParentDirectories(path);
      storePath(path, cfg, schema);
      return cfg;
    };

    let file;
    try {
      file = openRead(path);
    } catch (error) {
      if (error instanceof RustIoError && error.kind === 'ENOENT') {
        return loadValue();
      }
      if (error instanceof RustIoError) {
        throw confyError('GeneralLoadError', error);
      }
      throw error;
    }
    try {
      return format.deserialize(readToString(file), schema);
    } catch (error) {
      if (error instanceof RustIoError || error instanceof FormatError) {
        return loadValue();
      }
      throw error;
    } finally {
      closeFile(file);
    }
  }

  /**
   * Save changes made to a configuration object at a specified path.
   *
   * The file is created if it does not exist yet.
   */
  function storePath(path, cfg, schema) {
    doStore(path, cfg, schema, undefined);
  }

  /**
   * Save changes made to a configuration object at a specified path, giving the
   * file the mode `perms`.
   */
  function storePathPerms(path, cfg, schema, perms) {
    doStore(path, cfg, schema, perms);
  }

  /** Save changes made to a configuration object. */
  function store(appName, configName, cfg, schema) {
    storePath(getConfigurationFilePath(appName, configName), cfg, schema);
  }

  /** Save changes made to a configuration object, giving the file the mode `perms`. */
  function storePerms(appName, configName, cfg, schema, perms) {
    storePathPerms(getConfigurationFilePath(appName, configName), cfg, schema, perms);
  }

  return {
    getConfigurationFilePath,
    load,
    loadOrElse,
    loadPath,
    store,
    storePath,
    storePathPerms,
    storePerms,
  };
}
