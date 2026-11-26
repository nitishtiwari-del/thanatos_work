"use strict";

/**
 * Python's `inspect.cleandoc`: strip leading whitespace common to all lines
 * after the first, and drop leading and trailing blank lines.
 *
 * @param {string} doc The docstring.
 * @returns {string} The cleaned docstring.
 */
function cleandoc(doc) {
  if (!doc) return "";
  const lines = doc.expandTabs ? doc.expandTabs().split("\n") : expandTabs(doc).split("\n");
  let margin = Infinity;
  for (let i = 1; i < lines.length; i++) {
    const content = lines[i].replace(/^\s+/, "");
    if (content) margin = Math.min(margin, lines[i].length - content.length);
  }
  if (lines.length) lines[0] = lines[0].replace(/^\s+/, "");
  if (margin !== Infinity) {
    for (let i = 1; i < lines.length; i++) lines[i] = lines[i].slice(margin);
  }
  while (lines.length && !lines[lines.length - 1].trim()) lines.pop();
  while (lines.length && !lines[0].trim()) lines.shift();
  return lines.join("\n");
}

/**
 * Python's `str.expandtabs`.
 *
 * @param {string} text The text.
 * @param {number} [tabSize] The tab size.
 * @returns {string} The text with tabs expanded.
 */
function expandTabs(text, tabSize = 8) {
  let output = "";
  let column = 0;
  for (const char of text) {
    if (char === "\t") {
      const spaces = tabSize - (column % tabSize);
      output += " ".repeat(spaces);
      column += spaces;
    } else if (char === "\n" || char === "\r") {
      output += char;
      column = 0;
    } else {
      output += char;
      column += 1;
    }
  }
  return output;
}

/**
 * Python's `textwrap.indent` with the default predicate.
 *
 * @param {string} text The text to indent.
 * @param {string} prefix The prefix for non-empty lines.
 * @returns {string} The indented text.
 */
function indent(text, prefix) {
  return text
    .split("\n")
    .map((line) => (line.trim() ? prefix + line : line))
    .join("\n");
}

module.exports = { cleandoc, expandTabs, indent };
