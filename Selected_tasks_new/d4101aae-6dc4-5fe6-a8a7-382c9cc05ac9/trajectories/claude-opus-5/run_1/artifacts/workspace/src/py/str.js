"use strict";

/**
 * Helpers that make JavaScript strings behave like Python strings, which are
 * sequences of code points rather than UTF-16 code units.
 */

/**
 * Split a string into its code points.
 *
 * @param {string} text The string to split.
 * @returns {string[]} One entry per code point.
 */
function cpArray(text) {
  return Array.from(text);
}

/**
 * The length of a string in code points.
 *
 * @param {string} text The string to measure.
 * @returns {number} The number of code points.
 */
function cpLen(text) {
  let count = 0;
  for (let i = 0; i < text.length; i++) {
    const code = text.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff && i + 1 < text.length) {
      const next = text.charCodeAt(i + 1);
      if (next >= 0xdc00 && next <= 0xdfff) i++;
    }
    count++;
  }
  return count;
}

/**
 * Convert a code point index into a UTF-16 index.
 *
 * @param {string} text The string to index into.
 * @param {number} index The code point index.
 * @returns {number} The UTF-16 index, clamped to the string length.
 */
function cpIndexToUtf16(text, index) {
  if (index <= 0) return 0;
  let count = 0;
  let i = 0;
  while (i < text.length) {
    if (count === index) return i;
    const code = text.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff && i + 1 < text.length) {
      const next = text.charCodeAt(i + 1);
      if (next >= 0xdc00 && next <= 0xdfff) i++;
    }
    i++;
    count++;
  }
  return text.length;
}

/**
 * Slice a string by code point indices, like Python's `text[start:end]`.
 *
 * @param {string} text The string to slice.
 * @param {number} start The first code point index.
 * @param {number} [end] The code point index to stop before.
 * @returns {string} The slice.
 */
function cpSlice(text, start, end) {
  if (!/[\uD800-\uDBFF]/.test(text)) return text.slice(start, end);
  const startIndex = cpIndexToUtf16(text, start);
  const endIndex = end === undefined ? text.length : cpIndexToUtf16(text, end);
  return text.slice(startIndex, endIndex);
}

/** Python's `str.isdigit()` restricted to the ASCII digits used by rich. */
function isDigits(text) {
  return text.length > 0 && /^[0-9]+$/.test(text);
}

const LINE_BOUNDARIES = /\r\n|[\n\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029]/g;

/**
 * Python's `str.splitlines`.
 *
 * @param {string} text The text to split.
 * @param {boolean} [keepends] Keep the line boundaries in the result.
 * @returns {string[]} The lines.
 */
function splitlines(text, keepends = false) {
  if (text === "") return [];
  const lines = [];
  let start = 0;
  LINE_BOUNDARIES.lastIndex = 0;
  let match;
  while ((match = LINE_BOUNDARIES.exec(text)) !== null) {
    const end = match.index;
    lines.push(keepends ? text.slice(start, end + match[0].length) : text.slice(start, end));
    start = end + match[0].length;
    LINE_BOUNDARIES.lastIndex = start;
  }
  if (start < text.length) lines.push(text.slice(start));
  return lines;
}

module.exports = { cpArray, cpLen, cpSlice, cpIndexToUtf16, isDigits, splitlines };
