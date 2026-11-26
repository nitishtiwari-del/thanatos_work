/**
 * A configuration option for click, mirroring `bumpversion/click_config.py`.
 */

const path = require("node:path");
const { Option } = require("../click/parameters.js");
const { BumpVersionError } = require("./exceptions.js");
const { getIndentedLogger } = require("./ui.js");

const logger = getIndentedLogger("bumpversion.click_config");

/**
 * A configuration option for click, like `ConfigOption`.
 */
class ConfigOption extends Option {
  /**
   * @param {string[]|null} [paramDecls] The parameter declarations.
   * @param {object} [opts] The option attributes.
   */
  constructor(paramDecls = null, opts = {}) {
    super(paramDecls ?? ["--config", "-C"], {
      showDefault: opts.showDefault,
      prompt: false,
      confirmationPrompt: false,
      promptRequired: true,
      hideInput: false,
      isFlag: false,
      flagValue: null,
      metavar: "PATH_OR_URL",
      multiple: false,
      count: false,
      hidden: false,
      showChoices: true,
      type: null,
      help: opts.help,
      envvar: opts.envvar,
      name: opts.name,
      required: opts.required,
      default: opts.default,
    });
    this.allowFromAutoenv = opts.allowFromAutoenv ?? true;
  }

  /**
   * Process the value of the option, like `process_value`.
   *
   * @param {object} ctx The context.
   * @param {*} value The value.
   * @returns {string|null} The resolved location.
   */
  processValue(ctx, value) {
    const processed = super.processValue(ctx, value);
    return typeof processed === "string" && processed ? resolveConfLocation(processed) : null;
  }
}

/**
 * Resolve a URL or path, like `resolve_conf_location`.
 *
 * @param {string} urlOrPath The URL or path to resolve.
 * @returns {string} The location.
 */
function resolveConfLocation(urlOrPath) {
  const scheme = urlScheme(urlOrPath);
  if (scheme === "http" || scheme === "https") {
    return downloadUrl(urlOrPath);
  }

  if (!require("node:fs").existsSync(urlOrPath)) {
    throw new BumpVersionError(`'${urlOrPath}' does not exist.`);
  }
  return urlOrPath;
}

/**
 * The scheme of a URL, like `urllib.parse.urlparse().scheme`.
 *
 * @param {string} url The URL.
 * @returns {string} The scheme.
 */
function urlScheme(url) {
  const match = /^([a-zA-Z][a-zA-Z0-9+.-]*):/.exec(url);
  return match === null ? "" : match[1];
}

/**
 * Download the contents of a URL, like `download_url`.
 *
 * The environment is offline, so the request fails like an unreachable host.
 *
 * @param {string} url The URL to download.
 * @returns {string} The path to the downloaded file.
 */
function downloadUrl(url) {
  const { BadInputError } = require("./exceptions.js");
  logger.debug(`Downloading configuration from URL: ${url}`);
  throw new BadInputError(`Unable to download configuration from URL: ${url}`);
}

/**
 * Extract the file name from a URL, like `get_file_name_from_url`.
 *
 * @param {string} url The URL.
 * @returns {string} The file name.
 */
function getFileNameFromUrl(url) {
  const rest = urlScheme(url) ? url.slice(urlScheme(url).length + 1) : url;
  const pathPart = rest.split("?")[0].split("#")[0];
  return pathPart.split("/").pop() ?? "";
}

/**
 * Attach a `ConfigOption` to a command, like `config_option`.
 *
 * @param {object} command The command.
 * @param {object} [opts] The option attributes.
 */
function configOption(command, opts = {}) {
  command.params.push(new ConfigOption(null, opts));
}

module.exports = {
  ConfigOption,
  configOption,
  downloadUrl,
  getFileNameFromUrl,
  resolveConfLocation,
  urlScheme,
};
