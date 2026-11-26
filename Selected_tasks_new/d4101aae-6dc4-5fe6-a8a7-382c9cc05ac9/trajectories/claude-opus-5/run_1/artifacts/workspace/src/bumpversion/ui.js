"use strict";

const { Text } = require("../rich/text");
const { Table } = require("../rich/table");
const { Renderables } = require("../rich/render");
const { Console } = require("../rich/console");
const { pyRepr, pyStr } = require("../py/repr");

/** Python logging levels. */
const LEVELS = { NOTSET: 0, DEBUG: 10, INFO: 20, WARNING: 30, ERROR: 40, CRITICAL: 50 };

const VERBOSITY = {
  0: LEVELS.WARNING,
  1: LEVELS.INFO,
  2: LEVELS.DEBUG,
  3: LEVELS.DEBUG,
};

const state = {
  level: LEVELS.WARNING,
  configured: false,
  currentIndent: 0,
  console: null,
};

/**
 * Apply Python's `%` string formatting for logging messages.
 *
 * @param {string} message The format string.
 * @param {Array} args The arguments.
 * @returns {string} The formatted message.
 */
function percentFormat(message, args) {
  if (!args.length) return message;
  let index = 0;
  return message.replace(/%(?:\((\w+)\))?([-+ #0]*)(\d+)?(?:\.(\d+))?([srdifg%])/g, (match, _name, _flags, _width, _prec, kind) => {
    if (kind === "%") return "%";
    const value = args[index++];
    if (kind === "r") return pyRepr(value);
    if (kind === "d" || kind === "i") return typeof value === "bigint" ? value.toString() : String(Math.trunc(Number(value)));
    if (kind === "f" || kind === "g") return String(value);
    return pyStr(value);
  });
}

/**
 * Write a log record through rich's logging handler.
 *
 * @param {string} message The already formatted message.
 */
function emitRich(message) {
  if (state.console === null) state.console = new Console();
  const table = Table.grid({ padding: [0, 1] });
  table.expand = true;
  table.addColumn({ ratio: 1, overflow: "fold" });
  table.addRow(new Renderables([new Text(message)]));
  const lines = table.renderLines({ maxWidth: state.console.width });
  process.stdout.write(lines.map((line) => line + "\n").join(""));
}

/** A logger that adds an indent to the beginning of each message. */
class IndentedLoggerAdapter {
  /**
   * @param {string} name The logger name.
   * @param {number} [depth] Number of `indentChar` per indent level.
   * @param {string} [indentChar] The character used for indenting.
   */
  constructor(name, depth = 2, indentChar = " ") {
    this.name = name;
    this.depth = depth;
    this.indentChar = indentChar;
  }

  /** @returns {number} The current indent level. */
  get currentIndent() {
    return state.currentIndent;
  }

  /** Increase the indent level. */
  indent(amount = 1) {
    state.currentIndent += amount;
  }

  /** Decrease the indent level. */
  dedent(amount = 1) {
    state.currentIndent = Math.max(0, state.currentIndent - amount);
  }

  /** Reset the indent level to zero. */
  reset() {
    state.currentIndent = 0;
  }

  /** @returns {string} The current indent string. */
  get indentStr() {
    return this.indentChar.repeat(this.depth).repeat(state.currentIndent);
  }

  /** Log a message at the given level. */
  log(level, message, ...args) {
    if (level < state.level) return;
    const text = this.indentStr + percentFormat(message, args);
    if (!state.configured) {
      if (level >= LEVELS.WARNING) process.stderr.write(text + "\n");
      return;
    }
    emitRich(text);
  }

  /** Log a debug message. */
  debug(message, ...args) {
    this.log(LEVELS.DEBUG, message, ...args);
  }

  /** Log an info message. */
  info(message, ...args) {
    this.log(LEVELS.INFO, message, ...args);
  }

  /** Log a warning message. */
  warning(message, ...args) {
    this.log(LEVELS.WARNING, message, ...args);
  }

  /** Log an error message. */
  error(message, ...args) {
    this.log(LEVELS.ERROR, message, ...args);
  }

  /** Log an error message for an exception. */
  exception(message, ...args) {
    this.log(LEVELS.ERROR, message, ...args);
  }
}

/**
 * Get a logger with indentation.
 *
 * @param {string} name The logger name.
 * @returns {IndentedLoggerAdapter} The logger.
 */
function getIndentedLogger(name) {
  return new IndentedLoggerAdapter(name);
}

/**
 * Configure logging for the given verbosity.
 *
 * @param {number|bigint} [verbose] The verbosity level.
 */
function setupLogging(verbose = 0) {
  const level = Number(verbose);
  state.level = VERBOSITY[level] ?? VERBOSITY[3];
  state.configured = true;
  state.console = new Console();
}

/**
 * Echo a message to stdout.
 *
 * @param {string} msg The message.
 */
function printInfo(msg) {
  let out = msg;
  if (pyTruthy(msg) && typeof msg !== "string") out = pyStr(msg);
  if (!pyTruthy(out)) out = "";
  process.stdout.write(`${out}\n`);
}

/**
 * Python's truthiness, used by `click.echo`.
 *
 * @param {*} value The value to test.
 * @returns {boolean} `true` when Python would consider the value true.
 */
function pyTruthy(value) {
  if (value === null || value === undefined || value === false) return false;
  if (value === 0 || value === 0n || value === "") return false;
  if (Array.isArray(value)) return value.length > 0;
  if (value && typeof value === "object" && typeof value.length === "number") return value.length > 0;
  return true;
}

/**
 * Raise an error and exit.
 *
 * @param {string} msg The message.
 */
function printError(msg) {
  const { UsageError } = require("../click/errors");
  throw new UsageError(msg);
}

/**
 * Echo a warning panel to stderr.
 *
 * @param {string} msg The message.
 */
function printWarning(msg) {
  const { formatWarning } = require("../click/richhelp");
  process.stderr.write(formatWarning(msg));
}

module.exports = {
  pyTruthy,
  LEVELS,
  VERBOSITY,
  IndentedLoggerAdapter,
  getIndentedLogger,
  setupLogging,
  printInfo,
  printError,
  printWarning,
  percentFormat,
  loggingState: state,
};
