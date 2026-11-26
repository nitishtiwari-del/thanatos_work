"use strict";

const { PyTuple, isDict } = require("./values");

const NON_PRINTABLE = /[\p{Cc}\p{Cf}\p{Cs}\p{Co}\p{Cn}\p{Zl}\p{Zp}\p{Zs}]/u;

/**
 * Is a single character printable according to Python's `str.isprintable`?
 *
 * @param {string} char The character.
 * @returns {boolean} `true` when the character is printable.
 */
function isPrintable(char) {
  if (char === " ") return true;
  return !NON_PRINTABLE.test(char);
}

/**
 * Python's `repr()` of a string.
 *
 * @param {string} value The string.
 * @returns {string} The quoted representation.
 */
function strRepr(value) {
  let quote = "'";
  if (value.includes("'") && !value.includes('"')) quote = '"';
  let output = quote;
  for (const char of value) {
    if (char === quote || char === "\\") {
      output += "\\" + char;
    } else if (char === "\n") {
      output += "\\n";
    } else if (char === "\r") {
      output += "\\r";
    } else if (char === "\t") {
      output += "\\t";
    } else if (!isPrintable(char)) {
      const code = char.codePointAt(0);
      if (code < 0x100) output += "\\x" + code.toString(16).padStart(2, "0");
      else if (code < 0x10000) output += "\\u" + code.toString(16).padStart(4, "0");
      else output += "\\U" + code.toString(16).padStart(8, "0");
    } else {
      output += char;
    }
  }
  return output + quote;
}

/**
 * Python's `repr()` of a float.
 *
 * @param {number} value The float.
 * @returns {string} The representation.
 */
function floatRepr(value) {
  if (Number.isNaN(value)) return "nan";
  if (value === Infinity) return "inf";
  if (value === -Infinity) return "-inf";
  if (value === 0) return Object.is(value, -0) ? "-0.0" : "0.0";
  const exponent = Math.floor(Math.log10(Math.abs(value)));
  if (exponent >= 16 || exponent < -4) {
    const [mantissa, exponentPart] = value.toExponential().split("e");
    const sign = exponentPart.startsWith("-") ? "-" : "+";
    const digits = exponentPart.replace(/^[+-]/, "").padStart(2, "0");
    return `${mantissa}e${sign}${digits}`;
  }
  if (Number.isInteger(value)) return `${value.toFixed(1)}`;
  return String(value);
}

/**
 * Python's `repr()`.
 *
 * @param {*} value The value.
 * @returns {string} The representation.
 */
function pyRepr(value) {
  if (value === null || value === undefined) return "None";
  if (typeof value === "string") return strRepr(value);
  if (typeof value === "boolean") return value ? "True" : "False";
  if (typeof value === "bigint") return value.toString();
  if (typeof value === "number") return floatRepr(value);
  if (Array.isArray(value)) return `[${value.map((item) => pyRepr(item)).join(", ")}]`;
  if (value instanceof PyTuple) {
    const items = value.toArray();
    if (items.length === 1) return `(${pyRepr(items[0])},)`;
    return `(${items.map((item) => pyRepr(item)).join(", ")})`;
  }
  if (typeof value.__repr__ === "function") return value.__repr__();
  if (value instanceof Map) {
    const parts = [];
    for (const [key, item] of value) parts.push(`${pyRepr(key)}: ${pyRepr(item)}`);
    return `{${parts.join(", ")}}`;
  }
  if (isDict(value)) {
    const parts = [];
    for (const [key, item] of Object.entries(value)) parts.push(`${pyRepr(key)}: ${pyRepr(item)}`);
    return `{${parts.join(", ")}}`;
  }
  if (typeof value.__str__ === "function") return value.__str__();
  return String(value);
}

/**
 * Python's `str()`.
 *
 * @param {*} value The value.
 * @returns {string} The string conversion.
 */
function pyStr(value) {
  if (value === null || value === undefined) return "None";
  if (typeof value === "string") return value;
  if (typeof value === "boolean") return value ? "True" : "False";
  if (typeof value === "bigint") return value.toString();
  if (typeof value === "number") return floatRepr(value);
  if (value instanceof PyTuple || Array.isArray(value)) return pyRepr(value);
  if (typeof value.__str__ === "function") return value.__str__();
  if (typeof value.__repr__ === "function") return value.__repr__();
  return pyRepr(value);
}

/**
 * Python's `ascii()`.
 *
 * @param {*} value The value.
 * @returns {string} The ASCII-only representation.
 */
function pyAscii(value) {
  const text = pyRepr(value);
  let output = "";
  for (const char of text) {
    const code = char.codePointAt(0);
    if (code < 128) output += char;
    else if (code < 0x10000) output += "\\u" + code.toString(16).padStart(4, "0");
    else output += "\\U" + code.toString(16).padStart(8, "0");
  }
  return output;
}

module.exports = { pyRepr, pyStr, pyAscii, strRepr, floatRepr, isPrintable };
