"use strict";

const fs = require("node:fs");
const path = require("node:path");
const re = require("../../py/re");
const { contextDiff } = require("../../py/difflib");
const { RawConfigParser, ConfigParser } = require("../../py/configparser");
const { autocastValue } = require("../autocast");
const { getIndentedLogger } = require("../ui");
const { pyStr } = require("../../py/repr");
const { splitlines } = require("../../py/str");

const logger = getIndentedLogger("bumpversion.config.files_legacy");

/**
 * Parse an INI file and return the bumpversion options.
 *
 * @param {string} filePath The path to the INI file.
 * @returns {object} The parsed options.
 */
function readIniFile(filePath) {
  const configParser = path.basename(filePath) === "setup.cfg" ? new ConfigParser() : new RawConfigParser();
  configParser.read(filePath);
  const bumpversionOptions = { files: [], parts: {} };
  for (const sectionName of configParser.sections()) {
    if (!sectionName.startsWith("bumpversion")) continue;
    const sectionParts = sectionName.split(":");
    const numParts = sectionParts.length;
    const options = {};
    for (const [key, value] of configParser.items(sectionName)) options[key] = autocastValue(value);
    if ("current_version" in options) options.current_version = pyStr(options.current_version);
    if (numParts === 1) {
      Object.assign(bumpversionOptions, options);
      const serialize = bumpversionOptions.serialize ?? [];
      if (Array.isArray(bumpversionOptions.message)) {
        bumpversionOptions.message = bumpversionOptions.message.join(",");
      }
      if (!Array.isArray(serialize)) bumpversionOptions.serialize = [serialize];
    } else if (numParts > 1 && sectionParts[1].startsWith("file")) {
      const fileOptions = { filename: sectionParts[2], ...options };
      if (Array.isArray(fileOptions.search)) fileOptions.search = fileOptions.search.join("\n");
      if (Array.isArray(fileOptions.replace)) fileOptions.replace = fileOptions.replace.join("\n");
      bumpversionOptions.files.push(fileOptions);
    } else if (numParts > 1 && sectionParts[1].startsWith("glob")) {
      const fileOptions = { glob: sectionParts[2], ...options };
      if (Array.isArray(fileOptions.search)) fileOptions.search = fileOptions.search.join("\n");
      if (Array.isArray(fileOptions.replace)) fileOptions.replace = fileOptions.replace.join("\n");
      bumpversionOptions.files.push(fileOptions);
    } else if (numParts > 1 && sectionParts[1].startsWith("part")) {
      bumpversionOptions.parts[sectionParts[2]] = options;
    }
  }
  return bumpversionOptions;
}

/**
 * Update the `current_version` key in a legacy INI configuration file.
 *
 * @param {string} configFile The configuration file.
 * @param {string} currentVersion The serialized current version.
 * @param {string} newVersion The serialized new version.
 * @param {boolean} [dryRun] `true` if the update should be a dry run.
 */
function updateIniConfigFile(configFile, currentVersion, newVersion, dryRun = false) {
  const cfgCurrentVersionRegex = re.compile(
    `(?P<section_prefix>\\[bumpversion]\n[^[]*current_version\\s*=\\s*)(?P<version>${currentVersion})`,
    "m"
  );
  const configPath = configFile;
  const existingConfig = fs.readFileSync(configPath, "utf-8");
  let newConfig;
  if (path.extname(configPath) === ".cfg" && cfgCurrentVersionRegex.search(existingConfig)) {
    newConfig = cfgCurrentVersionRegex.sub(`\\g<section_prefix>${newVersion}`, existingConfig);
  } else {
    logger.info("Could not find the current version in the config file: %s.", configPath);
    return;
  }
  logger.info("%s to config file %s:", dryRun ? "Would write" : "Writing", configPath);
  logger.info(
    contextDiff(splitlines(existingConfig), splitlines(newConfig), {
      fromfile: `before ${configPath}`,
      tofile: `after ${configPath}`,
      lineterm: "",
    }).join("\n")
  );
  if (!dryRun) fs.writeFileSync(configPath, newConfig, "utf-8");
}

module.exports = { readIniFile, updateIniConfigFile };
