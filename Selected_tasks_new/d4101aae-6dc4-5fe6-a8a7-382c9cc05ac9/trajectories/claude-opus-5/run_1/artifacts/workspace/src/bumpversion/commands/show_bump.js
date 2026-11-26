"use strict";

const { getConfiguration } = require("../config");
const { findConfigFile } = require("../config/files");
const { setupLogging } = require("../ui");
const { visualize } = require("../visualize");

/**
 * Show the possible versions resulting from the bump subcommand.
 *
 * @param {object} params The parsed command line parameters.
 */
function showBump(params) {
  setupLogging(params.verbose);
  const foundConfigFile = findConfigFile(params.config_file);
  const config = getConfiguration(foundConfigFile);
  const version = params.version ? params.version : config.current_version;
  const boxStyle = params.ascii ? "ascii" : "light";
  visualize(config, version, boxStyle);
}

module.exports = { showBump };
