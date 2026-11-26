"use strict";

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { shlexSplit } = require("../../py/shlex");
const { splitlines } = require("../../py/str");
const { pyFormat } = require("../../py/format");
const { DirtyWorkingDirectoryError, SignedTagsError } = require("../exceptions");
const { LatestTagInfo, isAllowedDirty } = require("./models");
const { getIndentedLogger } = require("../ui");
const { findRepoRoot, formatAndRaiseError, isSubpath, runCommand } = require("../utils");
const { PyPath } = require("../../py/path");

const logger = getIndentedLogger("bumpversion.scm.hg");

const TEST_AVAILABLE_COMMAND = ["hg", "root"];
const COMMIT_COMMAND = ["hg", "commit", "--logfile"];

/** Mercurial source control management. */
class Mercurial {
  /** @param {object} config The SCM configuration. */
  constructor(config) {
    this.config = config;
    this._latestTagInfo = null;
  }

  /** @returns {string} Python's `str()` of the tool. */
  __str__() {
    return "Mercurial";
  }

  /** @returns {string} Python's `repr()` of the tool. */
  __repr__() {
    return this.__str__();
  }

  /** @returns {boolean} Is Mercurial usable here? */
  isAvailable() {
    try {
      const result = runCommand(TEST_AVAILABLE_COMMAND);
      return result.returncode === 0;
    } catch (error) {
      return false;
    }
  }

  /** @returns {LatestTagInfo} Information about the latest tag. */
  latestTagInfo() {
    if (this._latestTagInfo !== null) return this._latestTagInfo;
    if (!this.isAvailable()) return new LatestTagInfo();
    this._latestTagInfo = new LatestTagInfo(commitInfo(this.config));
    return this._latestTagInfo;
  }

  /** @returns {string[]} All tags in the repository. */
  getAllTags() {
    try {
      const result = runCommand(["hg", "tags", "-T", "json"]);
      const tags = result.stdout ? JSON.parse(result.stdout) : [];
      return tags.map((entry) => entry.tag);
    } catch (error) {
      formatAndRaiseError(error);
      return [];
    }
  }

  /**
   * Add a path to the repository.
   *
   * @param {string} candidate The path to add.
   */
  addPath(candidate) {
    const repositoryRoot = this.latestTagInfo().repository_root;
    if (!(repositoryRoot && isSubpath(repositoryRoot, candidate))) return;
    const tempPath = path.relative(process.cwd(), candidate);
    try {
      runCommand(["hg", "add", String(tempPath)]);
    } catch (error) {
      formatAndRaiseError(error);
    }
  }

  /**
   * Commit and tag files using the configuration.
   *
   * @param {string[]} files The files to commit.
   * @param {object} context The rendering context.
   * @param {boolean} [dryRun] `true` for a dry run.
   */
  commitAndTag(files, context, dryRun = false) {
    if (dryRun) return;
    if (this.config.commit) {
      for (const file of files) this.addPath(file);
      this.commit(context);
    }
    if (this.config.tag) {
      const tagName = pyFormat(this.config.tag_name, context);
      const tagMessage = pyFormat(this.config.tag_message, context);
      tag(tagName, this.config.sign_tags, tagMessage);
    }
  }

  /**
   * Commit the changes.
   *
   * @param {object} context The rendering context.
   */
  commit(context) {
    const extraArgs = this.config.commit_args ? shlexSplit(this.config.commit_args) : [];
    const currentVersion = context.get ? context.get("current_version") || "" : "";
    const newVersion = context.get ? context.get("new_version") || "" : "";
    const commitMessage = pyFormat(this.config.message, context);
    const tempFile = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "bumpversion-")), "commit-message");
    fs.writeFileSync(tempFile, Buffer.from(commitMessage, "utf-8"));
    const env = { ...process.env };
    env.BUMPVERSION_CURRENT_VERSION = currentVersion;
    env.BUMPVERSION_NEW_VERSION = newVersion;
    try {
      runCommand([...COMMIT_COMMAND, tempFile, ...extraArgs], env);
    } catch (error) {
      formatAndRaiseError(error);
    } finally {
      fs.unlinkSync(tempFile);
    }
  }

  /** Assert that the working directory is clean. */
  assertNondirty() {
    assertNondirty(this.config.allow_dirty_files);
  }

  /**
   * Create a tag of the new version.
   *
   * @param {string} name The tag name.
   * @param {boolean} [sign] Sign the tag.
   * @param {string|null} [message] An optional tag message.
   */
  static tag(name, sign = false, message = null) {
    tag(name, sign, message);
  }
}

/**
 * Get the commit information of the repository.
 *
 * @param {object} config The SCM configuration.
 * @returns {object} The commit information.
 */
function commitInfo(config) {
  const tagPattern = config.tag_name.split("{new_version}").join(".*");
  const info = {
    dirty: null,
    commit_sha: null,
    short_commit_sha: null,
    distance_to_latest_tag: 0n,
    current_version: null,
    current_tag: null,
    branch_name: null,
    short_branch_name: null,
    repository_root: null,
  };
  const result = runCommand(["hg", "log", "-r", `last(tag('re:${tagPattern}') - tip)`, "-T", "json"]);
  const outputInfo = parseCommitLog(result.stdout, config);
  Object.assign(info, outputInfo);
  if (!Object.keys(outputInfo).length) logger.debug("No tags found");
  const root = findRepoRoot(process.cwd());
  info.repository_root = root === null ? null : new PyPath(root);
  info.dirty = runCommand(["hg", "status", "-mard"]).stdout.length !== 0;
  return info;
}

/**
 * Parse the commit log of the repository.
 *
 * @param {string} logString The JSON log output.
 * @param {object} config The SCM configuration.
 * @returns {object} The parsed information.
 */
function parseCommitLog(logString, config) {
  const outputInfo = logString ? JSON.parse(logString) : [];
  if (!outputInfo || !outputInfo.length) return {};
  const firstRev = outputInfo[0];
  const branchName = firstRev.branch;
  const shortBranchName = branchName.replace(/[^a-zA-Z0-9]*/g, "").toLowerCase().slice(0, 20);
  return {
    current_version: config.getVersionFromTag(firstRev.tags[0]),
    current_tag: firstRev.tags[0],
    commit_sha: firstRev.node,
    short_commit_sha: firstRev.node.slice(0, 7),
    distance_to_latest_tag: 0n,
    branch_name: branchName,
    short_branch_name: shortBranchName,
  };
}

/**
 * Create a tag of the new version.
 *
 * @param {string} name The tag name.
 * @param {boolean} [sign] Sign the tag.
 * @param {string|null} [message] An optional tag message.
 */
function tag(name, sign = false, message = null) {
  const command = ["hg", "tag", name];
  if (sign) throw new SignedTagsError("Mercurial does not support signed tags.");
  if (message) command.push("--message", message);
  runCommand(command);
}

/**
 * Assert that the working directory is clean.
 *
 * @param {string[]} [allowDirtyFiles] Patterns of files allowed to be dirty.
 */
function assertNondirty(allowDirtyFiles = []) {
  const patterns = allowDirtyFiles || [];
  const lines = splitlines(runCommand(["hg", "status", "-mard"]).stdout)
    .filter((line) => !line.trim().startsWith("??") && !isAllowedDirty(line.slice(2).trim(), patterns))
    .map((line) => line.trim());
  if (lines.length) {
    throw new DirtyWorkingDirectoryError(`Mercurial working directory is not clean:\n${lines.join("\n")}`);
  }
}

module.exports = { Mercurial, commitInfo, parseCommitLog, tag, assertNondirty };
