"use strict";

const path = require("node:path");
const re = require("../../py/re");
const pyglob = require("../../py/glob");
const { PyTuple } = require("../../py/values");
const { pyRepr } = require("../../py/repr");
const { FileChange } = require("./models");
const { BumpVersionError, ConfigurationError, FileNotFoundError } = require("../exceptions");
const { getIndentedLogger } = require("../ui");
const { findRepoRoot } = require("../utils");
const { VersionComponentSpec } = require("../versioning/models");

const REPO_ROOT_TOKEN = "{" + "repo_root}";

const logger = getIndentedLogger("bumpversion.config.utils");

/**
 * Make sure all file configurations have the global defaults.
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
    include_bumps: new PyTuple(Object.keys(configDict.parts instanceof Map ? Object.fromEntries(configDict.parts) : configDict.parts)),
  };
  for (const filecfg of configDict.files) {
    const isMapping =
      filecfg !== null &&
      typeof filecfg === "object" &&
      !Array.isArray(filecfg) &&
      !(filecfg instanceof PyTuple);
    if (!isMapping) {
      throw new ConfigurationError(`Each 'files' entry must be a table/mapping, got ${pyRepr(filecfg)}.`);
    }
  }
  const files = configDict.files
    .filter((filecfg) => filecfg && Object.keys(filecfg).length)
    .map((filecfg) => {
      const entry = {};
      for (const [key, value] of Object.entries(filecfg)) {
        if (value !== null && value !== undefined) entry[key] = value;
      }
      return entry;
    });
  for (const entry of files) {
    for (const [key, value] of Object.entries(defaults)) {
      if (!Object.prototype.hasOwnProperty.call(entry, key)) entry[key] = value;
    }
  }
  return files.map((entry) => new FileChange(entry));
}

/**
 * Resolve the `filename` and `glob` of each file configuration in place.
 *
 * @param {FileChange[]} files The file configurations.
 * @param {string|null} configFile The configuration file the files were read from.
 */
function resolveFilePaths(files, configFile) {
  const configDir = configFile ? path.dirname(path.resolve(configFile)) : process.cwd();
  const rebase = configDir !== path.resolve(process.cwd());
  const repoRoot = findRepoRoot(configDir);
  const token = REPO_ROOT_TOKEN;

  const resolve = (value, escapeValue = false, negatable = false) => {
    let text = value;
    const negated = negatable && text.startsWith("!");
    if (negated) text = text.slice(1);
    if (text.includes(token)) {
      if (repoRoot === null) {
        throw new ConfigurationError(`'${token}' used in '${text}', but not in a git or mercurial repository.`);
      }
      const root = repoRoot.split(path.sep).join("/");
      text = text.split(token).join(escapeValue ? pyglob.escape(root) : root);
    }
    const isAbsolute = text.startsWith("/") || /^[A-Za-z]:[\\/]/.test(text) || text.startsWith("\\");
    if (rebase && !isAbsolute) {
      const base = configDir.split(path.sep).join("/");
      text = `${escapeValue ? pyglob.escape(base) : base}/${text}`;
    }
    return negated ? `!${text}` : text;
  };

  for (const fileCfg of files) {
    if (fileCfg.filename) fileCfg.filename = resolve(fileCfg.filename);
    if (fileCfg.glob) {
      fileCfg.glob = resolve(fileCfg.glob, true);
      if (fileCfg.glob_exclude) {
        fileCfg.glob_exclude = new PyTuple(
          fileCfg.glob_exclude.toArray().map((item) => resolve(item, true, true))
        );
      }
    }
  }
}

/**
 * Make sure all version components of the parse pattern are configured.
 *
 * @param {object} configDict The configuration dictionary.
 * @returns {Map<string, VersionComponentSpec>} The component configurations.
 */
function getAllPartConfigs(configDict) {
  let parsingGroups;
  try {
    parsingGroups = re.compile(configDict.parse).groupNames;
  } catch (error) {
    throw new BumpVersionError(`Could not parse regex '${configDict.parse}': ${error.message}`);
  }
  const parts = configDict.parts instanceof Map ? configDict.parts : new Map(Object.entries(configDict.parts || {}));
  const partConfigs = new Map();
  for (const label of parsingGroups) {
    const isIndependent = label.startsWith("$");
    if (parts.has(label)) {
      const value = parts.get(label);
      partConfigs.set(label, value instanceof VersionComponentSpec ? value : new VersionComponentSpec(value));
    } else {
      partConfigs.set(label, new VersionComponentSpec({ independent: isIndependent }));
    }
  }
  return partConfigs;
}

/**
 * Return the file configurations that match a glob pattern.
 *
 * @param {FileChange} fileCfg The file configuration containing the glob.
 * @param {boolean} [ignoreMissing] Don't raise if the pattern matches no files.
 * @returns {FileChange[]} The resolved file configurations.
 */
function resolveGlobFiles(fileCfg, ignoreMissing = false) {
  const files = [];
  const exclude = fileCfg.glob_exclude ? fileCfg.glob_exclude.toArray() : [];
  for (const filenameGlob of pyglob.glob(fileCfg.glob, { exclude })) {
    const newFileCfg = fileCfg.copy();
    newFileCfg.filename = filenameGlob;
    newFileCfg.glob = null;
    files.push(newFileCfg);
  }
  if (!files.length) {
    if (!(fileCfg.ignore_missing_file || ignoreMissing)) {
      throw new FileNotFoundError(`No files found matching glob '${fileCfg.glob}'`);
    }
    logger.info("No files found matching glob '%s', but ignoring", fileCfg.glob);
  }
  return files;
}

module.exports = {
  REPO_ROOT_TOKEN,
  getAllFileConfigs,
  resolveFilePaths,
  getAllPartConfigs,
  resolveGlobFiles,
};
