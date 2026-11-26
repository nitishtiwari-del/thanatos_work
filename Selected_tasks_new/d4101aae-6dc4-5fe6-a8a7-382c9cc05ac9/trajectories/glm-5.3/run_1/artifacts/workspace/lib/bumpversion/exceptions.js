/**
 * Custom exceptions for bump-my-version, mirroring `bumpversion/exceptions.py`.
 */

const { UsageError } = require("../click/core.js");

/**
 * The base class for all bump-my-version exception types.
 */
class BumpVersionError extends UsageError {
  /**
   * @param {string} message The error message.
   * @param {object} [ctx] The click context, if any.
   */
  constructor(message, ctx = null) {
    super(message);
    this.name = "BumpVersionError";
    this.message = message;
    this.ctx = ctx;
  }
}

/** A version format cannot represent a version. */
class FormattingError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "FormattingError";
  }
}

/** A part required for a version format is empty. */
class MissingValueError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "MissingValueError";
  }
}

/** The working directory is dirty, and it is not allowed. */
class DirtyWorkingDirectoryError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "DirtyWorkingDirectoryError";
  }
}

/** The VCS does not support signed tags. */
class SignedTagsError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "SignedTagsError";
  }
}

/** A version number was not found in a source file. */
class VersionNotFoundError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "VersionNotFoundError";
  }
}

/** The specified part (e.g. 'bugfix') was not found. */
class InvalidVersionPartError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "InvalidVersionPartError";
  }
}

/** A configuration key-value is missing or in the wrong type. */
class ConfigurationError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "ConfigurationError";
  }
}

/** User input was bad. */
class BadInputError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "BadInputError";
  }
}

/** A hook failed. */
class HookError extends BumpVersionError {
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "HookError";
  }
}

/** Python's `ValueError`. */
class PyValueError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "ValueError";
  }
}

/** pydantic-settings' `SettingsError`: an environment value could not be decoded. */
class SettingsError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "SettingsError";
  }
}

module.exports = {
  BadInputError,
  BumpVersionError,
  ConfigurationError,
  DirtyWorkingDirectoryError,
  FormattingError,
  HookError,
  InvalidVersionPartError,
  MissingValueError,
  PyValueError,
  SettingsError,
  SignedTagsError,
  UsageError,
  VersionNotFoundError,
};
