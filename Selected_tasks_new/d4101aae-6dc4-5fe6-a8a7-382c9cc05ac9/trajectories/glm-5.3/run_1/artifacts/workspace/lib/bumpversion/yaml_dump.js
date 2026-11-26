/**
 * A simple YAML dumper to avoid extra dependencies, mirroring
 * `bumpversion/yaml_dump.py`.
 */

const INDENT = "  ";

/**
 * Dump a value to a string, like `dump`.
 *
 * @param {*} data The value.
 * @returns {string} The YAML representation.
 */
function dump(data) {
  if (data === null || data === undefined) {
    return formatNone(data);
  }
  if (typeof data === "string") {
    return formatStr(data);
  }
  if (typeof data === "boolean") {
    return formatBool(data);
  }
  if (data instanceof PyFloatValue) {
    return formatFloat(data.value);
  }
  if (typeof data === "number") {
    return Number.isInteger(data) ? formatInt(data) : formatFloat(data);
  }
  if (data instanceof PyTupleValue) {
    return formatSequence(data.items);
  }
  if (Array.isArray(data)) {
    return formatSequence(data);
  }
  if (data instanceof PyDateTimeValue) {
    return data.dateOnly ? formatDate(data) : formatDatetime(data);
  }
  if (data instanceof SCMinfOValue) {
    return formatScminfo(data);
  }
  if (typeof data === "object") {
    if (typeof data.asDict === "function") {
      return formatScminfo(data);
    }
    // Python's dump() walks the type's MRO for a registered dumper and falls
    // back to the `str` dumper with the object's `str`.
    if (data.constructor !== Object) {
      return formatStr(pyStrOf(data));
    }
    return formatDict(data);
  }
  return formatStr(pyStrOf(data));
}

/**
 * Return a YAML representation of a string, like `format_str`.
 *
 * @param {string} val The value.
 * @returns {string} The representation.
 */
function formatStr(val) {
  const escaped = val.split("\\").join("\\\\").split("\n").join("\\n");
  return `"${escaped}"`;
}

/**
 * Return a YAML representation of an int, like `format_int`.
 *
 * @param {number} val The value.
 * @returns {string} The representation.
 */
function formatInt(val) {
  return String(val);
}

/**
 * Return a YAML representation of a float, like `format_float`.
 *
 * @param {number} data The value.
 * @returns {string} The representation.
 */
function formatFloat(data) {
  const infValue = 1e300;

  if (data !== data) {
    return ".nan";
  }
  if (data === infValue) {
    return ".inf";
  }
  if (data === -infValue) {
    return "-.inf";
  }
  let value = pyReprOf(new PyFloatValue(data)).toLowerCase();
  if (!value.includes(".") && value.includes("e")) {
    value = value.replace("e", ".0e");
  }
  return value;
}

/**
 * Return a YAML representation of a bool, like `format_bool`.
 *
 * @param {boolean} val The value.
 * @returns {string} The representation.
 */
function formatBool(val) {
  return val ? "true" : "false";
}

/**
 * Return a YAML representation of a dict, like `format_dict`.
 *
 * @param {object} val The value.
 * @returns {string} The representation.
 */
function formatDict(val) {
  const buffer = [];

  const entries = Object.entries(val).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
  for (const [key, value] of entries) {
    let renderedValue = dump(value).replace(/^\s+|\s+$/g, "");
    if (isSequenceOrMapping(value)) {
      renderedValue = `\n${textIndent(renderedValue, INDENT)}`;
    } else {
      renderedValue = ` ${renderedValue}`;
    }
    buffer.push(`${key}:${renderedValue}\n`);
  }

  return buffer.join("");
}

/**
 * Return a string representation of a sequence, like `format_sequence`.
 *
 * @param {Array} val The value.
 * @returns {string} The representation.
 */
function formatSequence(val) {
  const buffer = [];

  for (const item of val) {
    let renderedValue = dump(item).replace(/^\s+|\s+$/g, "");
    if (isMapping(item)) {
      renderedValue = textIndent(renderedValue, INDENT).replace(/^\s+/, "");
    }

    if (isSequence(item)) {
      renderedValue = `\n${textIndent(renderedValue, INDENT)}`;
    } else {
      renderedValue = ` ${renderedValue}`;
    }
    buffer.push(`-${renderedValue}\n`);
  }

  return buffer.join("");
}

/**
 * Return a YAML representation of None, like `format_none`.
 *
 * @returns {string} The representation.
 */
function formatNone() {
  return "null";
}

/**
 * Return a YAML representation of a date, like `format_date`.
 *
 * @param {PyDateTimeValue} val The value.
 * @returns {string} The representation.
 */
function formatDate(val) {
  return val.isoformat();
}

/**
 * Return a YAML representation of a datetime, like `format_datetime`.
 *
 * @param {PyDateTimeValue} val The value.
 * @returns {string} The representation.
 */
function formatDatetime(val) {
  return val.isoformat(" ");
}

/**
 * Return a YAML representation of an `SCMInfo`, like `format_scminfo`.
 *
 * @param {object} val The value.
 * @returns {string} The representation.
 */
function formatScminfo(val) {
  return formatDict(val.asDict());
}

/**
 * Indent every line of a text, like `textwrap.indent`.
 *
 * @param {string} text The text.
 * @param {string} prefix The prefix.
 * @returns {string} The indented text.
 */
function textIndent(text, prefix) {
  return text
    .split("\n")
    .map((line) => (line.trim() === "" ? line : prefix + line))
    .join("\n");
}

/**
 * Whether a value is an SCMInfo object, like the `isinstance(..., SCMInfo)`
 * check in `format_dict`.
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is an SCMInfo.
 */
function isScmInfo(value) {
  return value !== null && typeof value === "object" && typeof value.asDict === "function";
}

/**
 * Whether a value is a mapping, like the `isinstance(value, dict)` check in
 * `format_dict`.
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is a mapping.
 */
function isMapping(value) {
  // Python's `isinstance(value, dict)` — only plain mapping values; the
  // SCMInfo check in `format_dict` is handled by isScmInfo.
  if (value !== null && typeof value === "object" && value.constructor === Object) return true;
  return isScmInfo(value);
}

/**
 * Whether a value is a sequence (list or tuple).
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is a sequence.
 */
function isSequence(value) {
  return Array.isArray(value) || value instanceof PyTupleValue;
}

/**
 * Whether a value is a dict, list, tuple or SCMInfo, like the check in
 * `format_dict`.
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is one of those.
 */
function isSequenceOrMapping(value) {
  return isSequence(value) || isMapping(value);
}

// The value classes are imported lazily to avoid import cycles.
let PyTupleValue = null;
let PyFloatValue = null;
let PyDateTimeValue = null;
let SCMinfOValue = null;

/**
 * Load the lazily imported classes.
 */
function loadClasses() {
  const values = require("../py/values.js");
  PyTupleValue = values.PyTuple;
  PyFloatValue = values.PyFloat;
  PyDateTimeValue = values.PyDateTime;
  SCMinfOValue = require("./scm/models.js").SCMInfo;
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
 * The Python `repr` of a value.
 *
 * @param {*} value The value.
 * @returns {string} The representation.
 */
function pyReprOf(value) {
  const { pyRepr } = require("../py/values.js");
  return pyRepr(value);
}

loadClasses();

module.exports = {
  dump,
  formatBool,
  formatDate,
  formatDatetime,
  formatDict,
  formatFloat,
  formatInt,
  formatNone,
  formatScminfo,
  formatSequence,
  formatStr,
};
