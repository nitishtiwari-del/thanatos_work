/**
 * A key value pair representing an environment variable and its value.
 */
export class DotenvEntry {
  #key;
  #value;

  /**
   * Creates a new dotenv entry using the provided key and value.
   * @param {string} key the dotenv entry name
   * @param {string} value the dotenv entry value
   */
  constructor(key, value) {
    this.#key = key;
    this.#value = value;
  }

  /** Returns the key for the entry. */
  getKey() {
    return this.#key;
  }

  /** Returns the value for the entry. */
  getValue() {
    return this.#value;
  }

  toString() {
    return `${this.#key}=${this.#value}`;
  }
}
