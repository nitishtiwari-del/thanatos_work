"use strict";

const { isDigits } = require("../py/str");
const { Text } = require("./text");
const { renderLines } = require("./render");

/**
 * Determine the console width the way rich does when the output is not a terminal.
 *
 * @param {NodeJS.ProcessEnv} [env] The environment to read `COLUMNS` from.
 * @returns {number} The console width in cells.
 */
function detectWidth(env = process.env) {
  let width = null;
  for (const stream of [process.stdin, process.stdout, process.stderr]) {
    if (stream && stream.isTTY && typeof stream.columns === "number" && stream.columns > 0) {
      width = stream.columns;
      break;
    }
  }
  const columns = env.COLUMNS;
  if (columns !== undefined && isDigits(columns)) width = parseInt(columns, 10);
  return width || 80;
}

/** A minimal rich `Console` that renders to a string buffer. */
class Console {
  /** @param {{width?: number|null, env?: NodeJS.ProcessEnv}} [options] Console options. */
  constructor(options = {}) {
    this.width = options.width ?? detectWidth(options.env);
    this.buffer = [];
  }

  /**
   * Render a renderable (or a string) and append it to the buffer.
   *
   * @param {object|string} [renderable] The renderable to print.
   */
  print(renderable) {
    if (renderable === undefined) {
      this.buffer.push("\n");
      return;
    }
    const target = typeof renderable === "string" ? new Text(renderable) : renderable;
    const lines = renderLines(target, { maxWidth: this.width }, false);
    for (const line of lines) this.buffer.push(line + "\n");
  }

  /** @returns {string} Everything printed so far. */
  getValue() {
    return this.buffer.join("");
  }
}

module.exports = { Console, detectWidth };
