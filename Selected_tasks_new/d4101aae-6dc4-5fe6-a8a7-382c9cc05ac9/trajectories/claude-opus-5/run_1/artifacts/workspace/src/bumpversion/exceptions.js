"use strict";

const { UsageError } = require("../click/errors");

/** Custom base class for all BumpVersion exception types. */
class BumpVersionError extends UsageError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "BumpVersionError";
  }
}

/** We are unable to represent a version required by a format. */
class FormattingError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "FormattingError";
  }
}

/** A part required for a version format is empty. */
class MissingValueError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "MissingValueError";
  }
}

/** The working directory is dirty, and it is not allowed. */
class DirtyWorkingDirectoryError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "DirtyWorkingDirectoryError";
  }
}

/** The VCS does not support signed tags. */
class SignedTagsError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "SignedTagsError";
  }
}

/** A version number was not found in a source file. */
class VersionNotFoundError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "VersionNotFoundError";
  }
}

/** The specified part (e.g. 'bugfix') was not found. */
class InvalidVersionPartError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "InvalidVersionPartError";
  }
}

/** A configuration key-value is missing or in the wrong type. */
class ConfigurationError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "ConfigurationError";
  }
}

/** User input was bad. */
class BadInputError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "BadInputError";
  }
}

/** A hook failed. */
class HookError extends BumpVersionError {
  /**
   * @param {string} message The error message.
   * @param {object|null} [ctx] The click context.
   */
  constructor(message, ctx = null) {
    super(message, ctx);
    this.name = "HookError";
  }
}

/** A file required by the configuration is missing (Python's `FileNotFoundError`). */
class FileNotFoundError extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "FileNotFoundError";
  }
}

module.exports = {
  BumpVersionError,
  FormattingError,
  MissingValueError,
  DirtyWorkingDirectoryError,
  SignedTagsError,
  VersionNotFoundError,
  InvalidVersionPartError,
  ConfigurationError,
  BadInputError,
  HookError,
  FileNotFoundError,
};
