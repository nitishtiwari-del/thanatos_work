"use strict";

const { pyRepr } = require("../py/repr");
const { getCloseMatches } = require("../py/difflib");

/** Base class for exceptions that click handles and reports to the user. */
class ClickException extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "ClickException";
    this.message = message;
    this.exitCode = 1;
  }

  /** @returns {string} The message shown to the user. */
  formatMessage() {
    return this.message;
  }
}

/** An error that also shows the command usage. */
class UsageError extends ClickException {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context the error happened in.
   */
  constructor(message, ctx = null) {
    super(message);
    this.name = "UsageError";
    this.exitCode = 2;
    this.ctx = ctx || null;
  }
}

/** An invalid value was passed for a parameter. */
class BadParameter extends UsageError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   * @param {object|null} [param] The parameter.
   * @param {string|null} [paramHint] An explicit hint shown instead of the parameter.
   */
  constructor(message, ctx = null, param = null, paramHint = null) {
    super(message, ctx);
    this.name = "BadParameter";
    this.param = param;
    this.paramHint = paramHint;
  }

  /** @returns {string} The message shown to the user. */
  formatMessage() {
    let hint;
    if (this.paramHint !== null) hint = this.paramHint;
    else if (this.param) hint = this.param.getErrorHint();
    else return `Invalid value: ${this.message}`;
    return `Invalid value for ${hint}: ${this.message}`;
  }
}

/** A required parameter was not provided. */
class MissingParameter extends BadParameter {
  /**
   * @param {string} message The error message.
   * @param {object|null} ctx The click context.
   * @param {object|null} param The parameter.
   * @param {string|null} [paramType] The kind of parameter, e.g. `option`.
   */
  constructor(message, ctx, param, paramType = null) {
    super(message || "", ctx, param);
    this.name = "MissingParameter";
    this.paramType = paramType;
  }

  /** @returns {string} The message shown to the user. */
  formatMessage() {
    const paramType = this.paramType || (this.param ? this.param.paramTypeName : "parameter");
    const hint = this.param ? this.param.getErrorHint() : null;
    let missing;
    if (paramType === "argument") missing = "Missing argument";
    else if (paramType === "option") missing = "Missing option";
    else if (paramType === "parameter") missing = "Missing parameter";
    else missing = `Missing ${paramType}`;
    const messagePart = this.message ? ` ${this.message}` : "";
    return `${missing} ${hint}.${messagePart}`;
  }
}

/** An unknown option was used. */
class NoSuchOption extends UsageError {
  /**
   * @param {string} optionName The option name.
   * @param {string|null} [message] An explicit message.
   * @param {string[]|null} [possibilities] Known option names used for suggestions.
   * @param {object|null} [ctx] The click context.
   */
  constructor(optionName, message = null, possibilities = null, ctx = null) {
    super(message === null ? `No such option: ${optionName}` : message, ctx);
    if (message === null) this.message = `No such option ${pyRepr(optionName)}.`;
    this.name = "NoSuchOption";
    this.optionName = optionName;
    this.possibilities = possibilities && possibilities.length ? getCloseMatches(optionName, possibilities) : null;
  }

  /** @returns {string} The message shown to the user. */
  formatMessage() {
    if (!this.possibilities || !this.possibilities.length) return this.message;
    return `${this.message} ${formatPossibilities(this.possibilities)}`;
  }
}

/** An unknown subcommand was used. */
class NoSuchCommand extends UsageError {
  /**
   * @param {string} commandName The command name.
   * @param {string|null} [message] An explicit message.
   * @param {string[]|null} [possibilities] Known command names used for suggestions.
   * @param {object|null} [ctx] The click context.
   */
  constructor(commandName, message = null, possibilities = null, ctx = null) {
    super(message === null ? `No such command ${pyRepr(commandName)}.` : message, ctx);
    this.name = "NoSuchCommand";
    this.commandName = commandName;
    this.possibilities = possibilities && possibilities.length ? getCloseMatches(commandName, possibilities) : null;
  }

  /** @returns {string} The message shown to the user. */
  formatMessage() {
    if (!this.possibilities || !this.possibilities.length) return this.message;
    return `${this.message} ${formatPossibilities(this.possibilities)}`;
  }
}

/** An option was used in an invalid way. */
class BadOptionUsage extends UsageError {
  /**
   * @param {string} optionName The option name.
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(optionName, message, ctx = null) {
    super(message, ctx);
    this.name = "BadOptionUsage";
    this.optionName = optionName;
  }
}

/** An argument was used in an invalid way. */
class BadArgumentUsage extends UsageError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "BadArgumentUsage";
  }
}

/** Raised when a group is invoked without a subcommand. */
class NoArgsIsHelpError extends UsageError {
  /** @param {object} ctx The click context, whose help text becomes the message. */
  constructor(ctx) {
    super(ctx.getHelp(), ctx);
    this.name = "NoArgsIsHelpError";
  }
}

/** Signals that the program should exit with a status code. */
class Exit extends Error {
  /** @param {number} [code] The exit status. */
  constructor(code = 0) {
    super(`Exit(${code})`);
    this.name = "Exit";
    this.exitCode = code;
  }
}

/**
 * Format the "Did you mean" hint exactly as click does.
 *
 * @param {string[]} possibilities The close matches.
 * @returns {string} The formatted hint.
 */
function formatPossibilities(possibilities) {
  const sorted = possibilities.slice().sort();
  const possibilityStr = sorted.map((item) => pyRepr(item)).join(", ");
  if (sorted.length === 1) return `Did you mean ${possibilityStr}?`;
  return `(Did you mean one of: ${possibilityStr}?)`;
}

/**
 * Join parameter hints the way click does.
 *
 * @param {string|string[]|null} paramHint The hint or hints.
 * @returns {string|null} The joined hint.
 */
function joinParamHints(paramHint) {
  if (paramHint !== null && paramHint !== undefined && typeof paramHint !== "string") {
    return paramHint.map((item) => pyRepr(item)).join(" / ");
  }
  return paramHint;
}

module.exports = {
  ClickException,
  UsageError,
  BadParameter,
  MissingParameter,
  NoSuchOption,
  NoSuchCommand,
  BadOptionUsage,
  BadArgumentUsage,
  NoArgsIsHelpError,
  Exit,
  formatPossibilities,
  joinParamHints,
};
