/**
 * Tests for the SCMInfo class, ported from `tests/test_scm/test_models_scminfo.py`.
 */

const { describe, test } = require("node:test");
const path = require("node:path");

const gitModule = require("../../lib/bumpversion/scm/git.js");
const { Git, refs } = gitModule;
const { DefaultSCMTool, LatestTagInfo, SCMInfo, SCMConfig } = require("../../lib/bumpversion/scm/models.js");
const { DEFAULTS } = require("../../lib/bumpversion/config/index.js");
const { assert, insideDir, tmpPath } = require("../helpers.js");

/**
 * The dummy SCMConfig fixture.
 *
 * @returns {SCMConfig} The configuration.
 */
function scmConfigFixture() {
  return new SCMConfig({
    tag: DEFAULTS.tag,
    push_tag: DEFAULTS.push_tag,
    sign_tags: DEFAULTS.sign_tags,
    tag_name: DEFAULTS.tag_name,
    allow_dirty: DEFAULTS.allow_dirty,
    commit: DEFAULTS.commit,
    message: DEFAULTS.message,
    moveable_tags: DEFAULTS.moveable_tags,
    parse_pattern: DEFAULTS.parse,
    tag_message: DEFAULTS.tag_message,
    commit_args: DEFAULTS.commit_args,
  });
}

test("test_initialization", () => {
  // Ensure SCMInfo initializes with correct defaults.
  const tmp = tmpPath();
  const scmConfig = scmConfigFixture();
  const scmInfo = insideDir(tmp, () => new SCMInfo(scmConfig));

  assert.equal(scmInfo.config, scmConfig);
  assert.equal(scmInfo.commitSha, null);
  assert.equal(scmInfo.distanceToLatestTag, 0);
  assert.equal(scmInfo.currentVersion, null);
  assert.equal(scmInfo.currentTag, null);
  assert.equal(scmInfo.branchName, null);
  assert.equal(scmInfo.shortBranchName, null);
  assert.equal(scmInfo.repositoryRoot, null);
  assert.equal(scmInfo.dirty, null);
  assert.ok(scmInfo.tool instanceof DefaultSCMTool);
});

describe("TestPathInRepo", () => {
  // Tests for the path_in_repo method.
  test("test_no_repository_root_returns_true", () => {
    // Ensure path_in_repo returns True when repository_root is None.
    const tmp = tmpPath();
    const scmInfo = insideDir(tmp, () => new SCMInfo(scmConfigFixture()));
    scmInfo.repositoryRoot = null;

    const result = scmInfo.pathInRepo("some/path");

    assert.equal(result, true);
  });

  test("test_absolute_path_in_repo_returns_true", () => {
    // Ensure path_in_repo returns the correct result for absolute paths.
    const tmp = tmpPath();
    const scmInfo = insideDir(tmp, () => {
      const info = new SCMInfo(scmConfigFixture());
      info.repositoryRoot = path.join(tmp, "repo", "root");
      return info;
    });

    const result = scmInfo.pathInRepo(path.join(tmp, "repo", "root", "some", "path"));

    assert.equal(result, true);
  });

  test("test_relative_path_in_repo_returns_true", () => {
    // Ensure path_in_repo returns the correct result for relative paths.
    const tmp = tmpPath();
    const scmInfo = insideDir(tmp, () => {
      const info = new SCMInfo(scmConfigFixture());
      info.repositoryRoot = path.join(tmp, "repo", "root");
      return info;
    });

    const result = scmInfo.pathInRepo("some/path");

    assert.equal(result, true);
  });

  test("test_absolute_path_outside_repo_returns_false", () => {
    // Ensure path_in_repo returns the correct result for absolute paths.
    const tmp = tmpPath();
    const scmInfo = insideDir(tmp, () => {
      const info = new SCMInfo(scmConfigFixture());
      info.repositoryRoot = path.join(tmp, "repo", "root");
      return info;
    });

    const result = scmInfo.pathInRepo(tmp);

    assert.equal(result, false);
  });
});

test("test_set_from_scm_tool", () => {
  // Ensure _set_from_scm_tool sets the correct tool if available.
  const tmp = tmpPath();
  const originalIsAvailable = Git.prototype.isAvailable;
  const originalLatestTagInfo = Git.prototype.latestTagInfo;
  Git.prototype.isAvailable = () => true;
  Git.prototype.latestTagInfo = () =>
    new LatestTagInfo({
      commit_sha: "abc123",
      distance_to_latest_tag: 5,
      current_version: "0.1.0",
      current_tag: "v0.1.0",
      branch_name: "main",
      short_branch_name: "main",
      repository_root: tmp,
      dirty: false,
    });
  try {
    const scmInfo = new SCMInfo(scmConfigFixture());

    scmInfo._setFromScmTool();

    assert.equal(scmInfo.commitSha, "abc123");
    assert.equal(scmInfo.distanceToLatestTag, 5);
    assert.equal(scmInfo.currentVersion, "0.1.0");
    assert.equal(scmInfo.currentTag, "v0.1.0");
    assert.equal(scmInfo.branchName, "main");
    assert.equal(scmInfo.shortBranchName, "main");
    assert.equal(scmInfo.repositoryRoot, tmp);
    assert.equal(scmInfo.dirty, false);
  } finally {
    Git.prototype.isAvailable = originalIsAvailable;
    Git.prototype.latestTagInfo = originalLatestTagInfo;
  }
});

describe("TestCommitAndTag", () => {
  // Tests for the commit_and_tag method.
  test("test_skips_commit_if_not_configured", () => {
    // Ensure commit_and_tag skips commit if not configured.
    const scmConfig = scmConfigFixture();
    scmConfig.commit = false;
    scmConfig.tag = true;
    const tmp = tmpPath();
    insideDir(tmp, () => {
      const scmInfo = new SCMInfo(scmConfig);
      scmInfo.tool = new DefaultSCMTool(scmConfig);
      const mockContext = { current_version: "1.0.0", new_version: "1.0.1" };

      const commitCalls = [];
      const tagCalls = [];
      const originalCommit = scmInfo._commit;
      const originalTag = scmInfo._tag;
      scmInfo._commit = (...args) => commitCalls.push(args);
      scmInfo._tag = (...args) => tagCalls.push(args);
      try {
        scmInfo.commitAndTag([], mockContext);

        assert.equal(commitCalls.length, 0);
        assert.ok(tagCalls.length > 0);
      } finally {
        scmInfo._commit = originalCommit;
        scmInfo._tag = originalTag;
      }
    });
  });

  test("test_skips_tag_if_not_configured", () => {
    // Ensure commit_and_tag skips tag if not configured.
    const scmConfig = scmConfigFixture();
    scmConfig.commit = true;
    scmConfig.tag = false;
    const tmp = tmpPath();
    insideDir(tmp, () => {
      const scmInfo = new SCMInfo(scmConfig);
      scmInfo.tool = new DefaultSCMTool(scmConfig);
      const mockContext = { current_version: "1.0.0", new_version: "1.0.1" };

      const commitCalls = [];
      const tagCalls = [];
      const originalCommit = scmInfo._commit;
      const originalTag = scmInfo._tag;
      scmInfo._commit = (...args) => commitCalls.push(args);
      scmInfo._tag = (...args) => tagCalls.push(args);
      try {
        scmInfo.commitAndTag([], mockContext);

        assert.ok(commitCalls.length > 0);
        assert.equal(tagCalls.length, 0);
      } finally {
        scmInfo._commit = originalCommit;
        scmInfo._tag = originalTag;
      }
    });
  });
});
