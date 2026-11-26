/**
 * Data models for source code management functions, mirroring
 * `bumpversion/scm/models.py`.
 */

const { compile: reCompile, escape: reEscape } = require("../../py/regex.js");
const { getIndentedLogger } = require("../ui.js");
const { extractRegexFlags } = require("../utils.js");

const logger = getIndentedLogger("bumpversion.scm.models");

/**
 * Configuration for source code management functions.
 */
class SCMConfig {
  /**
   * @param {object} opts The options.
   * @param {boolean} opts.tag Whether to tag.
   * @param {boolean} opts.push_tag Whether to push the tag.
   * @param {boolean} opts.sign_tags Whether to sign tags.
   * @param {string} opts.tag_name The tag name template.
   * @param {boolean} opts.allow_dirty Whether a dirty working directory is allowed.
   * @param {boolean} opts.commit Whether to commit.
   * @param {string} opts.message The commit message template.
   * @param {string} opts.parse_pattern The parse pattern.
   * @param {string|null} [opts.tag_message] The tag message template.
   * @param {string|null} [opts.commit_args] The extra commit arguments.
   * @param {string[]} [opts.moveable_tags] The moveable tags.
   * @param {string[]} [opts.allow_dirty_files] The dirty files that are allowed.
   */
  constructor({
    tag,
    push_tag: pushTag,
    sign_tags: signTags,
    tag_name: tagName,
    allow_dirty: allowDirty,
    commit,
    message,
    parse_pattern: parsePattern,
    tag_message: tagMessage = null,
    commit_args: commitArgs = null,
    moveable_tags: moveableTags = [],
    allow_dirty_files: allowDirtyFiles = [],
  }) {
    this.tag = tag;
    this.pushTag = pushTag;
    this.signTags = signTags;
    this.tagName = tagName;
    this.allowDirty = allowDirty;
    this.commit = commit;
    this.message = message;
    this.parsePattern = parsePattern;
    this.tagMessage = tagMessage;
    this.commitArgs = commitArgs;
    this.moveableTags = moveableTags;
    this.allowDirtyFiles = allowDirtyFiles;
  }

  /**
   * Return the version from a tag, like `get_version_from_tag`.
   *
   * @param {string} tag The tag.
   * @returns {string|null} The version.
   */
  getVersionFromTag(tag) {
    const versionPattern = this.parsePattern.split("\\\\").join("\\");
    const [pattern, regexFlags] = extractRegexFlags(versionPattern);
    const parts = this.tagName.split("{new_version}");
    const prefix = parts[0];
    const rep = `${regexFlags}${reEscape(prefix)}(?P<current_version>${pattern})`;
    const tagRegex = reCompile(rep);
    const match = tagRegex.search(tag);
    return match ? match.group("current_version") : null;
  }

  /**
   * Return a `SCMConfig` from a `Config` object.
   *
   * @param {object} config The configuration.
   * @returns {SCMConfig} The SCM configuration.
   */
  static fromConfig(config) {
    return new SCMConfig({
      tag: config.tag,
      push_tag: config.pushTag,
      tag_name: config.tagName,
      sign_tags: config.signTags,
      allow_dirty: config.allowDirty,
      commit: config.commit,
      message: config.message,
      parse_pattern: config.parse,
      tag_message: config.tagMessage,
      commit_args: config.commitArgs,
      moveable_tags: config.moveableTags,
      allow_dirty_files: config.allowDirtyFiles,
    });
  }
}

/**
 * Information about the latest tag.
 */
class LatestTagInfo {
  /**
   * @param {object} [info] The values.
   */
  constructor({
    commit_sha: commitSha = null,
    short_commit_sha: shortCommitSha = null,
    distance_to_latest_tag: distanceToLatestTag = 0,
    current_version: currentVersion = null,
    current_tag: currentTag = null,
    branch_name: branchName = null,
    short_branch_name: shortBranchName = null,
    repository_root: repositoryRoot = null,
    dirty = null,
  } = {}) {
    this.commitSha = commitSha;
    this.shortCommitSha = shortCommitSha;
    this.distanceToLatestTag = distanceToLatestTag;
    this.currentVersion = currentVersion;
    this.currentTag = currentTag;
    this.branchName = branchName;
    this.shortBranchName = shortBranchName;
    this.repositoryRoot = repositoryRoot;
    this.dirty = dirty;
  }
}

/**
 * Whether a dirty path is allowed, like `is_allowed_dirty`.
 *
 * @param {string} path The path.
 * @param {string[]} patterns The `allow_dirty_files` patterns.
 * @returns {boolean} Whether it is allowed.
 */
function isAllowedDirty(path, patterns) {
  const posixPath = path.split("\\").join("/");
  return patterns.some((pattern) => fnmatch(posixPath, pattern));
}

/**
 * Python's `fnmatch.fnmatch` (case-normalizing on the platform, so a plain
 * translate-and-match on Linux).
 *
 * @param {string} name The name.
 * @param {string} pattern The pattern.
 * @returns {boolean} Whether it matches.
 */
function fnmatch(name, pattern) {
  const translated = fnmatchTranslate(pattern);
  return reCompile(translated).match(name) !== null;
}

/**
 * Translate a shell pattern to a regex, like `fnmatch.translate`.
 *
 * @param {string} pat The pattern.
 * @returns {string} The regex source.
 */
function fnmatchTranslate(pat) {
  let i = 0;
  let n = pat.length;
  let res = "(?s:";
  while (i < n) {
    const c = pat[i];
    i += 1;
    if (c === "*") {
      res += ".*";
    } else if (c === "?") {
      res += ".";
    } else if (c === "[") {
      let j = i;
      if (j < n && pat[j] === "!") j += 1;
      if (j < n && pat[j] === "]") j += 1;
      while (j < n && pat[j] !== "]") j += 1;
      if (j >= n) {
        res += "\\[";
      } else {
        let stuff = pat.slice(i, j);
        if (stuff.includes("-") && !stuff.startsWith("-")) {
          stuff = stuff.split("-").join("");
        }
        if (stuff.startsWith("!")) {
          stuff = `^${stuff.slice(1)}`;
        } else if (stuff.startsWith("^")) {
          stuff = `\\${stuff}`;
        } else if (stuff.startsWith("]")) {
          stuff = `\\]${stuff.slice(1)}`;
        }
        res += `[${stuff}]`;
        i = j + 1;
      }
    } else {
      res += reEscape(c);
    }
  }
  res += ")\\Z";
  return res;
}

/**
 * The default implementation of the `SCMTool` protocol.
 */
class DefaultSCMTool {
  /**
   * @param {SCMConfig} config The SCM configuration.
   */
  constructor(config) {
    this.config = config;
  }

  /**
   * A string representation of the object.
   *
   * @returns {string} The name.
   */
  toString() {
    return "None";
  }

  /**
   * The Python `str` of the tool.
   *
   * @returns {string} The name.
   */
  pyStr() {
    return this.toString();
  }

  /**
   * The Python `repr` of the tool, which is its `str`.
   *
   * @returns {string} The name.
   */
  pyRepr() {
    return this.toString();
  }

  /**
   * Return whether the SCM tool is available.
   *
   * @returns {boolean} Whether it is available.
   */
  isAvailable() {
    return true;
  }

  /**
   * Return the latest tag information.
   *
   * @returns {LatestTagInfo} The information.
   */
  latestTagInfo() {
    return new LatestTagInfo();
  }

  /**
   * Add a path to the pending commit.
   *
   * @param {string} path The path.
   */
  addPath(path) {
    logger.debug("No source code management system configured. Skipping adding path '%s'.", [path]);
  }

  /**
   * Return all tags in the SCM.
   *
   * @returns {string[]} The tags.
   */
  getAllTags() {
    return [];
  }

  /**
   * Pretend to commit and tag files to the repository.
   *
   * @param {string[]} files The files.
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  commitAndTag(files, context, dryRun = false) {
    logger.debug("No source code management system configured. Skipping committing and tagging.");
  }

  /**
   * Always says the repository is clean.
   */
  assertNondirty() {
    return null;
  }
}

/**
 * Information about the current source code manager and state.
 */
class SCMInfo {
  /**
   * @param {SCMConfig} config The SCM configuration.
   */
  constructor(config) {
    this.config = config;
    this.commitSha = null;
    this.shortCommitSha = null;
    this.distanceToLatestTag = 0;
    this.currentVersion = null;
    this.currentTag = null;
    this.branchName = null;
    this.shortBranchName = null;
    this.repositoryRoot = null;
    this.dirty = null;
    this.tool = new DefaultSCMTool(config);
    this._setFromScmTool();
  }

  /**
   * A string representation of the `SCMInfo`, like Python's `repr`.
   *
   * @returns {string} The representation.
   */
  pyRepr() {
    const { pformat } = require("../pprint.js");
    return pformat(this.asDict()).replace(/\s+$/, "");
  }

  /**
   * The Python `str` of the info, which is its repr.
   *
   * @returns {string} The text.
   */
  pyStr() {
    return this.pyRepr();
  }

  /**
   * Return the information as a dict.
   *
   * @returns {object} The information.
   */
  asDict() {
    return {
      commit_sha: this.commitSha,
      short_commit_sha: this.shortCommitSha,
      distance_to_latest_tag: this.distanceToLatestTag,
      current_version: this.currentVersion,
      current_tag: this.currentTag,
      branch_name: this.branchName,
      short_branch_name: this.shortBranchName,
      repository_root: this.repositoryRoot,
      dirty: this.dirty,
      tool: this.tool,
    };
  }

  /**
   * Set information from the source code management tool.
   */
  _setFromScmTool() {
    const { Git } = require("./git.js");
    const { Mercurial } = require("./hg.js");

    const git = new Git(this.config);
    const hg = new Mercurial(this.config);
    if (git.isAvailable()) {
      this.tool = git;
    } else if (hg.isAvailable()) {
      this.tool = hg;
    }
    this._updateFromLatestTagInfo(this.tool.latestTagInfo());
  }

  /**
   * Update information from the latest tag information.
   *
   * @param {LatestTagInfo} latestTagInfo The latest tag information.
   */
  _updateFromLatestTagInfo(latestTagInfo) {
    this.commitSha = latestTagInfo.commitSha;
    this.shortCommitSha = latestTagInfo.shortCommitSha;
    this.distanceToLatestTag = latestTagInfo.distanceToLatestTag;
    this.currentVersion = latestTagInfo.currentVersion;
    this.currentTag = latestTagInfo.currentTag;
    this.branchName = latestTagInfo.branchName;
    this.shortBranchName = latestTagInfo.shortBranchName;
    this.repositoryRoot = latestTagInfo.repositoryRoot;
    this.dirty = latestTagInfo.dirty;
  }

  /**
   * Return whether a path is inside this repository.
   *
   * @param {string} path The path.
   * @returns {boolean} Whether it is inside.
   */
  pathInRepo(path) {
    const { isAbsolute } = require("node:path");
    if (this.repositoryRoot === null) {
      return true;
    } else if (!isAbsolute(path)) {
      return true;
    }
    return String(path).startsWith(String(this.repositoryRoot));
  }

  /**
   * Commit the files to the source code management system.
   *
   * @param {string[]} files The files.
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  commitAndTag(files, context, dryRun = false) {
    logger.indent();

    if (this.config.commit) {
      this._commit(files, context, dryRun);
    } else {
      logger.info("Would not commit");
    }

    if (this.config.tag) {
      this._tag(context, dryRun);
    } else {
      logger.info("Would not tag");
    }

    this.tool.commitAndTag(files, context, dryRun);
    logger.dedent();
  }

  /**
   * Commit the files to the source code management system.
   *
   * @param {string[]} files The files.
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  _commit(files, context, dryRun = false) {
    const { formatTemplate } = require("../../py/format.js");
    const doCommit = !dryRun;
    logger.info("%s the commit", [doCommit ? "Preparing" : "Would prepare"]);

    for (const path of files) {
      logger.info("%s changes in file '%s' to repository", [
        doCommit ? "Adding" : "Would add",
        path,
      ]);
    }

    const commitMessage = formatTemplate(this.config.message, flattenContext(context));
    logger.info("%s to repository with message '%s'", [
      doCommit ? "Committing" : "Would commit",
      commitMessage,
    ]);
  }

  /**
   * Tag the current commit in the source code management system.
   *
   * @param {object} context The context.
   * @param {boolean} [dryRun] Whether this is a dry run.
   */
  _tag(context, dryRun = false) {
    const { formatTemplate } = require("../../py/format.js");
    const signTags = this.config.signTags;
    let tagName = formatTemplate(this.config.tagName, flattenContext(context));
    const tagMessage = formatTemplate(this.config.tagMessage ?? "", flattenContext(context));
    const existingTags = this.tool.getAllTags();
    const doTag = !dryRun;

    if (existingTags.includes(tagName)) {
      logger.warning("Tag '%s' already exists. Will not tag.", [tagName]);
      return;
    }

    logger.info("%s '%s' %s to repository and %s", [
      doTag ? "Adding tag" : "Would add tag",
      tagName,
      tagMessage ? `with message '${tagMessage}'` : "without message",
      signTags ? "signing" : "not signing",
    ]);

    for (const moveableTag of this.config.moveableTags) {
      tagName = formatTemplate(moveableTag, flattenContext(context));
      logger.info("%s moveable tag '%s' in repository", [doTag ? "Tagging" : "Would tag", tagName]);
    }
  }
}

/**
 * Flatten a context (which may be a chain map) into a plain object.
 *
 * @param {object} context The context.
 * @returns {object} The flattened values.
 */
function flattenContext(context) {
  if (context !== null && typeof context === "object" && Array.isArray(context.maps)) {
    const out = {};
    for (let i = context.maps.length - 1; i >= 0; i -= 1) {
      Object.assign(out, context.maps[i]);
    }
    return out;
  }
  return context;
}

module.exports = {
  DefaultSCMTool,
  LatestTagInfo,
  SCMConfig,
  SCMInfo,
  fnmatch,
  fnmatchTranslate,
  isAllowedDirty,
};
