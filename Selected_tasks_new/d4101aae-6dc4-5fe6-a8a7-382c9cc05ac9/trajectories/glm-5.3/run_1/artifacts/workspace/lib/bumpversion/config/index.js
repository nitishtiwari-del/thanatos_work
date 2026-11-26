/**
 * Configuration management, mirroring `bumpversion/config/__init__.py`.
 */

const { getIndentedLogger } = require("../ui.js");
const { ConfigurationError } = require("../exceptions.js");
const { Config, FileChange } = require("./models.js");
const { getPEP621Info, readConfigFile } = require("./files.js");
const { getAllFileConfigs, getAllPartConfigs, resolveFilePaths } = require("./utils.js");

const logger = getIndentedLogger("bumpversion.config");

/** The default configuration. */
const DEFAULTS = {
  current_version: null,
  parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
  serialize: ["{major}.{minor}.{patch}"],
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
 * Apply the defaults to the parsed config, like `set_config_defaults`.
 *
 * @param {object} parsedConfig The parsed configuration.
 * @param {object} overrides The overrides.
 * @returns {object} The configuration dictionary.
 */
function setConfigDefaults(parsedConfig, overrides = {}) {
  const configDict = { ...DEFAULTS };

  // We want to strip out unrecognized key-values to avoid inadvertent issues
  for (const [key, val] of Object.entries(parsedConfig)) {
    if (key in DEFAULTS) configDict[key] = val;
  }

  for (const [key, val] of Object.entries(overrides)) {
    if (key in DEFAULTS) configDict[key] = val;
  }

  return configDict;
}

/**
 * Return the configuration based on any configuration files and overrides,
 * like `get_configuration`.
 *
 * @param {string|null} [configFile] An explicit configuration file to use.
 * @param {object} overrides Specific configuration key-values to override.
 * @returns {object} The configuration.
 */
function getConfiguration(configFile = null, overrides = {}) {
  const { SCMConfig, SCMInfo } = require("../scm/models.js");

  logger.info("Reading configuration");
  logger.indent();

  const parsedConfig = configFile ? readConfigFile(configFile) : {};
  const configDict = setConfigDefaults(parsedConfig, overrides);

  // Set any missing version components
  configDict.parts = getAllPartConfigs(configDict);

  // Set any missing file configuration
  configDict.files = getAllFileConfigs(configDict);
  resolveFilePaths(configDict.files, configFile);

  const config = new Config(configDict);

  // Get the PEP 621 project.version key from pyproject.toml, if possible
  config.pep621Info = getPEP621Info(configFile);
  logger.debug("config.pep621_info = %r", [config.pep621Info]);

  // Get the information about the SCM
  const scmInfo = new SCMInfo(SCMConfig.fromConfig(config));
  config.scmInfo = scmInfo;

  // Update and verify the current_version
  config.currentVersion = checkCurrentVersion(config);

  logger.dedent();

  return config;
}

/**
 * Return `True` only when `currentVersion` is provably older than `taggedVersion`,
 * like `_is_behind`.
 *
 * @param {object} config The configuration.
 * @param {string} currentVersion The current version.
 * @param {string} taggedVersion The tagged version.
 * @returns {boolean} Whether the current version is behind.
 */
function isBehind(config, currentVersion, taggedVersion) {
  const versionConfig = config.versionConfig;
  const current = versionConfig.parse(currentVersion);
  const tagged = versionConfig.parse(taggedVersion);
  if (current === null || tagged === null) {
    return false;
  }

  /**
   * The sort key of a version component.
   *
   * @param {object} version The version.
   * @param {string} name The component name.
   * @returns {number} The key.
   */
  const sortKey = (version, name) => {
    const component = version.get(name);
    const values = component.func instanceof Object ? component.func.values : null;
    if (values) {
      const idx = values.indexOf(component.value);
      if (idx === -1) throw new Error("substring not found");
      return idx;
    }
    return parseInt(component.value, 10);
  };

  try {
    for (const name of versionConfig.order) {
      const currentKey = sortKey(current, name);
      const taggedKey = sortKey(tagged, name);
      if (currentKey !== taggedKey) {
        return currentKey < taggedKey;
      }
    }
  } catch (e) {
    return false;
  }
  return false;
}

/**
 * Returns the current version, like `check_current_version`.
 *
 * @param {object} config The current configuration.
 * @returns {string} The version number.
 */
function checkCurrentVersion(config) {
  const currentVersion = config.currentVersion;
  const pep621Info = config.pep621Info;
  const scmInfo = config.scmInfo;

  if (currentVersion === null && pep621Info !== null && pep621Info.version) {
    return pep621Info.version;
  } else if (currentVersion === null && scmInfo.currentVersion) {
    return scmInfo.currentVersion;
  } else if (currentVersion && scmInfo.currentVersion && currentVersion !== scmInfo.currentVersion) {
    // A version behind the last tag is suspicious. Ahead of it is normal during development.
    if (isBehind(config, currentVersion, scmInfo.currentVersion)) {
      logger.warning("Specified version (%s) does not match last tagged version (%s)", [
        currentVersion,
        scmInfo.currentVersion,
      ]);
    } else {
      logger.debug("Specified version (%s) does not match last tagged version (%s)", [
        currentVersion,
        scmInfo.currentVersion,
      ]);
    }
    return currentVersion;
  } else if (currentVersion) {
    return currentVersion;
  }

  throw new ConfigurationError("Unable to determine the current version.");
}

module.exports = {
  DEFAULTS,
  checkCurrentVersion,
  getConfiguration,
  readConfigFile,
  setConfigDefaults,
};
