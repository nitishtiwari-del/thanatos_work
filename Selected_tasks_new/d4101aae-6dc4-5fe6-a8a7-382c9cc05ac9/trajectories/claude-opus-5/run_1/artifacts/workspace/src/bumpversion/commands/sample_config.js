"use strict";

const fs = require("node:fs");
const tomlkit = require("../../tomlkit");
const { createConfiguration } = require("../config/create");
const prompt = require("../prompt");
const { printInfo } = require("../ui");

/**
 * Print a sample configuration file.
 *
 * @param {object} params The parsed command line parameters.
 */
function sampleConfig(params) {
  let destination = params.destination;
  if (params.prompt) {
    destination = prompt.select("Destination", ["stdout", ".bumpversion.toml", "pyproject.toml"], destination);
  }
  const destinationConfig = createConfiguration(destination, params.prompt);
  if (destination === "stdout") printInfo(tomlkit.dumps(destinationConfig));
  else fs.writeFileSync(destination, tomlkit.dumps(destinationConfig), "utf-8");
}

module.exports = { sampleConfig };
