"use strict";

const test = require("node:test");
const assert = require("node:assert");
const path = require("node:path");
const { SCMConfig, SCMInfo, DefaultSCMTool } = require("../../src/bumpversion/scm/models");
const { Git } = require("../../src/bumpversion/scm/git");
const { PyPath } = require("../../src/py/path");
const { tmpPath, inDir, gitInit, writeFile, captureOutput } = require("../helpers");

/** The SCM configuration used by the tests. */
function scmConfig(overrides = {}) {
  return new SCMConfig({
    tag: false,
    push_tag: false,
    sign_tags: false,
    tag_name: "v{new_version}",
    allow_dirty: false,
    commit: false,
    message: "Bump version: {current_version} → {new_version}",
    parse_pattern: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
    tag_message: "Bump version: {current_version} → {new_version}",
    ...overrides,
  });
}

test("test_initialization", (t) => {
  const directory = tmpPath(t);
  inDir(directory, () => {
    const info = new SCMInfo(scmConfig());
    assert.strictEqual(info.commit_sha, null);
    assert.strictEqual(info.distance_to_latest_tag, 0n);
    assert.strictEqual(info.current_version, null);
    assert.ok(info.tool instanceof DefaultSCMTool);
    assert.strictEqual(info.tool.__repr__(), "None");
  });
});

test("TestPathInRepo", async (t) => {
  await t.test("test_no_repository_root_returns_true", () => {
    const info = Object.create(SCMInfo.prototype);
    info.repository_root = null;
    assert.strictEqual(SCMInfo.prototype.pathInRepo.call(info, "/anywhere/file.txt"), true);
  });

  await t.test("test_absolute_path_in_repo_returns_true", () => {
    const info = Object.create(SCMInfo.prototype);
    info.repository_root = new PyPath("/repo");
    assert.strictEqual(SCMInfo.prototype.pathInRepo.call(info, "/repo/file.txt"), true);
  });

  await t.test("test_relative_path_in_repo_returns_true", () => {
    const info = Object.create(SCMInfo.prototype);
    info.repository_root = new PyPath("/repo");
    assert.strictEqual(SCMInfo.prototype.pathInRepo.call(info, "file.txt"), true);
  });

  await t.test("test_absolute_path_outside_repo_returns_false", () => {
    const info = Object.create(SCMInfo.prototype);
    info.repository_root = new PyPath("/repo");
    assert.strictEqual(SCMInfo.prototype.pathInRepo.call(info, "/elsewhere/file.txt"), false);
  });
});

test("test_set_from_scm_tool", (t) => {
  const directory = tmpPath(t);
  writeFile(path.join(directory, "VERSION"), "1.0.0\n");
  gitInit(directory);
  inDir(directory, () => {
    const info = new SCMInfo(scmConfig());
    assert.ok(info.tool instanceof Git);
    assert.strictEqual(info.branch_name, "main");
  });
});

test("TestCommitAndTag", async (t) => {
  await t.test("test_skips_commit_if_not_configured", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      const info = new SCMInfo(scmConfig({ commit: false, tag: false }));
      const { out } = captureOutput(() => info.commitAndTag([], { current_version: "1", new_version: "2" }, true));
      assert.strictEqual(out, "");
    });
  });

  await t.test("test_skips_tag_if_not_configured", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      const info = new SCMInfo(scmConfig({ commit: false, tag: false }));
      info.commitAndTag(["file.txt"], { current_version: "1", new_version: "2" }, true);
      assert.strictEqual(info.config.tag, false);
    });
  });
});
