import { DotenvEntry } from "./dotenv-entry.js";
import { DotenvParser } from "./internal/dotenv-parser.js";
import { DotenvReader } from "./internal/dotenv-reader.js";
import { unmodifiableSet } from "./internal/jdk/collections.js";
import { getenv, getenvEntries, setProperty } from "./system.js";

/**
 * Builds and loads a Dotenv instance.
 * @see Dotenv.configure
 */
export class DotenvBuilder {
  #filename = ".env";
  #directoryPath = "./";
  #systemProperties = false;
  #throwIfMissing = true;
  #throwIfMalformed = true;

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
   * Sets each environment variable as a system property.
   * @returns {DotenvBuilder} this builder
   */
  systemProperties() {
    this.#systemProperties = true;
    return this;
  }

  /**
   * Loads the contents of .env into the virtual environment.
   * @returns {DotenvImpl} a new loaded Dotenv instance
   * @throws {DotenvException} when an error occurs
   */
  load() {
    const reader = new DotenvParser(
      new DotenvReader(this.#directoryPath, this.#filename),
      this.#throwIfMissing,
      this.#throwIfMalformed,
    );
    const env = reader.parse();
    if (this.#systemProperties) {
      for (const entry of env) {
        setProperty(entry.getKey(), entry.getValue());
      }
    }

    return new DotenvImpl(env);
  }
}

/** A loaded set of environment variables. */
class DotenvImpl {
  #envVars;
  #set;
  #setInFile;

  constructor(env) {
    const envVarsInFile = new Map();
    for (const entry of env) {
      envVarsInFile.set(entry.getKey(), entry.getValue());
    }

    this.#envVars = new Map(envVarsInFile);
    for (const [key, value] of getenvEntries()) {
      this.#envVars.set(key, value);
    }

    const toEntries = (map) =>
      unmodifiableSet(
        Array.from(map, ([key, value]) => new DotenvEntry(key, value)),
      );
    this.#set = toEntries(this.#envVars);
    this.#setInFile = toEntries(envVarsInFile);
  }

  /**
   * Returns the set of entries for all environment variables, or only for those
   * declared in the .env file when a filter is given.
   * @param {object} [filter] e.g. Dotenv.Filter.DECLARED_IN_ENV_FILE
   * @returns {Set<DotenvEntry>} the matching entries
   */
  entries(filter) {
    return filter === undefined || filter === null ? this.#set : this.#setInFile;
  }

  /**
   * Retrieves the value of the environment variable specified by key. If the key
   * does not exist, the default value is returned, which is null unless given.
   * @param {string} key the environment variable
   * @param {string} [defaultValue] the default value to return
   * @returns {string|null} the value of the environment variable or default value
   */
  get(key, defaultValue = null) {
    const fromHost = getenv(key);
    const value =
      fromHost === null
        ? this.#envVars.has(key)
          ? this.#envVars.get(key)
          : null
        : fromHost;
    return value === null ? defaultValue : value;
  }
}
