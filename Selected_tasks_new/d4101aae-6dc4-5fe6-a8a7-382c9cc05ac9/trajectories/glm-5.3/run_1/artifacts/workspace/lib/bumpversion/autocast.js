/**
 * Automatically detect the true Python type of a string and cast it to the
 * correct type, mirroring `bumpversion/autocast.py`.
 *
 * Only used by the legacy configuration file parser.
 */

/**
 * Convert a string to a boolean, like `boolify`.
 *
 * @param {string} s The string.
 * @returns {boolean} The boolean.
 */
function boolify(s) {
  if (s === "True" || s === "true") {
    return true;
  }
  if (s === "False" || s === "false") {
    return false;
  }
  throw new PyAutoCastError("Not Boolean Value!");
}

/**
 * Convert a string to None, like `noneify`.
 *
 * @param {string} s The string.
 * @returns {null} The null value.
 */
function noneify(s) {
  if (s === "None") {
    return null;
  }
  throw new PyAutoCastError("Not None Value!");
}

/**
 * Convert a string representation of a list into a list of homogeneous basic
 * types, like `listify`.
 *
 * @param {string} s The string representation of a list.
 * @returns {Array} The list.
 */
function listify(s) {
  let strList;
  if (s.includes("\n")) {
    strList = s.trim().split("\n");
  } else if (s.includes(",")) {
    strList = s.trim().split(",");
  } else {
    throw new PyAutoCastError("Not a List");
  }

  // derive the type of the variable
  let elementCaster = (x) => x;
  for (const caster of [boolify, intCast, floatCast, noneify, elementCaster]) {
    try {
      caster(strList[0]);
      elementCaster = caster;
      break;
    } catch (e) {
      if (!(e instanceof PyAutoCastError)) throw e;
    }
  }
  // cast all elements
  try {
    return strList.map((x) => elementCaster(x));
  } catch (e) {
    if (!(e instanceof PyAutoCastError)) throw e;
    throw new TypeError("Autocasted list must be all same type");
  }
}

/**
 * Convert a string to an integer, like Python's `int`.
 *
 * @param {string} s The string.
 * @returns {number} The integer.
 */
function intCast(s) {
  const stripped = s.replace(/^[ \t\n\r\f\v]+/, "").replace(/[ \t\n\r\f\v]+$/, "");
  if (!/^[+-]?\d(_?\d)*$/.test(stripped)) {
    throw new PyAutoCastError(`invalid literal for int() with base 10: '${s}'`);
  }
  const value = Number.parseInt(stripped.split("_").join(""), 10);
  if (!Number.isSafeInteger(value)) {
    throw new PyAutoCastError(`invalid literal for int() with base 10: '${s}'`);
  }
  return value;
}

/**
 * Convert a string to a float, like Python's `float`.
 *
 * The result is wrapped in `PyFloat` so that it formats like a Python float.
 *
 * @param {string} s The string.
 * @returns {PyFloat} The float.
 */
function floatCast(s) {
  const { PyFloat } = require("../py/values.js");
  const stripped = s.replace(/^[ \t\n\r\f\v]+/, "").replace(/[ \t\n\r\f\v]+$/, "");
  if (stripped !== "" && /^[+-]?(\d(_?\d)*)?(\.\d(_?\d)*)?([eE][+-]?\d(_?\d)*)?$/.test(stripped) && /\d/.test(stripped)) {
    const value = Number(stripped.split("_").join(""));
    if (!Number.isNaN(value)) return new PyFloat(value);
  }
  if (/^[+-]?(inf(inity)?)$/i.test(stripped)) {
    return new PyFloat(stripped.startsWith("-") ? -Infinity : Infinity);
  }
  if (/^[+-]?nan$/i.test(stripped)) {
    return new PyFloat(NaN);
  }
  throw new PyAutoCastError(`could not convert string to float: '${s}'`);
}

/**
 * Guess the string representation of the variable's type, like
 * `autocast_value`.
 *
 * @param {*} varValue The value to autocast.
 * @returns {*} The autocasted value.
 */
function autocastValue(varValue) {
  if (typeof varValue !== "string") {
    // don't need to guess non-string types
    return varValue;
  }

  // guess string representation of var
  for (const caster of [boolify, intCast, floatCast, noneify, listify]) {
    try {
      return caster(varValue);
    } catch (e) {
      if (!(e instanceof PyAutoCastError)) throw e;
    }
  }

  return varValue;
}

/** A Python `ValueError` used to try the next caster. */
class PyAutoCastError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "ValueError";
  }
}

module.exports = {
  PyAutoCastError,
  autocastValue,
  boolify,
  floatCast,
  intCast,
  listify,
  noneify,
};
