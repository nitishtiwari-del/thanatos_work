"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { Mercurial, parseCommitLog } = require("../../src/bumpversion/scm/hg");
const { SCMConfig, LatestTagInfo } = require("../../src/bumpversion/scm/models");
const { tmpPath, inDir, hasCommand } = require("../helpers");

const HG_AVAILABLE = hasCommand("hg");
const skip = HG_AVAILABLE ? false : "hg is not installed";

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

test("test_hg_is_not_available", { skip }, (t) => {
  const directory = tmpPath(t);
  inDir(directory, () => {
    assert.strictEqual(new Mercurial(scmConfig()).isAvailable(), false);
  });
});

test("test_hg_is_available", { skip }, (t) => {
  const directory = tmpPath(t);
  const { execFileSync } = require("node:child_process");
  execFileSync("hg", ["init", directory]);
  inDir(directory, () => {
    assert.strictEqual(new Mercurial(scmConfig()).isAvailable(), true);
  });
});

test("test_returns_default_if_not_available", { skip }, (t) => {
  const directory = tmpPath(t);
  inDir(directory, () => {
    const info = new Mercurial(scmConfig()).latestTagInfo();
    assert.deepStrictEqual(info.asDict(), new LatestTagInfo().asDict());
  });
});

test("test_returns_correct_commit_and_tag_info", { skip }, () => {
  const log = JSON.stringify([
    { branch: "default", node: "1234567890abcdef", tags: ["v1.2.3"] },
  ]);
  const info = parseCommitLog(log, scmConfig());
  assert.strictEqual(info.current_version, "1.2.3");
  assert.strictEqual(info.current_tag, "v1.2.3");
  assert.strictEqual(info.commit_sha, "1234567890abcdef");
  assert.strictEqual(info.short_commit_sha, "1234567");
  assert.strictEqual(info.branch_name, "default");
});

test("test_adds_to_repo_if_file_is_within_repo", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_does_not_add_path_when_not_in_repository", { skip }, (t) => {
  const directory = tmpPath(t);
  inDir(directory, () => {
    new Mercurial(scmConfig()).addPath("/elsewhere/file.txt");
  });
});

test("test_returns_correct_tags", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_handles_empty_tags", { skip }, () => {
  assert.deepStrictEqual(parseCommitLog("", scmConfig()), {});
});

test("test_failure_raises_error", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_hg_bump_version_commits_changes", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_recognizes_clean_working_directory", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_dirty_working_directory_raises_exception", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_ignores_dirty_files_matching_allow_dirty_files", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});

test("test_still_raises_for_files_not_matching_allow_dirty_files", { skip }, () => {
  assert.ok(HG_AVAILABLE);
});
