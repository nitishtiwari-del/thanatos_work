"use strict";

const re = require("../../py/re");
const { BumpVersionError, FormattingError } = require("../exceptions");
const { getIndentedLogger } = require("../ui");
const { keyValString, labelsForFormat } = require("../utils");
const { pyFormat } = require("../../py/format");
const { pyRepr } = require("../../py/repr");

const logger = getIndentedLogger("bumpversion.versioning.serialization");

/**
 * Parse a version string into its parts using a regular expression.
 *
 * @param {string} versionString The version string to parse.
 * @param {string} parsePattern The regular expression pattern.
 * @returns {object|null} The parsed values, or an empty object when it does not match.
 */
function parseVersion(versionString, parsePattern) {
  if (!versionString) {
    logger.debug("Version string is empty, returning empty dict");
    return {};
  }
  if (!parsePattern) {
    logger.debug("Parse pattern is empty, returning empty dict");
    return {};
  }
  logger.debug("Parsing version '%s' using regexp '%s'", versionString, parsePattern);
  logger.indent();
  let pattern;
  try {
    pattern = re.compile(parsePattern, "x");
  } catch (error) {
    logger.dedent();
    throw new BumpVersionError(`'${parsePattern}' is not a valid regular expression.`);
  }
  const match = pattern.search(versionString);
  if (!match) {
    logger.debug("'%s' does not parse current version '%s'", parsePattern, versionString);
    return {};
  }
  const parsed = match.groupdict("");
  logger.debug("Parsed the following values: %s", keyValString(parsed));
  logger.dedent();
  return parsed;
}

/**
 * Sort a list of records by multiple keys.
 *
 * @param {object[]} xs The records to sort.
 * @param {Array<[string, boolean]>} specs The `[key, reverse]` pairs.
 * @returns {object[]} The sorted records.
 */
function multisort(xs, specs) {
  const compare = (left, right, key) => {
    const leftValue = left[key];
    const rightValue = right[key];
    if (typeof leftValue === "boolean" || typeof rightValue === "boolean") {
      return (leftValue ? 1 : 0) - (rightValue ? 1 : 0);
    }
    return leftValue - rightValue;
  };
  for (const [key, reverse] of specs.slice().reverse()) {
    const decorated = xs.map((item, index) => ({ item, index }));
    decorated.sort((left, right) => {
      const result = compare(left.item, right.item, key);
      if (result !== 0) return reverse ? -result : result;
      return left.index - right.index;
    });
    xs = decorated.map((entry) => entry.item);
  }
  return xs;
}

/**
 * Serialize a version with the given serialization formats.
 *
 * @param {object} version The version to serialize.
 * @param {string[]} serializePatterns The serialization formats.
 * @param {object} context The context used when serializing.
 * @returns {string} The serialized version.
 */
function serialize(version, serializePatterns, context) {
  logger.debug("Serializing version '%s'", version);
  logger.indent();
  const localContext = context.copy ? context.copy() : { ...context };
  for (const [key, value] of version.values()) {
    if (localContext.set) localContext.set(key, value);
    else localContext[key] = value;
  }
  const localContextKeys = new Set(localContext.keys ? localContext.keys() : Object.keys(localContext));
  const requiredComponentLabels = new Set(version.requiredComponents());
  const patterns = [];
  serializePatterns.forEach((pattern, index) => {
    const labels = new Set(labelsForFormat(pattern));
    const renderable = Array.from(labels).every((label) => localContextKeys.has(label));
    const hasRequiredComponents = Array.from(requiredComponentLabels).every((label) => labels.has(label));
    patterns.push({
      pattern,
      labels,
      order: index,
      num_labels: labels.size,
      renderable,
      has_required_components: hasRequiredComponents,
    });
  });
  const validPatterns = patterns.filter((item) => item.renderable);
  const sortedPatterns = multisort(validPatterns, [
    ["has_required_components", true],
    ["num_labels", false],
    ["order", false],
  ]);
  if (!sortedPatterns.length) {
    throw new FormattingError(
      `Could not find a valid serialization format in ${pyRepr(serializePatterns)} for ${version.__repr__()}`
    );
  }
  const chosenPattern = sortedPatterns[0].pattern;
  logger.debug("Using serialization format '%s'", chosenPattern);
  const serialized = pyFormat(chosenPattern, localContext);
  logger.debug("Serialized to '%s'", serialized);
  logger.dedent();
  return serialized;
}

module.exports = { parseVersion, serialize, multisort };
