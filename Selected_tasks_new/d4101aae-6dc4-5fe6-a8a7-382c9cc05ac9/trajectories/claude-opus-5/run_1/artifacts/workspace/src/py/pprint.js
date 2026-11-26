"use strict";

const { pyRepr } = require("./repr");
const { PyTuple, isDict } = require("./values");

const INDENT_PER_LEVEL = 1;
const WIDTH = 80;

/** Is the value a container that pprint knows how to split over lines? */
function dispatchKind(value) {
  if (Array.isArray(value)) return "list";
  if (value instanceof PyTuple) return "tuple";
  if (value instanceof Map || isDict(value)) return "dict";
  return null;
}

/** The entries of a mapping as `[key, value]` pairs. */
function mappingItems(value) {
  return value instanceof Map ? Array.from(value.entries()) : Object.entries(value);
}

/** Sort mapping items the way `pprint` does with `sort_dicts=True`. */
function sortItems(items) {
  return items.slice().sort((left, right) => {
    const leftKey = left[0];
    const rightKey = right[0];
    if (typeof leftKey === typeof rightKey) {
      if (leftKey < rightKey) return -1;
      if (leftKey > rightKey) return 1;
      return 0;
    }
    return String(typeof leftKey) < String(typeof rightKey) ? -1 : 1;
  });
}

/**
 * A port of Python's `pprint.pformat` with the default options
 * (`width=80`, `indent=1`, `sort_dicts=True`, `compact=False`).
 *
 * @param {*} value The value to format.
 * @returns {string} The formatted value.
 */
function pformat(value) {
  const output = [];
  format(value, output, 0, 0);
  return output.join("");
}

/** Format a value into the output buffer. */
function format(value, output, indent, allowance) {
  const rep = pyRepr(value);
  const maxWidth = WIDTH - indent - allowance;
  if (rep.length > maxWidth) {
    const kind = dispatchKind(value);
    if (kind === "dict") {
      output.push("{");
      const items = sortItems(mappingItems(value));
      if (items.length) formatDictItems(items, output, indent, allowance + 1);
      output.push("}");
      return;
    }
    if (kind === "list" || kind === "tuple") {
      const items = kind === "list" ? value : value.toArray();
      output.push(kind === "list" ? "[" : "(");
      formatItems(items, output, indent, allowance + 1);
      output.push(kind === "list" ? "]" : items.length === 1 ? ",)" : ")");
      return;
    }
  }
  output.push(rep);
}

/** Format the items of a mapping. */
function formatDictItems(items, output, indent, allowance) {
  const innerIndent = indent + INDENT_PER_LEVEL;
  const delimnl = ",\n" + " ".repeat(innerIndent);
  const lastIndex = items.length - 1;
  items.forEach(([key, value], index) => {
    const last = index === lastIndex;
    const rep = pyRepr(key);
    output.push(rep);
    output.push(": ");
    format(value, output, innerIndent + rep.length + 2, last ? allowance : 1);
    if (!last) output.push(delimnl);
  });
}

/** Format the items of a sequence. */
function formatItems(items, output, indent, allowance) {
  const innerIndent = indent + INDENT_PER_LEVEL;
  const delimnl = ",\n" + " ".repeat(innerIndent);
  let delim = "";
  const lastIndex = items.length - 1;
  items.forEach((item, index) => {
    const last = index === lastIndex;
    output.push(delim);
    delim = delimnl;
    format(item, output, innerIndent, last ? allowance : 1);
  });
}

module.exports = { pformat };
