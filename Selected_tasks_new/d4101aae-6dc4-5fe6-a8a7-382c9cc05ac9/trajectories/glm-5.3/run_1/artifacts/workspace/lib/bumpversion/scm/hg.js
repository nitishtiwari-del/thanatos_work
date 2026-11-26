/**
 * Mercurial source control management implementation, mirroring
 * `bumpversion/scm/hg.py`.
 */

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { DirtyWorkingDirectoryError, SignedTagsError } = require("../exceptions.js");
const { LatestTagInfo, SCMConfig, isAllowedDirty } = require("./models.js");
const { getIndentedLogger } = require("../ui.js");
const { findRepoRoot, formatAndRaiseError, isSubpath, runCommand, CalledProcessError } = require("../utils.js");
const { shlexSplit } = require("./git.js");

const logger = getIndentedLogger("bumpversion.scm.hg");

/** The command that tests whether Mercurial is usable. */
const TEST_AVAILABLE_COMMAND = ["hg", "root"];
/** The commit command. */
const COMMIT_COMMAND = ["hg", "commit", "--logfile"];

/**
 * Mercurial source control management.
 */
class Mercurial {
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
    return "Mercurial";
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
   * @returns {boolean} Whether Mercurial is usable.
   */
  isAvailable() {
    try {
      const result = runCommand(TEST_AVAILABLE_COMMAND);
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
    const info = commitInfo(this.config);
    this._latestTagInfo = new LatestTagInfo(info);
    return this._latestTagInfo;
  }

  /**
   * Return all tags in a mercurial repository.
   *
   * @returns {string[]} The tags.
   */
  getAllTags() {
    try {
      const result = runCommand(["hg", "tags", "-T", "json"]);
      const tags = result.stdout ? JSON.parse(result.stdout) : [];
      return tags.map((t) => t.tag);
    } catch (e) {
      formatAndRaiseError(e);
      return [];
    }
  }

  /**
   * Add a path to the Source Control Management repository.
   *
   * @param {string} filePath The path.
   */
  addPath(filePath) {
    const repositoryRoot = this.latestTagInfo().repositoryRoot;
    if (!(repositoryRoot && isSubpath(repositoryRoot, filePath))) {
      return;
    }
    const cwd = process.cwd();
    const tempPath = path.relative(cwd, filePath);
    try {
      runCommand(["hg", "add", tempPath]);
    } catch (e) {
      if (e instanceof CalledProcessError) {
        formatAndRaiseError(e);
      } else {
        throw e;
      }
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
      tag(tagName, this.config.signTags, tagMessage);
    }
  }

  /**
   * Asserts that the repository is not dirty.
   */
  assertNondirty() {
    assertNondirty(this.config.allowDirtyFiles);
  }

  /**
   * Commit the changes.
   *
   * @param {object} context The context.
   */
  commit(context) {
    const extraArgs = this.config.commitArgs ? shlexSplit(this.config.commitArgs) : [];

    const currentVersion = contextGet(context, "current_version", "");
    const newVersion = contextGet(context, "new_version", "");
    const { formatTemplate } = require("../../py/format.js");
    const commitMessage = formatTemplate(this.config.message, context);

    if (!currentVersion) {
      logger.warning("No current version given, using an empty string.");
    }
    if (!newVersion) {
      logger.warning("No new version given, using an empty string.");
    }

    const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "bumpversion-"));
    const fPath = path.join(tmpDir, "COMMIT_EDITMSG");
    fs.writeFileSync(fPath, commitMessage, "utf-8");

    const env = { ...process.env };
    env.BUMPVERSION_CURRENT_VERSION = currentVersion;
    env.BUMPVERSION_NEW_VERSION = newVersion;

    try {
      const cmd = [...COMMIT_COMMAND, fPath, ...extraArgs];
      runCommand(cmd, env);
    } catch (e) {
      if (e instanceof CalledProcessError) {
        formatAndRaiseError(e);
      } else {
        throw e;
      }
    } finally {
      fs.rmSync(tmpDir, { recursive: true, force: true });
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
function contextGet(context, key, defaultValue) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    for (const map of context.maps) {
      if (key in map) return map[key];
    }
    return defaultValue;
  }
  return context[key] ?? defaultValue;
}

/**
 * Get the commit info for the repo, like `commit_info`.
 *
 * @param {SCMConfig} config The source control configuration.
 * @returns {object} The commit information.
 */
function commitInfo(config) {
  const tagPattern = config.tagName.split("{new_version}").join(".*");
  const info = {
    dirty: null,
    commit_sha: null,
    short_commit_sha: null,
    distance_to_latest_tag: 0,
    current_version: null,
    current_tag: null,
    branch_name: null,
    short_branch_name: null,
    repository_root: null,
  };

  const result = runCommand(["hg", "log", "-r", `last(tag('re:${tagPattern}') - tip)`, "-T", "json"]);

  const outputInfo = parseCommitLog(result.stdout, config);
  Object.assign(info, outputInfo);

  if (Object.keys(outputInfo).length === 0) {
    logger.debug("No tags found");
  }

  info.repository_root = findRepoRoot(process.cwd());
  info.dirty = runCommand(["hg", "status", "-mard"]).stdout.length !== 0;
  return info;
}

/**
 * Parse the commit log string, like `parse_commit_log`.
 *
 * @param {string} logString The log string.
 * @param {SCMConfig} config The source control configuration.
 * @returns {object} The commit information.
 */
function parseCommitLog(logString, config) {
  const outputInfo = logString ? JSON.parse(logString) : {};
  if (!outputInfo || outputInfo.length === 0) {
    return {};
  }
  const firstRev = outputInfo[0];
  const branchName = firstRev.branch;
  const shortBranchName = branchName.replace(/([^a-zA-Z0-9]*)/g, "").toLowerCase().slice(0, 20);

  return {
    current_version: config.getVersionFromTag(firstRev.tags[0]),
    current_tag: firstRev.tags[0],
    commit_sha: firstRev.node,
    short_commit_sha: firstRev.node.slice(0, 7),
    distance_to_latest_tag: 0,
    branch_name: branchName,
    short_branch_name: shortBranchName,
  };
}

/**
 * Create a tag of the new_version in VCS, like `tag`.
 *
 * @param {string} name The name of the tag.
 * @param {boolean} [sign] True to sign the tag.
 * @param {string|null} [message] An optional message to annotate the tag.
 */
function tag(name, sign = false, message = null) {
  const command = ["hg", "tag", name];
  if (sign) {
    throw new SignedTagsError("Mercurial does not support signed tags.");
  }
  if (message) {
    command.push("--message", message);
  }
  runCommand(command);
}

/**
 * Assert that the working directory is clean, like `assert_nondirty`.
 *
 * @param {string[]|null} [allowDirtyFiles] The files that may be dirty.
 */
function assertNondirty(allowDirtyFiles = null) {
  const patterns = allowDirtyFiles || [];
  const lines = runCommand(["hg", "status", "-mard"])
    .stdout.split("\n")
    .filter((line) => line.trim() !== "")
    .filter((line) => !line.trim().startsWith("??") && !isAllowedDirty(line.slice(2).trim(), patterns))
    .map((line) => line.trim());
  if (lines.length > 0) {
    const joinedLines = lines.join("\n");
    throw new DirtyWorkingDirectoryError(`Mercurial working directory is not clean:\n${joinedLines}`);
  }
}

module.exports = {
  Mercurial,
  assertNondirty,
  commitInfo,
  parseCommitLog,
  tag,
};
