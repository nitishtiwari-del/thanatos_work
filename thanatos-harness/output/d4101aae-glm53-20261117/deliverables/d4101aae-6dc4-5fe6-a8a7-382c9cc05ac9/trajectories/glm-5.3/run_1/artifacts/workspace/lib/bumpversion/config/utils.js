/**
 * Helper functions for the config module, mirroring
 * `bumpversion/config/utils.py`.
 */

const { compile: reCompile } = require("../../py/regex.js");
const { glob: wcGlob, escape: globEscape } = require("../../wcmatch/glob.js");
const { BumpVersionError, ConfigurationError } = require("../exceptions.js");
const { FileChange } = require("./models.js");
const { getIndentedLogger } = require("../ui.js");
const { findRepoRoot, PyFileNotFoundError, pyPathResolve } = require("../utils.js");
const { VersionComponentSpec } = require("../versioning/models.js");

const logger = getIndentedLogger("bumpversion.config.utils");

/** The token that expands to the repository root. */
const REPO_ROOT_TOKEN = "{" + "repo_root}";

/**
 * Make sure all file configurations are complete, like `get_all_file_configs`.
 *
 * @param {object} configDict The configuration dictionary.
 * @returns {FileChange[]} The file configurations.
 */
function getAllFileConfigs(configDict) {
  const defaults = {
    parse: configDict.parse,
    serialize: configDict.serialize,
    search: configDict.search,
    replace: configDict.replace,
    ignore_missing_version: configDict.ignore_missing_version,
    ignore_missing_file: configDict.ignore_missing_files,
    regex: configDict.regex,
    include_bumps: Object.keys(configDict.parts),
  };
  for (const filecfg of configDict.files) {
    if (typeof filecfg !== "object" || filecfg === null || Array.isArray(filecfg)) {
      const { pyRepr } = require("../../py/values.js");
      throw new ConfigurationError(`Each 'files' entry must be a table/mapping, got ${pyRepr(filecfg)}.`);
    }
  }
  const files = configDict.files
    .filter((filecfg) => filecfg)
    .map((filecfg) => {
      const out = {};
      for (const [key, value] of Object.entries(filecfg)) {
        if (value !== null && value !== undefined) out[key] = value;
      }
      return out;
    });
  for (const f of files) {
    for (const [key, value] of Object.entries(defaults)) {
      if (!(key in f)) f[key] = value;
    }
  }
  return files.map((f) => fileChangeFromDict(f));
}

/**
 * Build a `FileChange` from a configuration dictionary, like pydantic does.
 *
 * @param {object} f The file configuration.
 * @returns {FileChange} The file change.
 */
function fileChangeFromDict(f) {
  return new FileChange({
    parse: f.parse,
    serialize: f.serialize,
    search: f.search,
    replace: f.replace,
    regex: f.regex,
    ignoreMissingVersion: f.ignore_missing_version,
    ignoreMissingFile: f.ignore_missing_file,
    filename: f.filename ?? null,
    glob: f.glob ?? null,
    globExclude: f.glob_exclude ?? null,
    keyPath: f.key_path ?? null,
    includeBumps: f.include_bumps ?? null,
    excludeBumps: f.exclude_bumps ?? [],
  });
}

/**
 * Resolve `filename` and `glob` of each file configuration in place, like
 * `resolve_file_paths`.
 *
 * @param {FileChange[]} files The file configurations to update in place.
 * @param {string|null} configFile The configuration file, if any.
 */
function resolveFilePaths(files, configFile) {
  const { resolve, isAbsolute, posix } = require("node:path");
  const configDir = configFile ? dirnameOf(pyPathResolve(configFile)) : process.cwd();
  // Leave paths untouched when they already resolve from the cwd, to keep output stable.
  const rebase = configDir !== resolve(process.cwd());
  const repoRoot = findRepoRoot(configDir);
  const token = REPO_ROOT_TOKEN;

  /**
   * Resolve a single path value.
   *
   * @param {string} value The value.
   * @param {boolean} [escape] Whether to escape the value for globbing.
   * @param {boolean} [negatable] Whether the value may be negated.
   * @returns {string} The resolved value.
   */
  const resolveValue = (value, escape = false, negatable = false) => {
    const negated = negatable && value.startsWith("!");
    if (negated) value = value.slice(1);
    if (value.includes(token)) {
      if (repoRoot === null) {
        throw new ConfigurationError(
          `'${token}' used in '${value}', but not in a git or mercurial repository.`,
        );
      }
      const root = repoRoot.split("\\").join("/");
      value = value.split(token).join(escape ? globEscape(root) : root);
    }
    // Check both flavours so `/foo` and `C:\foo` are absolute on every platform.
    if (rebase && !isAbsolute(value) && !/^([a-zA-Z]:|\\\\)/.test(value)) {
      const base = configDir.split("\\").join("/");
      value = `${escape ? globEscape(base) : base}/${value}`;
    }
    return negated ? `!${value}` : value;
  };

  for (const fileCfg of files) {
    if (fileCfg.filename) {
      fileCfg.filename = resolveValue(fileCfg.filename);
    }
    if (fileCfg.glob) {
      fileCfg.glob = resolveValue(fileCfg.glob, true);
      if (fileCfg.globExclude) {
        fileCfg.globExclude = fileCfg.globExclude.map((p) => resolveValue(p, true, true));
      }
    }
  }
}

/**
 * The directory part of a path, like `Path.parent`.
 *
 * @param {string} p The path.
 * @returns {string} The directory.
 */
function dirnameOf(p) {
  const { dirname } = require("node:path");
  return dirname(p);
}

/**
 * Make sure all version components are included, like `get_all_part_configs`.
 *
 * @param {object} configDict The configuration dictionary.
 * @returns {Object<string, object>} The part configurations.
 */
function getAllPartConfigs(configDict) {
  let parsingGroups;
  try {
    parsingGroups = [...reCompile(configDict.parse).groupIndex.keys()];
  } catch (e) {
    throw new BumpVersionError(`Could not parse regex '${configDict.parse}': ${e.message}`);
  }
  const parts = configDict.parts ?? {};

  const partConfigs = {};
  for (const label of parsingGroups) {
    const isInIndependent = label.startsWith("$");
    partConfigs[label] =
      label in parts
        ? new VersionComponentSpec(partSpecFromDict(parts[label]))
        : new VersionComponentSpec({ independent: isInIndependent });
  }
  return partConfigs;
}

/**
 * The options for a `VersionComponentSpec` from a part configuration.
 *
 * The `model_validator` that sets `always_increment` when `calver_format` is
 * present runs here, before the constructor sees the values.
 *
 * @param {object} part The part configuration.
 * @returns {object} The options.
 */
function partSpecFromDict(part) {
  const out = {
    values: part.values,
    optionalValue: part.optional_value,
    firstValue: part.first_value,
    independent: part.independent,
    alwaysIncrement: part.always_increment,
    calverFormat: part.calver_format,
    dependsOn: part.depends_on,
  };
  if (out.calverFormat && !("always_increment" in part)) {
    out.alwaysIncrement = true;
  }
  return out;
}

/**
 * Return a list of file configurations that match the glob pattern, like
 * `resolve_glob_files`.
 *
 * @param {FileChange} fileCfg The file configuration containing the glob pattern.
 * @param {boolean} [ignoreMissing] Don't raise if the pattern matches no files.
 * @returns {FileChange[]} The resolved file configurations.
 */
function resolveGlobFiles(fileCfg, ignoreMissing = false) {
  const files = [];
  const exclude = fileCfg.globExclude || [];
  const globFlags = GLOBSTAR | FORCEUNIX | SPLIT | EXTGLOB;
  const matches = wcGlob(fileCfg.glob, { flags: globFlags, exclude });
  for (const filenameGlob of matches) {
    const newFileCfg = fileCfg.copy();
    newFileCfg.filename = filenameGlob;
    newFileCfg.glob = null;
    files.push(newFileCfg);
  }
  if (files.length === 0) {
    if (!(fileCfg.ignoreMissingFile || ignoreMissing)) {
      throw new PyFileNotFoundError(`No files found matching glob '${fileCfg.glob}'`);
    }
    logger.info("No files found matching glob '%s', but ignoring", [fileCfg.glob]);
  }
  return files;
}

const { GLOBSTAR, FORCEUNIX, SPLIT, EXTGLOB } = require("../../wcmatch/wcparse.js");

module.exports = {
  REPO_ROOT_TOKEN,
  getAllFileConfigs,
  getAllPartConfigs,
  resolveFilePaths,
  resolveGlobFiles,
};
