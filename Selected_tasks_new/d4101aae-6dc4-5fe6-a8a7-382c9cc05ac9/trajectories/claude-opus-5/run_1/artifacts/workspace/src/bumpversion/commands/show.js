"use strict";

const { getConfiguration } = require("../config");
const { findConfigFile } = require("../config/files");
const { doShow } = require("../show");

/**
 * Show current configuration information.
 *
 * @param {object} params The parsed command line parameters.
 */
function show(params) {
  const args = params.args ? params.args.toArray() : [];
  const foundConfigFile = findConfigFile(params.config_file);
  const config = getConfiguration(foundConfigFile);
  const options = {
    config,
    format_: params.format_,
    increment: params.increment,
    current_version: params.current_version,
  };
  if (!args.length) doShow(["all"], options);
  else doShow(args, options);
}

module.exports = { show };
