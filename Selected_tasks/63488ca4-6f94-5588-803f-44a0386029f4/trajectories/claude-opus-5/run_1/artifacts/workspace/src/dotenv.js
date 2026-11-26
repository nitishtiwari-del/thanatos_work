import { DotenvBuilder } from "./dotenv-builder.js";

/** A dotenv entry filter. */
const Filter = Object.freeze({
  /** Filter matching only environment variables declared in the .env file. */
  DECLARED_IN_ENV_FILE: Object.freeze({
    toString: () => "DECLARED_IN_ENV_FILE",
  }),
});

/**
 * Creates and configures a new Dotenv instance.
 */
export class Dotenv {
  static Filter = Filter;

  /**
   * Configures a new Dotenv instance.
   * @returns {DotenvBuilder} a new builder
   */
  static configure() {
    return new DotenvBuilder();
  }

  /**
   * Creates and loads a Dotenv instance with default options.
   * @returns {object} a new loaded Dotenv instance
   */
  static load() {
    return new DotenvBuilder().load();
  }
}
