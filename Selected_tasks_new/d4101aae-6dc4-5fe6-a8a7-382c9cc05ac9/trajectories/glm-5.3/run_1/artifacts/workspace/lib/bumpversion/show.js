/**
 * Functions for displaying information about the version, mirroring
 * `bumpversion/show.py`.
 */

const { getNextVersion } = require("./bump.js");
const { getContext } = require("./context.js");
const { BadInputError } = require("./exceptions.js");
const { SCMInfo } = require("./scm/models.js");
const { printError, printInfo } = require("./ui.js");
const { recursiveSortDict } = require("./utils.js");

/**
 * Output the value with key=value or just value if there is only one item,
 * like `output_default`.
 *
 * @param {object} value The value.
 */
function outputDefault(value) {
  if (Object.keys(value).length === 1) {
    printInfo(Object.values(value)[0]);
  } else {
    const { pformat } = require("./pprint.js");
    printInfo(`${pformat(value, { sortDicts: true })}\n`);
  }
}

/**
 * Output the value as yaml, like `output_yaml`.
 *
 * @param {object} value The value.
 */
function outputYaml(value) {
  const { dump } = require("./yaml_dump.js");
  printInfo(dump(recursiveSortDict(value)));
}

/**
 * Output the value as json, like `output_json`.
 *
 * @param {object} value The value.
 */
function outputJson(value) {
  printInfo(jsonDumps(value));
}

/** The outputters by format. */
const OUTPUTTERS = {
  yaml: outputYaml,
  json: outputJson,
  default: outputDefault,
};

/**
 * Get a key or attr `name` from obj or default value, like `resolve_name`.
 *
 * @param {*} obj The object to access.
 * @param {string} name A dotted name to the value.
 * @param {*} [defaultValue] The default value.
 * @param {boolean} [errOnMissing] Raise a `BadInputError` if the name cannot be resolved.
 * @returns {*} The value at the resolved name or the default value.
 */
function resolveName(obj, name, defaultValue = null, errOnMissing = false) {
  const lookups = name.split(".");
  let current = obj;
  try {
    for (const bit of lookups) {
      try {
        // dictionary lookup
        current = mappingLookup(current, bit);
      } catch (e) {
        if (!isLookupError(e)) throw e;
        try {
          // attribute lookup
          current = getattrLookup(current, bit);
        } catch (e2) {
          if (!isLookupErrors(e2)) throw e2;
          // list-index lookup
          try {
            current = indexLookup(current, bit);
          } catch (e3) {
            if (!isLookupErrors(e3)) throw e3;
            return defaultValue;
          }
        }
      }
    }
    return current;
  } catch (e) {
    if (errOnMissing) {
      throw new BadInputError(`Could not resolve '${name}'`);
    }
    return defaultValue;
  }
}

/**
 * Look up a key in a mapping.
 *
 * @param {*} current The current value.
 * @param {string} bit The key.
 * @returns {*} The value.
 */
function mappingLookup(current, bit) {
  if (current === null || current === undefined) {
    throw new TypeError("not subscriptable");
  }
  if (typeof current.get === "function" && !(typeof current === "string")) {
    const value = current.get(bit);
    if (value === undefined && !current.has?.(bit)) {
      throw new KeyErrorLike(bit);
    }
    return value;
  }
  if (Array.isArray(current)) {
    throw new TypeError("list indices must be integers");
  }
  if (typeof current === "object" && bit in current) {
    return current[bit];
  }
  throw new KeyErrorLike(bit);
}

/**
 * Look up an attribute.
 *
 * @param {*} current The current value.
 * @param {string} bit The attribute name.
 * @returns {*} The value.
 */
function getattrLookup(current, bit) {
  if (current === null || current === undefined) {
    throw new AttributeErrorLike(bit);
  }
  if (typeof current === "object" && bit in camelCaseMap(current)) {
    const value = camelCaseMap(current)[bit];
    return typeof value === "function" ? value.call(current) : value;
  }
  throw new AttributeErrorLike(bit);
}

/**
 * Look up a list index.
 *
 * @param {*} current The current value.
 * @param {string} bit The index.
 * @returns {*} The value.
 */
function indexLookup(current, bit) {
  const index = Number(bit);
  if (!Number.isInteger(index)) {
    throw new ValueErrorLike(`invalid literal for int() with base 10: '${bit}'`);
  }
  if (!Array.isArray(current)) {
    throw new TypeError("object is not subscriptable");
  }
  if (index < 0 || index >= current.length) {
    throw new IndexErrorLike("list index out of range");
  }
  return current[index];
}

/**
 * The snake_case attribute names of an object, mapped to their camelCase
 * properties.
 *
 * @param {*} current The object.
 * @returns {object} The map.
 */
function camelCaseMap(current) {
  const out = {};
  for (const [key, value] of Object.entries(current)) {
    out[snakeToCamel(key)] = value;
  }
  return out;
}

/**
 * Convert a snake_case name to camelCase.
 *
 * @param {string} name The name.
 * @returns {string} The camelCase name.
 */
function snakeToCamel(name) {
  return name.replace(/_([a-z])/g, (m, c) => c.toUpperCase());
}

/** A stand-in for Python's `KeyError`. */
class KeyErrorLike extends Error {}

/** A stand-in for Python's `AttributeError`. */
class AttributeErrorLike extends Error {}

/** A stand-in for Python's `ValueError`. */
class ValueErrorLike extends Error {}

/** A stand-in for Python's `IndexError`. */
class IndexErrorLike extends Error {}

/**
 * Whether an error is a lookup error that should fall through.
 *
 * @param {Error} e The error.
 * @returns {boolean} Whether it is.
 */
function isLookupError(e) {
  return e instanceof KeyErrorLike || e instanceof AttributeErrorLike || e instanceof TypeError;
}

/**
 * Whether an error is a lookup error that should fall through.
 *
 * @param {Error} e The error.
 * @returns {boolean} Whether it is.
 */
function isLookupErrors(e) {
  return (
    e instanceof KeyErrorLike ||
    e instanceof AttributeErrorLike ||
    e instanceof ValueErrorLike ||
    e instanceof IndexErrorLike ||
    e instanceof TypeError
  );
}

/**
 * Show current version or configuration information, like `do_show`.
 *
 * @param {string[]} args The names to show.
 * @param {object} opts The options.
 * @param {object} opts.config The configuration.
 * @param {string} [opts.format_] The output format.
 * @param {string|null} [opts.increment] The part to increment.
 * @param {string|null} [opts.currentVersion] The current version override.
 */
function doShow(args, { config, format_ = "default", increment = null, currentVersion = null }) {
  const argList = Array.isArray(args) ? args : [args];
  if (currentVersion) {
    config.currentVersion = currentVersion;
  }
  const configDict = config.modelDump();
  const ctx = getContext(config);

  if (increment) {
    const version = config.versionConfig.parse(config.currentVersion);
    const nextVersion = getNextVersion(version, config, increment, null);
    const nextVersionStr = config.versionConfig.serialize(nextVersion, ctx);
    configDict.new_version = nextVersionStr;
  }

  try {
    let showItems;
    if (argList.includes("all") || argList.length === 0) {
      showItems = configDict;
    } else {
      showItems = {};
      for (const key of argList) {
        showItems[key] = resolveName(configDict, key);
      }
    }

    const outputter = OUTPUTTERS[format_] ?? OUTPUTTERS.default;
    outputter(showItems);
  } catch (e) {
    if (e instanceof BadInputError) {
      printError(e.message);
    } else {
      throw e;
    }
  }
}

/**
 * The Python `str` of a value.
 *
 * @param {*} value The value.
 * @returns {string} The text.
 */
function pyStrOf(value) {
  const { pyStr } = require("../py/values.js");
  return pyStr(value);
}

/**
 * Serialize a value as JSON, like `json.dumps` with the default encoder.
 *
 * @param {*} value The value.
 * @returns {string} The JSON text.
 */
function jsonDumps(value) {
  const parts = [];
  emitJson(value, parts, 2, 0, true);
  return parts.join("");
}

/**
 * Emit a value as JSON.
 *
 * @param {*} value The value.
 * @param {string[]} parts The output parts.
 * @param {number} indent The indent width.
 * @param {number} level The level.
 * @param {boolean} sortKeys Whether to sort the keys.
 */
function emitJson(value, parts, indent, level, sortKeys) {
  const pyStrOfValue = (v) => pyStrOf(v);
  if (value === null || value === undefined) {
    parts.push("null");
    return;
  }
  if (typeof value === "number" || typeof value === "boolean") {
    parts.push(jsonScalar(value));
    return;
  }
  if (typeof value === "string") {
    parts.push(jsonString(value));
    return;
  }
  if (Array.isArray(value) || value instanceof PyTupleValue) {
    const items = Array.isArray(value) ? value : value.items;
    if (items.length === 0) {
      parts.push("[]");
      return;
    }
    parts.push("[\n");
    items.forEach((item, i) => {
      parts.push(" ".repeat(indent * (level + 1)));
      emitJson(item, parts, indent, level + 1, sortKeys);
      if (i < items.length - 1) parts.push(",");
      parts.push("\n");
    });
    parts.push(`${" ".repeat(indent * level)}]`);
    return;
  }
  if (value instanceof SCMInfo) {
    emitJson(value.asDict(), parts, indent, level, sortKeys);
    return;
  }
  if (value instanceof PyDateTimeValue) {
    parts.push(jsonString(pyStrOfValue(value)));
    return;
  }
  if (typeof value === "object" && value.constructor === Object) {
    const entries = Object.entries(value);
    if (sortKeys) entries.sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
    if (entries.length === 0) {
      parts.push("{}");
      return;
    }
    parts.push("{\n");
    entries.forEach(([key, item], i) => {
      parts.push(`${" ".repeat(indent * (level + 1))}${jsonString(key)}: `);
      emitJson(item, parts, indent, level + 1, sortKeys);
      if (i < entries.length - 1) parts.push(",");
      parts.push("\n");
    });
    parts.push(`${" ".repeat(indent * level)}}`);
    return;
  }
  // The default encoder: anything else is rendered as its `str`.
  parts.push(jsonString(pyStrOfValue(value)));
}

/**
 * Encode a scalar as JSON.
 *
 * @param {number|boolean} value The value.
 * @returns {string} The JSON text.
 */
function jsonScalar(value) {
  if (typeof value === "boolean") return value ? "true" : "false";
  if (Number.isInteger(value)) return String(value);
  return jsonFloat(value);
}

/**
 * Encode a float as JSON, like Python's `json.dumps`.
 *
 * @param {number} value The value.
 * @returns {string} The JSON text.
 */
function jsonFloat(value) {
  const { PyFloat } = require("../py/values.js");
  if (Number.isNaN(value) || value === Infinity || value === -Infinity) {
    return "null";
  }
  return pyStrOf(new PyFloat(value));
}

/**
 * Encode a string as JSON, like Python's `json.dumps` with `ensure_ascii=True`.
 *
 * Astral characters are written as surrogate pairs, like Python does.
 *
 * @param {string} value The value.
 * @returns {string} The JSON text.
 */
function jsonString(value) {
  let out = '"';
  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i);
    const c = value[i];
    if (c === '"') {
      out += '\\"';
    } else if (c === "\\") {
      out += "\\\\";
    } else if (c === "\n") {
      out += "\\n";
    } else if (c === "\r") {
      out += "\\r";
    } else if (c === "\t") {
      out += "\\t";
    } else if (c === "\b") {
      out += "\\b";
    } else if (c === "\f") {
      out += "\\f";
    } else if (code < 0x20 || code >= 0x7f) {
      out += `\\u${code.toString(16).padStart(4, "0")}`;
    } else {
      out += c;
    }
  }
  out += '"';
  return out;
}

let PyTupleValue = null;
let PyDateTimeValue = null;

/**
 * Load the lazily imported classes.
 */
function loadClasses() {
  const values = require("../py/values.js");
  PyTupleValue = values.PyTuple;
  PyDateTimeValue = values.PyDateTime;
}

loadClasses();

module.exports = {
  OUTPUTTERS,
  doShow,
  outputDefault,
  outputJson,
  outputYaml,
  resolveName,
};
