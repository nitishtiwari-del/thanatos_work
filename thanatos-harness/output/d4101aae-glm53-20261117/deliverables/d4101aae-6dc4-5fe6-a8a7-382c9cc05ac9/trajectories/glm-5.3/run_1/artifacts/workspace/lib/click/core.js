const { getCloseMatches } = require("../py/difflib.js");

/**
 * A focused port of click 8.5's parameter parser and command dispatch.
 *
 * Mirrors the behaviour the CLI depends on: option/argument parsing (including
 * short option bundling, `--opt=value` forms and unknown-option handling),
 * environment variable sourcing, defaults, type conversion with click's error
 * messages, and command groups with subcommand resolution and suggestions.
 */

/**
 * Sentinel for "no value provided".
 */
const UNSET = Symbol("unset");

/**
 * Raised for usage errors; mirrors click's exception hierarchy.
 */
class ClickException extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.message = message;
    this.exitCode = 1;
  }
}

/**
 * Usage errors print the usage line and a hint before the error.
 */
class UsageError extends ClickException {
  /**
   * @param {string} message The error message.
   * @param {Context} [ctx] The context the error occurred in.
   */
  constructor(message, ctx = null) {
    super(message);
    this.exitCode = 2;
    this.ctx = ctx;
  }
}

/**
 * Raised for a bad parameter value.
 */
class BadParameter extends UsageError {
  /**
   * @param {string} message The error message.
   * @param {object} [opts] Options.
   * @param {Context} [opts.ctx] The context.
   * @param {Parameter} [opts.param] The offending parameter.
   * @param {string|Array<string>} [opts.paramHint] A custom parameter hint.
   */
  constructor(message, { ctx = null, param = null, paramHint = null } = {}) {
    super(message, ctx);
    this.param = param;
    this.paramHint = paramHint;
  }

  /**
   * Format the message with the parameter hint, like click's BadParameter.
   *
   * @returns {string} The formatted message.
   */
  formatMessage() {
    let paramHint = this.paramHint;
    if (paramHint !== null) {
      // kept as-is
    } else if (this.param !== null && this.param !== undefined) {
      paramHint = this.param.getErrorHint(this.ctx);
    } else {
      return `Invalid value: ${this.message}`;
    }
    if (Array.isArray(paramHint)) {
      paramHint = paramHint.map((x) => pyRepr(x)).join(" / ");
    }
    return `Invalid value for ${paramHint}: ${this.message}`;
  }
}

/**
 * Raised for a bad option usage (wrong option name or missing value).
 */
class BadOptionUsage extends UsageError {
  /**
   * @param {string} optionName The option name.
   * @param {string} message The error message.
   * @param {Context} [ctx] The context.
   */
  constructor(optionName, message, ctx = null) {
    super(message, ctx);
    this.optionName = optionName;
  }
}

/**
 * Raised for a bad argument usage.
 */
class BadArgumentUsage extends UsageError {}

/**
 * Python's repr of a string: prefers single quotes, switches to double quotes
 * when the string contains a single quote (and no double quote).
 *
 * @param {string} value The string.
 * @returns {string} The repr.
 */
function pyRepr(value) {
  if (value.includes("'") && !value.includes('"')) {
    return `"${value}"`;
  }
  return `'${value}'`;
}

/**
 * Format click's "Did you mean" suggestion.
 *
 * @param {Array<string>} possibilities The close matches.
 * @returns {string} The suggestion text.
 */
function formatPossibilities(possibilities) {
  const possibilityStr = [...possibilities].sort().map((p) => pyRepr(p)).join(", ");
  if (possibilities.length === 1) {
    return `Did you mean ${possibilityStr}?`;
  }
  return `(Did you mean one of: ${possibilityStr}?)`;
}

/**
 * Raised when an option or command is not known.
 */
class NoSuchOption extends UsageError {
  /**
   * @param {string} optionName The option name.
   * @param {string} [message] A custom message.
   * @param {Array<string>|null} [possibilities] Known options for suggestions.
   * @param {Context} [ctx] The context.
   */
  constructor(optionName, message = null, possibilities = null, ctx = null) {
    if (message === null) {
      message = `No such option '${optionName}'.`;
    }
    super(message, ctx);
    this.optionName = optionName;
    this.possibilities =
      possibilities && possibilities.length ? getCloseMatches(optionName, possibilities) : null;
  }

  /**
   * Format the message with suggestions.
   *
   * @returns {string} The formatted message.
   */
  formatMessage() {
    if (!this.possibilities || this.possibilities.length === 0) return this.message;
    return `${this.message} ${formatPossibilities(this.possibilities)}`;
  }
}

/**
 * Raised when a command is not known.
 */
class NoSuchCommand extends UsageError {
  /**
   * @param {string} commandName The command name.
   * @param {string} [message] A custom message.
   * @param {Array<string>|null} [possibilities] Known commands for suggestions.
   * @param {Context} [ctx] The context.
   */
  constructor(commandName, message = null, possibilities = null, ctx = null) {
    if (message === null) {
      message = `No such command '${commandName}'.`;
    }
    super(message, ctx);
    this.commandName = commandName;
    this.possibilities =
      possibilities && possibilities.length ? getCloseMatches(commandName, possibilities) : null;
  }

  /**
   * Format the message with suggestions.
   *
   * @returns {string} The formatted message.
   */
  formatMessage() {
    if (!this.possibilities || this.possibilities.length === 0) return this.message;
    return `${this.message} ${formatPossibilities(this.possibilities)}`;
  }
}

/**
 * Raised when a parameter is required but missing.
 */
class MissingParameter extends BadParameter {
  /**
   * @param {object} [opts] Options.
   * @param {string|null} [opts.message] A message.
   * @param {Context} [opts.ctx] The context.
   * @param {Parameter} [opts.param] The parameter.
   * @param {string|null} [opts.paramType] A parameter type name.
   */
  constructor({ message = null, ctx = null, param = null, paramType = null } = {}) {
    super(message || "", { ctx, param });
    this.paramType = paramType;
  }

  /**
   * Format the message, mirroring click's MissingParameter.
   *
   * @returns {string} The formatted message.
   */
  formatMessage() {
    let paramHint = this.paramHint;
    if (paramHint === null && this.param !== null && this.param !== undefined) {
      paramHint = this.param.getErrorHint(this.ctx);
    }
    if (Array.isArray(paramHint)) {
      paramHint = paramHint.map((x) => pyRepr(x)).join(" / ");
    }
    paramHint = paramHint ? ` ${paramHint}` : "";

    let paramType = this.paramType;
    if (paramType === null && this.param !== null && this.param !== undefined) {
      paramType = this.param.paramTypeName;
    }
    let missing;
    if (paramType === "argument") missing = "Missing argument";
    else if (paramType === "option") missing = "Missing option";
    else if (paramType === "parameter") missing = "Missing parameter";
    else missing = `Missing ${paramType}`;

    let msg = this.message;
    if (this.param !== null && this.param !== undefined) {
      const msgExtra = this.param.type.getMissingMessage
        ? this.param.type.getMissingMessage(this.param, this.ctx)
        : null;
      if (msgExtra) {
        msg = msg ? `${msg}. ${msgExtra}` : msgExtra;
      }
    }
    msg = msg ? ` ${msg}` : "";
    return `${missing}${paramHint}.${msg}`;
  }
}

/**
 * Raised by ctx.exit() to signal an exit code.
 */
class Exit extends Error {
  /**
   * @param {number} code The exit code.
   */
  constructor(code = 0) {
    super("Exit");
    this.exitCode = code;
  }
}

/**
 * Raised when a command receives no arguments and no-args-is-help is enabled.
 */
class NoArgsIsHelpError extends UsageError {
  /**
   * @param {Context} ctx The context.
   */
  constructor(ctx) {
    super(ctx.getHelp(), ctx);
  }
}


module.exports = {
  BadArgumentUsage,
  BadOptionUsage,
  BadParameter,
  ClickException,
  Exit,
  MissingParameter,
  NoArgsIsHelpError,
  NoSuchCommand,
  NoSuchOption,
  UNSET,
  UsageError,
  getCloseMatches,
  pyRepr,
};
