/**
 * Methods for finding and reading configuration files, mirroring
 * `bumpversion/config/files.py`.
 */

const fs = require("node:fs");
const path = require("node:path");
const { getIndentedLogger } = require("../ui.js");
const { printWarning } = require("../ui.js");
const { findRepoRoot } = require("../utils.js");

const logger = getIndentedLogger("bumpversion.config.files");

/** The order files are searched in. */
const CONFIG_FILE_SEARCH_ORDER = [".bumpversion.cfg", ".bumpversion.toml", "setup.cfg", "pyproject.toml"];

/**
 * Parse a TOML file, returning `{}` if it is invalid or not a mapping.
 *
 * @param {string} p The path.
 * @returns {object} The data.
 */
function loadTomlMapping(p) {
  const toml = require("../../toml/index.js");
  try {
    const data = toml.toPlain(toml.parse(fs.readFileSync(p, "utf-8")));
    return data instanceof Object && !Array.isArray(data) ? data : {};
  } catch {
    return {};
  }
}

/**
 * Retrieve the PEP 621 `project` table, like `get_pep621_info`.
 *
 * @param {string|null} [configFile] The configuration file.
 * @returns {object|null} The `PEP621Info`, if given a `pyproject.toml`.
 */
function getPEP621Info(configFile = null) {
  if (!configFile) return null;
  if (!fs.existsSync(configFile)) return null;
  // PEP 621 explicitly requires pyproject.toml
  if (path.basename(configFile) !== "pyproject.toml") return null;

  const { PEP621Info } = require("./models.js");
  const data = loadTomlMapping(configFile);
  const project = data.project;
  if (project === undefined || !(project instanceof Object)) {
    return new PEP621Info(null);
  }
  const dynamic = project.dynamic;
  if (Array.isArray(dynamic) && dynamic.includes("version")) {
    return new PEP621Info(null);
  }
  const version = project.version;
  return new PEP621Info(typeof version === "string" ? version : null);
}

/**
 * Find the configuration file if it exists, like `find_config_file`.
 *
 * @param {string|null} [explicitFile] The configuration file to explicitly use.
 * @returns {string|null} The configuration file path.
 */
function findConfigFile(explicitFile = null) {
  let searchPaths;
  if (explicitFile) {
    searchPaths = [explicitFile];
  } else {
    const cwd = process.cwd();
    const repoRoot = findRepoRoot(cwd);
    // Inside a repo, walk up to the repo root; otherwise only look in the cwd.
    let dirs = [cwd];
    if (repoRoot) {
      const resolved = path.resolve(cwd);
      const parts = resolved.split(path.sep);
      const rootParts = repoRoot.split(path.sep);
      const count = Math.max(1, parts.length - rootParts.length + 1);
      const upDirs = [];
      for (let i = 0; i < count; i += 1) {
        upDirs.push(parts.slice(0, parts.length - i).join(path.sep) || path.sep);
      }
      dirs = upDirs;
    }
    searchPaths = [];
    for (const d of dirs) {
      for (const name of CONFIG_FILE_SEARCH_ORDER) {
        searchPaths.push(path.join(d, name));
      }
    }
  }
  const existing = searchPaths.filter((f) => fs.existsSync(f));
  const match = existing.find((f) => hasBumpversionConfig(f)) ?? null;
  // A bare pyproject.toml with a static PEP 621 version is the last resort
  return match || existing.find((f) => hasStaticPEP621Version(f)) || null;
}

/**
 * Does the file contain bump-my-version configuration?
 *
 * @param {string} p The path.
 * @returns {boolean} Whether it does.
 */
function hasBumpversionConfig(p) {
  if (path.extname(p) !== ".toml") {
    return fs.readFileSync(p, "utf-8").includes("bumpversion]");
  }
  const tool = loadTomlMapping(p).tool;
  return tool instanceof Object && tool.bumpversion instanceof Object;
}

/**
 * Is the file a `pyproject.toml` with a static `project.version`?
 *
 * @param {string} p The path.
 * @returns {boolean} Whether it is.
 */
function hasStaticPEP621Version(p) {
  const info = getPEP621Info(p);
  return info !== null && Boolean(info.version);
}

/**
 * Read the configuration file if it exists, like `read_config_file`.
 *
 * @param {string|null} [configFile] The configuration file to explicitly use.
 * @returns {object} The read configuration.
 */
function readConfigFile(configFile = null) {
  if (!configFile) {
    logger.warning("No configuration file found.");
    return {};
  }
  if (!fs.existsSync(configFile)) {
    logger.warning("Configuration file not found: %s.", [configFile]);
    return {};
  }

  logger.info("Reading config file: %s", [configFile]);

  if (path.extname(configFile) === ".cfg") {
    printWarning("The .cfg file format is deprecated. Please use .toml instead.");
    const { readIniFile } = require("./files_legacy.js");
    return readIniFile(configFile);
  } else if (path.extname(configFile) === ".toml") {
    return readTomlFile(configFile);
  }
  logger.warning("Unknown config file suffix: %s. Using defaults.", [path.extname(configFile)]);
  return {};
}

/**
 * Parse a TOML file and return the `bumpversion` section, like `read_toml_file`.
 *
 * @param {string} filePath The path to the TOML file.
 * @returns {object} The `bumpversion` section.
 */
function readTomlFile(filePath) {
  const toml = require("../../toml/index.js");
  const data = toml.toPlain(toml.parse(fs.readFileSync(filePath, "utf-8")));
  const tool = data.tool ?? {};
  return tool.bumpversion ?? {};
}

/**
 * Update the current_version key in the configuration file, like
 * `update_config_file`.
 *
 * @param {string|null} configFile The configuration file to explicitly use.
 * @param {object} config The configuration to use.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {object} context The context to use for serialization.
 * @param {boolean} [dryRun] True if the update should be a dry run.
 */
function updateConfigFile(configFile, config, currentVersion, newVersion, context, dryRun = false) {
  const { FileChange } = require("./models.js");
  const { DataFileUpdater } = require("../files.js");

  if (!configFile) {
    logger.info("\n%sNo configuration file found to update.", [logger.indentStr]);
    return;
  }
  logger.info("\n%sProcessing config file: %s", [logger.indentStr, configFile]);
  logger.indent();
  const configPath = path.resolve(configFile);

  if (config.scmInfo.tool && !config.scmInfo.pathInRepo(configPath)) {
    logger.info("\n%sConfiguration file is outside of the repo. Not going to change.", [logger.indentStr]);
    return;
  }

  if (path.extname(configPath) !== ".toml") {
    logger.info("You must have a `.toml` suffix to update the config file: %s.", [configPath]);
    return;
  }

  const datafileConfig = new FileChange({
    filename: configPath,
    keyPath: "tool.bumpversion.current_version",
    search: config.search,
    replace: config.replace,
    regex: config.regex,
    ignoreMissingVersion: true,
    ignoreMissingFile: true,
    serialize: config.serialize,
    parse: config.parse,
  });

  const updater = new DataFileUpdater(datafileConfig, config.versionConfig.partConfigs);
  updater.updateFile(currentVersion, newVersion, context, dryRun);

  // Keep PEP 621 `project.version` consistent with `tool.bumpversion.current_version`.
  if (path.basename(configPath) === "pyproject.toml" && config.pep621Info !== null && config.pep621Info.version !== null) {
    const datafileConfigPyprojecttoml = new FileChange({
      filename: configPath,
      keyPath: "project.version",
      search: config.search,
      replace: config.replace,
      regex: config.regex,
      ignoreMissingVersion: true,
      ignoreMissingFile: true,
      serialize: config.serialize,
      parse: config.parse,
    });
    const updater2 = new DataFileUpdater(datafileConfigPyprojecttoml, config.versionConfig.partConfigs);
    updater2.updateFile(currentVersion, newVersion, context, dryRun);
  }

  logger.dedent();
}

module.exports = {
  CONFIG_FILE_SEARCH_ORDER,
  findConfigFile,
  getPEP621Info,
  readConfigFile,
  readTomlFile,
  updateConfigFile,
};
