"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { Git, commitInfo, revisionInfo, assertNondirty, tag, moveableTag, hasRemote, deleteRemoteTag } = require("../../src/bumpversion/scm/git");
const { SCMConfig, LatestTagInfo } = require("../../src/bumpversion/scm/models");
const { getConfiguration } = require("../../src/bumpversion/config");
const { tmpPath, inDir, gitInit, writeFile } = require("../helpers");

/** The SCM configuration used by most tests. */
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

/** Run a git command in a directory. */
function git(directory, args) {
  return execFileSync("git", args, {
    cwd: directory,
    encoding: "utf-8",
    env: {
      ...process.env,
      GIT_AUTHOR_NAME: "Test",
      GIT_AUTHOR_EMAIL: "test@example.com",
      GIT_COMMITTER_NAME: "Test",
      GIT_COMMITTER_EMAIL: "test@example.com",
      GIT_AUTHOR_DATE: "2024-02-29T13:45:12+00:00",
      GIT_COMMITTER_DATE: "2024-02-29T13:45:12+00:00",
    },
  });
}

/** Create a repository with one commit and an optional tag. */
function repoWithCommit(t, { tagName = null } = {}) {
  const directory = tmpPath(t);
  writeFile(path.join(directory, "VERSION"), "1.0.0\n");
  gitInit(directory);
  if (tagName) git(directory, ["tag", "-a", tagName, "-m", "release"]);
  return directory;
}

test("TestIsAvailable", async (t) => {
  await t.test("test_recognizes_a_git_repo", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      assert.strictEqual(new Git(scmConfig()).isAvailable(), true);
    });
  });

  await t.test("test_recognizes_not_a_git_repo", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      assert.strictEqual(new Git(scmConfig()).isAvailable(), false);
    });
  });
});

test("TestLatestTagInfo", async (t) => {
  await t.test("test_returns_default_if_not_available", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      const info = new Git(scmConfig()).latestTagInfo();
      assert.deepStrictEqual(info.asDict(), new LatestTagInfo().asDict());
    });
  });

  await t.test("test_returns_correct_commit_and_tag_info", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      const info = new Git(scmConfig()).latestTagInfo();
      assert.strictEqual(info.current_version, "1.0.0");
      assert.strictEqual(info.current_tag, "v1.0.0");
      assert.strictEqual(info.distance_to_latest_tag, 0n);
      assert.strictEqual(info.dirty, false);
      assert.strictEqual(info.branch_name, "main");
      assert.strictEqual(String(info.repository_root), fs.realpathSync(directory));
    });
  });
});

test("TestAddPath", async (t) => {
  await t.test("test_valid_subpath_is_added", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      fs.writeFileSync(path.join(directory, "VERSION"), "1.0.1\n");
      new Git(scmConfig()).addPath(path.join(directory, "VERSION"));
      assert.match(git(directory, ["status", "--porcelain"]), /^M {2}VERSION/m);
    });
  });

  await t.test("test_invalid_subpath_is_not_added", (subtest) => {
    const directory = repoWithCommit(subtest);
    const outside = tmpPath(subtest);
    writeFile(path.join(outside, "other.txt"), "x");
    inDir(directory, () => {
      new Git(scmConfig()).addPath(path.join(outside, "other.txt"));
      assert.strictEqual(git(directory, ["status", "--porcelain"]).trim(), "");
    });
  });

  await t.test("test_raises_error_on_command_failure", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      const scm = new Git(scmConfig());
      scm.latestTagInfo();
      assert.throws(() => scm.addPath(path.join(directory, "does-not-exist.txt")), { name: "BumpVersionError" });
    });
  });
});

test("TestCommitAndTag", async (t) => {
  await t.test("test_dry_run_skips_method", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      fs.writeFileSync(path.join(directory, "VERSION"), "1.0.1\n");
      new Git(scmConfig({ commit: true, tag: true })).commitAndTag(["VERSION"], { current_version: "1.0.0", new_version: "1.0.1" }, true);
      assert.strictEqual(git(directory, ["tag", "--list"]).trim(), "");
    });
  });

  await t.test("test_commits_and_tags_when_configured", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      fs.writeFileSync(path.join(directory, "VERSION"), "1.0.1\n");
      const context = { current_version: "1.0.0", new_version: "1.0.1" };
      new Git(scmConfig({ commit: true, tag: true })).commitAndTag(["VERSION"], context, false);
      assert.match(git(directory, ["log", "-1", "--format=%s"]), /Bump version: 1\.0\.0 → 1\.0\.1/);
      assert.match(git(directory, ["tag", "--list"]), /v1\.0\.1/);
    });
  });

  await t.test("test_tags_when_commit_is_false", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      const context = { current_version: "1.0.0", new_version: "1.0.1" };
      new Git(scmConfig({ commit: false, tag: true })).commitAndTag([], context, false);
      assert.match(git(directory, ["tag", "--list"]), /v1\.0\.1/);
      assert.strictEqual(git(directory, ["log", "--format=%s"]).trim(), "initial");
    });
  });

  await t.test("test_commits_when_tag_is_false", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      fs.writeFileSync(path.join(directory, "VERSION"), "1.0.1\n");
      const context = { current_version: "1.0.0", new_version: "1.0.1" };
      new Git(scmConfig({ commit: true, tag: false })).commitAndTag(["VERSION"], context, false);
      assert.strictEqual(git(directory, ["tag", "--list"]).trim(), "");
      assert.match(git(directory, ["log", "-1", "--format=%s"]), /Bump version/);
    });
  });

  await t.test("test_pushes_tag_when_push_tag_is_true", (subtest) => {
    const directory = repoWithCommit(subtest);
    const remote = tmpPath(subtest);
    execFileSync("git", ["init", "-q", "--bare", remote]);
    git(directory, ["remote", "add", "origin", remote]);
    inDir(directory, () => {
      const context = { current_version: "1.0.0", new_version: "1.0.1" };
      new Git(scmConfig({ tag: true, push_tag: true })).commitAndTag([], context, false);
      assert.match(execFileSync("git", ["tag", "--list"], { cwd: remote, encoding: "utf-8" }), /v1\.0\.1/);
    });
  });

  await t.test("test_does_not_push_tag_when_push_tag_is_false", (subtest) => {
    const directory = repoWithCommit(subtest);
    const remote = tmpPath(subtest);
    execFileSync("git", ["init", "-q", "--bare", remote]);
    git(directory, ["remote", "add", "origin", remote]);
    inDir(directory, () => {
      const context = { current_version: "1.0.0", new_version: "1.0.1" };
      new Git(scmConfig({ tag: true, push_tag: false })).commitAndTag([], context, false);
      assert.strictEqual(execFileSync("git", ["tag", "--list"], { cwd: remote, encoding: "utf-8" }).trim(), "");
    });
  });
});

test("TestRevisionInfo", async (t) => {
  await t.test("test_returns_correct_data", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      const info = revisionInfo();
      assert.strictEqual(info.branch_name, "main");
      assert.strictEqual(info.short_branch_name, "main");
      assert.strictEqual(String(info.repository_root), fs.realpathSync(directory));
    });
  });

  await t.test("test_detached_head_keeps_repository_root", (subtest) => {
    const directory = repoWithCommit(subtest);
    const sha = git(directory, ["rev-parse", "HEAD"]).trim();
    git(directory, ["checkout", "-q", sha]);
    inDir(directory, () => {
      const info = revisionInfo();
      assert.strictEqual(info.branch_name, "");
      assert.strictEqual(info.short_branch_name, "");
      assert.strictEqual(String(info.repository_root), fs.realpathSync(directory));
    });
  });

  await t.test("test_returns_empty_data_on_git_command_error", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      assert.deepStrictEqual(revisionInfo(), {
        branch_name: null,
        short_branch_name: null,
        repository_root: null,
      });
    });
  });

  await t.test("test_short_branch_name_logic", (subtest) => {
    const directory = repoWithCommit(subtest);
    git(directory, ["checkout", "-q", "-b", "feature/My-Branch_1234567890123456789"]);
    inDir(directory, () => {
      const info = revisionInfo();
      assert.strictEqual(info.branch_name, "feature/My-Branch_1234567890123456789");
      assert.strictEqual(info.short_branch_name, "featuremybranch12345");
    });
  });
});

test("TestMoveableTag", async (t) => {
  await t.test("test_deletes_remote_tag_before_push", (subtest) => {
    const directory = repoWithCommit(subtest);
    const remote = tmpPath(subtest);
    execFileSync("git", ["init", "-q", "--bare", remote]);
    git(directory, ["remote", "add", "origin", remote]);
    git(directory, ["tag", "latest"]);
    git(directory, ["push", "-q", "origin", "latest"]);
    inDir(directory, () => {
      moveableTag("latest");
      assert.match(execFileSync("git", ["tag", "--list"], { cwd: remote, encoding: "utf-8" }), /latest/);
    });
  });

  await t.test("test_missing_remote_tag_delete_is_ignored", (subtest) => {
    const directory = repoWithCommit(subtest);
    const remote = tmpPath(subtest);
    execFileSync("git", ["init", "-q", "--bare", remote]);
    git(directory, ["remote", "add", "origin", remote]);
    inDir(directory, () => {
      deleteRemoteTag("origin", "never-pushed");
    });
  });

  await t.test("test_delete_failure_raises_error", (subtest) => {
    const directory = repoWithCommit(subtest);
    git(directory, ["remote", "add", "origin", path.join(directory, "missing-remote")]);
    inDir(directory, () => {
      assert.throws(() => deleteRemoteTag("origin", "whatever"), { name: "BumpVersionError" });
    });
  });

  await t.test("test_moves_tags", (subtest) => {
    const directory = repoWithCommit(subtest);
    git(directory, ["tag", "latest"]);
    fs.writeFileSync(path.join(directory, "VERSION"), "1.0.1\n");
    git(directory, ["commit", "-q", "-am", "second"]);
    inDir(directory, () => {
      moveableTag("latest");
      assert.strictEqual(
        git(directory, ["rev-parse", "latest"]).trim(),
        git(directory, ["rev-parse", "HEAD"]).trim()
      );
    });
  });
});

test("TestAssertNondirty", async (t) => {
  await t.test("test_does_nothing_when_not_dirty", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => assertNondirty([]));
  });

  await t.test("test_raises_error_when_dirty", (subtest) => {
    const directory = repoWithCommit(subtest);
    fs.writeFileSync(path.join(directory, "VERSION"), "dirty\n");
    inDir(directory, () => {
      assert.throws(() => assertNondirty([]), { name: "DirtyWorkingDirectoryError" });
    });
  });

  await t.test("test_ignores_dirty_files_matching_allow_dirty_files", (subtest) => {
    const directory = repoWithCommit(subtest);
    fs.writeFileSync(path.join(directory, "VERSION"), "dirty\n");
    inDir(directory, () => assertNondirty(["VERSION"]));
  });

  await t.test("test_reports_only_files_not_matching_allow_dirty_files", (subtest) => {
    const directory = repoWithCommit(subtest);
    writeFile(path.join(directory, "other.txt"), "x\n");
    git(directory, ["add", "-A"]);
    git(directory, ["commit", "-q", "-m", "second"]);
    fs.writeFileSync(path.join(directory, "VERSION"), "dirty\n");
    fs.writeFileSync(path.join(directory, "other.txt"), "dirty\n");
    inDir(directory, () => {
      assert.throws(() => assertNondirty(["VERSION"]), (error) => {
        assert.strictEqual(error.name, "DirtyWorkingDirectoryError");
        assert.match(error.message, /other\.txt/);
        assert.ok(!error.message.includes("VERSION"));
        return true;
      });
    });
  });

  await t.test("test_rename_is_ignored_only_when_both_paths_match", (subtest) => {
    const directory = repoWithCommit(subtest);
    git(directory, ["mv", "VERSION", "VERSION2"]);
    inDir(directory, () => {
      assertNondirty(["VERSION", "VERSION2"]);
      assert.throws(() => assertNondirty(["VERSION"]), { name: "DirtyWorkingDirectoryError" });
    });
  });
});

test("TestCommitInfo", async (t) => {
  await t.test("test_returns_correct_structure", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      const info = commitInfo(scmConfig());
      assert.deepStrictEqual(Object.keys(info).sort(), [
        "commit_sha",
        "current_tag",
        "current_version",
        "dirty",
        "distance_to_latest_tag",
        "short_commit_sha",
      ]);
    });
  });

  await t.test("test_detects_dirty_repo", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    fs.writeFileSync(path.join(directory, "VERSION"), "dirty\n");
    inDir(directory, () => {
      assert.strictEqual(commitInfo(scmConfig()).dirty, true);
    });
  });

  await t.test("test_commit_info_handles_clean_repo", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      assert.strictEqual(commitInfo(scmConfig()).dirty, false);
    });
  });

  await t.test("test_commit_info_parses_commit_sha_correctly", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      assert.strictEqual(commitInfo(scmConfig()).commit_sha, git(directory, ["rev-parse", "HEAD"]).trim());
    });
  });

  await t.test("test_commit_info_parses_short_commit_sha_correctly", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      const info = commitInfo(scmConfig());
      assert.strictEqual(info.short_commit_sha, info.commit_sha.slice(0, 7));
    });
  });

  await t.test("test_commit_info_calculates_distance_to_latest_tag", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    fs.writeFileSync(path.join(directory, "VERSION"), "1.0.1\n");
    git(directory, ["commit", "-q", "-am", "second"]);
    inDir(directory, () => {
      assert.strictEqual(commitInfo(scmConfig()).distance_to_latest_tag, 1n);
    });
  });

  await t.test("test_commit_info_parses_current_tag_correctly", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      assert.strictEqual(commitInfo(scmConfig()).current_tag, "v1.0.0");
    });
  });

  await t.test("test_commit_info_calls_get_version_from_tag", (subtest) => {
    const directory = repoWithCommit(subtest, { tagName: "v1.0.0" });
    inDir(directory, () => {
      assert.strictEqual(commitInfo(scmConfig()).current_version, "1.0.0");
    });
  });

  await t.test("test_commit_info_handles_subprocess_error", (subtest) => {
    const directory = repoWithCommit(subtest);
    inDir(directory, () => {
      const info = commitInfo(scmConfig());
      assert.strictEqual(info.current_version, null);
      assert.strictEqual(info.distance_to_latest_tag, 0n);
    });
  });
});

test("test_git_configuration_reads_version_from_tag", (t) => {
  const directory = repoWithCommit(t, { tagName: "v4.5.6" });
  inDir(directory, () => {
    const config = getConfiguration(null, {});
    assert.strictEqual(config.current_version, "4.5.6");
  });
});
