"use strict";

const { getPep621Info, readConfigFile } = require("./files");
const { Config } = require("./models");
const { ConfigurationError } = require("../exceptions");
const { getIndentedLogger } = require("../ui");
const { PyTuple } = require("../../py/values");

const logger = getIndentedLogger("bumpversion.config");

/** The default configuration values. */
const DEFAULTS = {
  current_version: null,
  parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
  serialize: new PyTuple(["{major}.{minor}.{patch}"]),
  search: "{current_version}",
  replace: "{new_version}",
  regex: false,
  ignore_missing_version: false,
  ignore_missing_files: false,
  tag: false,
  push_tag: false,
  sign_tags: false,
  tag_name: "v{new_version}",
  tag_message: "Bump version: {current_version} → {new_version}",
  allow_dirty: false,
  allow_dirty_files: [],
  commit: false,
  message: "Bump version: {current_version} → {new_version}",
  moveable_tags: [],
  commit_args: null,
  pep621_info: null,
  scm_info: null,
  parts: {},
  files: [],
  setup_hooks: [],
  pre_commit_hooks: [],
  post_commit_hooks: [],
  allow_shell_hooks: false,
};

/**
 * Apply the defaults to the parsed configuration.
 *
 * @param {object} parsedConfig The configuration read from a file.
 * @param {object} [overrides] Specific values to override.
 * @returns {object} The configuration dictionary.
 */
function setConfigDefaults(parsedConfig, overrides = {}) {
  const configDict = { ...DEFAULTS };
  for (const [key, value] of Object.entries(parsedConfig)) {
    if (Object.prototype.hasOwnProperty.call(DEFAULTS, key)) configDict[key] = value;
  }
  for (const [key, value] of Object.entries(overrides)) {
    if (Object.prototype.hasOwnProperty.call(DEFAULTS, key)) configDict[key] = value;
  }
  return configDict;
}

/**
 * Return the configuration based on any configuration files and overrides.
 *
 * @param {string|null} [configFile] An explicit configuration file to use.
 * @param {object} [overrides] Specific configuration values to override.
 * @returns {Config} The configuration.
 */
function getConfiguration(configFile = null, overrides = {}) {
  // Imported here to break the cycle between the configuration and its helpers.
  const { getAllFileConfigs, getAllPartConfigs, resolveFilePaths } = require("./utils");
  const { SCMConfig, SCMInfo } = require("../scm/models");

  logger.info("Reading configuration");
  logger.indent();

  const parsedConfig = configFile ? readConfigFile(configFile) : {};
  const configDict = setConfigDefaults(parsedConfig, overrides);

  configDict.parts = getAllPartConfigs(configDict);
  configDict.files = getAllFileConfigs(configDict);
  resolveFilePaths(configDict.files, configFile);

  const config = new Config(configDict);

  config.pep621_info = getPep621Info(configFile);
  logger.debug("config.pep621_info = %r", config.pep621_info);

  const scmInfo = new SCMInfo(SCMConfig.fromConfig(config));
  config.scm_info = scmInfo;

  config.current_version = checkCurrentVersion(config);

  logger.dedent();

  return config;
}

/**
 * Is `currentVersion` provably older than `taggedVersion`?
 *
 * @param {Config} config The configuration.
 * @param {string} currentVersion The configured version.
 * @param {string} taggedVersion The version from the latest tag.
 * @returns {boolean} `true` when the configured version is behind.
 */
function isBehind(config, currentVersion, taggedVersion) {
  const versionConfig = config.versionConfig;
  const current = versionConfig.parse(currentVersion);
  const tagged = versionConfig.parse(taggedVersion);
  if (current === null || tagged === null) return false;
  const sortKey = (version, name) => {
    const component = version.get(name);
    if (!component) {
      const error = new Error(name);
      error.name = "KeyError";
      throw error;
    }
    const values = component.func._values;
    if (values) {
      const index = values.indexOf(component.value);
      if (index === -1) {
        const error = new Error(`${component.value} is not in list`);
        error.name = "ValueError";
        throw error;
      }
      return index;
    }
    if (!/^[+-]?\d+$/.test(String(component.value).trim())) {
      const error = new Error(`invalid literal for int(): '${component.value}'`);
      error.name = "ValueError";
      throw error;
    }
    return Number(component.value);
  };
  try {
    for (const name of versionConfig.order) {
      const currentKey = sortKey(current, name);
      const taggedKey = sortKey(tagged, name);
      if (currentKey !== taggedKey) return currentKey < taggedKey;
    }
  } catch (error) {
    if (["ValueError", "TypeError", "KeyError"].includes(error.name)) return false;
    throw error;
  }
  return false;
}

/**
 * Determine the current version from the configuration, PEP 621 info or SCM.
 *
 * @param {Config} config The configuration.
 * @returns {string} The current version.
 */
function checkCurrentVersion(config) {
  const currentVersion = config.current_version;
  const pep621Info = config.pep621_info;
  const scmInfo = config.scm_info;

  if (currentVersion === null && pep621Info !== null && pep621Info.version) return pep621Info.version;
  if (currentVersion === null && scmInfo.current_version) return scmInfo.current_version;
  if (currentVersion && scmInfo.current_version && currentVersion !== scmInfo.current_version) {
    const behind = isBehind(config, currentVersion, scmInfo.current_version);
    const log = behind ? (...args) => logger.warning(...args) : (...args) => logger.debug(...args);
    log(
      "Specified version (%s) does not match last tagged version (%s)",
      currentVersion,
      scmInfo.current_version
    );
    return currentVersion;
  }
  if (currentVersion) return currentVersion;
  throw new ConfigurationError("Unable to determine the current version.");
}

module.exports = { DEFAULTS, setConfigDefaults, getConfiguration, checkCurrentVersion, Config };
