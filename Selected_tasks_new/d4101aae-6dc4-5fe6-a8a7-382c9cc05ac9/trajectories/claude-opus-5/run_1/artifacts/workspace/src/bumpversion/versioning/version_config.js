"use strict";

const re = require("../../py/re");
const { UsageError } = require("../../click/errors");
const { BumpVersionError } = require("../exceptions");
const { getIndentedLogger } = require("../ui");
const { labelsForFormat } = require("../utils");
const { VersionSpec } = require("./models");
const { parseVersion, serialize } = require("./serialization");

const logger = getIndentedLogger("bumpversion.versioning.version_config");

/** Holds a complete representation of a version string. */
class VersionConfig {
  /**
   * @param {string} parse The parse pattern.
   * @param {string[]} serializeFormats The serialization formats.
   * @param {string} search The search template.
   * @param {string} replace The replace template.
   * @param {Map<string, object>|object|null} [partConfigs] The version component configurations.
   */
  constructor(parse, serializeFormats, search, replace, partConfigs = null) {
    try {
      this.parseRegex = re.compile(parse, "x");
    } catch (error) {
      throw new UsageError(`'${parse}' is not a valid regex.`);
    }
    this.serializeFormats = Array.from(serializeFormats);
    this.partConfigs =
      partConfigs instanceof Map ? partConfigs : new Map(Object.entries(partConfigs || {}));
    this.versionSpec = new VersionSpec(this.partConfigs);
    this.search = search;
    this.replace = replace;
  }

  /** @returns {string[]} The order of the labels in the first serialization format. */
  get order() {
    return labelsForFormat(this.serializeFormats[0]);
  }

  /**
   * Parse a version string into a version object.
   *
   * @param {string|null} versionString The version string.
   * @param {boolean} [raiseError] Raise an error if the version is invalid.
   * @returns {object|null} The version, or `null`.
   */
  parse(versionString = null, raiseError = false) {
    const parsed = parseVersion(versionString, this.parseRegex.pattern);
    if (!Object.keys(parsed).length && raiseError) {
      throw new BumpVersionError(`Unable to parse version ${versionString} using ${this.parseRegex.pattern}`);
    }
    if (!Object.keys(parsed).length) return null;
    const version = this.versionSpec.createVersion(parsed);
    version.original = versionString;
    return version;
  }

  /**
   * Serialize a version to a string.
   *
   * @param {object} version The version.
   * @param {object} context The context used when serializing.
   * @returns {string} The serialized version.
   */
  serialize(version, context) {
    return serialize(version, Array.from(this.serializeFormats), context);
  }

  /** @returns {string} Python's `repr()` of the version config. */
  __repr__() {
    return `<bumpversion.VersionConfig:${this.parseRegex.pattern}:${this.serializeFormats}>`;
  }

  /**
   * Compare two version configurations.
   *
   * @param {*} other The other configuration.
   * @returns {boolean} `true` when they are equal.
   */
  equals(other) {
    return (
      this.parseRegex.pattern === other.parseRegex.pattern &&
      JSON.stringify(this.serializeFormats) === JSON.stringify(other.serializeFormats) &&
      this.search === other.search &&
      this.replace === other.replace
    );
  }
}

module.exports = { VersionConfig };
