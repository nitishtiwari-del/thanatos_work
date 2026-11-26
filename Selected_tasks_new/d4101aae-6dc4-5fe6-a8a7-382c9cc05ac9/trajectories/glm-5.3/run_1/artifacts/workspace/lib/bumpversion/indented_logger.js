/**
 * A logger adapter that adds an indent to the beginning of each message,
 * mirroring `bumpversion/indented_logger.py`.
 */

const { getRootLogger } = require("./ui.js");

/** The current indent level, shared across loggers. */
let currentIndent = 0;

/**
 * A logger that prepends the indent to each message.
 */
class IndentedLoggerAdapter {
  /**
   * @param {string} name The logger name.
   * @param {number} [depth] The number of indent characters per level.
   * @param {string} [indentChar] The indent character.
   * @param {boolean} [reset] Whether to reset the indent level to zero.
   */
  constructor(name, depth = 2, indentChar = " ", reset = false) {
    this.name = name;
    this._depth = depth;
    this._indentChar = indentChar;
    if (reset) this.reset();
  }

  /**
   * The current indent level.
   */
  get currentIndent() {
    return currentIndent;
  }

  /**
   * Increase the indent level.
   *
   * @param {number} [amount] The amount.
   */
  indent(amount = 1) {
    currentIndent += amount;
  }

  /**
   * Decrease the indent level.
   *
   * @param {number} [amount] The amount.
   */
  dedent(amount = 1) {
    currentIndent = Math.max(0, currentIndent - amount);
  }

  /**
   * Reset the indent level to zero.
   */
  reset() {
    currentIndent = 0;
  }

  /**
   * The indent string.
   */
  get indentStr() {
    return this._indentChar.repeat(this._depth).repeat(currentIndent);
  }

  /**
   * Log a message at the DEBUG level.
   *
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments.
   */
  debug(msg, ...args) {
    this.log("DEBUG", msg, args);
  }

  /**
   * Log a message at the INFO level.
   *
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments.
   */
  info(msg, ...args) {
    this.log("INFO", msg, args);
  }

  /**
   * Log a message at the WARNING level.
   *
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments.
   */
  warning(msg, ...args) {
    this.log("WARNING", msg, args);
  }

  /**
   * Log a message at the ERROR level.
   *
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments.
   */
  error(msg, ...args) {
    this.log("ERROR", msg, args);
  }

  /**
   * Log a message at the CRITICAL level.
   *
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments.
   */
  critical(msg, ...args) {
    this.log("CRITICAL", msg, args);
  }

  /**
   * Log a message at the ERROR level, like `logging.exception`, with the
   * exception recorded for the traceback handlers.
   *
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments.
   */
  exception(msg, ...args) {
    this.log("ERROR", msg, args);
  }

  /**
   * Log a message at a level, applying the indent, like `process` and the
   * `%(message)s` format.
   *
   * The port passes the positional arguments as a single array, mirroring
   * Python's `logger.info(msg, *args)`.
   *
   * @param {string} level The level.
   * @param {string} msg The message.
   * @param {*[]} [args] The positional arguments for `%`-formatting.
   */
  log(level, msg, args = []) {
    const positional = args.length === 1 && Array.isArray(args[0]) ? args[0] : args;
    getRootLogger().emit(level, this.indentStr + msg, positional, this.name);
  }
}

module.exports = {
  IndentedLoggerAdapter,
  getCurrentIndent: () => currentIndent,
  setCurrentIndent: (value) => {
    currentIndent = value;
  },
};
