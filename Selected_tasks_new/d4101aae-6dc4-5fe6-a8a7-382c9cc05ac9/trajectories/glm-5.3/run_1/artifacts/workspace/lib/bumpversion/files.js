/**
 * Methods for changing files, mirroring `bumpversion/files.py`.
 */

const { PyFileNotFoundError } = require("./utils.js");
const fs = require("node:fs");
const path = require("node:path");
const { compile: reCompile, escape: reEscape } = require("../py/regex.js");
const { contextDiff } = require("../py/difflib.js");
const { DEFAULTS } = require("./config/index.js");
const { FileChange } = require("./config/models.js");
const { VersionNotFoundError } = require("./exceptions.js");
const { getIndentedLogger } = require("./ui.js");
const { getNestedValue, setNestedValue, pySplitlines } = require("./utils.js");
const { VersionConfig } = require("./versioning/version_config.js");

const logger = getIndentedLogger("bumpversion.files");

/**
 * Does the search pattern match any part of the contents?
 *
 * @param {object|null} search The compiled search pattern.
 * @param {string} contents The contents.
 * @returns {boolean} Whether it matches.
 */
function containsPattern(search, contents) {
  if (!search || !contents) {
    return false;
  }

  for (const m of search.finditer(contents)) {
    const lineNo = countNewlines(contents, m.start(0)) + 1;
    logger.info("Found '%s' at line %s: %s", [search.pattern, lineNo, m.string.slice(m.start(), m.end(0))]);
    return true;
  }
  return false;
}

/**
 * Count the newlines in `contents` before `pos`, like `str.count("\n", 0, pos)`.
 *
 * @param {string} contents The contents.
 * @param {number} pos The position.
 * @returns {number} The count.
 */
function countNewlines(contents, pos) {
  let count = 0;
  for (let i = 0; i < pos; i += 1) {
    if (contents[i] === "\n") count += 1;
  }
  return count;
}

/**
 * Log the changes that would be made to the file, like `log_changes`.
 *
 * @param {string} filePath The path to the file.
 * @param {string} fileContentBefore The file contents before the change.
 * @param {string} fileContentAfter The file contents after the change.
 * @param {boolean} [dryRun] True if this is a report-only job.
 */
function logChanges(filePath, fileContentBefore, fileContentAfter, dryRun = false) {
  if (fileContentBefore !== fileContentAfter) {
    logger.info("%s file %s:", [dryRun ? "Would change" : "Changing", filePath]);
    logger.indent();
    const indentStr = logger.indentStr;

    logger.info(
      contextDiff(
        pySplitlines(fileContentBefore),
        pySplitlines(fileContentAfter),
        `before ${filePath}`,
        `after ${filePath}`,
        "",
        "",
        3,
        "",
      ).join(`\n${indentStr}`),
    );
    logger.dedent();
  } else {
    logger.info("%s file %s", [dryRun ? "Would not change" : "Not changing", filePath]);
  }
}

/**
 * A file to modify in a configured way.
 */
class ConfiguredFile {
  /**
   * @param {FileChange} fileChange The file configuration.
   * @param {VersionConfig} versionConfig The version configuration.
   * @param {string|null} [search] The search pattern override.
   * @param {string|null} [replace] The replace pattern override.
   */
  constructor(fileChange, versionConfig, search = null, replace = null) {
    const replacements = [replace, fileChange.replace, versionConfig.replace];
    const replacement = replacements.find((r) => r !== null && r !== undefined) ?? "";
    this.fileChange = new FileChange({
      parse: fileChange.parse || versionConfig.parseRegex.pattern,
      serialize: fileChange.serialize || versionConfig.serializeFormats,
      search: search || fileChange.search || versionConfig.search,
      replace: replacement,
      regex: fileChange.regex || false,
      ignoreMissingVersion: fileChange.ignoreMissingVersion || false,
      ignoreMissingFile: fileChange.ignoreMissingFile || false,
      filename: fileChange.filename,
      glob: fileChange.glob,
      globExclude: fileChange.globExclude,
      keyPath: fileChange.keyPath,
      includeBumps: fileChange.includeBumps,
      excludeBumps: fileChange.excludeBumps,
    });
    this.versionConfig = new VersionConfig(
      this.fileChange.parse,
      this.fileChange.serialize,
      this.fileChange.search,
      this.fileChange.replace,
      versionConfig.partConfigs,
    );
    this._newlines = null;
  }

  /**
   * Return the contents of the file, like `get_file_contents`.
   *
   * Python reads in text mode, translating every line ending to `\n` and
   * recording the newline style seen first for the write.
   *
   * @returns {string} The contents.
   */
  getFileContents() {
    if (!fs.existsSync(this.fileChange.filename)) {
      throw new PyFileNotFoundError(`File not found: '${this.fileChange.filename}'`);
    }

    const decoded = fs.readFileSync(this.fileChange.filename).toString("utf-8");
    const { newlines, translated } = translateNewlines(decoded);
    this._newlines = Array.isArray(newlines) ? newlines[0] : newlines;
    return translated;
  }

  /**
   * Write the contents of the file, like `write_file_contents`.
   *
   * @param {string} contents The contents.
   */
  writeFileContents(contents) {
    if (this._newlines === null) {
      this.getFileContents();
    }
    writeTextWithNewlines(this.fileChange.filename, contents, this._newlines);
  }

  /**
   * Does the file contain the change pattern?
   *
   * @param {object} searchExpression The compiled search expression.
   * @param {string} rawSearchExpression The raw search expression.
   * @param {object} version The version to check.
   * @param {string|null} [fileContents] The contents to search.
   * @returns {boolean} True if the version number is present.
   */
  _containsChangePattern(searchExpression, rawSearchExpression, version, fileContents = null) {
    if (fileContents === null) {
      fileContents = this.getFileContents();
    }
    if (containsPattern(searchExpression, fileContents)) {
      return true;
    }

    // The `search` pattern did not match, but the original supplied version
    // number (representing the same version component values) might match
    // instead. This is probably the case if environment variables are used.

    // check whether `search` isn't customized
    const searchPatternIsDefault = this.fileChange.search === DEFAULTS.search;

    if (searchPatternIsDefault && containsPattern(reCompile(reEscape(version.original)), fileContents)) {
      // The original version is present, and we're not looking for something
      // more specific -> this is accepted as a match
      return true;
    }

    // version not found
    if (this.fileChange.ignoreMissingVersion) {
      return false;
    }
    throw new VersionNotFoundError(
      `Did not find '${rawSearchExpression}' in file: '${this.fileChange.filename}'`,
    );
  }

  /**
   * Make the change to this file and write it, unless this is a dry run.
   *
   * @param {object} currentVersion The current version.
   * @param {object} newVersion The new version.
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  makeFileChange(currentVersion, newVersion, context, dryRun = false) {
    const fileContentAfter = this.getChangedContents(currentVersion, newVersion, context, null, dryRun);
    if (fileContentAfter !== null && !dryRun) {
      this.writeFileContents(fileContentAfter);
    }
  }

  /**
   * Return the contents of the file with the change made, without writing
   * anything, like `get_changed_contents`.
   *
   * @param {object} currentVersion The current version.
   * @param {object} newVersion The new version.
   * @param {object} context The context.
   * @param {string|null} [fileContents] The contents to change.
   * @param {boolean} [dryRun] Whether this is a report-only job.
   * @returns {string|null} The changed contents.
   */
  getChangedContents(currentVersion, newVersion, context, fileContents = null, dryRun = false) {
    logger.info("\n%sFile %s: replace `%s` with `%s`", [
      logger.indentStr,
      this.fileChange.filename,
      this.fileChange.search,
      this.fileChange.replace,
    ]);
    logger.indent();
    if (!fs.existsSync(this.fileChange.filename)) {
      if (this.fileChange.ignoreMissingFile) {
        logger.info("File not found, but ignoring");
        logger.dedent();
        return null;
      }
      logger.dedent();
      throw new PyFileNotFoundError(`File not found: '${this.fileChange.filename}'`);
    }
    contextSet(context, "current_version", this._getSerializedVersion("current_version", currentVersion, context));
    if (newVersion) {
      contextSet(context, "new_version", this._getSerializedVersion("new_version", newVersion, context));
    } else {
      logger.debug("No new version, using current version as new version");
      contextSet(context, "new_version", contextGet(context, "current_version"));
    }

    const [searchFor, rawSearchPattern] = this.fileChange.getSearchPattern(context);
    const replaceWith = formatReplace(this.versionConfig.replace, context);

    if (fileContents === null) {
      fileContents = this.getFileContents();
    }
    if (!this._containsChangePattern(searchFor, rawSearchPattern, currentVersion, fileContents)) {
      logger.dedent();
      return null;
    }

    const fileContentBefore = fileContents;

    let fileContentAfter = searchFor.sub(replaceWith, fileContentBefore);

    if (fileContentBefore === fileContentAfter && currentVersion.original) {
      const ogContext = contextDeepCopy(context);
      contextSet(ogContext, "current_version", currentVersion.original);
      const [searchForOg] = this.fileChange.getSearchPattern(ogContext);
      fileContentAfter = searchForOg.sub(replaceWith, fileContentBefore);
    }

    logChanges(this.fileChange.filename, fileContentBefore, fileContentAfter, dryRun);
    logger.dedent();
    return fileContentAfter;
  }

  /**
   * Get the serialized version.
   *
   * @param {string} contextKey The context key.
   * @param {object} version The version.
   * @param {object} context The context.
   * @returns {string} The serialized version.
   */
  _getSerializedVersion(contextKey, version, context) {
    logger.debug("Serializing the %s", [contextKey.split("_").join(" ")]);
    logger.indent();
    const serializedVersion = this.versionConfig.serialize(version, context);
    logger.dedent();
    return serializedVersion;
  }

  /**
   * The Python `repr` of the configured file.
   *
   * @returns {string} The representation.
   */
  repr() {
    return `<bumpversion.ConfiguredFile:${this.fileChange.filename}>`;
  }
}

/**
 * Resolve the files, like `resolve_file_config`.
 *
 * @param {FileChange[]} files The file configurations.
 * @param {VersionConfig} versionConfig The version configuration.
 * @param {string|null} [search] The search pattern override.
 * @param {string|null} [replace] The replace pattern override.
 * @returns {ConfiguredFile[]} The configured files.
 */
function resolveFileConfig(files, versionConfig, search = null, replace = null) {
  return files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig, search, replace));
}

/**
 * Modify the files, like `modify_files`.
 *
 * @param {ConfiguredFile[]} files The configured files.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {object} context The context.
 * @param {boolean} [dryRun] Whether this is a report-only job.
 */
function modifyFiles(files, currentVersion, newVersion, context, dryRun = false) {
  // Every change is made in memory first, so that no file is written unless all of them can be changed.
  // Several changes to the same file apply one after another, each to the contents left by the previous one.
  const pendingContents = {};
  const writers = {};
  for (const f of files) {
    const p = path.resolve(f.fileChange.filename);
    const changed = f.getChangedContents(
      currentVersion,
      newVersion,
      context,
      p in pendingContents ? pendingContents[p] : null,
      dryRun,
    );
    if (changed !== null) {
      pendingContents[p] = changed;
      writers[p] = f;
    }
  }

  if (dryRun) {
    return;
  }

  // If a write fails, put back what was already written, so the files stay consistent.
  const originals = [];
  try {
    for (const [p, f] of Object.entries(writers)) {
      originals.push([f, f.getFileContents()]);
      f.writeFileContents(pendingContents[p]);
    }
  } catch (e) {
    const { PyOSError } = require("./utils.js");
    const isOsError = (e instanceof Error && typeof e.code === "string") || e instanceof PyOSError;
    if (!isOsError) throw e;
    for (const [f, original] of [...originals].reverse()) {
      try {
        f.writeFileContents(original);
      } catch {
        logger.error("Could not restore '%s'; check its contents.", [f.fileChange.filename]);
      }
    }
    throw e;
  }
}

/**
 * A class to handle updating files.
 */
class DataFileUpdater {
  /**
   * @param {FileChange} fileChange The file configuration.
   * @param {Object<string, object>} versionPartConfigs The version part configs.
   */
  constructor(fileChange, versionPartConfigs) {
    this.fileChange = fileChange;
    this.versionConfig = new VersionConfig(
      this.fileChange.parse,
      this.fileChange.serialize,
      this.fileChange.search,
      this.fileChange.replace,
      versionPartConfigs,
    );
    this.path = fileChange.filename;
    this._newlines = null;
  }

  /**
   * Update the files, like `update_file`.
   *
   * @param {object} currentVersion The current version.
   * @param {object} newVersion The new version.
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  updateFile(currentVersion, newVersion, context, dryRun = false) {
    const { PyKeyError } = require("./utils.js");
    const newContext = contextDeepCopy(context);
    contextSet(newContext, "current_version", this.versionConfig.serialize(currentVersion, context));
    contextSet(newContext, "new_version", this.versionConfig.serialize(newVersion, context));
    const [searchFor, rawSearchPattern] = this.fileChange.getSearchPattern(newContext);
    const replaceWith = formatReplace(this.fileChange.replace, newContext);
    if (path.extname(this.path) === ".toml") {
      try {
        this._updateTomlFile(searchFor, rawSearchPattern, replaceWith, dryRun);
      } catch (e) {
        if (e instanceof PyKeyError) {
          if (this.fileChange.ignoreMissingFile || this.fileChange.ignoreMissingVersion) {
            // pass
          } else {
            throw e;
          }
        } else {
          throw e;
        }
      }
    }
  }

  /**
   * Update a TOML file, like `_update_toml_file`.
   *
   * @param {object} searchFor The compiled search pattern.
   * @param {string} rawSearchPattern The raw search pattern.
   * @param {string} replaceWith The replacement.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  _updateTomlFile(searchFor, rawSearchPattern, replaceWith, dryRun = false) {
    const toml = require("../toml/index.js");
    const contents = fs.readFileSync(this.path, "utf-8");
    const tomlData = toml.parse(contents);
    const valueBefore = getNestedValue(tomlData, this.fileChange.keyPath);

    if (!containsPattern(searchFor, valueBefore) && !this.fileChange.ignoreMissingVersion) {
      throw new Error(
        `Key '${this.fileChange.keyPath}' in ${this.path} does not contain the correct contents: ${rawSearchPattern}`,
      );
    }

    const newValue = searchFor.sub(replaceWith, valueBefore);
    logChanges(`${this.path}:${this.fileChange.keyPath}`, valueBefore, newValue, dryRun);

    if (dryRun) {
      return;
    }

    setNestedValue(tomlData, newValue, this.fileChange.keyPath);

    fs.writeFileSync(this.path, toml.dumps(tomlData), "utf-8");
  }
}

/**
 * Format the replace template with the context values.
 *
 * @param {string} template The template.
 * @param {object} context The context.
 * @returns {string} The formatted text.
 */
function formatReplace(template, context) {
  const { formatTemplate } = require("../py/format.js");
  return formatTemplate(template, context);
}

/**
 * Set a value in a plain object or chain map, like `dict.__setitem__`.
 *
 * @param {object} context The context.
 * @param {string} key The key.
 * @param {*} value The value.
 */
function contextSet(context, key, value) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    const map = context.maps[0];
    if (map !== undefined) {
      map[key] = value;
      return;
    }
    context.maps.unshift({ [key]: value });
    return;
  }
  context[key] = value;
}

/**
 * Get a value from a plain object or chain map, like `dict.get`.
 *
 * @param {object} context The context.
 * @param {string} key The key.
 * @param {*} [defaultValue] The default value.
 * @returns {*} The value.
 */
function contextGet(context, key, defaultValue = null) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    for (const map of context.maps) {
      if (key in map) return map[key];
    }
    return defaultValue;
  }
  return context[key] ?? defaultValue;
}

/**
 * Deep copy a plain object or chain map, like `copy.deepcopy`.
 *
 * @param {object} context The context.
 * @returns {object} The copy.
 */
function contextDeepCopy(context) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    const copy = new context.constructor([]);
    copy.maps = context.maps.map((map) => ({ ...map }));
    return copy;
  }
  return { ...context };
}

/**
 * Translate line endings like Python's universal newlines, recording the
 * newline styles in the order they are first seen.
 *
 * @param {string} text The decoded text.
 * @returns {{newlines: string[]|string|null, translated: string}} The styles and the text.
 */
function translateNewlines(text) {
  if (!text.includes("\r") && !text.includes("\n")) {
    return { newlines: null, translated: text };
  }
  const seen = [];
  let out = "";
  let i = 0;
  const n = text.length;
  while (i < n) {
    const c = text[i];
    if (c === "\r") {
      if (text[i + 1] === "\n") {
        if (!seen.includes("\r\n")) seen.push("\r\n");
        out += "\n";
        i += 2;
      } else {
        if (!seen.includes("\r")) seen.push("\r");
        out += "\n";
        i += 1;
      }
    } else if (c === "\n") {
      if (!seen.includes("\n")) seen.push("\n");
      out += "\n";
      i += 1;
    } else {
      out += c;
      i += 1;
    }
  }
  return { newlines: seen, translated: out };
}

/**
 * Write text translating newlines, like `open(..., newline=...)`.
 *
 * @param {string} filename The file name.
 * @param {string} contents The contents.
 * @param {string|null} newlines The newline style.
 */
function writeTextWithNewlines(filename, contents, newlines) {
  if (newlines === null || newlines === "\n") {
    fs.writeFileSync(filename, contents, "utf-8");
    return;
  }
  const translated = contents.split("\n").join(newlines);
  fs.writeFileSync(filename, translated, "utf-8");
}

module.exports = {
  ConfiguredFile,
  DataFileUpdater,
  FileChange,
  containsPattern,
  logChanges,
  modifyFiles,
  resolveFileConfig,
  translateNewlines,
  writeTextWithNewlines,
};
