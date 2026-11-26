"use strict";

/**
 * A port of Python's `fnmatch` module (case sensitive on POSIX).
 */

/**
 * Translate a shell pattern into a regular expression source.
 *
 * @param {string} pattern The shell pattern.
 * @returns {string} The regex source.
 */
function translate(pattern) {
  let index = 0;
  const result = [];
  const chars = Array.from(pattern);
  while (index < chars.length) {
    const char = chars[index];
    index += 1;
    if (char === "*") {
      result.push("*");
    } else if (char === "?") {
      result.push(".");
    } else if (char === "[") {
      let j = index;
      if (j < chars.length && chars[j] === "!") j += 1;
      if (j < chars.length && chars[j] === "]") j += 1;
      while (j < chars.length && chars[j] !== "]") j += 1;
      if (j >= chars.length) {
        result.push("\\[");
      } else {
        let stuff = chars.slice(index, j).join("");
        if (!stuff.includes("--")) {
          stuff = stuff.replace(/\\/g, "\\\\");
        } else {
          stuff = stuff
            .split("-")
            .map((chunk) => chunk.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"))
            .join("-");
        }
        stuff = stuff.replace(/([&~|])/g, "\\$1");
        index = j + 1;
        if (stuff.startsWith("!")) stuff = "^" + stuff.slice(1);
        else if (stuff.startsWith("^") || stuff.startsWith("[")) stuff = "\\" + stuff;
        result.push(`[${stuff}]`);
      }
    } else {
      result.push(char.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
    }
  }
  const parts = [];
  for (const item of result) {
    if (item === "*") parts.push(".*");
    else parts.push(item);
  }
  return `(?s:${parts.join("")})\\Z`;
}

const cache = new Map();

/**
 * Test whether a name matches a shell pattern.
 *
 * @param {string} name The name to test.
 * @param {string} pattern The shell pattern.
 * @returns {boolean} `true` when the name matches.
 */
function fnmatch(name, pattern) {
  let regex = cache.get(pattern);
  if (!regex) {
    const source = translate(pattern).replace(/\(\?s:/, "(?:").replace(/\\Z$/, "$");
    regex = new RegExp(`^${source}`, "s");
    cache.set(pattern, regex);
  }
  return regex.test(name);
}

module.exports = { fnmatch, translate };
