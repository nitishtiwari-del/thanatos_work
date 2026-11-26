/**
 * Git source control management implementation, mirroring
 * `bumpversion/scm/git.py`.
 */

const os = require("node:os");
const fs = require("node:fs");
const path = require("node:path");
const { compile: reCompile } = require("../../py/regex.js");
const { DirtyWorkingDirectoryError } = require("../exceptions.js");
const { LatestTagInfo, SCMConfig, isAllowedDirty } = require("./models.js");
const { getIndentedLogger } = require("../ui.js");
const utils = require("../utils.js");
const { findRepoRoot, formatAndRaiseError, isSubpath, runCommand, pySplitlines, CalledProcessError } = utils;

const logger = getIndentedLogger("bumpversion.scm.git");

/** The command that tests whether git is usable. */
const TEST_AVAILABLE_COMMAND = ["git", "rev-parse", "--git-dir"];
/** The commit command. */
const COMMIT_COMMAND = ["git", "commit", "-F"];
/** The tag listing command. */
const ALL_TAGS_COMMAND = ["git", "tag", "--list"];

/**
 * Git implementation.
 */
class Git {
  /**
   * @param {SCMConfig} config The SCM configuration.
   */
  constructor(config) {
    this.config = config;
    this._latestTagInfo = null;
  }

  /**
   * A string representation of the object.
   *
   * @returns {string} The name.
   */
  toString() {
    return "Git";
  }

  /**
   * The Python `repr` of the object.
   *
   * @returns {string} The representation.
   */
  pyRepr() {
    return this.toString();
  }

  /**
   * Is the VCS implementation usable?
   *
   * @returns {boolean} Whether git is usable.
   */
  isAvailable() {
    try {
      const result = refs.runCommand(TEST_AVAILABLE_COMMAND);
      return result.returncode === 0;
    } catch (e) {
      return false;
    }
  }

  /**
   * Return information about the latest tag.
   *
   * @returns {LatestTagInfo} The information.
   */
  latestTagInfo() {
    if (this._latestTagInfo !== null) {
      return this._latestTagInfo;
    }
    if (!this.isAvailable()) {
      return new LatestTagInfo();
    }

    const info = {
      ...commitInfo(this.config),
      ...revisionInfo(),
    };
    this._latestTagInfo = new LatestTagInfo(info);
    return this._latestTagInfo;
  }

  /**
   * Add a path to the VCS.
   *
   * @param {string} filePath The path.
   */
  addPath(filePath) {
    const repositoryRoot = this.latestTagInfo().repositoryRoot;
    if (!(repositoryRoot && refs.isSubpath(repositoryRoot, filePath))) {
      return;
    }
    const cwd = process.cwd();
    const tempPath = path.relative(cwd, filePath);
    try {
      refs.runCommand(["git", "add", "--update", tempPath]);
    } catch (e) {
      if (e instanceof CalledProcessError) {
        formatAndRaiseError(e);
      } else {
        throw e;
      }
    }
  }

  /**
   * Return all tags in git.
   *
   * @returns {string[]} The tags.
   */
  getAllTags() {
    try {
      const result = refs.runCommand(ALL_TAGS_COMMAND);
      return pySplitlines(result.stdout);
    } catch (e) {
      return [];
    }
  }

  /**
   * Commit and tag files to the repository using the configuration.
   *
   * @param {string[]} files The files.
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  commitAndTag(files, context, dryRun = false) {
    if (dryRun) return;

    if (this.config.commit) {
      for (const p of files) {
        this.addPath(p);
      }
      this.commit(context);
    }

    if (this.config.tag) {
      const { formatTemplate } = require("../../py/format.js");
      const tagName = formatTemplate(this.config.tagName, context);
      const tagMessage = formatTemplate(this.config.tagMessage ?? "", context);
      refs.tag(tagName, this.config.signTags, tagMessage);
      if (this.config.pushTag) {
        refs.pushRemote("origin", tagName);
      }
      for (const mTagName of this.config.moveableTags) {
        refs.moveableTag(formatTemplate(mTagName, context));
      }
    }
  }

  /**
   * Asserts that the repository is not dirty.
   */
  assertNondirty() {
    refs.assertNondirty(this.config.allowDirtyFiles);
  }

  /**
   * Commit the changes.
   *
   * @param {object} context The context.
   */
  commit(context) {
    const extraArgs = this.config.commitArgs ? shlexSplit(this.config.commitArgs) : [];

    const currentVersion = contextValue(context, "current_version", "");
    const newVersion = contextValue(context, "new_version", "");
    const { formatTemplate } = require("../../py/format.js");
    const commitMessage = formatTemplate(this.config.message, context);

    if (!currentVersion) {
      logger.warning("No current version given, using an empty string.");
    }
    if (!newVersion) {
      logger.warning("No new version given, using an empty string.");
    }

    // `NamedTemporaryFile` names the file `tmp` plus eight random characters.
    const fPath = path.join(os.tmpdir(), `tmp${randomName(8)}`);
    fs.writeFileSync(fPath, Buffer.from(commitMessage, "utf-8"));

    const env = { ...process.env };
    env.BUMPVERSION_CURRENT_VERSION = currentVersion;
    env.BUMPVERSION_NEW_VERSION = newVersion;

    try {
      const cmd = [...COMMIT_COMMAND, fPath, ...extraArgs];
      refs.runCommand(cmd, env);
    } catch (e) {
      if (e instanceof CalledProcessError || e instanceof TypeError) {
        formatAndRaiseError(e);
      } else {
        throw e;
      }
    } finally {
      fs.unlinkSync(fPath);
    }
  }
}

/**
 * Get a value from a plain object or chain map.
 *
 * @param {object} context The context.
 * @param {string} key The key.
 * @param {string} defaultValue The default value.
 * @returns {string} The value.
 */
/**
 * Generate a random lowercase alphanumeric name, like `tempfile`'s names.
 *
 * @param {number} length The length.
 * @returns {string} The name.
 */
function randomName(length) {
  const chars = "abcdefghijklmnopqrstuvwxyz0123456789_";
  let out = "";
  for (let i = 0; i < length; i += 1) {
    out += chars[Math.floor(Math.random() * chars.length)];
  }
  return out;
}

function contextValue(context, key, defaultValue) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    for (const map of context.maps) {
      if (key in map) return map[key];
    }
    return defaultValue;
  }
  return context[key] ?? defaultValue;
}

/**
 * Split a string into shell arguments, like Python's `shlex.split`.
 *
 * @param {string} s The string.
 * @returns {string[]} The arguments.
 */
function shlexSplit(s) {
  const out = [];
  let token = "";
  let quote = null;
  let escaped = false;
  for (let i = 0; i < s.length; i += 1) {
    const ch = s[i];
    if (escaped) {
      token += ch;
      escaped = false;
    } else if (ch === "\\") {
      if (quote === "'") {
        token += ch;
      } else {
        escaped = true;
      }
    } else if (quote !== null && ch === quote) {
      quote = null;
    } else if (quote === null && (ch === "'" || ch === '"')) {
      quote = ch;
    } else if (quote === null && /\s/.test(ch)) {
      if (token !== "") {
        out.push(token);
        token = "";
      }
    } else {
      token += ch;
    }
  }
  if (token !== "") out.push(token);
  return out;
}

/**
 * Update the git index.
 */
function updateIndex() {
  try {
    refs.runCommand(["git", "update-index", "--refresh", "-q"]);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      logger.debug("Error when running git update-index: %s", [e.stderr]);
    } else {
      throw e;
    }
  }
}

/**
 * Get the commit info for the repo, like `commit_info`.
 *
 * @param {SCMConfig} config The source control configuration.
 * @returns {object} The commit information.
 */
function commitInfo(config) {
  const tagPattern = config.tagName.split("{new_version}").join("*");
  const info = {
    dirty: null,
    commit_sha: null,
    short_commit_sha: null,
    distance_to_latest_tag: 0,
    current_version: null,
    current_tag: null,
  };
  let result;
  try {
    const gitCmd = [
      "git",
      "describe",
      "--dirty",
      "--tags",
      "--long",
      "--abbrev=40",
      `--match=${tagPattern}`,
    ];
    result = refs.runCommand(gitCmd);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      if (e.stderr && e.stderr.includes("fatal: no names found, cannot describe anything.")) {
        logger.debug("No tags found, returning default values.");
      } else {
        logger.debug("Error when running git describe: %s", [e.stderr]);
      }
      return info;
    }
    throw e;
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
  info.distance_to_latest_tag = parseInt(describeOut.pop(), 10);
  info.current_tag = describeOut.join("-");
  const version = config.getVersionFromTag(describeOut.join("-"));
  info.current_version = version || describeOut.join("-").replace(/^v/, "");

  return info;
}

/**
 * Returns a dictionary containing revision information, like `revision_info`.
 *
 * @returns {object} The revision information.
 */
function revisionInfo() {
  const info = {
    branch_name: null,
    short_branch_name: null,
    repository_root: null,
  };
  const currentBranchCommand = ["git", "symbolic-ref", "--short", "HEAD"];

  const repositoryRoot = findRepoRoot(process.cwd());
  if (repositoryRoot === null) {
    logger.debug("Error when determining the repository root: not in a repository");
    return info;
  }

  info.repository_root = repositoryRoot;

  let branchNameResult;
  try {
    branchNameResult = refs.runCommand(currentBranchCommand);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      // A detached HEAD (e.g. a CI checkout) has no branch, but files still need staging
      logger.debug("Error when determining the current branch: %s", [e.stderr]);
      info.branch_name = "";
      info.short_branch_name = "";
      return info;
    }
    throw e;
  }

  const branchName = branchNameResult.stdout.replace(/\s+$/, "");
  const shortBranchName = branchName.replace(/([^a-zA-Z0-9]*)/g, "").toLowerCase().slice(0, 20);
  info.branch_name = branchName;
  info.short_branch_name = shortBranchName;

  return info;
}

/**
 * Create a tag of the new_version in git, like `tag`.
 *
 * @param {string} name The name of the tag.
 * @param {boolean} [sign] True to sign the tag.
 * @param {string|null} [message] An optional message to annotate the tag.
 */
function tag(name, sign = false, message = null) {
  const command = ["git", "tag", name];
  if (sign) {
    command.push("--sign");
  }
  if (message) {
    command.push("--message", message);
  }
  try {
    refs.runCommand(command);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      formatAndRaiseError(e);
    } else {
      throw e;
    }
  }
}

/**
 * Create a moveable lightweight tag, like `moveable_tag`.
 *
 * @param {string} name The name of the moveable tag.
 */
function moveableTag(name) {
  try {
    refs.runCommand(["git", "tag", "-f", name]);
    if (!refs.hasRemote("origin")) {
      return;
    }
    refs.deleteRemoteTag("origin", name);
    refs.pushRemote("origin", name);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      formatAndRaiseError(e);
    } else {
      throw e;
    }
  }
}

/**
 * Assert that the working directory is not dirty, like `assert_nondirty`.
 *
 * @param {string[]|null} [allowDirtyFiles] The files that may be dirty.
 */
function assertNondirty(allowDirtyFiles = null) {
  const patterns = allowDirtyFiles || [];
  const status = refs.runCommand(["git", "status", "--porcelain"]).stdout;
  const lines = pySplitlines(status)
    .filter((line) => !line.trim().startsWith("??"))
    .filter(
      (line) => !line
        .slice(3)
        .split(" -> ")
        .every((p) => isAllowedDirty(p.trim().replace(/^"|"$/g, ""), patterns)),
    )
    .map((line) => line.trim());
  const joinedLines = lines.join("\n");
  if (joinedLines) {
    throw new DirtyWorkingDirectoryError(`Git working directory is not clean:\n\n${joinedLines}`);
  }
}

/**
 * Push the `refName` to the `remoteName` repository, like `push_remote`.
 *
 * @param {string} remoteName The remote name.
 * @param {string} refName The ref name.
 * @param {boolean} [force] Whether to force the push.
 */
function pushRemote(remoteName, refName, force = false) {
  try {
    if (!refs.hasRemote(remoteName)) {
      return;
    }
    const command = ["git", "push", remoteName, refName];
    if (force) {
      command.push("--force");
    }
    refs.runCommand(command);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      formatAndRaiseError(e);
    } else {
      throw e;
    }
  }
}

/**
 * Delete `refName` from `remoteName`, like `delete_remote_tag`.
 *
 * @param {string} remoteName The remote name.
 * @param {string} refName The ref name.
 */
function deleteRemoteTag(remoteName, refName) {
  try {
    refs.runCommand(["git", "push", "--delete", remoteName, refName]);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      if (refs.isMissingRemoteTagError(e)) {
        logger.debug("Remote tag '%s' does not exist in '%s', continuing.", [refName, remoteName]);
        return;
      }
      formatAndRaiseError(e);
    } else {
      throw e;
    }
  }
}

/**
 * Return True if `remoteName` exists in the repository remotes, like `has_remote`.
 *
 * @param {string} remoteName The remote name.
 * @returns {boolean} Whether it exists.
 */
function hasRemote(remoteName) {
  let result;
  try {
    result = refs.runCommand(["git", "remote"]);
  } catch (e) {
    if (e instanceof CalledProcessError) {
      formatAndRaiseError(e);
    } else {
      throw e;
    }
    return false;
  }
  if (!pySplitlines(result.stdout).includes(remoteName)) {
    logger.warning("Remote '%s' not found, skipping push.", [remoteName]);
    return false;
  }
  return true;
}

/**
 * Return True if the error indicates the remote tag does not exist.
 *
 * @param {CalledProcessError} error The error.
 * @returns {boolean} Whether the tag is missing.
 */
function isMissingRemoteTagError(error) {
  const stderr = (error.stderr || "").toLowerCase();
  return stderr.includes("remote ref does not exist");
}

/**
 * The module's patchable references, like the module namespace `unittest.mock.patch`
 * replaces. Internal cross-calls go through this object.
 */
const refs = { commitInfo, revisionInfo, tag, moveableTag, assertNondirty, pushRemote, hasRemote, deleteRemoteTag, isMissingRemoteTagError, runCommand, isSubpath };

module.exports = {
  refs,
  Git,
  assertNondirty,
  commitInfo,
  deleteRemoteTag,
  hasRemote,
  moveableTag,
  pushRemote,
  revisionInfo,
  shlexSplit,
  tag,
  updateIndex,
};
