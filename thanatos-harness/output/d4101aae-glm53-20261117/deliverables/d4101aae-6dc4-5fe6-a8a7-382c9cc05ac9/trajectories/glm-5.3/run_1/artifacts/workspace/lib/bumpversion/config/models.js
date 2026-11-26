/**
 * Bump-my-version configuration models, mirroring
 * `bumpversion/config/models.py`.
 */

const { compile: reCompile, RE_FLAG_MULTILINE, RE_FLAG_DOTALL, escape: reEscape } = require("../../py/regex.js");
const { PyTuple } = require("../../py/values.js");
const { SettingsError } = require("../exceptions.js");
const { getIndentedLogger } = require("../ui.js");

const logger = getIndentedLogger("bumpversion.config.models");

/**
 * A change to make to a file.
 */
/**
 * Validate the string fields of a file change, like pydantic's validators.
 *
 * @param {FileChange} fileChange The file change.
 * @returns {void}
 */
function validateFileChangeStrings(fileChange) {
  const { PyValidationError } = require("../utils.js");
  const fields = {
    filename: fileChange.filename,
    glob: fileChange.glob,
    key_path: fileChange.keyPath,
  };
  for (const [field, value] of Object.entries(fields)) {
    if (value !== null && typeof value !== "string") {
      throw new PyValidationError(`Input should be a valid string for field '${field}'`);
    }
  }
}

class FileChange {
  /**
   * @param {object} opts The file configuration.
   * @param {string} [opts.parse] The parse pattern.
   * @param {string[]} [opts.serialize] The serialization formats.
   * @param {string} [opts.search] The search pattern.
   * @param {string} [opts.replace] The replace pattern.
   * @param {boolean} [opts.regex] Whether the search pattern is a regular expression.
   * @param {boolean} [opts.ignoreMissingVersion] Whether a missing version is ignored.
   * @param {boolean} [opts.ignoreMissingFile] Whether a missing file is ignored.
   * @param {string|null} [opts.filename] The file name.
   * @param {string|null} [opts.glob] The glob pattern; wins over `filename`.
   * @param {string[]|null} [opts.globExclude] The excluded globs.
   * @param {string|null} [opts.keyPath] The key path of a data file.
   * @param {string[]|null} [opts.includeBumps] The bumps the file is included in.
   * @param {string[]} [opts.excludeBumps] The bumps the file is excluded from.
   */
  constructor({
    parse,
    serialize,
    search,
    replace,
    regex,
    ignoreMissingVersion = false,
    ignoreMissingFile = false,
    filename = null,
    glob = null,
    globExclude = null,
    keyPath = null,
    includeBumps = null,
    excludeBumps = [],
  }) {
    this.parse = parse;
    this.serialize = serialize;
    this.search = search;
    this.replace = replace;
    this.regex = regex;
    this.ignoreMissingVersion = ignoreMissingVersion;
    this.ignoreMissingFile = ignoreMissingFile;
    this.filename = filename;
    this.glob = glob;
    this.globExclude = globExclude;
    this.keyPath = keyPath;
    this.includeBumps = includeBumps;
    this.excludeBumps = excludeBumps;
    validateFileChangeStrings(this);
  }

  /**
   * A copy of the file configuration, like pydantic's `model_copy`.
   *
   * @returns {FileChange} The copy.
   */
  copy() {
    return new FileChange({
      parse: this.parse,
      serialize: [...this.serialize],
      search: this.search,
      replace: this.replace,
      regex: this.regex,
      ignoreMissingVersion: this.ignoreMissingVersion,
      ignoreMissingFile: this.ignoreMissingFile,
      filename: this.filename,
      glob: this.glob,
      globExclude: this.globExclude === null ? null : [...this.globExclude],
      keyPath: this.keyPath,
      includeBumps: this.includeBumps === null ? null : [...this.includeBumps],
      excludeBumps: [...this.excludeBumps],
    });
  }

  /**
   * The model's field names, like `model_fields.keys()`.
   *
   * @returns {string[]} The field names in declaration order.
   */
  get modelFields() {
    return [
      "parse",
      "serialize",
      "search",
      "replace",
      "regex",
      "ignore_missing_version",
      "ignore_missing_file",
      "filename",
      "glob",
      "glob_exclude",
      "key_path",
      "include_bumps",
      "exclude_bumps",
    ];
  }

  /**
   * The pydantic model dump, like `model_dump` in mode `python`.
   *
   * @returns {object} The dumped fields.
   */
  modelDump() {
    const { PyTuple } = require("../../py/values.js");
    return {
      parse: this.parse,
      serialize: new PyTuple([...this.serialize]),
      search: this.search,
      replace: this.replace,
      regex: this.regex,
      ignore_missing_version: this.ignoreMissingVersion,
      ignore_missing_file: this.ignoreMissingFile,
      filename: this.filename ?? null,
      glob: this.glob ?? null,
      glob_exclude: this.globExclude === null ? null : new PyTuple([...this.globExclude]),
      key_path: this.keyPath ?? null,
      include_bumps: this.includeBumps === null ? null : new PyTuple([...this.includeBumps]),
      exclude_bumps: new PyTuple([...this.excludeBumps]),
    };
  }

  /**
   * Render the search pattern and return the compiled regex pattern and the raw
   * pattern.
   *
   * @param {object} context The context to use for rendering the search pattern.
   * @returns {[object, string]} The compiled pattern and the raw pattern.
   */
  getSearchPattern(context) {
    const { formatTemplate } = require("../../py/format.js");
    const { ChainMap } = require("../context.js");
    logger.debug("Rendering search pattern with context");
    logger.indent();
    const rawPattern = formatTemplate(this.search, contextValues(context));
    const defaultPattern = reCompile(reEscape(rawPattern), RE_FLAG_MULTILINE | RE_FLAG_DOTALL);
    if (!this.regex) {
      logger.debug("No RegEx flag detected. Searching for the default pattern: '%s'", [defaultPattern.pattern]);
      logger.dedent();
      return [defaultPattern, rawPattern];
    }

    const values = contextValues(context);
    const reContext = {};
    for (const [key, value] of Object.entries(values)) {
      reContext[key] = reEscape(String(value));
    }
    const regexPattern = formatTemplate(this.search, reContext);
    try {
      const searchForRe = reCompile(regexPattern, RE_FLAG_MULTILINE | RE_FLAG_DOTALL);
      logger.debug("Searching for the regex: '%s'", [searchForRe.pattern]);
      logger.dedent();
      return [searchForRe, rawPattern];
    } catch (e) {
      logger.error("Invalid regex '%s': %s.", [defaultPattern, e.message]);
    }

    logger.debug("Invalid regex. Searching for the default pattern: '%s'", [rawPattern]);
    logger.dedent();

    return [defaultPattern, rawPattern];
  }

  /**
   * The Python `repr` of the file configuration.
   *
   * @returns {string} The representation.
   */
  repr() {
    const { pyRepr } = require("../../py/values.js");
    const entries = [
      ["parse", this.parse],
      ["serialize", this.serialize],
      ["search", this.search],
      ["replace", this.replace],
      ["regex", this.regex],
      ["ignore_missing_version", this.ignoreMissingVersion],
      ["ignore_missing_file", this.ignoreMissingFile],
      ["filename", this.filename],
      ["glob", this.glob],
      ["glob_exclude", this.globExclude],
      ["key_path", this.keyPath],
      ["include_bumps", this.includeBumps],
      ["exclude_bumps", this.excludeBumps],
    ];
    const body = entries.map(([key, value]) => `${key}=${pyRepr(value)}`).join(", ");
    return `bumpversion.config.models.FileChange(parse=None, replace=None, regex=None, ignore_missing_version=None, ignore_missing_file=None, ${body})`;
  }
}

/**
 * The values of a context, flattened in priority order.
 *
 * @param {*} context The context.
 * @returns {object} The values.
 */
function contextValues(context) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    const out = {};
    for (let i = context.maps.length - 1; i >= 0; i -= 1) {
      Object.assign(out, context.maps[i]);
    }
    return out;
  }
  return { ...context };
}

/** PEP 621 info, in particular, the static version number. */
class PEP621Info {
  /**
   * @param {string|null} version The version.
   */
  constructor(version) {
    this.version = version;
  }

  /**
   * The dataclass as a plain dict, as pydantic's `model_dump` converts it.
   *
   * @returns {object} The dict.
   */
  toDict() {
    return { version: this.version };
  }

  /**
   * The Python `repr` of the info, like a dataclass's.
   *
   * @returns {string} The representation.
   */
  pyRepr() {
    const { pyRepr } = require("../../py/values.js");
    return `PEP621Info(version=${pyRepr(this.version)})`;
  }

  /**
   * The Python `str` of the info, which is the dataclass repr.
   *
   * @returns {string} The text.
   */
  pyStr() {
    return this.pyRepr();
  }
}

/**
 * The bump-my-version configuration.
 */
class Config {
  /**
   * @param {object} values The configuration values.
   */
  constructor(values) {
    this.currentVersion = values.current_version;
    this.parse = values.parse;
    this.serialize = values.serialize;
    this.search = values.search;
    this.replace = values.replace;
    this.regex = values.regex;
    this.ignoreMissingVersion = values.ignore_missing_version;
    this.ignoreMissingFiles = values.ignore_missing_files;
    this.tag = values.tag;
    this.pushTag = values.push_tag;
    this.signTags = values.sign_tags;
    this.tagName = values.tag_name;
    this.tagMessage = values.tag_message;
    this.allowDirty = values.allow_dirty;
    this.allowDirtyFiles = values.allow_dirty_files;
    this.commit = values.commit;
    this.message = values.message;
    this.commitArgs = values.commit_args;
    this.pep621Info = values.pep621_info;
    this.scmInfo = values.scm_info;
    this.parts = values.parts;
    this.moveableTags = values.moveable_tags;
    this.files = values.files;
    this.setupHooks = values.setup_hooks;
    this.preCommitHooks = values.pre_commit_hooks;
    this.postCommitHooks = values.post_commit_hooks;
    this.allowShellHooks = values.allow_shell_hooks;
    this.includedPaths = envSettingsList("included_paths", values.included_paths);
    this.excludedPaths = envSettingsList("excluded_paths", values.excluded_paths);
    this._resolvedFilemap = null;
    this._ignoreUnmatchedGlobs = false;
  }

  /**
   * The pydantic model dump, like `model_dump` in mode `python`.
   *
   * @returns {object} The dumped fields.
   */
  modelDump() {
    const partsDump = {};
    for (const [key, value] of Object.entries(this.parts)) {
      partsDump[key] = value.modelDump();
    }
    return {
      current_version: this.currentVersion ?? null,
      parse: this.parse,
      serialize: new PyTuple([...this.serialize]),
      search: this.search,
      replace: this.replace,
      regex: this.regex,
      ignore_missing_version: this.ignoreMissingVersion,
      ignore_missing_files: this.ignoreMissingFiles,
      tag: this.tag,
      push_tag: this.pushTag,
      sign_tags: this.signTags,
      tag_name: this.tagName,
      tag_message: this.tagMessage ?? null,
      allow_dirty: this.allowDirty,
      allow_dirty_files: [...this.allowDirtyFiles],
      commit: this.commit,
      message: this.message,
      commit_args: this.commitArgs ?? null,
      pep621_info: this.pep621Info ? this.pep621Info.toDict() : null,
      scm_info: this.scmInfo ?? null,
      parts: partsDump,
      moveable_tags: [...this.moveableTags],
      files: this.files.map((f) => f.modelDump()),
      setup_hooks: [...this.setupHooks],
      pre_commit_hooks: [...this.preCommitHooks],
      post_commit_hooks: [...this.postCommitHooks],
      allow_shell_hooks: this.allowShellHooks,
      included_paths: [...this.includedPaths],
      excluded_paths: [...this.excludedPaths],
    };
  }

  /**
   * Add a filename to the list of files.
   *
   * @param {string|string[]|null} filename The file name or names.
   */
  addFiles(filename) {
    if (!filename) return;
    const { pyPathResolve } = require("../utils.js");
    const filenames = typeof filename === "string" ? [filename] : filename;
    const files = new Set(this.files);
    const configured = new Set(Object.keys(this.resolvedFilemap).map((key) => pyPathResolve(key)));
    for (const name of filenames) {
      if (configured.has(pyPathResolve(name))) continue;
      files.add(
        new FileChange({
          filename: name,
          glob: null,
          keyPath: null,
          parse: this.parse,
          serialize: [...this.serialize],
          search: this.search,
          replace: this.replace,
          regex: this.regex,
          ignoreMissingVersion: this.ignoreMissingVersion,
          ignoreMissingFile: this.ignoreMissingFiles,
          includeBumps: Object.keys(this.parts),
        }),
      );
    }
    this.files = [...files];
    this._resolvedFilemap = null;
  }

  /**
   * Exclude all configured files, so only files added later are modified.
   */
  excludeConfiguredFiles() {
    this._ignoreUnmatchedGlobs = true;
    this._resolvedFilemap = null;
    this.excludedPaths = Object.keys(this.resolvedFilemap);
  }

  /**
   * The cached resolved filemap.
   */
  get resolvedFilemap() {
    if (this._resolvedFilemap === null) {
      this._resolvedFilemap = this._resolveFilemap();
    }
    return this._resolvedFilemap;
  }

  /**
   * A map of filenames to file configs, expanding any globs.
   *
   * @returns {Object<string, FileChange[]>} The filemap.
   */
  _resolveFilemap() {
    const { resolveGlobFiles } = require("./utils.js");
    const output = {};
    const newFiles = [];
    for (const fileCfg of this.files) {
      if (fileCfg.glob) {
        newFiles.push(...resolveGlobFiles(fileCfg, this._ignoreUnmatchedGlobs));
      } else {
        newFiles.push(fileCfg);
      }
    }
    for (const fileCfg of newFiles) {
      if (!output[fileCfg.filename]) output[fileCfg.filename] = [];
      output[fileCfg.filename].push(fileCfg);
    }
    return output;
  }

  /**
   * A list of files to modify.
   */
  get filesToModify() {
    const { pyPathResolve } = require("../utils.js");
    const excluded = new Set(this.excludedPaths.map((p) => pyPathResolve(p)));
    const included = new Set(this.includedPaths.map((p) => pyPathResolve(p)));
    const selected = [];
    for (const [key, fileCfgList] of Object.entries(this.resolvedFilemap)) {
      const resolvedKey = pyPathResolve(key);
      if (included.has(resolvedKey) || !excluded.has(resolvedKey)) {
        selected.push(fileCfgList);
      }
    }
    return selected.flat();
  }

  /**
   * The version configuration.
   */
  get versionConfig() {
    const { VersionConfig } = require("../versioning/version_config.js");
    return new VersionConfig(this.parse, this.serialize, this.search, this.replace, this.parts);
  }

  /**
   * The version specification.
   *
   * @returns {object} The version spec.
   */
  versionSpec() {
    const { VersionSpec } = require("../versioning/models.js");
    return new VersionSpec(this.parts);
  }
}

/**
 * Read a complex list field from the `BUMPVERSION_*` environment, like
 * pydantic-settings' `EnvSettingsSource`.
 *
 * `Config` is a `BaseSettings` subclass with `env_prefix="bumpversion_"`, so
 * environment variables are looked up case-insensitively and complex fields
 * (lists) are decoded as JSON. An init value always wins, and a value that is
 * not valid JSON raises the settings error pydantic reports.
 *
 * @param {string} fieldName The field name, e.g. `included_paths`.
 * @param {Array|undefined} initValue The value from the init kwargs, if any.
 * @returns {Array} The value from the environment, or the init value.
 */
function envSettingsList(fieldName, initValue) {
  if (initValue !== undefined) return initValue;
  const envName = `BUMPVERSION_${fieldName}`.toUpperCase();
  let envValue;
  for (const [key, value] of Object.entries(process.env)) {
    if (key.toUpperCase() === envName) {
      envValue = value;
      break;
    }
  }
  if (envValue === undefined) return [];
  try {
    return JSON.parse(envValue);
  } catch (err) {
    throw new SettingsError(
      `error parsing value for field "${fieldName}" from source "EnvSettingsSource"`,
      { cause: err },
    );
  }
}

module.exports = {
  Config,
  FileChange,
  PEP621Info,
};
