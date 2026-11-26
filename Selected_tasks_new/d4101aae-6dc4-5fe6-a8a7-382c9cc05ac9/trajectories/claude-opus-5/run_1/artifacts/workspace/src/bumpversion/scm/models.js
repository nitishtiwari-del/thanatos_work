"use strict";

const path = require("node:path");
const re = require("../../py/re");
const { pformat } = require("../../py/pprint");
const { pyFormat } = require("../../py/format");
const { getIndentedLogger } = require("../ui");
const { extractRegexFlags } = require("../utils");
const { fnmatch } = require("../../py/fnmatch");

const logger = getIndentedLogger("bumpversion.scm.models");

/** Configuration for source code management functions. */
class SCMConfig {
  /** @param {object} options The SCM configuration values. */
  constructor(options) {
    this.tag = options.tag;
    this.push_tag = options.push_tag;
    this.sign_tags = options.sign_tags;
    this.tag_name = options.tag_name;
    this.allow_dirty = options.allow_dirty;
    this.commit = options.commit;
    this.message = options.message;
    this.parse_pattern = options.parse_pattern;
    this.tag_message = options.tag_message ?? null;
    this.commit_args = options.commit_args ?? null;
    this.moveable_tags = options.moveable_tags || [];
    this.allow_dirty_files = options.allow_dirty_files || [];
  }

  /**
   * Return the version from a tag.
   *
   * @param {string} tag The tag name.
   * @returns {string|null} The version, or `null` when the tag does not match.
   */
  getVersionFromTag(tag) {
    let versionPattern = this.parse_pattern.split("\\\\").join("\\");
    const [pattern, regexFlags] = extractRegexFlags(versionPattern);
    const parts = this.tag_name.split("{new_version}");
    const prefix = parts[0];
    const rep = `${regexFlags}${re.escape(prefix)}(?P<current_version>${pattern})`;
    const tagRegex = re.compile(rep);
    const match = tagRegex.search(tag);
    return match ? match.group("current_version") : null;
  }

  /**
   * Build an SCM configuration from a bump-my-version configuration.
   *
   * @param {object} config The configuration.
   * @returns {SCMConfig} The SCM configuration.
   */
  static fromConfig(config) {
    return new SCMConfig({
      tag: config.tag,
      push_tag: config.push_tag,
      tag_name: config.tag_name,
      sign_tags: config.sign_tags,
      allow_dirty: config.allow_dirty,
      commit: config.commit,
      message: config.message,
      parse_pattern: config.parse,
      tag_message: config.tag_message,
      commit_args: config.commit_args,
      moveable_tags: config.moveable_tags,
      allow_dirty_files: config.allow_dirty_files,
    });
  }
}

/** Information about the latest tag. */
class LatestTagInfo {
  /** @param {object} [options] The tag information. */
  constructor(options = {}) {
    this.commit_sha = options.commit_sha ?? null;
    this.short_commit_sha = options.short_commit_sha ?? null;
    this.distance_to_latest_tag = options.distance_to_latest_tag ?? 0n;
    this.current_version = options.current_version ?? null;
    this.current_tag = options.current_tag ?? null;
    this.branch_name = options.branch_name ?? null;
    this.short_branch_name = options.short_branch_name ?? null;
    this.repository_root = options.repository_root ?? null;
    this.dirty = options.dirty ?? null;
  }

  /** @returns {object} The information as a plain object. */
  asDict() {
    return {
      commit_sha: this.commit_sha,
      short_commit_sha: this.short_commit_sha,
      distance_to_latest_tag: this.distance_to_latest_tag,
      current_version: this.current_version,
      current_tag: this.current_tag,
      branch_name: this.branch_name,
      short_branch_name: this.short_branch_name,
      repository_root: this.repository_root,
      dirty: this.dirty,
    };
  }
}

/**
 * Does the path match any of the `allow_dirty_files` glob patterns?
 *
 * @param {string} candidate The path.
 * @param {string[]} patterns The patterns.
 * @returns {boolean} `true` when the path is allowed to be dirty.
 */
function isAllowedDirty(candidate, patterns) {
  const posixPath = candidate.split(path.sep).join("/");
  return patterns.some((pattern) => fnmatch(posixPath, pattern));
}

/** Default implementation of the SCM tool protocol. */
class DefaultSCMTool {
  /** @param {SCMConfig} config The SCM configuration. */
  constructor(config) {
    this.config = config;
  }

  /** @returns {string} Python's `str()` of the tool. */
  __str__() {
    return "None";
  }

  /** @returns {string} Python's `repr()` of the tool. */
  __repr__() {
    return this.__str__();
  }

  /** @returns {boolean} Is the SCM tool available? */
  isAvailable() {
    return true;
  }

  /** @returns {LatestTagInfo} The latest tag information. */
  latestTagInfo() {
    return new LatestTagInfo();
  }

  /** Add a path to the pending commit. */
  addPath(candidate) {
    logger.debug("No source code management system configured. Skipping adding path '%s'.", candidate);
  }

  /** @returns {string[]} All tags in the SCM. */
  getAllTags() {
    return [];
  }

  /** Pretend to commit and tag files. */
  commitAndTag() {
    logger.debug("No source code management system configured. Skipping committing and tagging.");
  }

  /** Always says the repository is clean. */
  assertNondirty() {}
}

/** Information about the current source code manager and state. */
class SCMInfo {
  /** @param {SCMConfig} config The SCM configuration. */
  constructor(config) {
    this.config = config;
    this.commit_sha = null;
    this.short_commit_sha = null;
    this.distance_to_latest_tag = 0n;
    this.current_version = null;
    this.current_tag = null;
    this.branch_name = null;
    this.short_branch_name = null;
    this.repository_root = null;
    this.dirty = null;
    this.tool = new DefaultSCMTool(config);
    this.setFromScmTool();
  }

  /** @returns {string} Python's `repr()` of the SCM info. */
  __repr__() {
    return pformat(this.asDict()).replace(/\s+$/, "");
  }

  /** @returns {object} The information as a plain object. */
  asDict() {
    return {
      commit_sha: this.commit_sha,
      short_commit_sha: this.short_commit_sha,
      distance_to_latest_tag: this.distance_to_latest_tag,
      current_version: this.current_version,
      current_tag: this.current_tag,
      branch_name: this.branch_name,
      short_branch_name: this.short_branch_name,
      repository_root: this.repository_root,
      dirty: this.dirty,
      tool: this.tool,
    };
  }

  /** Set the information from the source code management tool. */
  setFromScmTool() {
    // Imported here because the tools import this module for their own models.
    const { Git } = require("./git");
    const { Mercurial } = require("./hg");
    const git = new Git(this.config);
    const hg = new Mercurial(this.config);
    if (git.isAvailable()) this.tool = git;
    else if (hg.isAvailable()) this.tool = hg;
    this.updateFromLatestTagInfo(this.tool.latestTagInfo());
  }

  /** Update the information from the latest tag information. */
  updateFromLatestTagInfo(latestTagInfo) {
    for (const [key, value] of Object.entries(latestTagInfo.asDict())) this[key] = value;
  }

  /**
   * Is the path inside this repository?
   *
   * @param {string} candidate The path.
   * @returns {boolean} `true` when the path is inside the repository.
   */
  pathInRepo(candidate) {
    if (this.repository_root === null) return true;
    if (!path.isAbsolute(candidate)) return true;
    return String(candidate).startsWith(String(this.repository_root));
  }

  /**
   * Commit the files to the source code management system.
   *
   * @param {string[]} files The files to commit.
   * @param {object} context The context used to render the messages.
   * @param {boolean} [dryRun] `true` for a dry run.
   */
  commitAndTag(files, context, dryRun = false) {
    logger.indent();
    if (this.config.commit) this.commit(files, context, dryRun);
    else logger.info("Would not commit");
    if (this.config.tag) this.tag(context, dryRun);
    else logger.info("Would not tag");
    this.tool.commitAndTag(files, context, dryRun);
    logger.dedent();
  }

  /** Log the commit that will be made. */
  commit(files, context, dryRun = false) {
    const doCommit = !dryRun;
    logger.info("%s the commit", doCommit ? "Preparing" : "Would prepare");
    for (const file of files) {
      logger.info("%s changes in file '%s' to repository", doCommit ? "Adding" : "Would add", file);
    }
    const commitMessage = pyFormat(this.config.message, context);
    logger.info("%s to repository with message '%s'", doCommit ? "Committing" : "Would commit", commitMessage);
  }

  /** Log the tag that will be created. */
  tag(context, dryRun = false) {
    const signTags = this.config.sign_tags;
    let tagName = pyFormat(this.config.tag_name, context);
    const tagMessage = pyFormat(this.config.tag_message, context);
    const existingTags = this.tool.getAllTags();
    const doTag = !dryRun;
    if (existingTags.includes(tagName)) {
      logger.warning("Tag '%s' already exists. Will not tag.", tagName);
      return;
    }
    logger.info(
      "%s '%s' %s to repository and %s",
      doTag ? "Adding tag" : "Would add tag",
      tagName,
      tagMessage ? `with message '${tagMessage}'` : "without message",
      signTags ? "signing" : "not signing"
    );
    for (const moveableTag of this.config.moveable_tags) {
      tagName = pyFormat(moveableTag, context);
      logger.info("%s moveable tag '%s' in repository", doTag ? "Tagging" : "Would tag", tagName);
    }
  }
}

module.exports = { SCMConfig, LatestTagInfo, SCMInfo, DefaultSCMTool, isAllowedDirty };
