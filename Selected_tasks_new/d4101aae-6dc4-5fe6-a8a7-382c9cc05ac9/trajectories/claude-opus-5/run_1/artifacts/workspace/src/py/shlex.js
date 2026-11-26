"use strict";

/**
 * A port of Python's `shlex.split(text, posix=True)`.
 *
 * @param {string} text The text to split.
 * @returns {string[]} The resulting arguments.
 */
function shlexSplit(text) {
  const result = [];
  let current = null;
  let index = 0;
  const whitespace = " \t\r\n\f\v";
  while (index < text.length) {
    const char = text[index];
    if (whitespace.includes(char)) {
      if (current !== null) {
        result.push(current);
        current = null;
      }
      index += 1;
      continue;
    }
    if (char === "'") {
      index += 1;
      let value = "";
      while (index < text.length && text[index] !== "'") {
        value += text[index];
        index += 1;
      }
      if (index >= text.length) throw new Error("No closing quotation");
      index += 1;
      current = (current ?? "") + value;
      continue;
    }
    if (char === '"') {
      index += 1;
      let value = "";
      while (index < text.length && text[index] !== '"') {
        if (text[index] === "\\" && index + 1 < text.length && '"\\$`\n'.includes(text[index + 1])) {
          value += text[index + 1];
          index += 2;
          continue;
        }
        value += text[index];
        index += 1;
      }
      if (index >= text.length) throw new Error("No closing quotation");
      index += 1;
      current = (current ?? "") + value;
      continue;
    }
    if (char === "\\") {
      if (index + 1 < text.length) {
        current = (current ?? "") + text[index + 1];
        index += 2;
      } else {
        throw new Error("No escaped character");
      }
      continue;
    }
    if (char === "#" && (current === null || current === "")) {
      while (index < text.length && text[index] !== "\n") index += 1;
      continue;
    }
    current = (current ?? "") + char;
    index += 1;
  }
  if (current !== null) result.push(current);
  return result;
}

const UNSAFE = /[^\w@%+=:,./-]/;

/**
 * A port of Python's `shlex.quote`.
 *
 * @param {string} value The value to quote.
 * @returns {string} The shell-safe value.
 */
function shlexQuote(value) {
  if (value === "") return "''";
  if (!UNSAFE.test(value)) return value;
  return "'" + value.split("'").join(`'"'"'`) + "'";
}

module.exports = { shlexSplit, shlexQuote };
