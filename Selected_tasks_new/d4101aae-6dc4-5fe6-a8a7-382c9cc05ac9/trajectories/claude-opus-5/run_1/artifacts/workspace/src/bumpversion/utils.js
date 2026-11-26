"use strict";

const fs = require("node:fs");
const path = require("node:path");
const { spawnSync } = require("node:child_process");
const re = require("../py/re");
const { formatFieldNames } = require("../py/format");
const { pyStr } = require("../py/repr");
const { BumpVersionError } = require("./exceptions");
const { getIndentedLogger } = require("./ui");

const logger = getIndentedLogger("bumpversion.utils");

/**
 * Extract the regex flags from the start of a pattern.
 *
 * @param {string} regexPattern The pattern that might start with regex flags.
 * @returns {[string, string]} The pattern without the flags and the flag string.
 */
function extractRegexFlags(regexPattern) {
  const flagPattern = re.compile("^(\\(\\?[aiLmsux]+\\))");
  const bits = flagPattern.split(regexPattern);
  return bits.length === 1 ? [regexPattern, ""] : [bits[2], bits[1]];
}

/**
 * Sort a dictionary recursively by key.
 *
 * @param {*} inputValue The value to sort.
 * @returns {*} The sorted value.
 */
function recursiveSortDict(inputValue) {
  if (inputValue === null || typeof inputValue !== "object" || Array.isArray(inputValue)) return inputValue;
  if (inputValue instanceof Map) return inputValue;
  if (Object.getPrototypeOf(inputValue) !== Object.prototype && Object.getPrototypeOf(inputValue) !== null) {
    return inputValue;
  }
  const result = {};
  for (const key of Object.keys(inputValue).sort()) result[key] = recursiveSortDict(inputValue[key]);
  return result;
}

/**
 * Render a mapping as a comma-delimited `key=value` string, sorted by key.
 *
 * @param {object|Map} d The mapping.
 * @returns {string} The rendered string.
 */
function keyValString(d) {
  const entries = d instanceof Map ? Array.from(d.entries()) : Object.entries(d);
  entries.sort((left, right) => (left[0] < right[0] ? -1 : left[0] > right[0] ? 1 : 0));
  return entries.map(([key, value]) => `${key}=${pyStr(value)}`).join(", ");
}

/**
 * The labels used by a serialization format.
 *
 * @param {string} serializeFormat The format string.
 * @returns {string[]} The labels.
 */
function labelsForFormat(serializeFormat) {
  return formatFieldNames(serializeFormat);
}

/**
 * Keep only the key-values that are not `null`/`undefined`.
 *
 * @param {object} kwargs The candidate overrides.
 * @returns {object} The overrides that are set.
 */
function getOverrides(kwargs) {
  const result = {};
  for (const [key, value] of Object.entries(kwargs)) {
    if (value !== null && value !== undefined) result[key] = value;
  }
  return result;
}

/**
 * Retrieve the value of a nested key in a mapping.
 *
 * @param {object|Map} d The mapping to search.
 * @param {string} dottedPath The dotted path to the key.
 * @returns {*} The value at the path.
 */
function getNestedValue(d, dottedPath) {
  const keys = dottedPath.split(".");
  let current = d;
  for (let index = 0; index < keys.length; index++) {
    const key = keys[index];
    const isMapping = current instanceof Map || (current !== null && typeof current === "object");
    if (!isMapping) {
      const error = new Error(`Element at '${keys.slice(0, index).join(".")}' is not a dictionary`);
      error.name = "ValueError";
      throw error;
    }
    const has = current instanceof Map ? current.has(key) : Object.prototype.hasOwnProperty.call(current, key);
    if (!has) {
      const error = new Error(`Key '${key}' not found at '${keys.slice(0, index).join(".")}'`);
      error.name = "KeyError";
      throw error;
    }
    current = current instanceof Map ? current.get(key) : current[key];
  }
  return current;
}

/**
 * Set the value of a nested key in a mapping.
 *
 * @param {object|Map} d The mapping to update.
 * @param {*} value The value to set.
 * @param {string} dottedPath The dotted path to the key.
 */
function setNestedValue(d, value, dottedPath) {
  const keys = dottedPath.split(".");
  const lastElement = keys[keys.length - 1];
  let current = d;
  for (let index = 0; index < keys.length; index++) {
    const key = keys[index];
    const get = (container, name) => (container instanceof Map ? container.get(name) : container[name]);
    const has = (container, name) =>
      container instanceof Map ? container.has(name) : Object.prototype.hasOwnProperty.call(container, name);
    if (key === lastElement) {
      if (current instanceof Map) current.set(key, value);
      else current[key] = value;
    } else if (!has(current, key)) {
      const error = new Error(`Key '${key}' not found at '${keys.slice(0, index).join(".")}'`);
      error.name = "KeyError";
      throw error;
    } else if (typeof get(current, key) !== "object" || get(current, key) === null) {
      const error = new Error(`Path '${keys.slice(0, index + 1).join(".")}' does not lead to a dictionary.`);
      error.name = "ValueError";
      throw error;
    } else {
      current = get(current, key);
    }
  }
}

/**
 * Format the error message of a failed command and re-raise it.
 *
 * @param {object} exc The error with `cmd`, `returncode`, `stdout` and `stderr`.
 */
function formatAndRaiseError(exc) {
  let errMsg;
  if (exc && exc.cmd) {
    const output = [exc.stdout, exc.stderr].filter((item) => item).join("\n");
    const cmd = exc.cmd.join(" ");
    errMsg = `Failed to run \`${cmd}\`: return code ${exc.returncode}, output: ${output}`;
  } else {
    errMsg = `Failed to run a command: ${exc}`;
  }
  logger.exception(errMsg);
  throw new BumpVersionError(errMsg);
}

/** Raised when a subprocess exits with a non-zero status, like Python's `CalledProcessError`. */
class CalledProcessError extends Error {
  /**
   * @param {number} returncode The exit status.
   * @param {string[]} cmd The command.
   * @param {string} stdout The standard output.
   * @param {string} stderr The standard error.
   */
  constructor(returncode, cmd, stdout, stderr) {
    super(`Command '${cmd.join(" ")}' returned non-zero exit status ${returncode}.`);
    this.name = "CalledProcessError";
    this.returncode = returncode;
    this.cmd = cmd;
    this.stdout = stdout;
    this.stderr = stderr;
  }
}

/**
 * Run a command and return its output, raising on failure.
 *
 * @param {string[]} command The command and its arguments.
 * @param {object|null} [env] The environment for the command.
 * @returns {{returncode: number, stdout: string, stderr: string}} The result.
 */
function runCommand(command, env = null) {
  const result = spawnSync(command[0], command.slice(1), {
    encoding: "utf-8",
    env: env || process.env,
  });
  if (result.error) {
    const error = new Error(result.error.message);
    error.name = result.error.code === "ENOENT" ? "FileNotFoundError" : result.error.code || "OSError";
    throw error;
  }
  const output = { returncode: result.status, stdout: result.stdout || "", stderr: result.stderr || "" };
  if (result.status !== 0) {
    throw new CalledProcessError(result.status, command, output.stdout, output.stderr);
  }
  return output;
}

/**
 * The nearest ancestor of `start` (inclusive) containing a `.git` or `.hg` entry.
 *
 * @param {string} start The directory to start searching from.
 * @returns {string|null} The repository root, or `null`.
 */
function findRepoRoot(start) {
  let current = path.resolve(start);
  for (;;) {
    if (fs.existsSync(path.join(current, ".git")) || fs.existsSync(path.join(current, ".hg"))) return current;
    const parent = path.dirname(current);
    if (parent === current) return null;
    current = parent;
  }
}

/**
 * Determine if a path is inside a parent path.
 *
 * @param {string} parent The parent directory.
 * @param {string} candidate The path to check.
 * @returns {boolean} `true` when the path is relative or inside the parent.
 */
function isSubpath(parent, candidate) {
  const candidatePath = String(candidate);
  if (!path.isAbsolute(candidatePath)) return true;
  try {
    const resolvedParent = fs.realpathSync.native(path.resolve(String(parent)));
    const resolvedPath = path.resolve(candidatePath);
    const relative = path.relative(resolvedParent, resolvedPath);
    return !relative.startsWith("..") && !path.isAbsolute(relative);
  } catch (error) {
    return false;
  }
}

module.exports = {
  extractRegexFlags,
  recursiveSortDict,
  keyValString,
  labelsForFormat,
  getOverrides,
  getNestedValue,
  setNestedValue,
  formatAndRaiseError,
  runCommand,
  findRepoRoot,
  isSubpath,
  CalledProcessError,
};
