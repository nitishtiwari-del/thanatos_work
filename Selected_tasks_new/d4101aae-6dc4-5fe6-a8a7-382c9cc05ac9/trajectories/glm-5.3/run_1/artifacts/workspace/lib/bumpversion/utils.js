/**
 * General utilities, mirroring `bumpversion/utils.py`.
 */

const { spawnSync } = require("node:child_process");
const { BumpVersionError } = require("./exceptions.js");
const { getIndentedLogger } = require("./ui.js");

const logger = getIndentedLogger("bumpversion.utils");

/**
 * Extract the regex flags from a pattern, like `extract_regex_flags`.
 *
 * @param {string} regexPattern The pattern, which may start with an inline flag
 *   string such as `(?i)`.
 * @returns {[string, string]} The pattern without the flags and the flags.
 */
function extractRegexFlags(regexPattern) {
  const bits = regexPattern.split(/^(\(\?[aiLmsux]+\))/);
  if (bits.length === 1) return [regexPattern, ""];
  return [bits[2], bits[1]];
}

/**
 * Sort a dictionary recursively, like `recursive_sort_dict`.
 *
 * @param {*} inputValue The value.
 * @returns {*} The sorted value.
 */
function recursiveSortDict(inputValue) {
  if (inputValue === null || typeof inputValue !== "object" || Array.isArray(inputValue)) return inputValue;
  // Python's `isinstance(input_value, dict)` is false for arbitrary objects:
  // only plain mapping values are sorted, other objects pass through.
  if (inputValue.constructor !== Object) return inputValue;
  const out = {};
  for (const key of Object.keys(inputValue).sort()) {
    out[key] = recursiveSortDict(inputValue[key]);
  }
  return out;
}

/**
 * Render the dictionary as a comma-delimited key=value string, formatting the
 * values like Python's f-strings (`VersionComponent.__format__`).
 *
 * @param {object} d The dictionary.
 * @returns {string} The string.
 */
function keyValString(d) {
  const { formatValue } = require("../py/format.js");
  return Object.keys(d)
    .sort()
    .map((k) => `${k}=${formatValue(d[k], "")}`)
    .join(", ");
}

/**
 * Return the labels in a format string, like `labels_for_format`.
 *
 * @param {string} serializeFormat The format string.
 * @returns {string[]} The labels.
 */
function labelsForFormat(serializeFormat) {
  const { parseFormat } = require("../py/format.js");
  return parseFormat(serializeFormat)
    .filter((item) => item.fieldName !== null && item.fieldName !== undefined && item.fieldName !== "")
    .map((item) => item.fieldName);
}

/**
 * A dictionary containing only the overridden key-values.
 *
 * @param {object} kwargs The values.
 * @returns {object} The overrides.
 */
function getOverrides(kwargs) {
  const out = {};
  for (const [key, value] of Object.entries(kwargs)) {
    if (value !== null && value !== undefined) out[key] = value;
  }
  return out;
}

/**
 * Retrieve a nested key from a dictionary, like `get_nested_value`.
 *
 * TOML containers are navigated with their `get` method.
 *
 * @param {object|*} d The dictionary.
 * @param {string} path The dotted path.
 * @returns {*} The value.
 */
function getNestedValue(d, path) {
  const keys = path.split(".");
  let current = d;
  keys.forEach((key, index) => {
    if (!isMapping(current)) {
      throw new PyValueError(`Element at '${keys.slice(0, index).join(".")}' is not a dictionary`);
    }
    if (!mappingHas(current, key)) {
      throw new PyKeyError(`Key '${key}' not found at '${keys.slice(0, index).join(".")}'`);
    }
    current = mappingGet(current, key);
  });
  return current;
}

/**
 * Set a nested key in a dictionary, like `set_nested_value`.
 *
 * @param {object} d The dictionary.
 * @param {*} value The value.
 * @param {string} path The dotted path.
 */
function setNestedValue(d, value, path) {
  const keys = path.split(".");
  const lastElement = keys[keys.length - 1];
  let current = d;
  keys.forEach((key, index) => {
    if (key === lastElement) {
      mappingSet(current, key, value);
    } else if (!mappingHas(current, key)) {
      throw new PyKeyError(`Key '${key}' not found at '${keys.slice(0, index).join(".")}'`);
    } else if (!isMapping(mappingGet(current, key))) {
      throw new PyValueError(`Path '${keys.slice(0, index + 1).join(".")}' does not lead to a dictionary.`);
    } else {
      current = mappingGet(current, key);
    }
  });
}

/**
 * Whether a value is a mapping: a plain object or a TOML container.
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is a mapping.
 */
function isMapping(value) {
  if (value === null || typeof value !== "object") return false;
  if (Array.isArray(value)) return false;
  return true;
}

/**
 * Whether a mapping contains a key.
 *
 * @param {*} mapping The mapping.
 * @param {string} key The key.
 * @returns {boolean} Whether it contains the key.
 */
function mappingHas(mapping, key) {
  if (typeof mapping.has === "function") return mapping.has(key);
  return key in mapping;
}

/**
 * Get a value from a mapping.
 *
 * @param {*} mapping The mapping.
 * @param {string} key The key.
 * @returns {*} The value.
 */
function mappingGet(mapping, key) {
  if (typeof mapping.get === "function") {
    const value = mapping.get(key);
    if (value === undefined) throw new PyKeyError(key);
    return value;
  }
  return mapping[key];
}

/**
 * Set a value in a mapping.
 *
 * @param {*} mapping The mapping.
 * @param {string} key The key.
 * @param {*} value The value.
 */
function mappingSet(mapping, key, value) {
  if (typeof mapping.set === "function") {
    mapping.set(key, value);
    return;
  }
  mapping[key] = value;
}

/** Python's `KeyError`. */
/** Python's `KeyError`. */
class PyKeyError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "KeyError";
  }
}

/** Python's `ValueError`. */
class PyValueError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "ValueError";
  }
}

/** Python's `pydantic.ValidationError`. */
class PyValidationError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "ValidationError";
  }
}

/** Python's `FileNotFoundError`. */
class PyFileNotFoundError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "FileNotFoundError";
    this.code = "ENOENT";
  }
}

/** Python's `OSError`, for errors without an underlying `errno`. */
class PyOSError extends Error {
  /**
   * @param {string} message The error message.
   */
  constructor(message) {
    super(message);
    this.name = "OSError";
  }
}

/** An error from a command that exited with a non-zero status. */
class CalledProcessError extends Error {
  /**
   * @param {number} returncode The exit code.
   * @param {string[]} cmd The command.
   * @param {string} [stdout] The standard output.
   * @param {string} [stderr] The standard error.
   */
  constructor(returncode, cmd, stdout = "", stderr = "") {
    // `" ".join(cmd)` joins a string's characters, like Python.
    const cmdText = Array.isArray(cmd) ? cmd.join(" ") : [...String(cmd)].join(" ");
    super(`Command '${cmdText}' returned non-zero exit status ${returncode}.`);
    this.returncode = returncode;
    this.cmd = cmd;
    this.stdout = stdout;
    this.stderr = stderr;
  }
}

/**
 * Format the error message from an exception and re-raise it as a
 * `BumpVersionError`, like `format_and_raise_error`.
 *
 * @param {Error} exc The exception.
 */
function formatAndRaiseError(exc) {
  let errMessage;
  if (exc instanceof CalledProcessError) {
    const output = [exc.stdout, exc.stderr].filter((x) => x).join("\n");
    // `" ".join(cmd)` joins a string's characters, like Python.
    const cmd = Array.isArray(exc.cmd) ? exc.cmd.join(" ") : [...String(exc.cmd)].join(" ");
    errMessage = `Failed to run \`${cmd}\`: return code ${exc.returncode}, output: ${output}`;
  } else {
    errMessage = `Failed to run a command: ${exc}`;
  }
  logger.exception(errMessage);
  throw new BumpVersionError(errMessage);
}

/**
 * Run a shell command and return its output, like `run_command`.
 *
 * @param {string[]} command The command and arguments.
 * @param {object|null} [env] The environment for the child process.
 * @returns {{stdout: string, stderr: string, returncode: number}} The completed process.
 */
function runCommand(command, env = null) {
  const options = { encoding: "utf8", stdio: ["inherit", "pipe", "pipe"] };
  if (env !== null) options.env = env;
  const result = spawnSync(command[0], command.slice(1), options);
  if (result.status !== 0) {
    if (result.status !== null) {
      throw new CalledProcessError(result.status, command, result.stdout ?? "", result.stderr ?? "");
    }
    throw new Error(`Command '${command.join(" ")}' failed: ${result.error ? result.error.message : "unknown error"}`);
  }
  return { stdout: result.stdout, stderr: result.stderr, returncode: 0 };
}

/**
 * Return the nearest ancestor of `start` (inclusive) containing a `.git` or
 * `.hg` entry, like `find_repo_root`.
 *
 * @param {string} start The directory to start searching from.
 * @returns {string|null} The repository root, or null.
 */
/**
 * Resolve a path like Python's `Path.resolve`: symlinks are resolved for the
 * components that exist; the rest is normalized and made absolute.
 *
 * @param {string} p The path.
 * @returns {string} The resolved path.
 */
function pyPathResolve(p) {
  const { resolve, dirname, basename } = require("node:path");
  const fs = require("node:fs");
  const absolute = resolve(p);
  const rest = [];
  let current = absolute;
  while (true) {
    if (fs.existsSync(current)) {
      return fs.realpathSync(current) + (rest.length ? `/${rest.reverse().join("/")}` : "");
    }
    rest.push(basename(current));
    const parent = dirname(current);
    if (parent === current) return current + (rest.length ? `/${rest.reverse().join("/")}` : "");
    current = parent;
  }
}

function findRepoRoot(start) {
  const { resolve, dirname } = require("node:path");
  let dir = resolve(start);
  if (require("node:fs").existsSync(dir) && !require("node:fs").statSync(dir).isDirectory()) dir = dirname(dir);
  while (true) {
    if (
      require("node:fs").existsSync(require("node:path").join(dir, ".git")) ||
      require("node:fs").existsSync(require("node:path").join(dir, ".hg"))
    ) {
      return dir;
    }
    const parent = dirname(dir);
    if (parent === dir) return null;
    dir = parent;
  }
}

/**
 * Whether a path is inside a parent path, like `is_subpath`.
 *
 * Relative paths count as inside.
 *
 * @param {string} parent The parent directory.
 * @param {string} path The path to check.
 * @returns {boolean} Whether the path is a subpath.
 */
function isSubpath(parent, path) {
  const { isAbsolute, resolve, relative } = require("node:path");
  const normalizedPath = path;
  if (!isAbsolute(normalizedPath)) return true;
  try {
    const resolvedParent = resolve(parent);
    const resolvedPath = resolve(normalizedPath);
    return relative(resolvedParent, resolvedPath).startsWith("..") === false;
  } catch {
    return false;
  }
}

/**
 * Split a string into lines, like Python's `str.splitlines`.
 *
 * Python splits on a wider set of line boundaries than JavaScript.
 *
 * @param {string} s The string.
 * @returns {string[]} The lines.
 */
function pySplitlines(s) {
  if (s === "") return [];
  const parts = s.split(/\r\n|[\n\r\v\f\x1c\x1d\x1e\x85\u2028\u2029]/);
  // Python's splitlines keeps no trailing empty piece for the final newline.
  if (parts.length > 1 && parts[parts.length - 1] === "" && /[\n\r\v\f\x1c\x1d\x1e\x85\u2028\u2029]$/.test(s)) {
    parts.pop();
  }
  return parts;
}

module.exports = {
  CalledProcessError,
  PyFileNotFoundError,
  PyKeyError,
  PyOSError,
  PyValidationError,
  pyPathResolve,
  PyValueError,
  extractRegexFlags,
  findRepoRoot,
  formatAndRaiseError,
  getNestedValue,
  getOverrides,
  isSubpath,
  keyValString,
  labelsForFormat,
  pySplitlines,
  recursiveSortDict,
  runCommand,
  setNestedValue,
};
