"use strict";

const path = require("node:path");
const { updateConfigFile } = require("./config/files");
const { updateIniConfigFile } = require("./config/files_legacy");
const { getContext } = require("./context");
const { ConfigurationError } = require("./exceptions");
const { runPostCommitHooks, runPreCommitHooks, runSetupHooks } = require("./hooks");
const { getIndentedLogger } = require("./ui");
const { keyValString } = require("./utils");

const logger = getIndentedLogger("bumpversion.bump");

/**
 * Bump the version part to the next value.
 *
 * @param {object} currentVersion The current version.
 * @param {object} config The configuration.
 * @param {string|null} versionPart The part of the version to bump.
 * @param {string|null} newVersion An explicit version to set.
 * @param {string|null} [toValue] An explicit value to set the part to.
 * @returns {object} The new version.
 */
function getNextVersion(currentVersion, config, versionPart, newVersion, toValue = null) {
  try {
    let nextVersion;
    if (newVersion) {
      logger.info("Attempting to set new version '%s'", newVersion);
      logger.indent();
      nextVersion = config.versionConfig.parse(newVersion);
    } else if (versionPart && toValue !== null && toValue !== undefined) {
      logger.info("Attempting to set part '%s' to '%s'", versionPart, toValue);
      logger.indent();
      nextVersion = currentVersion.bumpTo(versionPart, toValue);
    } else if (versionPart) {
      logger.info("Attempting to increment part '%s'", versionPart);
      logger.indent();
      nextVersion = currentVersion.bump(versionPart);
    } else {
      logger.indent();
      throw new ConfigurationError("Unable to get the next version.");
    }
    logger.info("Values are now: %s", keyValString(nextVersion.components));
    return nextVersion;
  } finally {
    logger.dedent();
  }
}

/**
 * Bump the version part to the next value or set the version to a new version.
 *
 * @param {string|null} versionPart The name of the version component to bump.
 * @param {string|null} newVersion The explicit version to set.
 * @param {object} config The configuration to use.
 * @param {string|null} [configFile] The configuration file to update.
 * @param {boolean} [dryRun] `true` for a dry run.
 * @param {string|null} [toValue] The explicit value to set the part to.
 */
function doBump(versionPart, newVersion, config, configFile = null, dryRun = false, toValue = null) {
  // Imported here because the file updater reads the configuration defaults.
  const { modifyFiles, resolveFileConfig } = require("./files");

  logger.indent();

  let ctx = getContext(config);

  logger.info("Parsing current version '%s'", config.current_version);
  logger.indent();
  const version = config.versionConfig.parse(config.current_version);
  logger.dedent();

  runSetupHooks(config, version, dryRun);

  const nextVersion = getNextVersion(version, config, versionPart, newVersion, toValue);
  const nextVersionStr = config.versionConfig.serialize(nextVersion, ctx);
  logger.info("New version will be '%s'", nextVersionStr);

  if (config.current_version === nextVersionStr) {
    logger.info("Version is already '%s'", nextVersionStr);
    return;
  }

  logger.dedent();

  if (dryRun) logger.info("Dry run active, won't touch any files.");

  ctx = getContext(config, version, nextVersion);

  let configuredFiles = resolveFileConfig(config.filesToModify, config.versionConfig);

  if (versionPart) {
    configuredFiles = configuredFiles.filter(
      (file) => file.file_change.include_bumps && file.file_change.include_bumps.toArray().includes(versionPart)
    );
    configuredFiles = configuredFiles.filter(
      (file) => !file.file_change.exclude_bumps.toArray().includes(versionPart)
    );
  }

  modifyFiles(configuredFiles, version, nextVersion, ctx, dryRun);
  if (configFile && [".cfg", ".ini"].includes(path.extname(configFile))) {
    updateIniConfigFile(configFile, config.current_version, nextVersionStr, dryRun);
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
 * Commit and tag the changes if a tool is configured.
 *
 * @param {object} config The configuration.
 * @param {string|null} configFile The configuration file to include in the commit.
 * @param {object[]} configuredFiles The files to commit.
 * @param {object} ctx The context used to render the tag and message.
 * @param {boolean} [dryRun] `true` for a dry run.
 */
function commitAndTag(config, configFile, configuredFiles, ctx, dryRun = false) {
  if (!config.scm_info || !config.scm_info.tool) return;
  const commitFiles = new Set(configuredFiles.map((file) => file.file_change.filename));
  if (configFile) commitFiles.add(String(configFile));
  config.scm_info.commitAndTag(Array.from(commitFiles), ctx, dryRun);
}

module.exports = { getNextVersion, doBump, commitAndTag };
