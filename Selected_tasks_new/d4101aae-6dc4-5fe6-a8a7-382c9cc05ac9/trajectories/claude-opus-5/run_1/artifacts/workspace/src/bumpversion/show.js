"use strict";

const { pformat } = require("../py/pprint");
const { dumps } = require("../py/json");
const { pyStr } = require("../py/repr");
const { isDict, PyTuple } = require("../py/values");
const { getNextVersion } = require("./bump");
const { getContext } = require("./context");
const { BadInputError } = require("./exceptions");
const { SCMInfo } = require("./scm/models");
const { dump } = require("./yaml_dump");
const { printError, printInfo } = require("./ui");
const { recursiveSortDict } = require("./utils");

/**
 * Output the value with `key=value`, or just the value if there is one item.
 *
 * @param {object} value The values to output.
 */
function outputDefault(value) {
  const entries = Object.entries(value);
  if (entries.length === 1) printInfo(entries[0][1]);
  else printInfo(pformat(value) + "\n");
}

/**
 * Output the value as YAML.
 *
 * @param {object} value The values to output.
 */
function outputYaml(value) {
  printInfo(dump(recursiveSortDict(value)));
}

/**
 * Output the value as JSON.
 *
 * @param {object} value The values to output.
 */
function outputJson(value) {
  const defaultEncoder = (obj) => {
    if (obj instanceof SCMInfo) return obj.asDict();
    return pyStr(obj);
  };

  printInfo(dumps(value, { sortKeys: true, indent: 2, default: defaultEncoder }));
}

const OUTPUTTERS = { yaml: outputYaml, json: outputJson, default: outputDefault };

/**
 * Get a key or attribute `name` from an object, or a default value.
 *
 * @param {*} obj The object to access.
 * @param {string} name A dotted name such as `mykey.0.name`.
 * @param {*} [defaultValue] The value returned when the name cannot be resolved.
 * @returns {*} The resolved value.
 */
function resolveName(obj, name, defaultValue = null, errOnMissing = false) {
  try {
    return resolveLookups(obj, name, defaultValue);
  } catch (error) {
    if (errOnMissing) throw new BadInputError(`Could not resolve '${name}'`);
    return defaultValue;
  }
}

/** Walk the dotted name, raising when an accessor itself fails. */
function resolveLookups(obj, name, defaultValue) {
  const lookups = name.split(".");
  let current = obj;
  for (const bit of lookups) {
    if (current === null || current === undefined) return defaultValue;
    if (current instanceof Map && current.has(bit)) {
      current = current.get(bit);
      continue;
    }
    if (isDict(current) && Object.prototype.hasOwnProperty.call(current, bit)) {
      current = current[bit];
      continue;
    }
    if (typeof current === "object" && !isDict(current) && bit in current) {
      current = current[bit];
      continue;
    }
    const items = Array.isArray(current) ? current : current instanceof PyTuple ? current.toArray() : null;
    if (items && /^-?\d+$/.test(bit)) {
      const index = parseInt(bit, 10);
      const value = index < 0 ? items[items.length + index] : items[index];
      if (value === undefined) return defaultValue;
      current = value;
      continue;
    }
    return defaultValue;
  }
  return current;
}

/**
 * Show the current version or configuration information.
 *
 * @param {string[]} args The attributes to show.
 * @param {{config: object, format_?: string, increment?: string|null, current_version?: string|null}} options
 *   The show options.
 */
function doShow(args, options) {
  const { config, format_ = "default", increment = null, current_version: currentVersion = null } = options;
  if (currentVersion) config.current_version = currentVersion;
  const configDict = config.modelDump();
  const ctx = getContext(config);

  if (increment) {
    const version = config.versionConfig.parse(config.current_version);
    const nextVersion = getNextVersion(version, config, increment, null);
    configDict.new_version = config.versionConfig.serialize(nextVersion, ctx);
  }

  try {
    let showItems;
    if (args.includes("all") || !args.length) {
      showItems = configDict;
    } else {
      showItems = {};
      for (const key of args) showItems[key] = resolveName(configDict, key);
    }
    (OUTPUTTERS[format_] || OUTPUTTERS.default)(showItems);
  } catch (error) {
    if (error instanceof BadInputError) printError(error.message);
    else throw error;
  }
}

module.exports = { doShow, resolveName, outputDefault, outputYaml, outputJson, OUTPUTTERS };
