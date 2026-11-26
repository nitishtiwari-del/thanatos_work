/**
 * The configuration directory strategies and their shared state.
 * @module strategy
 */

/**
 * The strategies confy uses to place configuration files.
 *
 * `App` is the default and uses the XDG directories on Linux and macOS. The
 * value of each strategy is the name of the Rust variant.
 * @readonly
 * @enum {string}
 */
export const ConfigStrategy = Object.freeze({
  App: 'App',
  Native: 'Native',
});

/** @type {string} The strategy used by all entry points of the package. */
let currentStrategy = ConfigStrategy.App;

/**
 * Change the strategy used to place configuration files.
 *
 * The default is the `App` strategy. The change applies to every entry point
 * of the package.
 * @param {string} strategy - `ConfigStrategy.App` or `ConfigStrategy.Native`.
 * @returns {void}
 */
export function changeConfigStrategy(strategy) {
  if (strategy !== ConfigStrategy.App && strategy !== ConfigStrategy.Native) {
    throw new TypeError(
      `expected 'App' or 'Native', got ${strategy === null || strategy === undefined ? String(strategy) : typeof strategy === 'string' ? `'${strategy}'` : String(strategy)}`,
    );
  }
  currentStrategy = strategy;
}

/**
 * Read the strategy currently in use.
 * @returns {string} `ConfigStrategy.App` or `ConfigStrategy.Native`.
 */
export function currentConfigStrategy() {
  return currentStrategy;
}
