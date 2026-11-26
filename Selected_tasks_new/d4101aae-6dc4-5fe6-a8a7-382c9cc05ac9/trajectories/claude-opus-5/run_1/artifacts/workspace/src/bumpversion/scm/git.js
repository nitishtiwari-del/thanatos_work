"use strict";

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const re = require("../../py/re");
const { shlexSplit } = require("../../py/shlex");
const { splitlines } = require("../../py/str");
const { pyFormat } = require("../../py/format");
const { DirtyWorkingDirectoryError } = require("../exceptions");
const { LatestTagInfo, isAllowedDirty } = require("./models");
const { getIndentedLogger } = require("../ui");
const { findRepoRoot, formatAndRaiseError, isSubpath, runCommand, CalledProcessError } = require("../utils");
const { PyPath } = require("../../py/path");

const logger = getIndentedLogger("bumpversion.scm.git");

const TEST_AVAILABLE_COMMAND = ["git", "rev-parse", "--git-dir"];
const COMMIT_COMMAND = ["git", "commit", "-F"];
const ALL_TAGS_COMMAND = ["git", "tag", "--list"];

/** Git source control management implementation. */
class Git {
  /** @param {object} config The SCM configuration. */
  constructor(config) {
    this.config = config;
    this._latestTagInfo = null;
  }

  /** @returns {string} Python's `str()` of the tool. */
  __str__() {
    return "Git";
  }

  /** @returns {string} Python's `repr()` of the tool. */
  __repr__() {
    return this.__str__();
  }

  /** @returns {boolean} Is git usable here? */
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
    updateIndex();
    const info = { ...commitInfo(this.config), ...revisionInfo() };
    this._latestTagInfo = new LatestTagInfo(info);
    return this._latestTagInfo;
  }

  /**
   * Add a path to the git index.
   *
   * @param {string} candidate The path to add.
   */
  addPath(candidate) {
    const repositoryRoot = this.latestTagInfo().repository_root;
    if (!(repositoryRoot && isSubpath(repositoryRoot, candidate))) return;
    const tempPath = path.relative(process.cwd(), candidate);
    try {
      runCommand(["git", "add", "--update", String(tempPath)]);
    } catch (error) {
      if (error instanceof CalledProcessError) formatAndRaiseError(error);
      else throw error;
    }
  }

  /** @returns {string[]} All tags in git. */
  getAllTags() {
    try {
      const result = runCommand(ALL_TAGS_COMMAND);
      return splitlines(result.stdout);
    } catch (error) {
      return [];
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
      if (this.config.push_tag) pushRemote("origin", tagName);
      for (const moveableTagName of this.config.moveable_tags) {
        moveableTag(pyFormat(moveableTagName, context));
      }
    }
  }

  /** Assert that the repository is not dirty. */
  assertNondirty() {
    assertNondirty(this.config.allow_dirty_files);
  }

  /**
   * Commit the changes.
   *
   * @param {object} context The rendering context.
   */
  commit(context) {
    const extraArgs = this.config.commit_args ? shlexSplit(this.config.commit_args) : [];
    const currentVersion = context.get ? context.get("current_version") || "" : context.current_version || "";
    const newVersion = context.get ? context.get("new_version") || "" : context.new_version || "";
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
}

/** Update the git index. */
function updateIndex() {
  try {
    runCommand(["git", "update-index", "--refresh", "-q"]);
  } catch (error) {
    logger.debug("Error when running git update-index: %s", error.stderr);
  }
}

/**
 * Get the commit information of the repository.
 *
 * @param {object} config The SCM configuration.
 * @returns {object} The commit information.
 */
function commitInfo(config) {
  const tagPattern = config.tag_name.split("{new_version}").join("*");
  const info = {
    dirty: null,
    commit_sha: null,
    short_commit_sha: null,
    distance_to_latest_tag: 0n,
    current_version: null,
    current_tag: null,
  };
  let result;
  try {
    const gitCmd = ["git", "describe", "--dirty", "--tags", "--long", "--abbrev=40", `--match=${tagPattern}`];
    result = runCommand(gitCmd);
  } catch (error) {
    if (error.stderr && error.stderr.includes("fatal: no names found, cannot describe anything.")) {
      logger.debug("No tags found, returning default values.");
    } else {
      logger.debug("Error when running git describe: %s", error.stderr);
    }
    return info;
  }
  const describeOut = result.stdout.trim().split("-");
  if (describeOut[describeOut.length - 1].trim() === "dirty") {
    info.dirty = true;
    describeOut.pop();
  } else {
    info.dirty = false;
  }
  info.commit_sha = describeOut.pop().replace(/^g+/, "");
  info.short_commit_sha = info.commit_sha.slice(0, 7);
  info.distance_to_latest_tag = BigInt(describeOut.pop());
  info.current_tag = describeOut.join("-");
  const version = config.getVersionFromTag(describeOut.join("-"));
  info.current_version = version || describeOut.join("-").replace(/^v+/, "");
  return info;
}

/**
 * Get the branch and repository information.
 *
 * @returns {object} The revision information.
 */
function revisionInfo() {
  const info = { branch_name: null, short_branch_name: null, repository_root: null };
  const currentBranchCommand = ["git", "symbolic-ref", "--short", "HEAD"];
  const repositoryRoot = findRepoRoot(process.cwd());
  if (repositoryRoot === null) {
    logger.debug("Error when determining the repository root: not in a repository");
    return info;
  }
  info.repository_root = new PyPath(repositoryRoot);
  let branchNameResult;
  try {
    branchNameResult = runCommand(currentBranchCommand);
  } catch (error) {
    logger.debug("Error when determining the current branch: %s", error.stderr);
    info.branch_name = "";
    info.short_branch_name = "";
    return info;
  }
  const branchName = branchNameResult.stdout.trim();
  const shortBranchName = branchName.replace(/[^a-zA-Z0-9]*/g, "").toLowerCase().slice(0, 20);
  info.branch_name = branchName;
  info.short_branch_name = shortBranchName;
  return info;
}

/**
 * Create a tag of the new version in git.
 *
 * @param {string} name The tag name.
 * @param {boolean} [sign] Sign the tag.
 * @param {string|null} [message] An optional tag message.
 */
function tag(name, sign = false, message = null) {
  const command = ["git", "tag", name];
  if (sign) command.push("--sign");
  if (message) command.push("--message", message);
  try {
    runCommand(command);
  } catch (error) {
    formatAndRaiseError(error);
  }
}

/**
 * Create a lightweight tag that overwrites previous tags with the same name.
 *
 * @param {string} name The tag name.
 */
function moveableTag(name) {
  try {
    runCommand(["git", "tag", "-f", name]);
    if (!hasRemote("origin")) return;
    deleteRemoteTag("origin", name);
    pushRemote("origin", name);
  } catch (error) {
    formatAndRaiseError(error);
  }
}

/**
 * Assert that the working directory is not dirty.
 *
 * @param {string[]} [allowDirtyFiles] Patterns of files allowed to be dirty.
 */
function assertNondirty(allowDirtyFiles = []) {
  const patterns = allowDirtyFiles || [];
  const lines = splitlines(runCommand(["git", "status", "--porcelain"]).stdout).filter((line) => {
    const stripped = line.trim();
    if (stripped.startsWith("??")) return false;
    const paths = line.slice(3).split(" -> ");
    return !paths.every((item) => isAllowedDirty(stripTrailingQuotes(item.trim()), patterns));
  });
  const joinedLines = lines.map((line) => line.trim()).join("\n");
  if (joinedLines) {
    throw new DirtyWorkingDirectoryError(`Git working directory is not clean:\n\n${joinedLines}`);
  }
}

/** Strip surrounding double quotes, like Python's `str.strip('"')`. */
function stripTrailingQuotes(value) {
  return value.replace(/^"+/, "").replace(/"+$/, "");
}

/**
 * Push a ref to a remote repository.
 *
 * @param {string} remoteName The remote name.
 * @param {string} refName The ref to push.
 * @param {boolean} [force] Force the push.
 */
function pushRemote(remoteName, refName, force = false) {
  try {
    if (!hasRemote(remoteName)) return;
    const command = ["git", "push", remoteName, refName];
    if (force) command.push("--force");
    runCommand(command);
  } catch (error) {
    formatAndRaiseError(error);
  }
}

/**
 * Delete a ref from a remote repository, ignoring missing remote tags.
 *
 * @param {string} remoteName The remote name.
 * @param {string} refName The ref to delete.
 */
function deleteRemoteTag(remoteName, refName) {
  try {
    runCommand(["git", "push", "--delete", remoteName, refName]);
  } catch (error) {
    if (isMissingRemoteTagError(error)) {
      logger.debug("Remote tag '%s' does not exist in '%s', continuing.", refName, remoteName);
      return;
    }
    formatAndRaiseError(error);
  }
}

/**
 * Does the remote exist?
 *
 * @param {string} remoteName The remote name.
 * @returns {boolean} `true` when the remote exists.
 */
function hasRemote(remoteName) {
  let result;
  try {
    result = runCommand(["git", "remote"]);
  } catch (error) {
    formatAndRaiseError(error);
  }
  if (!result.stdout.includes(remoteName)) {
    logger.warning("Remote '%s' not found, skipping push.", remoteName);
    return false;
  }
  return true;
}

/** Does the error indicate that the remote tag does not exist? */
function isMissingRemoteTagError(error) {
  const stderr = (error.stderr || "").toLowerCase();
  return stderr.includes("remote ref does not exist");
}

module.exports = {
  Git,
  updateIndex,
  commitInfo,
  revisionInfo,
  tag,
  moveableTag,
  assertNondirty,
  pushRemote,
  deleteRemoteTag,
  hasRemote,
};
