/**
 * Functions for serializing and deserializing version objects, mirroring
 * `bumpversion/versioning/serialization.py`.
 */

const { compile: reCompile, RE_FLAG_VERBOSE } = require("../../py/regex.js");
const { BumpVersionError, FormattingError } = require("../exceptions.js");
const { getIndentedLogger } = require("../ui.js");
const { keyValString, labelsForFormat } = require("../utils.js");

const logger = getIndentedLogger("bumpversion.versioning.serialization");

/**
 * Parse a version string into a dictionary of the parts and values using a
 * regular expression.
 *
 * @param {string|null} versionString The version string to parse.
 * @param {string} parsePattern The regular expression pattern to use.
 * @returns {Object<string, string>} The parsed values, or an empty object.
 */
function parseVersion(versionString, parsePattern) {
  if (!versionString) {
    logger.debug("Version string is empty, returning empty dict");
    return {};
  } else if (!parsePattern) {
    logger.debug("Parse pattern is empty, returning empty dict");
    return {};
  }

  logger.debug("Parsing version '%s' using regexp '%s'", [versionString, parsePattern]);
  logger.indent();

  let pattern;
  try {
    pattern = reCompile(parsePattern, RE_FLAG_VERBOSE);
  } catch (e) {
    throw new BumpVersionError(`'${parsePattern}' is not a valid regular expression.`);
  }

  const match = pattern.search(versionString);

  if (!match) {
    logger.debug("'%s' does not parse current version '%s'", [parsePattern, versionString]);
    return {};
  }

  const parsed = match.groupdict("");
  logger.debug("Parsed the following values: %s", [keyValString(parsed)]);
  logger.dedent();

  return parsed;
}

/**
 * Sort a list of dictionaries by multiple keys, like `multisort`.
 *
 * @param {object[]} xs The list of dictionaries.
 * @param {[string, boolean][]} specs The (key, reverse) pairs.
 * @returns {object[]} The sorted list.
 */
function multisort(xs, specs) {
  for (const [key, reverse] of [...specs].reverse()) {
    xs.sort((a, b) => {
      if (a[key] < b[key]) return reverse ? 1 : -1;
      if (a[key] > b[key]) return reverse ? -1 : 1;
      return 0;
    });
  }
  return xs;
}

/**
 * Serialize a version with the given serialization formats.
 *
 * - valid formats are those that are renderable with the given context
 * - formats that contain all required components are preferred
 * - the shortest valid format is used
 * - if two formats are equally short, the first one is used
 * - if no valid format is found, an error is raised
 *
 * @param {object} version The version to serialize.
 * @param {string[]} serializePatterns The serialization formats.
 * @param {object} context The context to use when serializing.
 * @returns {string} The serialized version.
 */
function serialize(version, serializePatterns, context) {
  logger.debug("Serializing version '%s'", [version.repr()]);
  logger.indent();

  const localContext = { ...contextValues(context) };
  const versionValues = version.values();
  for (const [key, component] of Object.entries(versionValues)) {
    localContext[key] = component;
  }
  const localContextKeys = new Set(Object.keys(localContext));
  const requiredComponentLabels = new Set(version.requiredComponents());

  const patterns = [];
  serializePatterns.forEach((pattern, index) => {
    const labels = new Set(labelsForFormat(pattern));
    patterns.push({
      pattern,
      labels,
      order: index,
      numLabels: labels.size,
      renderable: isSuperset(localContextKeys, labels),
      hasRequiredComponents: isSuperset(labels, requiredComponentLabels),
    });
  });

  const validPatterns = patterns.filter((p) => p.renderable);
  const sortedPatterns = multisort(validPatterns, [
    ["hasRequiredComponents", true],
    ["numLabels", false],
    ["order", false],
  ]);

  if (sortedPatterns.length === 0) {
    throw new FormattingError(
      `Could not find a valid serialization format in ${reprList(serializePatterns)} for ${version.repr()}`,
    );
  }

  const chosenPattern = sortedPatterns[0].pattern;
  logger.debug("Using serialization format '%s'", [chosenPattern]);
  const serialized = formatContext(chosenPattern, localContext);
  logger.debug("Serialized to '%s'", [serialized]);
  logger.dedent();

  return serialized;
}

/**
 * Whether a set is a superset of another.
 *
 * @param {Set} superset The superset.
 * @param {Set} subset The subset.
 * @returns {boolean} Whether it is a superset.
 */
function isSuperset(superset, subset) {
  for (const item of subset) {
    if (!superset.has(item)) return false;
  }
  return true;
}

/**
 * The values of a context: a plain object, a chain map, or a version's values.
 *
 * Chain maps are flattened in priority order, so the first map wins.
 *
 * @param {*} context The context.
 * @returns {object} The plain values.
 */
function contextValues(context) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    const out = {};
    for (let i = context.maps.length - 1; i >= 0; i -= 1) {
      Object.assign(out, context.maps[i]);
    }
    return out;
  }
  return { ...context };
}

/**
 * Format a pattern with a context of components and values.
 *
 * @param {string} pattern The format string.
 * @param {object} localContext The context.
 * @returns {string} The formatted string.
 */
function formatContext(pattern, localContext) {
  const { formatTemplate } = require("../../py/format.js");
  return formatTemplate(pattern, localContext);
}

/**
 * Python's repr of a list of strings.
 *
 * @param {string[]} value The list.
 * @returns {string} The repr.
 */
function reprList(value) {
  const { pyRepr } = require("../../py/values.js");
  return pyRepr(value);
}

module.exports = {
  multisort,
  parseVersion,
  serialize,
};
