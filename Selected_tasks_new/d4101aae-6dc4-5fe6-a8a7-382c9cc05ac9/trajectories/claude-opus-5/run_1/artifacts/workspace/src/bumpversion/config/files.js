"use strict";

const fs = require("node:fs");
const path = require("node:path");
const tomlkit = require("../../tomlkit");
const { readIniFile } = require("./files_legacy");
const { PEP621Info } = require("./models");
const { getIndentedLogger, printWarning } = require("../ui");
const { findRepoRoot } = require("../utils");

const logger = getIndentedLogger("bumpversion.config.files");

const CONFIG_FILE_SEARCH_ORDER = [".bumpversion.cfg", ".bumpversion.toml", "setup.cfg", "pyproject.toml"];

/**
 * Retrieve the PEP 621 `project` table of a `pyproject.toml`.
 *
 * @param {string|null} configFile The configuration file.
 * @returns {PEP621Info|null} The PEP 621 info, or `null`.
 */
function getPep621Info(configFile = null) {
  if (!configFile) return null;
  if (!fs.existsSync(configFile)) return null;
  if (path.basename(configFile) !== "pyproject.toml") return null;
  const project = loadTomlMapping(configFile).project;
  if (!project || typeof project !== "object" || Array.isArray(project)) return new PEP621Info(null);
  const dynamic = project.dynamic;
  if (Array.isArray(dynamic) && dynamic.includes("version")) return new PEP621Info(null);
  const version = project.version;
  return new PEP621Info(typeof version === "string" ? version : null);
}

/**
 * Find the configuration file if it exists.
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
    let dirs = [cwd];
    if (repoRoot) {
      const resolved = path.resolve(cwd);
      const parents = [];
      let current = resolved;
      for (;;) {
        parents.push(current);
        const parent = path.dirname(current);
        if (parent === current) break;
        current = parent;
      }
      const rootParts = repoRoot.split(path.sep).filter((item) => item !== "");
      const resolvedParts = resolved.split(path.sep).filter((item) => item !== "");
      dirs = parents.slice(0, resolvedParts.length - rootParts.length + 1);
    }
    searchPaths = [];
    for (const directory of dirs) {
      for (const name of CONFIG_FILE_SEARCH_ORDER) searchPaths.push(path.join(directory, name));
    }
  }
  const existing = searchPaths.filter((item) => fs.existsSync(item));
  const match = existing.find((item) => hasBumpversionConfig(item));
  if (match) return match;
  return existing.find((item) => hasStaticPep621Version(item)) || null;
}

/** Parse a TOML file, returning `{}` if it is invalid or not a mapping. */
function loadTomlMapping(filePath) {
  try {
    const data = tomlkit.parse(fs.readFileSync(filePath, "utf-8")).unwrap();
    return data && typeof data === "object" ? data : {};
  } catch (error) {
    return {};
  }
}

/** Does the file contain bump-my-version configuration? */
function hasBumpversionConfig(filePath) {
  if (path.extname(filePath) !== ".toml") {
    return fs.readFileSync(filePath, "utf-8").includes("bumpversion]");
  }
  const tool = loadTomlMapping(filePath).tool;
  return Boolean(tool && typeof tool === "object" && tool.bumpversion && typeof tool.bumpversion === "object");
}

/** Is the file a `pyproject.toml` with a static `project.version`? */
function hasStaticPep621Version(filePath) {
  const info = getPep621Info(filePath);
  return info !== null && Boolean(info.version);
}

/**
 * Read the configuration file if it exists.
 *
 * @param {string|null} [configFile] The configuration file.
 * @returns {object} The configuration values.
 */
function readConfigFile(configFile = null) {
  if (!configFile) {
    logger.warning("No configuration file found.");
    return {};
  }
  if (!fs.existsSync(configFile)) {
    logger.warning("Configuration file not found: %s.", configFile);
    return {};
  }
  logger.info("Reading config file: %s", configFile);
  const suffix = path.extname(configFile);
  if (suffix === ".cfg") {
    printWarning("The .cfg file format is deprecated. Please use .toml instead.");
    return readIniFile(configFile);
  }
  if (suffix === ".toml") return readTomlFile(configFile);
  logger.warning("Unknown config file suffix: %s. Using defaults.", suffix);
  return {};
}

/**
 * Parse a TOML file and return the `tool.bumpversion` table.
 *
 * @param {string} filePath The path to the TOML file.
 * @returns {object} The `bumpversion` section.
 */
function readTomlFile(filePath) {
  const tomlData = tomlkit.parse(fs.readFileSync(filePath, "utf-8")).unwrap();
  return (tomlData.tool || {}).bumpversion || {};
}

/**
 * Update the `current_version` key in the configuration file.
 *
 * @param {string|null} configFile The configuration file.
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {object} context The context used for serialization.
 * @param {boolean} [dryRun] `true` if the update should be a dry run.
 */
function updateConfigFile(configFile, config, currentVersion, newVersion, context, dryRun = false) {
  // Imported here to break the cycle with the file updater.
  const { FileChange } = require("./models");
  const { DataFileUpdater } = require("../files");
  if (!configFile) {
    logger.info("\n%sNo configuration file found to update.", logger.indentStr);
    return;
  }
  logger.info("\n%sProcessing config file: %s", logger.indentStr, configFile);
  logger.indent();
  const configPath = path.resolve(configFile);
  if (config.scm_info.tool && !config.scm_info.pathInRepo(configPath)) {
    logger.info("\n%sConfiguration file is outside of the repo. Not going to change.", logger.indentStr);
    return;
  }
  if (path.extname(configPath) !== ".toml") {
    logger.info("You must have a `.toml` suffix to update the config file: %s.", configPath);
    return;
  }
  const datafileConfig = new FileChange({
    filename: configPath,
    key_path: "tool.bumpversion.current_version",
    search: config.search,
    replace: config.replace,
    regex: config.regex,
    ignore_missing_version: true,
    ignore_missing_file: true,
    serialize: config.serialize,
    parse: config.parse,
  });
  const updater = new DataFileUpdater(datafileConfig, config.versionConfig.partConfigs);
  updater.updateFile(currentVersion, newVersion, context, dryRun);

  if (
    path.basename(configPath) === "pyproject.toml" &&
    config.pep621_info !== null &&
    config.pep621_info.version !== null
  ) {
    const pyprojectConfig = new FileChange({
      filename: configPath,
      key_path: "project.version",
      search: config.search,
      replace: config.replace,
      regex: config.regex,
      ignore_missing_version: true,
      ignore_missing_file: true,
      serialize: config.serialize,
      parse: config.parse,
    });
    const updater2 = new DataFileUpdater(pyprojectConfig, config.versionConfig.partConfigs);
    updater2.updateFile(currentVersion, newVersion, context, dryRun);
  }
  logger.dedent();
}

module.exports = {
  CONFIG_FILE_SEARCH_ORDER,
  getPep621Info,
  findConfigFile,
  readConfigFile,
  readTomlFile,
  updateConfigFile,
};
