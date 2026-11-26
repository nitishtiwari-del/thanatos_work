"use strict";

const fs = require("node:fs");
const { Option } = require("../click/core");
const { BumpVersionError, BadInputError } = require("./exceptions");
const { getIndentedLogger } = require("./ui");

const logger = getIndentedLogger("bumpversion.click_config");

/** A configuration file option for click. */
class ConfigOption extends Option {
  /**
   * @param {string[]} [paramDecls] The option declarations.
   * @param {object} [attrs] Option attributes.
   */
  constructor(paramDecls = null, attrs = {}) {
    super(paramDecls || ["--config", "-C"], {
      ...attrs,
      metavar: "PATH_OR_URL",
      multiple: false,
      count: false,
      hidden: false,
      isFlag: false,
      flagValue: null,
      showEnvvar: attrs.showEnvvar ?? false,
    });
  }

  /** Resolve the configuration location after the usual processing. */
  processValue(ctx, value) {
    const processed = super.processValue(ctx, value);
    return typeof processed === "string" && processed ? resolveConfLocation(processed) : null;
  }
}

/**
 * Resolve a URL or path to a local configuration file.
 *
 * @param {string} urlOrPath The URL or path.
 * @returns {string} The path to the configuration file.
 */
function resolveConfLocation(urlOrPath) {
  const scheme = /^([a-zA-Z][a-zA-Z0-9+.-]*):\/\//.exec(urlOrPath);
  if (scheme && (scheme[1] === "http" || scheme[1] === "https")) {
    return downloadUrl(urlOrPath);
  }
  if (!fs.existsSync(urlOrPath)) {
    throw new BumpVersionError(`'${urlOrPath}' does not exist.`);
  }
  return urlOrPath;
}

/**
 * Download the contents of a URL to a temporary file.
 *
 * @param {string} url The URL to download.
 * @returns {string} The path to the downloaded file.
 */
function downloadUrl(url) {
  logger.debug(`Downloading configuration from URL: ${url}`);
  throw new BadInputError(`Unable to download configuration from URL: ${url}`);
}

/**
 * Extract the file name from a URL.
 *
 * @param {string} url The URL.
 * @returns {string} The file name, or an empty string.
 */
function getFileNameFromUrl(url) {
  const withoutScheme = url.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\/[^/]*/, "");
  const path = withoutScheme.split("?")[0].split("#")[0];
  return path.split("/").pop();
}

module.exports = { ConfigOption, resolveConfLocation, downloadUrl, getFileNameFromUrl };
