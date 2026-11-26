"use strict";

const { PyTuple, isDict } = require("./values");
const { floatRepr } = require("./repr");

/** Escape a string the way Python's `json.dumps` does with `ensure_ascii=True`. */
function encodeString(value) {
  let output = '"';
  for (const char of value) {
    const code = char.codePointAt(0);
    if (char === '"') output += '\\"';
    else if (char === "\\") output += "\\\\";
    else if (char === "\n") output += "\\n";
    else if (char === "\r") output += "\\r";
    else if (char === "\t") output += "\\t";
    else if (char === "\b") output += "\\b";
    else if (char === "\f") output += "\\f";
    else if (code < 0x20) output += "\\u" + code.toString(16).padStart(4, "0");
    else if (code < 0x7f) output += char;
    else if (code <= 0xffff) output += "\\u" + code.toString(16).padStart(4, "0");
    else {
      const adjusted = code - 0x10000;
      const high = 0xd800 + (adjusted >> 10);
      const low = 0xdc00 + (adjusted & 0x3ff);
      output += "\\u" + high.toString(16).padStart(4, "0") + "\\u" + low.toString(16).padStart(4, "0");
    }
  }
  return output + '"';
}

/**
 * A port of Python's `json.dumps` with `sort_keys`, `indent` and `default`.
 *
 * @param {*} value The value to serialize.
 * @param {{sortKeys?: boolean, indent?: number|null, default?: Function}} [options] Serialization options.
 * @returns {string} The JSON text.
 */
function dumps(value, options = {}) {
  const sortKeys = options.sortKeys ?? false;
  const indent = options.indent ?? null;
  const defaultEncoder = options.default ?? null;
  const newline = indent === null ? "" : "\n";
  const itemSeparator = indent === null ? ", " : ",";
  const pad = (level) => (indent === null ? "" : " ".repeat(indent * level));

  const encode = (item, level) => {
    if (item === null || item === undefined) return "null";
    if (typeof item === "boolean") return item ? "true" : "false";
    if (typeof item === "string") return encodeString(item);
    if (typeof item === "bigint") return item.toString();
    if (typeof item === "number") {
      if (Number.isNaN(item)) return "NaN";
      if (item === Infinity) return "Infinity";
      if (item === -Infinity) return "-Infinity";
      return floatRepr(item);
    }
    if (Array.isArray(item) || item instanceof PyTuple) {
      const items = item instanceof PyTuple ? item.toArray() : item;
      if (!items.length) return "[]";
      const parts = items.map((entry) => pad(level + 1) + encode(entry, level + 1));
      return `[${newline}${parts.join(itemSeparator + newline)}${newline}${pad(level)}]`;
    }
    if (item instanceof Map || isDict(item)) {
      let entries = item instanceof Map ? Array.from(item.entries()) : Object.entries(item);
      if (sortKeys) entries = entries.sort((left, right) => (left[0] < right[0] ? -1 : left[0] > right[0] ? 1 : 0));
      if (!entries.length) return "{}";
      const parts = entries.map(
        ([key, entry]) => `${pad(level + 1)}${encodeString(String(key))}: ${encode(entry, level + 1)}`
      );
      return `{${newline}${parts.join(itemSeparator + newline)}${newline}${pad(level)}}`;
    }
    if (defaultEncoder) return encode(defaultEncoder(item), level);
    throw new TypeError(`Object of type ${item.constructor ? item.constructor.name : typeof item} is not JSON serializable`);
  };

  return encode(value, 0);
}

module.exports = { dumps };
