/**
 * Utilities for user interface: logging setup, info, error and warning output,
 * mirroring `bumpversion/ui.py` on top of a port of rich's logging handler.
 */

const { Console, Padding } = require("../rich/renderables.js");
const { Text } = require("../rich/text.js");
const { Table } = require("../rich/table.js");
const { UsageError } = require("../click/core.js");

/** The verbosity levels and their log format. */
const VERBOSITY = [
  ["WARNING", "%(message)s"],
  ["INFO", "%(message)s"],
  ["DEBUG", "%(message)s"],
  ["DEBUG", "%(message)s %(pathname)s:%(lineno)d"],
];

/** The console used for logging output (stdout, as rich's global console). */
const logConsole = new Console();

/** The console used for warnings and errors (stderr). */
const errConsole = new Console({ file: process.stderr });

/**
 * The root logger, mirroring Python's root logger with a rich handler.
 *
 * Python's `logging.basicConfig` installs one handler on the root logger; the
 * `IndentedLoggerAdapter` prepends the indent before the message is formatted.
 */
class RootLogger {
  constructor() {
    this.level = "WARNING";
    this.format = "%(message)s";
    /** The handlers receiving each record, like Python's logging handlers. */
    this.handlers = [
      {
        emit: (record) => {
          this.printRecord(record);
        },
      },
    ];
  }

  /**
   * Print a record as rich's logging handler does.
   *
   * @param {{level: string, message: string, name: string}} record The record.
   */
  printRecord(record) {
    const table = new Table({ grid: true, padding: [0, 1], expand: true });
    table.addColumn({ ratio: 1, overflow: "fold" });
    table.addRow([new Text(record.message)]);
    logConsole.print(table);
  }

  /**
   * Set the logger's level.
   *
   * @param {string} level The level name.
   */
  setLevel(level) {
    this.level = level;
  }

  /**
   * Whether a level is enabled.
   *
   * A `forcedLevel` set by a test replaces the configured level for the
   * duration of the capture, like pytest's `caplog.set_level`.
   *
   * @param {string} level The level name.
   * @returns {boolean} Whether it is enabled.
   */
  isEnabledFor(level) {
    const order = ["DEBUG", "INFO", "WARNING", "ERROR", "CRITICAL"];
    const effective = this.forcedLevel !== undefined ? this.forcedLevel : this.level;
    return order.indexOf(level) >= order.indexOf(effective);
  }

  /**
   * Emit a log record, like `RichHandler.emit` with no time, level or path.
   *
   * @param {string} level The level name.
   * @param {string} message The formatted message.
   * @param {*[]} [args] Positional arguments for `%`-style formatting.
   * @param {string} [name] The logger name.
   */
  emit(level, message, args = [], name = "root") {
    if (!this.isEnabledFor(level)) return;
    let text = message;
    if (args.length > 0) {
      text = pyPercentFormat(message, args);
    }
    const record = { name, level, levelno: LEVEL_NUMBERS[level] ?? 0, message: text };
    for (const handler of this.handlers) {
      handler.emit(record);
    }
  }
}

/** Python's logging level numbers. */
const LEVEL_NUMBERS = { DEBUG: 10, INFO: 20, WARNING: 30, ERROR: 40, CRITICAL: 50 };

/** The root logger singleton. */
const rootLogger = new RootLogger();

/**
 * Apply Python's `%`-style formatting to a log message.
 *
 * @param {string} message The format string.
 * @param {*[]} args The arguments.
 * @returns {string} The formatted message.
 */
function pyPercentFormat(message, args) {
  let index = 0;
  return message.replace(/%[sdr]|%%/g, (token) => {
    if (token === "%%") return "%";
    const value = args[index];
    index += 1;
    if (token === "%r") return pyRepr(value);
    if (token === "%d") return String(parseInt(value, 10));
    return String(value);
  });
}

/**
 * Python's `repr` for the values that reach log messages.
 *
 * @param {*} value The value.
 * @returns {string} The representation.
 */
function pyRepr(value) {
  if (value === null) return "None";
  if (typeof value === "string") return `'${value}'`;
  if (typeof value === "object" && typeof value.pyRepr === "function") return value.pyRepr();
  return String(value);
}

/**
 * Get a logger that adds an indent to each message.
 *
 * @param {string} name The logger name.
 * @returns {object} The indented logger.
 */
function getIndentedLogger(name) {
  const { IndentedLoggerAdapter } = require("./indented_logger.js");
  return new IndentedLoggerAdapter(name);
}

/**
 * Configure the logging, like `setup_logging`.
 *
 * @param {number} [verbose] The verbosity level.
 */
function setupLogging(verbose = 0) {
  const [verbosity, logFormat] = VERBOSITY[Math.min(verbose, 3)];
  rootLogger.setLevel(verbosity);
  rootLogger.format = logFormat;
  const { setCurrentIndent } = require("./indented_logger.js");
  setCurrentIndent(0);
}

/**
 * The root logger used by the indented logger adapters.
 *
 * @returns {RootLogger} The logger.
 */
function getRootLogger() {
  return rootLogger;
}

/**
 * Echo a message to the console, like `click.secho`. Values are converted with
 * Python's `str`, and `None` prints as an empty line, as click's echo does.
 *
 * @param {*} msg The message.
 */
function printInfo(msg) {
  const { pyStr } = require("../py/values.js");
  const text = msg === null || msg === undefined ? "" : pyStr(msg);
  process.stdout.write(`${text}\n`);
}

/**
 * Raise a usage error, like `print_error`.
 *
 * @param {string} msg The message.
 */
function printError(msg) {
  throw new UsageError(msg);
}

/**
 * Echo a warning panel to stderr, like `print_warning`.
 *
 * @param {string} msg The message.
 */
function printWarning(msg) {
  const { getWarningPanel } = require("../click/rich-click.js");
  errConsole.print(getWarningPanel(msg, "Warning"));
}

module.exports = {
  errConsole,
  getIndentedLogger,
  getRootLogger,
  logConsole,
  printError,
  printInfo,
  printWarning,
  setupLogging,
};
