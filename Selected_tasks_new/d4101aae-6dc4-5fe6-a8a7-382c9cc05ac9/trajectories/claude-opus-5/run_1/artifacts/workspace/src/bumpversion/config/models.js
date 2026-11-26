"use strict";

const path = require("node:path");
const re = require("../../py/re");
const { PyTuple } = require("../../py/values");
const { pyFormat } = require("../../py/format");
const { pyStr } = require("../../py/repr");
const { getIndentedLogger } = require("../ui");

const logger = getIndentedLogger("bumpversion.config.models");

/** Convert a value to a tuple of its items. */
function toTuple(value) {
  if (value === null || value === undefined) return null;
  if (value instanceof PyTuple) return value;
  if (Array.isArray(value)) return new PyTuple(value);
  return new PyTuple([value]);
}

/** A change to make to a file. */
class FileChange {
  /** @param {object} options The file change fields. */
  constructor(options = {}) {
    this.parse = options.parse;
    this.serialize = toTuple(options.serialize);
    this.search = options.search;
    this.replace = options.replace;
    this.regex = Boolean(options.regex);
    this.ignore_missing_version = Boolean(options.ignore_missing_version);
    this.ignore_missing_file = Boolean(options.ignore_missing_file);
    this.filename = options.filename ?? null;
    this.glob = options.glob ?? null;
    this.glob_exclude = options.glob_exclude === undefined ? null : toTuple(options.glob_exclude);
    this.key_path = options.key_path ?? null;
    this.include_bumps = options.include_bumps === undefined ? null : toTuple(options.include_bumps);
    this.exclude_bumps =
      options.exclude_bumps === undefined || options.exclude_bumps === null
        ? new PyTuple([])
        : toTuple(options.exclude_bumps);
  }

  /** @returns {FileChange} A copy of this file change. */
  copy() {
    return new FileChange(this.modelDump());
  }

  /** @returns {object} The model dump, as pydantic produces it. */
  modelDump() {
    return {
      parse: this.parse,
      serialize: this.serialize,
      search: this.search,
      replace: this.replace,
      regex: this.regex,
      ignore_missing_version: this.ignore_missing_version,
      ignore_missing_file: this.ignore_missing_file,
      filename: this.filename,
      glob: this.glob,
      glob_exclude: this.glob_exclude,
      key_path: this.key_path,
      include_bumps: this.include_bumps,
      exclude_bumps: this.exclude_bumps,
    };
  }

  /**
   * Render the search pattern and return the compiled pattern and the raw pattern.
   *
   * @param {object} context The context used for rendering.
   * @returns {[object, string]} The compiled regex and the raw pattern.
   */
  getSearchPattern(context) {
    logger.debug("Rendering search pattern with context");
    logger.indent();
    const rawPattern = pyFormat(this.search, context);
    const defaultPattern = re.compile(re.escape(rawPattern), "ms");
    if (!this.regex) {
      logger.debug("No RegEx flag detected. Searching for the default pattern: '%s'", defaultPattern.pattern);
      logger.dedent();
      return [defaultPattern, rawPattern];
    }
    const reContext = {};
    const keys = context.keys ? context.keys() : Object.keys(context);
    for (const key of keys) {
      const value = context.get ? context.get(key) : context[key];
      reContext[key] = re.escape(pyStr(value));
    }
    const regexPattern = pyFormat(this.search, reContext);
    try {
      const searchForRe = re.compile(regexPattern, "ms");
      logger.debug("Searching for the regex: '%s'", searchForRe.pattern);
      logger.dedent();
      return [searchForRe, rawPattern];
    } catch (error) {
      logger.error("Invalid regex '%s': %s.", defaultPattern, error.message);
    }
    logger.debug("Invalid regex. Searching for the default pattern: '%s'", rawPattern);
    logger.dedent();
    return [defaultPattern, rawPattern];
  }
}

/** PEP 621 info, in particular the static version number. */
class PEP621Info {
  /** @param {string|null} version The static version. */
  constructor(version) {
    this.version = version ?? null;
  }

  /** @returns {object} The dataclass as a dict. */
  modelDump() {
    return { version: this.version };
  }
}

/** The bump-my-version configuration. */
class Config {
  /** @param {object} values The configuration values, in snake_case. */
  constructor(values) {
    this.current_version = values.current_version ?? null;
    this.parse = values.parse;
    this.serialize = toTuple(values.serialize);
    this.search = values.search;
    this.replace = values.replace;
    this.regex = Boolean(values.regex);
    this.ignore_missing_version = Boolean(values.ignore_missing_version);
    this.ignore_missing_files = Boolean(values.ignore_missing_files);
    this.tag = Boolean(values.tag);
    this.push_tag = Boolean(values.push_tag);
    this.sign_tags = Boolean(values.sign_tags);
    this.tag_name = values.tag_name;
    this.tag_message = values.tag_message ?? null;
    this.allow_dirty = Boolean(values.allow_dirty);
    this.allow_dirty_files = values.allow_dirty_files ? Array.from(values.allow_dirty_files) : [];
    this.commit = Boolean(values.commit);
    this.message = values.message;
    this.commit_args = values.commit_args ?? null;
    this.pep621_info = values.pep621_info ?? null;
    this.scm_info = values.scm_info ?? null;
    this.parts = values.parts instanceof Map ? values.parts : new Map(Object.entries(values.parts || {}));
    this.moveable_tags = values.moveable_tags ? Array.from(values.moveable_tags) : [];
    this.files = values.files ? Array.from(values.files) : [];
    this.setup_hooks = values.setup_hooks ? Array.from(values.setup_hooks) : [];
    this.pre_commit_hooks = values.pre_commit_hooks ? Array.from(values.pre_commit_hooks) : [];
    this.post_commit_hooks = values.post_commit_hooks ? Array.from(values.post_commit_hooks) : [];
    this.allow_shell_hooks = Boolean(values.allow_shell_hooks);
    this.included_paths = values.included_paths ? Array.from(values.included_paths) : [];
    this.excluded_paths = values.excluded_paths ? Array.from(values.excluded_paths) : [];
    this._resolvedFilemap = null;
    this._ignoreUnmatchedGlobs = false;
  }

  /**
   * Add filenames to the list of files to modify.
   *
   * @param {string|string[]} filename The filename or filenames.
   */
  addFiles(filename) {
    if (!filename || (Array.isArray(filename) && !filename.length)) return;
    const filenames = typeof filename === "string" ? [filename] : Array.from(filename);
    const files = this.files.slice();
    const configured = new Set(Object.keys(this.resolvedFilemap).map((key) => path.resolve(key)));
    for (const name of filenames) {
      if (configured.has(path.resolve(name))) continue;
      files.push(
        new FileChange({
          filename: name,
          glob: null,
          key_path: null,
          parse: this.parse,
          serialize: this.serialize,
          search: this.search,
          replace: this.replace,
          regex: this.regex,
          ignore_missing_version: this.ignore_missing_version,
          ignore_missing_file: this.ignore_missing_files,
          include_bumps: new PyTuple(Array.from(this.parts.keys())),
        })
      );
    }
    this.files = files;
    this._resolvedFilemap = null;
  }

  /** Exclude all configured files, so only files added later are modified. */
  excludeConfiguredFiles() {
    this._ignoreUnmatchedGlobs = true;
    this._resolvedFilemap = null;
    this.excluded_paths = Object.keys(this.resolvedFilemap);
  }

  /** @returns {object} A map of filenames to file configurations. */
  get resolvedFilemap() {
    if (this._resolvedFilemap === null) this._resolvedFilemap = this.resolveFilemap();
    return this._resolvedFilemap;
  }

  /** Resolve the filemap, expanding globs. */
  resolveFilemap() {
    // Imported here to break the cycle between the models and their helpers.
    const { resolveGlobFiles } = require("./utils");
    const output = {};
    const newFiles = [];
    for (const fileCfg of this.files) {
      if (fileCfg.glob) newFiles.push(...resolveGlobFiles(fileCfg, this._ignoreUnmatchedGlobs));
      else newFiles.push(fileCfg);
    }
    for (const fileCfg of newFiles) {
      if (!output[fileCfg.filename]) output[fileCfg.filename] = [];
      output[fileCfg.filename].push(fileCfg);
    }
    return output;
  }

  /** @returns {FileChange[]} The files to modify. */
  get filesToModify() {
    const excluded = new Set(this.excluded_paths.map((item) => path.resolve(item)));
    const included = new Set(this.included_paths.map((item) => path.resolve(item)));
    const selected = [];
    for (const [key, fileCfgList] of Object.entries(this.resolvedFilemap)) {
      const resolved = path.resolve(key);
      if (included.has(resolved) || !excluded.has(resolved)) selected.push(...fileCfgList);
    }
    return selected;
  }

  /** @returns {object} The version configuration. */
  get versionConfig() {
    const { VersionConfig } = require("../versioning/version_config");
    return new VersionConfig(this.parse, this.serialize.toArray(), this.search, this.replace, this.parts);
  }

  /** @returns {object} The version specification. */
  versionSpec() {
    const { VersionSpec } = require("../versioning/models");
    return new VersionSpec(this.parts);
  }

  /** @returns {object} The model dump, as pydantic produces it. */
  modelDump() {
    const parts = {};
    for (const [key, value] of this.parts) parts[key] = value.modelDump();
    return {
      current_version: this.current_version,
      parse: this.parse,
      serialize: this.serialize,
      search: this.search,
      replace: this.replace,
      regex: this.regex,
      ignore_missing_version: this.ignore_missing_version,
      ignore_missing_files: this.ignore_missing_files,
      tag: this.tag,
      push_tag: this.push_tag,
      sign_tags: this.sign_tags,
      tag_name: this.tag_name,
      tag_message: this.tag_message,
      allow_dirty: this.allow_dirty,
      allow_dirty_files: this.allow_dirty_files,
      commit: this.commit,
      message: this.message,
      commit_args: this.commit_args,
      pep621_info: this.pep621_info ? this.pep621_info.modelDump() : null,
      scm_info: this.scm_info,
      parts,
      moveable_tags: this.moveable_tags,
      files: this.files.map((file) => file.modelDump()),
      setup_hooks: this.setup_hooks,
      pre_commit_hooks: this.pre_commit_hooks,
      post_commit_hooks: this.post_commit_hooks,
      allow_shell_hooks: this.allow_shell_hooks,
      included_paths: this.included_paths,
      excluded_paths: this.excluded_paths,
    };
  }
}

module.exports = { Config, FileChange, PEP621Info, toTuple };
