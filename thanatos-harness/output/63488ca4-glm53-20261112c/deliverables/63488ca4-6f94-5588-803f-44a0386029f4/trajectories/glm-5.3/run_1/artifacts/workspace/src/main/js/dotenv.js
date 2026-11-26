/**
 * dotenv
 * copyright 2021 - Carmine DiMascio
 * license - Apache 2.0
 *
 * A dependency-free ES module that loads environment variables from a `.env`
 * file, behaving like dotenv-java 3.2.0 on the JVM.
 */

import { read } from "./internal/dotenv-reader.js";
import { parse } from "./internal/dotenv-parser.js";
import { DotenvException, UnsupportedOperationException } from "./internal/dotenv-exceptions.js";
import { JdkIOException } from "./internal/jdk-exceptions.js";
import {
  setClasspathRoots,
  addClasspathRoot,
  clearClasspathRoots,
  classpathRoots,
} from "./internal/resource-roots.js";

/**
 * A key value pair representing an environment variable and its value.
 */
export class DotenvEntry {
  /**
   * Creates a new dotenv entry using the provided key and value
   * @param {string} key the dotenv entry name
   * @param {string} value the dotenv entry value
   */
  constructor(key, value) {
    this.key = key;
    this.value = value;
  }

  /** Returns the key for the {@link DotenvEntry} */
  getKey() {
    return this.key;
  }

  /** Returns the value for the {@link DotenvEntry} */
  getValue() {
    return this.value;
  }

  toString() {
    return this.key + "=" + this.value;
  }
}

/** A dotenv entry filter. */
const Filter = {
  /** Filter matching only environment variables declared in the .env file */
  DECLARED_IN_ENV_FILE: "DECLARED_IN_ENV_FILE",
};

/**
 * A loaded dotenv: the environment variables from the host environment and the
 * .env file, and the ones declared in the file.
 */
class DotenvImpl {
  /**
   * @param {DotenvEntry[]} envVars the entries parsed from the .env file
   */
  constructor(envVars) {
    // Duplicate keys keep the last value, as the original's toMap merge does
    const envVarsInFile = new Map();
    for (const entry of envVars) {
      envVarsInFile.set(entry.key, entry.value);
    }

    // Environment variables in the host environment override the file's
    const envVarsMap = new Map(envVarsInFile);
    for (const [key, value] of Object.entries(process.env)) {
      envVarsMap.set(key, value);
    }

    this.envVars = envVarsMap;
    this.set = unmodifiableSet([...envVarsMap].map(([key, value]) => new DotenvEntry(key, value)));
    this.setInFile = unmodifiableSet(
      [...envVarsInFile].map(([key, value]) => new DotenvEntry(key, value))
    );
  }

  /**
   * Returns the set of {@link DotenvEntry}s for all environment variables, or
   * the set matching the given filter.
   *
   * @param {string} [filter] the filter e.g. `Dotenv.Filter.DECLARED_IN_ENV_FILE`
   * @returns {Set<DotenvEntry>}
   */
  entries(filter) {
    if (arguments.length === 0 || filter === null || filter === undefined) {
      return this.set;
    }
    return this.setInFile;
  }

  /**
   * Retrieves the value of the environment variable specified by key, or the
   * default value when the key does not exist.
   *
   * @param {string} key the environment variable
   * @param {string} [defaultValue] the default value to return
   * @returns {string|null} the value of the environment variable
   */
  get(key, defaultValue) {
    const value = this.get0(key);
    if (arguments.length >= 2) {
      return value === null ? defaultValue : value;
    }
    return value;
  }

  /** The original's `get(String)`: the host environment first, then the file. */
  get0(key) {
    const value = process.env[key];
    return value === undefined ? (this.envVars.has(key) ? this.envVars.get(key) : null) : value;
  }
}

/**
 * Builds and loads a {@link Dotenv} instance.
 * @see Dotenv.configure
 */
export class DotenvBuilder {
  /** @param {string} [directory] the directory containing the .env file */
  constructor(directory) {
    this.#directoryPath = directory ?? "./";
    this.#filename = ".env";
    this.#systemProperties = false;
    this.#throwIfMissing = true;
    this.#throwIfMalformed = true;
  }

  /**
   * Sets the directory containing the .env file.
   * @param {string} path the directory containing the .env file
   * @returns {DotenvBuilder} this builder
   */
  directory(path) {
    this.#directoryPath = path;
    return this;
  }

  /**
   * Sets the name of the .env file. The default is .env.
   * @param {string} name the filename
   * @returns {DotenvBuilder} this builder
   */
  filename(name) {
    this.#filename = name;
    return this;
  }

  /**
   * Does not throw an exception when .env is missing.
   * @returns {DotenvBuilder} this builder
   */
  ignoreIfMissing() {
    this.#throwIfMissing = false;
    return this;
  }

  /**
   * Does not throw an exception when .env is malformed.
   * @returns {DotenvBuilder} this builder
   */
  ignoreIfMalformed() {
    this.#throwIfMalformed = false;
    return this;
  }

  /**
   * Sets each environment variable as system properties.
   * @returns {DotenvBuilder} this builder
   */
  systemProperties() {
    this.#systemProperties = true;
    return this;
  }

  /**
   * Load the contents of .env into the virtual environment.
   * @returns {DotenvImpl} a new dotenv instance
   * @throws {DotenvException} when an error occurs
   */
  load() {
    let lines;
    try {
      lines = read(this.#directoryPath, this.#filename);
    } catch (e) {
      // `DotenvParser.lines()`: a missing file is ignored only when
      // `ignoreIfMissing` was given; an IOException is always wrapped
      if (e instanceof DotenvException && !this.#throwIfMissing) {
        lines = [];
      } else if (e instanceof JdkIOException) {
        throw new DotenvException(e);
      } else {
        throw e;
      }
    }
    const env = parse(lines, this.#throwIfMalformed);
    if (this.#systemProperties) {
      for (const entry of env) {
        setSystemProperty(entry.key, entry.value);
      }
    }
    return new DotenvImpl(env);
  }

  #directoryPath;
  #filename;
  #systemProperties;
  #throwIfMissing;
  #throwIfMalformed;
}

/**
 * Creates and configures new dotenv instances.
 */
export const Dotenv = {
  /** A dotenv entry filter */
  Filter,

  /**
   * Configures a new dotenv instance
   * @returns {DotenvBuilder} a new builder
   */
  configure() {
    return new DotenvBuilder();
  },

  /**
   * Creates and loads a dotenv instance with default options
   * @returns {DotenvImpl} a new dotenv instance
   */
  load() {
    return new DotenvBuilder().load();
  },
};

/**
 * An unmodifiable set of {@link DotenvEntry}s: `add`, `delete` and `clear`
 * throw `UnsupportedOperationException`, as the original's
 * `Collections.unmodifiableSet` does.
 */
class UnmodifiableEntrySet extends Set {
  /**
   * @param {Iterable<DotenvEntry>} entries
   */
  constructor(entries) {
    super();
    for (const entry of entries) {
      super.add(entry);
    }
  }

  add() {
    throw new UnsupportedOperationException();
  }

  delete() {
    throw new UnsupportedOperationException();
  }

  clear() {
    throw new UnsupportedOperationException();
  }
}

/** Creates the unmodifiable set for the entries. */
function unmodifiableSet(entries) {
  return new UnmodifiableEntrySet(entries);
}

/** The system properties, which the `systemProperties` option writes to. */
const systemProperties = new Map();

/**
 * Retrieves the system property indicated by the specified key, or `null` when
 * it is unset.
 * @param {string} key the name of the system property
 * @returns {string|null}
 */
export function getProperty(key) {
  return systemProperties.has(key) ? systemProperties.get(key) : null;
}

/**
 * Sets the system property indicated by the specified key, returning the
 * previous value, or `null` when there was none.
 * @param {string} key the name of the system property
 * @param {string} value the value of the system property
 * @returns {string|null} the previous value
 */
export function setProperty(key, value) {
  return setSystemProperty(key, value);
}

/**
 * Removes the system property indicated by the specified key, returning the
 * previous value, or `null` when there was none.
 * @param {string} key the name of the system property
 * @returns {string|null} the previous value
 */
export function clearProperty(key) {
  const previous = systemProperties.has(key) ? systemProperties.get(key) : null;
  systemProperties.delete(key);
  return previous;
}

function setSystemProperty(key, value) {
  const previous = systemProperties.has(key) ? systemProperties.get(key) : null;
  systemProperties.set(key, value);
  return previous;
}

export {
  DotenvException,
  UnsupportedOperationException,
  setClasspathRoots,
  addClasspathRoot,
  clearClasspathRoots,
  classpathRoots,
};
