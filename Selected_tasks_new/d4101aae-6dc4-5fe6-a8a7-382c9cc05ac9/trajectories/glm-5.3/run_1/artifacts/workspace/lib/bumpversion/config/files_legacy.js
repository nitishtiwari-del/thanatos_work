/**
 * This module handles the legacy config file format, mirroring
 * `bumpversion/config/files_legacy.py`.
 */

const path = require("node:path");
const fs = require("node:fs");
const { compile: reCompile } = require("../../py/regex.js");
const { RawConfigParser, ConfigParser } = require("../../py/configparser.js");
const { contextDiff } = require("../../py/difflib.js");
const { getIndentedLogger } = require("../ui.js");
const { pySplitlines } = require("../utils.js");
const { autocastValue } = require("../autocast.js");

const logger = getIndentedLogger("bumpversion.config.files_legacy");

/**
 * Parse an INI file and return a dictionary of sections and their options,
 * like `read_ini_file`.
 *
 * @param {string} filePath The path to the INI file.
 * @returns {object} A dictionary of sections and their options.
 */
function readIniFile(filePath) {
  // Create a ConfigParser object and read the INI file
  let configParser = new RawConfigParser();
  if (path.basename(filePath) === "setup.cfg") {
    configParser = new ConfigParser();
  }

  configParser.read(filePath);

  // Create an empty dictionary to hold the parsed sections and options
  const bumpversionOptions = { files: [], parts: {} };

  // Loop through each section in the INI file
  for (const sectionName of configParser.sections()) {
    if (!sectionName.startsWith("bumpversion")) {
      continue;
    }

    const sectionParts = sectionName.split(":");
    const numParts = sectionParts.length;
    const options = Object.fromEntries(
      configParser.items(sectionName).map(([key, val]) => [key, autocastValue(val)]),
    );
    if ("current_version" in options) {
      options.current_version = String(options.current_version);
    }

    if (numParts === 1) {
      // bumpversion section
      Object.assign(bumpversionOptions, options);
      const serialize = bumpversionOptions.serialize ?? [];
      if ("message" in bumpversionOptions && Array.isArray(bumpversionOptions.message)) {
        bumpversionOptions.message = bumpversionOptions.message.join(",");
      }
      if (!Array.isArray(serialize)) {
        bumpversionOptions.serialize = [serialize];
      }
    } else if (numParts > 1 && sectionParts[1].startsWith("file")) {
      const fileOptions = { filename: sectionParts[2] };
      Object.assign(fileOptions, options);
      if ("search" in fileOptions && Array.isArray(fileOptions.search)) {
        fileOptions.search = fileOptions.search.join("\n");
      }
      if ("replace" in fileOptions && Array.isArray(fileOptions.replace)) {
        fileOptions.replace = fileOptions.replace.join("\n");
      }
      bumpversionOptions.files.push(fileOptions);
    } else if (numParts > 1 && sectionParts[1].startsWith("glob")) {
      const fileOptions = { glob: sectionParts[2] };
      Object.assign(fileOptions, options);
      if ("search" in fileOptions && Array.isArray(fileOptions.search)) {
        fileOptions.search = fileOptions.search.join("\n");
      }
      if ("replace" in fileOptions && Array.isArray(fileOptions.replace)) {
        fileOptions.replace = fileOptions.replace.join("\n");
      }
      bumpversionOptions.files.push(fileOptions);
    } else if (numParts > 1 && sectionParts[1].startsWith("part")) {
      bumpversionOptions.parts[sectionParts[2]] = options;
    }
  }

  // Return the dictionary of sections and options
  return bumpversionOptions;
}

/**
 * Update the current_version key in the configuration file, like
 * `update_ini_config_file`.
 *
 * @param {string} configFile The configuration file to explicitly use.
 * @param {string} currentVersion The serialized current version.
 * @param {string} newVersion The serialized new version.
 * @param {boolean} [dryRun] True if the update should be a dry run.
 */
function updateIniConfigFile(configFile, currentVersion, newVersion, dryRun = false) {
  const cfgCurrentVersionRegex = reCompile(
    `(?P<section_prefix>\\[bumpversion]\n[^[]*current_version\\s*=\\s*)(?P<version>${currentVersion})`,
    "m",
  );

  const configPath = configFile;
  const existingConfig = fs.readFileSync(configPath, "utf-8");
  if (path.extname(configPath) === ".cfg" && cfgCurrentVersionRegex.search(existingConfig) !== null) {
    const subStr = "\\g<section_prefix>" + newVersion;
    const newConfig = cfgCurrentVersionRegex.sub(subStr, existingConfig);
    logger.info("%s to config file %s:", [dryRun ? "Would write" : "Writing", configPath]);

    logger.info(
      contextDiff(
        pySplitlines(existingConfig),
        pySplitlines(newConfig),
        `before ${configPath}`,
        `after ${configPath}`,
        "",
        "",
        3,
        "",
      ).join("\n"),
    );

    if (!dryRun) {
      fs.writeFileSync(configPath, newConfig, "utf-8");
    }
  } else {
    logger.info("Could not find the current version in the config file: %s.", [configPath]);
  }
}

module.exports = {
  readIniFile,
  updateIniConfigFile,
};
