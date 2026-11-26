/**
 * Version changing methods, mirroring `bumpversion/bump.py`.
 */

const { updateIniConfigFile } = require("./config/files_legacy.js");
const { getContext } = require("./context.js");
const { ConfigurationError } = require("./exceptions.js");
const { runPostCommitHooks, runPreCommitHooks, runSetupHooks } = require("./hooks.js");
const { getIndentedLogger } = require("./ui.js");
const { keyValString } = require("./utils.js");

const logger = getIndentedLogger("bumpversion.bump");

/**
 * Bump the version_part to the next value, like `get_next_version`.
 *
 * @param {object} currentVersion The current version.
 * @param {object} config The current configuration.
 * @param {string|null} versionPart The part of the version to bump.
 * @param {string|null} newVersion The specific version to bump to.
 * @param {string|null} [toValue] The specific value to set `versionPart` to.
 * @returns {object} The new version.
 */
function getNextVersion(currentVersion, config, versionPart, newVersion, toValue = null) {
  try {
    let nextVersion;
    if (newVersion) {
      logger.info("Attempting to set new version '%s'", [newVersion]);
      logger.indent();
      nextVersion = config.versionConfig.parse(newVersion);
    } else if (versionPart && toValue !== null) {
      logger.info("Attempting to set part '%s' to '%s'", [versionPart, toValue]);
      logger.indent();
      nextVersion = currentVersion.bumpTo(versionPart, toValue);
    } else if (versionPart) {
      logger.info("Attempting to increment part '%s'", [versionPart]);
      logger.indent();
      nextVersion = currentVersion.bump(versionPart);
    } else {
      logger.indent();
      throw new ConfigurationError("Unable to get the next version.");
    }

    logger.info("Values are now: %s", [keyValString(nextVersion.components)]);
    return nextVersion;
  } finally {
    logger.dedent();
  }
}

/**
 * Bump the version_part to the next value or set the version to new_version,
 * like `do_bump`.
 *
 * @param {string|null} versionPart The name of the version component to bump.
 * @param {string|null} newVersion The explicit version to set.
 * @param {object} config The configuration to use.
 * @param {string|null} [configFile] The configuration file to update.
 * @param {boolean} [dryRun] True if the operation should be a dry run.
 * @param {string|null} [toValue] The explicit value to set `versionPart` to.
 */
function doBump(versionPart, newVersion, config, configFile = null, dryRun = false, toValue = null) {
  const { modifyFiles, resolveFileConfig } = require("./files.js");
  const { updateConfigFile } = require("./config/files.js");

  logger.indent();

  let ctx = getContext(config);

  logger.info("Parsing current version '%s'", [config.currentVersion]);
  logger.indent();
  const version = config.versionConfig.parse(config.currentVersion);
  logger.dedent();

  runSetupHooks(config, version, dryRun);

  const nextVersion = getNextVersion(version, config, versionPart, newVersion, toValue);
  const nextVersionStr = config.versionConfig.serialize(nextVersion, ctx);
  logger.info("New version will be '%s'", [nextVersionStr]);

  if (config.currentVersion === nextVersionStr) {
    logger.info("Version is already '%s'", [nextVersionStr]);
    return;
  }

  logger.dedent();

  if (dryRun) {
    logger.info("Dry run active, won't touch any files.");
  }

  ctx = getContext(config, version, nextVersion);

  let configuredFiles = resolveFileConfig(config.filesToModify, config.versionConfig);

  if (versionPart) {
    // filter the files that are not valid for this bump
    configuredFiles = configuredFiles.filter((file) => file.fileChange.includeBumps.includes(versionPart));
    configuredFiles = configuredFiles.filter((file) => !file.fileChange.excludeBumps.includes(versionPart));
  }

  modifyFiles(configuredFiles, version, nextVersion, ctx, dryRun);
  if (configFile && [".cfg", ".ini"].includes(extname(configFile))) {
    updateIniConfigFile(configFile, config.currentVersion, nextVersionStr, dryRun);
  } else {
    updateConfigFile(configFile, config, version, nextVersion, ctx, dryRun);
  }

  ctx = getContext(config, version, nextVersion);
  ctx.set("new_version", nextVersionStr);

  runPreCommitHooks(config, version, nextVersion, dryRun);

  commitAndTag(config, configFile, configuredFiles, ctx, dryRun);

  runPostCommitHooks(config, version, nextVersion, dryRun);

  logger.info("Done.");
}

/**
 * The extension of a path, like `Path.suffix`.
 *
 * @param {string} p The path.
 * @returns {string} The extension.
 */
function extname(p) {
  const path = require("node:path");
  return path.extname(p);
}

/**
 * Commit and tag the changes if a tool is configured, like `commit_and_tag`.
 *
 * @param {object} config The configuration.
 * @param {string|null} configFile The configuration file to include in the commit.
 * @param {Array} configuredFiles A list of files to commit.
 * @param {object} ctx The context used to render the tag and tag message.
 * @param {boolean} [dryRun] True if this is a dry run.
 */
function commitAndTag(config, configFile, configuredFiles, ctx, dryRun = false) {
  if (!config.scmInfo || !config.scmInfo.tool) {
    return;
  }

  const commitFiles = new Set(configuredFiles.map((f) => f.fileChange.filename));
  if (configFile) {
    commitFiles.add(String(configFile));
  }

  config.scmInfo.commitAndTag([...commitFiles], ctx, dryRun);
}

module.exports = {
  commitAndTag,
  doBump,
  getNextVersion,
};
