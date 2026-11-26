/**
 * The module for managing versions and their internal parts, mirroring
 * `bumpversion/versioning/version_config.py`.
 */

const { compile: reCompile, RE_FLAG_VERBOSE } = require("../../py/regex.js");
const { UsageError } = require("../../click/core.js");
const { BumpVersionError } = require("../exceptions.js");
const { getIndentedLogger } = require("../ui.js");
const { labelsForFormat } = require("../utils.js");
const { VersionSpec } = require("./models.js");
const { parseVersion, serialize } = require("./serialization.js");

const logger = getIndentedLogger("bumpversion.versioning.version_config");

/**
 * Hold a complete representation of a version string.
 */
class VersionConfig {
  /**
   * @param {string} parse The parse pattern.
   * @param {string[]} serialize The serialization formats.
   * @param {string} search The search pattern.
   * @param {string} replace The replace pattern.
   * @param {Object<string, object>|null} [partConfigs] The part configurations.
   */
  constructor(parse, serialize, search, replace, partConfigs = null) {
    try {
      this.parseRegex = reCompile(parse, RE_FLAG_VERBOSE);
    } catch (e) {
      throw new UsageError(`'${parse}' is not a valid regex.`);
    }
    this.serializeFormats = serialize;
    this.partConfigs = partConfigs || {};
    this.versionSpec = new VersionSpec(this.partConfigs);
    this.search = search;
    this.replace = replace;
  }

  /**
   * The Python `repr` of the config.
   *
   * @returns {string} The representation.
   */
  repr() {
    const { pyRepr } = require("../../py/values.js");
    return `<bumpversion.VersionConfig:${this.parseRegex.pattern}:${pyRepr(this.serializeFormats)}>`;
  }

  /**
   * The order of the labels in a serialization format.
   *
   * The order depends on the first given serialization format, which should be
   * the most complete one.
   */
  get order() {
    return labelsForFormat(this.serializeFormats[0]);
  }

  /**
   * Parse a version string into a Version object.
   *
   * @param {string|null} [versionString] The version string to parse.
   * @param {boolean} [raiseError] Whether to raise if the version string is
   *   invalid.
   * @returns {object|null} The version, or null.
   */
  parse(versionString = null, raiseError = false) {
    const parsed = parseVersion(versionString, this.parseRegex.pattern);

    if (Object.keys(parsed).length === 0 && raiseError) {
      throw new BumpVersionError(`Unable to parse version ${versionString} using ${this.parseRegex.pattern}`);
    } else if (Object.keys(parsed).length === 0) {
      return null;
    }

    const version = this.versionSpec.createVersion(parsed);
    version.original = versionString;
    return version;
  }

  /**
   * Serialize a version to a string.
   *
   * @param {object} version The version to serialize.
   * @param {object} context The context to use when serializing.
   * @returns {string} The serialized version.
   */
  serialize(version, context) {
    return serialize(version, [...this.serializeFormats], context);
  }
}

module.exports = {
  VersionConfig,
};
