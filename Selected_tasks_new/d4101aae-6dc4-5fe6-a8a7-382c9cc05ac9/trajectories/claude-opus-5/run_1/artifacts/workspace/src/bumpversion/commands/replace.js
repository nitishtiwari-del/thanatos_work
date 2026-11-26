"use strict";

const { VERSION } = require("../version");
const { getConfiguration } = require("../config");
const { findConfigFile } = require("../config/files");
const { getContext } = require("../context");
const { ConfiguredFile, modifyFiles } = require("../files");
const { getIndentedLogger, setupLogging } = require("../ui");
const { getOverrides } = require("../utils");

const logger = getIndentedLogger("bumpversion.commands.replace");

/**
 * Replace the version in files.
 *
 * @param {object} params The parsed command line parameters.
 */
function replace(params) {
  setupLogging(params.verbose);

  logger.info("Starting BumpVersion %s", VERSION);

  const overrides = getOverrides({
    allow_dirty: params.allow_dirty,
    current_version: params.current_version,
    new_version: params.new_version,
    parse: params.parse,
    serialize: params.serialize && params.serialize.length ? params.serialize : null,
    commit: false,
    tag: false,
    sign_tags: false,
    tag_name: null,
    tag_message: null,
    message: null,
    commit_args: null,
    ignore_missing_version: params.ignore_missing_version,
    ignore_missing_files: params.ignore_missing_files,
    regex: params.regex,
  });

  const foundConfigFile = findConfigFile(params.config_file);
  const config = getConfiguration(foundConfigFile, overrides);

  config.allow_dirty =
    params.allow_dirty !== null && params.allow_dirty !== undefined ? params.allow_dirty : config.allow_dirty;
  if (!config.allow_dirty && config.scm_info.tool) config.scm_info.tool.assertNondirty();

  if (params.no_configured_files) config.excludeConfiguredFiles();

  const files = params.files ? params.files.toArray() : [];
  if (files.length) {
    config.addFiles(files);
    config.included_paths = files;
  }

  const configuredFiles = config.filesToModify.map(
    (fileCfg) => new ConfiguredFile(fileCfg, config.versionConfig, params.search, params.replace)
  );

  const version = config.versionConfig.parse(config.current_version);
  const nextVersion = params.new_version ? config.versionConfig.parse(params.new_version) : null;

  const ctx = getContext(config, version, nextVersion);

  modifyFiles(configuredFiles, version, nextVersion, ctx, params.dry_run);
}

module.exports = { replace };
