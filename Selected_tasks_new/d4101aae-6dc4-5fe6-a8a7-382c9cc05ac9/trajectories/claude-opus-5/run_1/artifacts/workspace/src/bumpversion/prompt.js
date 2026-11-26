"use strict";

const fs = require("node:fs");

/**
 * Simple terminal prompts, used by `sample-config` when it asks the user
 * questions. Reading stops at the first end of file, which answers the
 * remaining questions with their defaults.
 */

/** Read a single line from standard input, or `null` at end of file. */
function readLine() {
  const buffer = Buffer.alloc(1);
  let line = "";
  for (;;) {
    let bytes = 0;
    try {
      bytes = fs.readSync(0, buffer, 0, 1, null);
    } catch (error) {
      if (error.code === "EAGAIN") continue;
      bytes = 0;
    }
    if (bytes === 0) return line.length ? line : null;
    const char = buffer.toString("utf-8");
    if (char === "\n") return line;
    line += char;
  }
}

/**
 * Ask for a line of text.
 *
 * @param {string} message The question.
 * @param {string} [defaultValue] The value used when the answer is empty.
 * @param {string} [instruction] Extra guidance shown with the question.
 * @returns {string} The answer.
 */
function text(message, defaultValue = "", instruction = "") {
  process.stdout.write(`? ${message} ${instruction}`.trimEnd() + " ");
  const answer = readLine();
  process.stdout.write("\n");
  if (answer === null || answer.trim() === "") return defaultValue;
  return answer.trim();
}

/**
 * Ask a yes or no question.
 *
 * @param {string} message The question.
 * @param {boolean} [defaultValue] The value used when the answer is empty.
 * @param {string} [instruction] Extra guidance shown with the question.
 * @returns {boolean} The answer.
 */
function confirm(message, defaultValue = false, instruction = "") {
  const hint = instruction || (defaultValue ? "(Y/n)" : "(y/N)");
  process.stdout.write(`? ${message} ${hint} `);
  const answer = readLine();
  process.stdout.write("\n");
  if (answer === null || answer.trim() === "") return defaultValue;
  return /^y/i.test(answer.trim());
}

/**
 * Ask the user to pick one of several choices.
 *
 * @param {string} message The question.
 * @param {string[]} choices The available choices.
 * @param {string} defaultValue The choice used when the answer is empty.
 * @returns {string} The chosen value.
 */
function select(message, choices, defaultValue) {
  process.stdout.write(`? ${message} [${choices.join(", ")}] (${defaultValue}) `);
  const answer = readLine();
  process.stdout.write("\n");
  if (answer === null || answer.trim() === "") return defaultValue;
  const chosen = answer.trim();
  return choices.includes(chosen) ? chosen : defaultValue;
}

module.exports = { text, confirm, select };
