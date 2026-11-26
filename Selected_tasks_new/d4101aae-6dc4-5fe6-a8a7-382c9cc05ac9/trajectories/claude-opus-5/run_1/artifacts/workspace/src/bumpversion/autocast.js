"use strict";

/**
 * Automatically detect the true Python type of a string and cast it.
 *
 * Only used by the legacy configuration file parser.
 */

/** Raised where Python raises `ValueError`. */
class ValueErrorPy extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "ValueError";
  }
}

/**
 * Convert a string to a boolean.
 *
 * @param {string} s The string.
 * @returns {boolean} The boolean value.
 */
function boolify(s) {
  if (s === "True" || s === "true") return true;
  if (s === "False" || s === "false") return false;
  throw new ValueErrorPy("Not Boolean Value!");
}

/**
 * Parse a string as a Python integer.
 *
 * @param {string} s The string.
 * @returns {bigint} The integer value.
 */
function toInt(s) {
  const text = String(s).trim();
  if (!/^[+-]?\d+(_\d+)*$/.test(text)) throw new ValueErrorPy(`invalid literal for int() with base 10: '${s}'`);
  return BigInt(text.replace(/_/g, ""));
}

/**
 * Parse a string as a Python float.
 *
 * @param {string} s The string.
 * @returns {number} The float value.
 */
function toFloat(s) {
  const text = String(s).trim();
  if (!/^[+-]?((\d+(_\d+)*)?\.?\d*(_\d+)*([eE][+-]?\d+)?|inf(inity)?|nan)$/i.test(text) || text === "" || /^[+-]?[.]?$/.test(text)) {
    throw new ValueErrorPy(`could not convert string to float: '${s}'`);
  }
  const value = Number(text.replace(/_/g, "").replace(/^([+-]?)inf(inity)?$/i, "$1Infinity"));
  if (Number.isNaN(value) && !/nan/i.test(text)) throw new ValueErrorPy(`could not convert string to float: '${s}'`);
  return value;
}

/**
 * Convert a string to `None`.
 *
 * @param {string} s The string.
 * @returns {null} `null` when the string is `None`.
 */
function noneify(s) {
  if (s === "None") return null;
  throw new ValueErrorPy("Not None Value!");
}

/**
 * Convert a string representation of a list into a list of homogeneous types.
 *
 * @param {string} s The string.
 * @returns {Array} The list.
 */
function listify(s) {
  let strList;
  if (s.includes("\n")) strList = s.trim().split("\n");
  else if (s.includes(",")) strList = s.trim().split(",");
  else throw new ValueErrorPy("Not a List");
  let elementCaster = (item) => item;
  for (const caster of [boolify, toInt, toFloat, noneify, elementCaster]) {
    try {
      caster(strList[0]);
      elementCaster = caster;
      break;
    } catch (error) {
      if (!(error instanceof ValueErrorPy)) throw error;
    }
  }
  try {
    return strList.map((item) => elementCaster(item));
  } catch (error) {
    const typeError = new Error("Autocasted list must be all same type");
    typeError.name = "TypeError";
    throw typeError;
  }
}

/**
 * Guess the type of a string value and cast it.
 *
 * @param {*} value The value to autocast.
 * @returns {*} The autocast value.
 */
function autocastValue(value) {
  if (typeof value !== "string") return value;
  for (const caster of [boolify, toInt, toFloat, noneify, listify]) {
    try {
      return caster(value);
    } catch (error) {
      if (!(error instanceof ValueErrorPy)) throw error;
    }
  }
  return value;
}

module.exports = { boolify, noneify, listify, autocastValue, toInt, toFloat, ValueErrorPy };
