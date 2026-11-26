"use strict";

const fs = require("node:fs");
const tomlkit = require("../../tomlkit");
const prompt = require("../prompt");
const { DEFAULTS } = require("./index");
const { PyTuple } = require("../../py/values");

/**
 * Create a new configuration as a TOML document.
 *
 * @param {string} destination `stdout` or a path to a new or existing file.
 * @param {boolean} prompt `true` if the user should be prompted for input.
 * @returns {object} The TOML document with the configuration.
 */
function createConfiguration(destination, prompt) {
  const [config, destinationConfig] = getDefaultsFromDest(destination);
  if (prompt) Object.assign(config, askQuestions(config));
  for (const [key, value] of Object.entries(config)) {
    if (key === "current_version" && !value) continue;
    const item = value === null || value === undefined ? "" : value;
    destinationConfig.setPath(["tool", "bumpversion", key], item instanceof PyTuple ? item.toArray() : item);
  }
  return destinationConfig;
}

/**
 * Ask the user about the configuration and return the answers.
 *
 * @param {object} config The configuration with the current values as defaults.
 * @returns {object} The answers.
 */
function askQuestions(config) {
  const allowDirtyDefault = config.allow_dirty ? "(Y/n)" : "(y/N)";
  return {
    current_version: prompt.text(
      "What is the current version?",
      config.current_version,
      "If omitted, use the project.version key in pyproject.toml. " +
        "(Does not support dynamically set versions.)"
    ),
    commit: prompt.confirm("Commit changes made when bumping to version control?", config.commit),
    allow_dirty: prompt.confirm(
      "Allow dirty working directory when bumping?",
      config.allow_dirty,
      "If you are also creating or modifying other files (e.g. a CHANGELOG), say Yes. " +
        `${allowDirtyDefault} `
    ),
    tag: prompt.confirm("Tag changes made when bumping in version control?", config.tag),
    commit_args: prompt.text(
      "Any extra arguments to pass to the commit command?",
      config.commit_args || "",
      "For example, `--no-verify` is useful if you have a pre-commit hook. "
    ),
  };
}

/**
 * Get the default configuration and the configuration from the destination.
 *
 * @param {string} destination The destination path or `stdout`.
 * @returns {[object, object]} The configuration values and the TOML document.
 */
function getDefaultsFromDest(destination) {
  const config = { ...DEFAULTS };
  let destinationConfig;
  if (fs.existsSync(destination)) destinationConfig = tomlkit.parse(fs.readFileSync(destination, "utf-8"));
  else destinationConfig = tomlkit.createDocument();

  const existingConfig = destinationConfig.getPath(["tool", "bumpversion"]);
  if (existingConfig && typeof existingConfig === "object") Object.assign(config, existingConfig);

  const projectConfig = destinationConfig.getPath(["project", "version"]);
  config.current_version = config.current_version || projectConfig || "0.1.0";
  delete config.scm_info;
  delete config.pep621_info;
  delete config.parts;
  delete config.files;

  return [config, destinationConfig];
}

module.exports = { createConfiguration, getDefaultsFromDest };
