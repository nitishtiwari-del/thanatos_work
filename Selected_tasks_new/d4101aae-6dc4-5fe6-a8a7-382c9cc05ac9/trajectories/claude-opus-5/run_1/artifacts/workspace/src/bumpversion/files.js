"use strict";

const fs = require("node:fs");
const path = require("node:path");
const re = require("../py/re");
const tomlkit = require("../tomlkit");
const { contextDiff } = require("../py/difflib");
const { splitlines } = require("../py/str");
const { pyFormat } = require("../py/format");
const { DEFAULTS } = require("./config");
const { FileChange } = require("./config/models");
const { VersionNotFoundError, FileNotFoundError } = require("./exceptions");
const { getIndentedLogger } = require("./ui");
const { getNestedValue, setNestedValue } = require("./utils");
const { VersionConfig } = require("./versioning/version_config");

const logger = getIndentedLogger("bumpversion.files");

/**
 * Does the search pattern match any part of the contents?
 *
 * @param {object} search The compiled search pattern.
 * @param {string} contents The contents to search.
 * @returns {boolean} `true` when the pattern matches.
 */
function containsPattern(search, contents) {
  if (!search || !contents) return false;
  for (const match of search.finditer(contents)) {
    const lineNo = BigInt(countOccurrences(contents.slice(0, match.start), "\n")) + 1n;
    logger.info("Found '%s' at line %s: %s", search.pattern, lineNo, match.string.slice(match.start, match.end));
    return true;
  }
  return false;
}

/** Count the occurrences of a substring. */
function countOccurrences(text, substring) {
  let count = 0;
  let index = text.indexOf(substring);
  while (index !== -1) {
    count += 1;
    index = text.indexOf(substring, index + substring.length);
  }
  return count;
}

/**
 * Log the changes that would be made to a file.
 *
 * @param {string} filePath The path of the file.
 * @param {string} fileContentBefore The contents before the change.
 * @param {string} fileContentAfter The contents after the change.
 * @param {boolean} [dryRun] `true` if this is a report-only job.
 */
function logChanges(filePath, fileContentBefore, fileContentAfter, dryRun = false) {
  if (fileContentBefore !== fileContentAfter) {
    logger.info("%s file %s:", dryRun ? "Would change" : "Changing", filePath);
    logger.indent();
    const indentStr = logger.indentStr;
    logger.info(
      contextDiff(splitlines(fileContentBefore), splitlines(fileContentAfter), {
        fromfile: `before ${filePath}`,
        tofile: `after ${filePath}`,
        lineterm: "",
      }).join(`\n${indentStr}`)
    );
    logger.dedent();
  } else {
    logger.info("%s file %s", dryRun ? "Would not change" : "Not changing", filePath);
  }
}

/** Read a file the way Python's text mode does, reporting the newline style. */
function readTextFile(filePath) {
  const raw = fs.readFileSync(filePath, "utf-8");
  let newlines = null;
  const found = new Set();
  for (let index = 0; index < raw.length; index++) {
    if (raw[index] === "\r") {
      if (raw[index + 1] === "\n") {
        found.add("\r\n");
        index += 1;
      } else {
        found.add("\r");
      }
    } else if (raw[index] === "\n") {
      found.add("\n");
    }
  }
  if (found.size === 1) newlines = Array.from(found)[0];
  else if (found.size > 1) newlines = Array.from(found)[0];
  const contents = raw.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
  return { contents, newlines };
}

/** A file to modify in a configured way. */
class ConfiguredFile {
  /**
   * @param {FileChange} fileChange The file change configuration.
   * @param {VersionConfig} versionConfig The version configuration.
   * @param {string|null} [search] A search pattern that overrides the configured one.
   * @param {string|null} [replace] A replacement that overrides the configured one.
   */
  constructor(fileChange, versionConfig, search = null, replace = null) {
    const replacements = [replace, fileChange.replace, versionConfig.replace];
    const replacement = replacements.find((item) => item !== null && item !== undefined) ?? "";
    this.file_change = new FileChange({
      parse: fileChange.parse || versionConfig.parseRegex.pattern,
      serialize: fileChange.serialize || versionConfig.serializeFormats,
      search: search || fileChange.search || versionConfig.search,
      replace: replacement,
      regex: fileChange.regex || false,
      ignore_missing_version: fileChange.ignore_missing_version || false,
      ignore_missing_file: fileChange.ignore_missing_file || false,
      filename: fileChange.filename,
      glob: fileChange.glob,
      key_path: fileChange.key_path,
      include_bumps: fileChange.include_bumps,
      exclude_bumps: fileChange.exclude_bumps,
    });
    this.version_config = new VersionConfig(
      this.file_change.parse,
      this.file_change.serialize.toArray(),
      this.file_change.search,
      this.file_change.replace,
      versionConfig.partConfigs
    );
    this._newlines = null;
  }

  /** @returns {string} The contents of the file. */
  getFileContents() {
    if (!fs.existsSync(this.file_change.filename)) {
      throw new FileNotFoundError(`File not found: '${this.file_change.filename}'`);
    }
    const { contents, newlines } = readTextFile(this.file_change.filename);
    this._newlines = newlines;
    return contents;
  }

  /**
   * Write the contents of the file.
   *
   * @param {string} contents The new contents.
   */
  writeFileContents(contents) {
    if (this._newlines === null) this.getFileContents();
    const newline = this._newlines === null ? "\n" : this._newlines;
    const output = newline === "\n" ? contents : contents.split("\n").join(newline);
    fs.writeFileSync(this.file_change.filename, output, "utf-8");
  }

  /** Does the file contain the change pattern? */
  containsChangePattern(searchExpression, rawSearchExpression, version, fileContents = null) {
    const contents = fileContents === null ? this.getFileContents() : fileContents;
    if (containsPattern(searchExpression, contents)) return true;
    const searchPatternIsDefault = this.file_change.search === DEFAULTS.search;
    if (searchPatternIsDefault && containsPattern(re.compile(re.escape(version.original)), contents)) {
      return true;
    }
    if (this.file_change.ignore_missing_version) return false;
    throw new VersionNotFoundError(
      `Did not find '${rawSearchExpression}' in file: '${this.file_change.filename}'`
    );
  }

  /**
   * Make the change to this file and write it, unless this is a dry run.
   *
   * @param {object} currentVersion The current version.
   * @param {object} newVersion The new version.
   * @param {object} context The rendering context.
   * @param {boolean} [dryRun] `true` for a dry run.
   */
  makeFileChange(currentVersion, newVersion, context, dryRun = false) {
    const fileContentAfter = this.getChangedContents(currentVersion, newVersion, context, null, dryRun);
    if (fileContentAfter !== null && !dryRun) this.writeFileContents(fileContentAfter);
  }

  /**
   * Return the contents of the file with the change made, without writing.
   *
   * @param {object} currentVersion The current version.
   * @param {object} newVersion The new version.
   * @param {object} context The rendering context.
   * @param {string|null} [fileContents] Contents to change instead of the file on disk.
   * @param {boolean} [dryRun] `true` for a dry run.
   * @returns {string|null} The changed contents, or `null`.
   */
  getChangedContents(currentVersion, newVersion, context, fileContents = null, dryRun = false) {
    logger.info(
      "\n%sFile %s: replace `%s` with `%s`",
      logger.indentStr,
      this.file_change.filename,
      this.file_change.search,
      this.file_change.replace
    );
    logger.indent();
    if (!fs.existsSync(this.file_change.filename)) {
      if (this.file_change.ignore_missing_file) {
        logger.info("File not found, but ignoring");
        logger.dedent();
        return null;
      }
      throw new FileNotFoundError(`File not found: '${this.file_change.filename}'`);
    }
    context.set("current_version", this.getSerializedVersion("current_version", currentVersion, context));
    if (newVersion) {
      context.set("new_version", this.getSerializedVersion("new_version", newVersion, context));
    } else {
      logger.debug("No new version, using current version as new version");
      context.set("new_version", context.get("current_version"));
    }
    const [searchFor, rawSearchPattern] = this.file_change.getSearchPattern(context);
    const replaceWith = pyFormat(this.version_config.replace, context);
    let contents = fileContents;
    if (contents === null) contents = this.getFileContents();
    if (!this.containsChangePattern(searchFor, rawSearchPattern, currentVersion, contents)) {
      logger.dedent();
      return null;
    }
    const fileContentBefore = contents;
    let fileContentAfter = searchFor.sub(replaceWith, fileContentBefore);
    if (fileContentBefore === fileContentAfter && currentVersion.original) {
      const ogContext = context.copy();
      ogContext.set("current_version", currentVersion.original);
      const [searchForOg] = this.file_change.getSearchPattern(ogContext);
      fileContentAfter = searchForOg.sub(replaceWith, fileContentBefore);
    }
    logChanges(this.file_change.filename, fileContentBefore, fileContentAfter, dryRun);
    logger.dedent();
    return fileContentAfter;
  }

  /** Serialize a version for the context. */
  getSerializedVersion(contextKey, version, context) {
    logger.debug("Serializing the %s", contextKey.replace(/_/g, " "));
    logger.indent();
    const serializedVersion = this.version_config.serialize(version, context);
    logger.dedent();
    return serializedVersion;
  }

  /** @returns {string} Python's `str()` of the configured file. */
  __str__() {
    return this.file_change.filename;
  }

  /** @returns {string} Python's `repr()` of the configured file. */
  __repr__() {
    return `<bumpversion.ConfiguredFile:${this.file_change.filename}>`;
  }
}

/**
 * Resolve the files to modify into configured files.
 *
 * @param {FileChange[]} files The file configurations.
 * @param {VersionConfig} versionConfig The version configuration.
 * @param {string|null} [search] An overriding search pattern.
 * @param {string|null} [replace] An overriding replacement.
 * @returns {ConfiguredFile[]} The configured files.
 */
function resolveFileConfig(files, versionConfig, search = null, replace = null) {
  return files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig, search, replace));
}

/**
 * Modify the files, searching and replacing values according to their configuration.
 *
 * @param {ConfiguredFile[]} files The configured files.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {object} context The rendering context.
 * @param {boolean} [dryRun] `true` for a dry run.
 */
function modifyFiles(files, currentVersion, newVersion, context, dryRun = false) {
  const pendingContents = new Map();
  const writers = new Map();
  for (const file of files) {
    const filePath = path.resolve(file.file_change.filename);
    const changed = file.getChangedContents(
      currentVersion,
      newVersion,
      context,
      pendingContents.has(filePath) ? pendingContents.get(filePath) : null,
      dryRun
    );
    if (changed !== null) {
      pendingContents.set(filePath, changed);
      writers.set(filePath, file);
    }
  }
  if (dryRun) return;
  const originals = [];
  try {
    for (const [filePath, file] of writers) {
      originals.push([file, file.getFileContents()]);
      file.writeFileContents(pendingContents.get(filePath));
    }
  } catch (error) {
    for (const [file, original] of originals.reverse()) {
      try {
        file.writeFileContents(original);
      } catch (restoreError) {
        logger.error("Could not restore '%s'; check its contents.", file.file_change.filename);
      }
    }
    throw error;
  }
}

/** A class to handle updating data files such as TOML. */
class DataFileUpdater {
  /**
   * @param {FileChange} fileChange The file change configuration.
   * @param {Map<string, object>} versionPartConfigs The version component configurations.
   */
  constructor(fileChange, versionPartConfigs) {
    this.file_change = fileChange;
    this.version_config = new VersionConfig(
      this.file_change.parse,
      this.file_change.serialize.toArray(),
      this.file_change.search,
      this.file_change.replace,
      versionPartConfigs
    );
    this.path = this.file_change.filename;
    this._newlines = null;
  }

  /**
   * Update the data file.
   *
   * @param {object} currentVersion The current version.
   * @param {object} newVersion The new version.
   * @param {object} context The rendering context.
   * @param {boolean} [dryRun] `true` for a dry run.
   */
  updateFile(currentVersion, newVersion, context, dryRun = false) {
    const newContext = context.copy();
    newContext.set("current_version", this.version_config.serialize(currentVersion, context));
    newContext.set("new_version", this.version_config.serialize(newVersion, context));
    const [searchFor, rawSearchPattern] = this.file_change.getSearchPattern(newContext);
    const replaceWith = pyFormat(this.file_change.replace, newContext);
    if (path.extname(this.path) === ".toml") {
      try {
        this.updateTomlFile(searchFor, rawSearchPattern, replaceWith, dryRun);
      } catch (error) {
        if (error.name === "KeyError") {
          if (this.file_change.ignore_missing_file || this.file_change.ignore_missing_version) return;
        }
        throw error;
      }
    }
  }

  /** Update a TOML file. */
  updateTomlFile(searchFor, rawSearchPattern, replaceWith, dryRun = false) {
    const tomlData = tomlkit.parse(fs.readFileSync(this.path, "utf-8"));
    const keyPath = this.file_change.key_path.split(".");
    const entry = tomlData.findEntry(keyPath);
    if (entry === null) {
      const error = new Error(`Key '${keyPath[keyPath.length - 1]}' not found`);
      error.name = "KeyError";
      throw error;
    }
    const valueBefore = entry.value.unwrap();
    if (!containsPattern(searchFor, valueBefore) && !this.file_change.ignore_missing_version) {
      const error = new Error(
        `Key '${this.file_change.key_path}' in ${this.path} does not contain the correct contents: ${rawSearchPattern}`
      );
      error.name = "ValueError";
      throw error;
    }
    const newValue = searchFor.sub(replaceWith, valueBefore);
    logChanges(`${this.path}:${this.file_change.key_path}`, valueBefore, newValue, dryRun);
    if (dryRun) return;
    tomlData.setPath(keyPath, newValue);
    fs.writeFileSync(this.path, tomlkit.dumps(tomlData), "utf-8");
  }
}

module.exports = {
  containsPattern,
  logChanges,
  ConfiguredFile,
  resolveFileConfig,
  modifyFiles,
  DataFileUpdater,
  readTextFile,
};
