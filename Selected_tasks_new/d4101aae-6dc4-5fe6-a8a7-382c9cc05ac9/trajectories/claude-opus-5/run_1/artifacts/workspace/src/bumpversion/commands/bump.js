"use strict";

const { BadOptionUsage, BadArgumentUsage } = require("../../click/errors");
const { VERSION } = require("../version");
const { doBump } = require("../bump");
const { getConfiguration } = require("../config");
const { findConfigFile } = require("../config/files");
const { getIndentedLogger, setupLogging } = require("../ui");
const { getOverrides } = require("../utils");

const logger = getIndentedLogger("bumpversion.commands.bump");

/**
 * Change the version.
 *
 * @param {object} params The parsed command line parameters.
 */
function bump(params) {
  const args = params.args ? params.args.toArray() : [];
  const toValue = params.to_value ?? null;
  if (toValue !== null && toValue !== undefined) {
    if (params.new_version) throw new BadOptionUsage("to", "--to cannot be used with --new-version.");
    if (!args.length) throw new BadOptionUsage("to", "--to requires a VERSION_PART argument.");
  }

  setupLogging(params.verbose);

  logger.info("Starting BumpVersion %s", VERSION);

  const overrides = getOverrides({
    allow_dirty: params.allow_dirty,
    current_version: params.current_version,
    parse: params.parse,
    serialize: params.serialize && params.serialize.length ? params.serialize : null,
    search: params.search,
    replace: params.replace,
    commit: params.commit,
    tag: params.tag,
    push_tag: params.push_tag,
    sign_tags: params.sign_tags,
    tag_name: params.tag_name,
    tag_message: params.tag_message,
    message: params.message,
    commit_args: params.commit_args,
    ignore_missing_files: params.ignore_missing_files,
    ignore_missing_version: params.ignore_missing_version,
    regex: params.regex,
  });

  const foundConfigFile = findConfigFile(params.config_file);
  const config = getConfiguration(foundConfigFile, overrides);
  let versionPart = null;
  let files = [];
  if (args.length) {
    if (!config.parts.has(args[0])) throw new BadArgumentUsage(`Unknown version component: ${args[0]}`);
    versionPart = args[0];
    files = args.slice(1);
  }

  config.allow_dirty = params.allow_dirty !== null && params.allow_dirty !== undefined ? params.allow_dirty : config.allow_dirty;
  if (!config.allow_dirty && config.scm_info.tool) config.scm_info.tool.assertNondirty();

  if (params.no_configured_files) config.excludeConfiguredFiles();

  if (files.length) {
    config.addFiles(files);
    config.included_paths = files;
  }

  logger.dedent();
  doBump(versionPart, params.new_version, config, foundConfigFile, params.dry_run, toValue);
}

module.exports = { bump };
