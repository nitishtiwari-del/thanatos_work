/**
 * Tests for the git SCM, ported from `tests/test_scm/test_git.py`.
 */

const { describe, test } = require("node:test");
const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

const gitModule = require("../../lib/bumpversion/scm/git.js");
const { Git, assertNondirty, commitInfo, moveableTag, revisionInfo, tag, refs } = gitModule;
const { LatestTagInfo, SCMConfig } = require("../../lib/bumpversion/scm/models.js");
const { BumpVersionError, DirtyWorkingDirectoryError } = require("../../lib/bumpversion/exceptions.js");
const { DEFAULTS } = require("../../lib/bumpversion/config/index.js");
const { runCommand, CalledProcessError } = require("../../lib/bumpversion/utils.js");
const { assert, gitRepo, insideDir, tmpPath } = require("../helpers.js");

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

/**
 * Get the commit sha of a tag, like `get_commit_sha`.
 *
 * @param {string} tagRef The tag.
 * @returns {string} The commit sha.
 */
function getCommitSha(tagRef) {
  const result = execFileSync(
    "git",
    ["describe", "--tags", "--abbrev=40", "--long", `--match=${tagRef}`],
    { encoding: "utf8" },
  );
  const bits = result.trim().split("-");
  return bits[2].replace(/^g/, "");
}

/**
 * Commit the readme file and return the commit sha1, like `commit_readme`.
 *
 * @param {string} message The commit message.
 * @returns {string} The commit sha.
 */
function commitReadme(message) {
  execFileSync("git", ["add", "readme.md"]);
  execFileSync("git", ["commit", "-m", message]);
  return execFileSync("git", ["rev-parse", "HEAD"], { encoding: "utf8" }).trim();
}

/**
 * Patch a reference in the git module's namespace, like `unittest.mock.patch`.
 *
 * @param {string} name The reference name.
 * @param {*} implementation The replacement.
 * @returns {{calls: Array, restore: Function}} The recorded calls.
 */
function patchRef(name, implementation) {
  const calls = [];
  const original = refs[name];
  refs[name] = (...args) => {
    calls.push(args);
    if (implementation === null) return undefined;
    return implementation(...args);
  };
  return { calls, restore: () => (refs[name] = original) };
}

describe("TestGit", () => {
  // Tests related to Git.
  describe("TestIsAvailable", () => {
    // Tests related to Git.is_available.
    test("test_recognizes_a_git_repo", () => {
      // Should return true if git is available, and it is a git repo.
      const repoPath = gitRepo();
      const gitInstance = new Git(scmConfigFixture());
      insideDir(repoPath, () => {
        assert.equal(gitInstance.isAvailable(), true);
      });
    });

    test("test_recognizes_not_a_git_repo", () => {
      // Should return false if it is not a git repo.
      const tmp = tmpPath();
      const gitInstance = new Git(scmConfigFixture());
      insideDir(tmp, () => {
        assert.equal(gitInstance.isAvailable(), false);
      });
    });
  });

  describe("TestLatestTagInfo", () => {
    // Test for the Git.latest_tag_info() function.
    test("test_returns_default_if_not_available", () => {
      // If git is not available, it returns the default LatestTagInfo object, with all None values.
      const tmp = tmpPath();
      const gitInstance = new Git(scmConfigFixture());
      const expected = new LatestTagInfo();

      const info = insideDir(tmp, () => gitInstance.latestTagInfo());

      assert.deepEqual(
        {
          commitSha: info.commitSha,
          shortCommitSha: info.shortCommitSha,
          distanceToLatestTag: info.distanceToLatestTag,
          currentVersion: info.currentVersion,
          currentTag: info.currentTag,
          branchName: info.branchName,
          shortBranchName: info.shortBranchName,
          repositoryRoot: info.repositoryRoot,
          dirty: info.dirty,
        },
        {
          commitSha: expected.commitSha,
          shortCommitSha: expected.shortCommitSha,
          distanceToLatestTag: expected.distanceToLatestTag,
          currentVersion: expected.currentVersion,
          currentTag: expected.currentTag,
          branchName: expected.branchName,
          shortBranchName: expected.shortBranchName,
          repositoryRoot: expected.repositoryRoot,
          dirty: expected.dirty,
        },
      );
    });

    test("test_returns_correct_commit_and_tag_info", () => {
      // Should return information that it is a git repo.
      const repoPath = gitRepo();
      const gitInstance = new Git(scmConfigFixture());
      const tagPrefix = "app/";
      const readme = path.join(repoPath, "readme.md");
      fs.writeFileSync(readme, "");
      gitInstance.config.tagName = `${tagPrefix}{{new_version}}`.replace("{{new_version}}", "{new_version}");

      const tagInfo = insideDir(repoPath, () => {
        commitReadme("first");
        tag(`${tagPrefix}0.1.0`, false, "bumpversion");
        return gitInstance.latestTagInfo();
      });

      assert.notEqual(tagInfo.commitSha, null);
      assert.equal(tagInfo.currentVersion, "0.1.0");
      assert.equal(tagInfo.currentTag, `${tagPrefix}0.1.0`);
      assert.equal(tagInfo.distanceToLatestTag, 0);
      assert.equal(tagInfo.branchName, "main");
      assert.equal(tagInfo.shortBranchName, "main");
      assert.equal(tagInfo.repositoryRoot, repoPath);
      assert.equal(tagInfo.dirty, false);
    });
  });

  describe("TestGitAddPath", () => {
    // Tests for the add_path method in the Git class.
    test("test_valid_subpath_is_added", () => {
      // A path that is a subpath of the repository root should be added.
      const tmp = tmpPath();
      const repositoryRoot = path.join(tmp, "repository");
      fs.mkdirSync(repositoryRoot);
      const pathToAdd = path.join(repositoryRoot, "file.txt");
      const gitInstance = new Git(scmConfigFixture());

      const runMock = patchRef("runCommand", null);
      const subpathMock = patchRef("isSubpath", () => true);
      try {
        // Set the repository root on the returned tag info.
        const originalLatestTagInfo = Git.prototype.latestTagInfo;
        Git.prototype.latestTagInfo = () => ({ repositoryRoot });
        try {
          insideDir(repositoryRoot, () => gitInstance.addPath(pathToAdd));
        } finally {
          Git.prototype.latestTagInfo = originalLatestTagInfo;
        }
        assert.equal(runMock.calls.length, 1);
        assert.deepEqual(runMock.calls[0], [["git", "add", "--update", "file.txt"]]);
      } finally {
        runMock.restore();
        subpathMock.restore();
      }
    });

    test("test_invalid_subpath_is_not_added", () => {
      // A path that is not a subpath of the repository root should not be added.
      const tmp = tmpPath();
      const repositoryRoot = path.join(tmp, "repository");
      fs.mkdirSync(repositoryRoot);
      const pathToAdd = path.join(repositoryRoot, "file.txt");
      const gitInstance = new Git(scmConfigFixture());

      const runMock = patchRef("runCommand", null);
      const subpathMock = patchRef("isSubpath", () => false);
      const originalLatestTagInfo = Git.prototype.latestTagInfo;
      Git.prototype.latestTagInfo = () => ({ repositoryRoot });
      try {
        gitInstance.addPath(pathToAdd);
        assert.equal(runMock.calls.length, 0);
      } finally {
        Git.prototype.latestTagInfo = originalLatestTagInfo;
        runMock.restore();
        subpathMock.restore();
      }
    });

    test("test_raises_error_on_command_failure", () => {
      // If the git command fails, a BumpVersionError should be raised.
      const tmp = tmpPath();
      const repositoryRoot = path.join(tmp, "repository");
      fs.mkdirSync(repositoryRoot);
      const pathToAdd = path.join(repositoryRoot, "file.txt");
      const gitInstance = new Git(scmConfigFixture());

      const runMock = patchRef(
        "runCommand",
        () => {
          throw new CalledProcessError(1, "git add");
        },
      );
      const subpathMock = patchRef("isSubpath", () => true);
      const originalLatestTagInfo = Git.prototype.latestTagInfo;
      Git.prototype.latestTagInfo = () => ({ repositoryRoot });
      try {
        insideDir(repositoryRoot, () => {
          assert.throws(() => gitInstance.addPath(pathToAdd), { name: "BumpVersionError" });
        });
      } finally {
        Git.prototype.latestTagInfo = originalLatestTagInfo;
        runMock.restore();
        subpathMock.restore();
      }
    });
  });
});

describe("TestGitCommitAndTag", () => {
  // Tests for the commit_and_tag() method.
  test("test_dry_run_skips_method", () => {
    // If dry_run is True, the method is short-circuited.
    const gitInstance = new Git(scmConfigFixture());
    const files = ["file1.txt", "file2.txt"];
    const context = { new_version: "1.0.0", new_major: "1", current_version: "0.1.0" };

    const addPathCalls = [];
    const commitCalls = [];
    const originalAddPath = Git.prototype.addPath;
    const originalCommit = Git.prototype.commit;
    Git.prototype.addPath = (...args) => addPathCalls.push(args);
    Git.prototype.commit = (...args) => commitCalls.push(args);
    const tagMock = patchRef("tag", null);
    const moveableTagMock = patchRef("moveableTag", null);
    try {
      gitInstance.commitAndTag(files, context, true);
      assert.equal(addPathCalls.length, 0);
      assert.equal(commitCalls.length, 0);
      assert.equal(tagMock.calls.length, 0);
      assert.equal(moveableTagMock.calls.length, 0);
    } finally {
      Git.prototype.addPath = originalAddPath;
      Git.prototype.commit = originalCommit;
      tagMock.restore();
      moveableTagMock.restore();
    }
  });

  test("test_commits_and_tags_when_configured", () => {
    // Does both commit and tag functions when they are configured.
    const gitInstance = new Git(scmConfigFixture());
    const files = ["file1.txt", "file2.txt"];
    const context = { new_version: "1.0.0", new_major: "1", current_version: "0.1.0" };
    gitInstance.config.moveableTags = ["v{new_major}"];
    gitInstance.config.tag = true;
    gitInstance.config.commit = true;

    const addPathCalls = [];
    const commitCalls = [];
    const originalAddPath = Git.prototype.addPath;
    const originalCommit = Git.prototype.commit;
    Git.prototype.addPath = (...args) => addPathCalls.push(args);
    Git.prototype.commit = (...args) => commitCalls.push(args);
    const tagMock = patchRef("tag", null);
    const moveableTagMock = patchRef("moveableTag", null);
    try {
      gitInstance.commitAndTag(files, context, false);
      assert.equal(addPathCalls.length, files.length);
      assert.ok(addPathCalls.some((call) => call[0] === "file1.txt"));
      assert.ok(addPathCalls.some((call) => call[0] === "file2.txt"));
      assert.deepEqual(commitCalls, [[context]]);
      assert.deepEqual(tagMock.calls, [["v1.0.0", false, "Bump version: 0.1.0 → 1.0.0"]]);
      assert.deepEqual(moveableTagMock.calls, [["v1"]]);
    } finally {
      Git.prototype.addPath = originalAddPath;
      Git.prototype.commit = originalCommit;
      tagMock.restore();
      moveableTagMock.restore();
    }
  });

  test("test_tags_when_commit_is_false", () => {
    // The method only tags when commit is False.
    const gitInstance = new Git(scmConfigFixture());
    const files = ["file1.txt"];
    const context = { new_version: "1.0.0", new_major: "1", current_version: "0.1.0" };
    gitInstance.config.moveableTags = ["v{new_major}"];
    gitInstance.config.commit = false;
    gitInstance.config.tag = true;

    const addPathCalls = [];
    const commitCalls = [];
    const originalAddPath = Git.prototype.addPath;
    const originalCommit = Git.prototype.commit;
    Git.prototype.addPath = (...args) => addPathCalls.push(args);
    Git.prototype.commit = (...args) => commitCalls.push(args);
    const tagMock = patchRef("tag", null);
    const moveableTagMock = patchRef("moveableTag", null);
    try {
      gitInstance.commitAndTag(files, context, false);
      assert.equal(addPathCalls.length, 0);
      assert.equal(commitCalls.length, 0);
      assert.deepEqual(tagMock.calls, [["v1.0.0", false, "Bump version: 0.1.0 → 1.0.0"]]);
      assert.deepEqual(moveableTagMock.calls, [["v1"]]);
    } finally {
      Git.prototype.addPath = originalAddPath;
      Git.prototype.commit = originalCommit;
      tagMock.restore();
      moveableTagMock.restore();
    }
  });

  test("test_commits_when_tag_is_false", () => {
    // The method only commits when tag is False.
    const gitInstance = new Git(scmConfigFixture());
    const files = ["file1.txt"];
    const context = { new_version: "1.0.0", new_major: "1", current_version: "0.1.0" };
    gitInstance.config.moveableTags = ["v{new_major}"];
    gitInstance.config.tag = false;
    gitInstance.config.commit = true;

    const addPathCalls = [];
    const commitCalls = [];
    const originalAddPath = Git.prototype.addPath;
    const originalCommit = Git.prototype.commit;
    Git.prototype.addPath = (...args) => addPathCalls.push(args);
    Git.prototype.commit = (...args) => commitCalls.push(args);
    const tagMock = patchRef("tag", null);
    const moveableTagMock = patchRef("moveableTag", null);
    try {
      gitInstance.commitAndTag(files, context, false);
      assert.deepEqual(addPathCalls, [["file1.txt"]]);
      assert.deepEqual(commitCalls, [[context]]);
      assert.equal(tagMock.calls.length, 0);
      assert.equal(moveableTagMock.calls.length, 0);
    } finally {
      Git.prototype.addPath = originalAddPath;
      Git.prototype.commit = originalCommit;
      tagMock.restore();
      moveableTagMock.restore();
    }
  });

  test("test_pushes_tag_when_push_tag_is_true", () => {
    // The method pushes the tag to origin when push_tag is True.
    const gitInstance = new Git(scmConfigFixture());
    const files = ["file1.txt"];
    const context = { new_version: "1.0.0", new_major: "1", current_version: "0.1.0" };
    gitInstance.config.tag = true;
    gitInstance.config.pushTag = true;

    const pushRemoteMock = patchRef("pushRemote", null);
    const tagMock = patchRef("tag", null);
    try {
      gitInstance.commitAndTag(files, context, false);
      assert.deepEqual(pushRemoteMock.calls, [["origin", "v1.0.0"]]);
    } finally {
      pushRemoteMock.restore();
      tagMock.restore();
    }
  });

  test("test_does_not_push_tag_when_push_tag_is_false", () => {
    // The method does not push the tag when push_tag is False.
    const gitInstance = new Git(scmConfigFixture());
    const files = ["file1.txt"];
    const context = { new_version: "1.0.0", new_major: "1", current_version: "0.1.0" };
    gitInstance.config.tag = true;
    gitInstance.config.pushTag = false;

    const pushRemoteMock = patchRef("pushRemote", null);
    const tagMock = patchRef("tag", null);
    try {
      gitInstance.commitAndTag(files, context, false);
      assert.equal(pushRemoteMock.calls.length, 0);
    } finally {
      pushRemoteMock.restore();
      tagMock.restore();
    }
  });
});

describe("TestRevisionInfo", () => {
  // Tests for the revision_info function.
  test("test_returns_correct_data", () => {
    // Should return the correct branch name and repository root.
    const repoPath = gitRepo();
    const result = insideDir(repoPath, () => revisionInfo());

    assert.equal(result.branch_name, "main");
    assert.equal(result.short_branch_name, "main");
    assert.equal(result.repository_root, repoPath);
  });

  test("test_detached_head_keeps_repository_root", () => {
    // A detached HEAD has no branch name, but the repository root is still returned.
    const repoPath = gitRepo();
    const result = insideDir(repoPath, () => {
      fs.writeFileSync(path.join(repoPath, "readme.md"), "hello");
      runCommand(["git", "add", "readme.md"]);
      runCommand(["git", "commit", "-m", "first"]);
      runCommand(["git", "checkout", "--detach"]);
      return revisionInfo();
    });

    assert.equal(result.branch_name, "");
    assert.equal(result.short_branch_name, "");
    assert.equal(result.repository_root, repoPath);
  });

  test("test_returns_empty_data_on_git_command_error", () => {
    // Outside a repository, the branch name and repository root should be empty.
    const tmp = tmpPath();
    const runMock = patchRef(
      "runCommand",
      () => {
        throw new CalledProcessError(1, "git");
      },
    );
    try {
      const result = insideDir(tmp, () => revisionInfo());
      assert.equal(result.branch_name, null);
      assert.equal(result.short_branch_name, null);
      assert.equal(result.repository_root, null);
    } finally {
      runMock.restore();
    }
  });

  for (const [branchName, expected, id] of [
    ["feature/add-very-long-branch-name-testing", "featureaddverylongbr", "long branch name"],
    ["feat/add(#34)Special", "featadd34special", "branch name with special characters"],
  ]) {
    test(`test_short_branch_name_logic[${id}]`, () => {
      // Long branch names should be shortened to 20 characters.
      const repoPath = gitRepo();
      const result = insideDir(repoPath, () => {
        runCommand(["git", "checkout", "-b", branchName]);
        return revisionInfo();
      });

      assert.equal(result.branch_name, branchName);
      assert.equal(result.short_branch_name, expected);
    });
  }
});

describe("TestMoveableTag", () => {
  // Tests for the moveable_tag function.
  test("test_deletes_remote_tag_before_push", () => {
    // Moveable tags should delete remote tag and then push without force.
    const runMock = patchRef("runCommand", () => ({ stdout: "origin\n" }));
    try {
      moveableTag("v1");

      assert.deepEqual(runMock.calls, [
        [["git", "tag", "-f", "v1"]],
        [["git", "remote"]],
        [["git", "push", "--delete", "origin", "v1"]],
        [["git", "remote"]],
        [["git", "push", "origin", "v1"]],
      ]);
    } finally {
      runMock.restore();
    }
  });

  test("test_missing_remote_tag_delete_is_ignored", () => {
    // Missing remote tag during delete should not block the subsequent push.
    const results = [
      { stdout: "origin\n" },
      { stdout: "origin\n" },
      new CalledProcessError(1, "git push --delete origin v1", "", "error: unable to delete 'v1': remote ref does not exist"),
      { stdout: "origin\n" },
      { stdout: "" },
    ];
    let idx = 0;
    const runMock = patchRef("runCommand", () => {
      const result = results[idx];
      idx += 1;
      if (result instanceof Error) throw result;
      return result;
    });
    try {
      moveableTag("v1");

      assert.deepEqual(runMock.calls, [
        [["git", "tag", "-f", "v1"]],
        [["git", "remote"]],
        [["git", "push", "--delete", "origin", "v1"]],
        [["git", "remote"]],
        [["git", "push", "origin", "v1"]],
      ]);
    } finally {
      runMock.restore();
    }
  });

  test("test_delete_failure_raises_error", () => {
    // Unexpected delete failures should raise BumpVersionError.
    const results = [
      { stdout: "origin\n" },
      { stdout: "origin\n" },
      new CalledProcessError(1, "git push --delete origin v1", "", "remote: permission denied"),
    ];
    let idx = 0;
    const runMock = patchRef("runCommand", () => {
      const result = results[idx];
      idx += 1;
      if (result instanceof Error) throw result;
      return result;
    });
    try {
      assert.throws(() => moveableTag("v1"), { name: "BumpVersionError" });
    } finally {
      runMock.restore();
    }
  });

  test("test_moves_tags", () => {
    // Tag moves to subsequent commit.
    const repoPath = gitRepo();
    const readme = path.join(repoPath, "readme.md");
    fs.writeFileSync(readme, "");

    insideDir(repoPath, () => {
      const firstSha = commitReadme("first");
      moveableTag("v1");

      fs.writeFileSync(readme, "ping");
      const secondSha = commitReadme("second");
      moveableTag("v1");

      const v1Sha = getCommitSha("v1");

      assert.equal(v1Sha, secondSha);
      assert.notEqual(v1Sha, firstSha);
    });
  });
});

describe("TestAssertNonDirty", () => {
  // Tests for the Git.assert_nondirty() function.
  test("test_does_nothing_when_not_dirty", () => {
    // If the git repo is clean, assert_nondirty should do nothing.
    const repoPath = gitRepo();
    insideDir(repoPath, () => {
      assertNondirty();
    });
  });

  test("test_raises_error_when_dirty", () => {
    // If the git repo has modified files, assert_nondirty should return false.
    const repoPath = gitRepo();
    fs.writeFileSync(path.join(repoPath, "readme.md"), "");
    assert.throws(
      () =>
        insideDir(repoPath, () => {
          execFileSync("git", ["add", "readme.md"], { stdio: "ignore" });
          assertNondirty();
        }),
      { name: "DirtyWorkingDirectoryError" },
    );
  });

  test("test_ignores_dirty_files_matching_allow_dirty_files", () => {
    // Modified files matching an `allow_dirty_files` pattern do not make the repo dirty.
    const repoPath = gitRepo();
    insideDir(repoPath, () => {
      fs.writeFileSync(path.join(repoPath, "CHANGELOG.md"), "");
      fs.mkdirSync(path.join(repoPath, "docs"));
      fs.writeFileSync(path.join(repoPath, "docs", "notes.md"), "");
      execFileSync("git", ["add", "."]);
      assertNondirty(["CHANGELOG.md", "docs/*"]);
    });
  });

  test("test_reports_only_files_not_matching_allow_dirty_files", () => {
    // Files that do not match `allow_dirty_files` still make the repo dirty and are the only ones listed.
    const repoPath = gitRepo();
    assert.throws(
      () =>
        insideDir(repoPath, () => {
          fs.writeFileSync(path.join(repoPath, "readme.md"), "");
          fs.writeFileSync(path.join(repoPath, "CHANGELOG.md"), "");
          execFileSync("git", ["add", "."]);
          assertNondirty(["CHANGELOG.md"]);
        }),
      (err) => {
        assert.equal(err.name, "DirtyWorkingDirectoryError");
        assert.ok(err.message.includes("readme.md"));
        assert.ok(!err.message.includes("CHANGELOG.md"));
        return true;
      },
    );
  });

  test("test_rename_is_ignored_only_when_both_paths_match", () => {
    // A rename from a protected file to an allowed name is still dirty.
    const repoPath = gitRepo();
    fs.writeFileSync(path.join(repoPath, "readme.md"), `${"some text\n".repeat(5)}`);
    insideDir(repoPath, () => {
      commitReadme("first");
      execFileSync("git", ["mv", "readme.md", "CHANGELOG.md"]);
      assert.throws(() => assertNondirty(["CHANGELOG.md"]), { name: "DirtyWorkingDirectoryError" });
      assertNondirty(["readme.md", "CHANGELOG.md"]);
    });
  });
});

describe("TestCommitInfo", () => {
  // Tests for the commit_info function.
  test("test_returns_correct_structure", () => {
    // Test that the returned dictionary has the correct structure.
    const scmConfig = scmConfigFixture();
    const repoPath = gitRepo();
    fs.writeFileSync(path.join(repoPath, "readme.md"), "");

    const result = insideDir(repoPath, () => {
      commitReadme("first");
      tag("v1.0.0");
      return commitInfo(scmConfig);
    });

    assert.equal(typeof result, "object");
    assert.ok("dirty" in result);
    assert.ok("commit_sha" in result);
    assert.ok("distance_to_latest_tag" in result);
    assert.ok("current_version" in result);
    assert.ok("current_tag" in result);
  });

  test("test_detects_dirty_repo", () => {
    // Test that the function detects a dirty repository.
    const scmConfig = scmConfigFixture();
    const repoPath = gitRepo();
    fs.writeFileSync(path.join(repoPath, "readme.md"), "");

    const result = insideDir(repoPath, () => {
      commitReadme("first");
      const tagName = scmConfig.tagName.replace("{new_version}", "1.0.0");
      tag(tagName);
      fs.writeFileSync(path.join(repoPath, "readme.md"), "ping");
      runCommand(["git", "add", path.join(repoPath, "readme.md")]);
      return commitInfo(scmConfig);
    });

    assert.equal(result.dirty, true);
  });

  test("test_commit_info_handles_clean_repo", () => {
    // Test that the function correctly identifies a clean repository.
    const runMock = patchRef("runCommand", () => ({ stdout: "v1.0.0-0-gabcd1234\n" }));
    try {
      const config = { tagName: "{new_version}", getVersionFromTag: () => null };

      const result = commitInfo(config);

      assert.equal(result.dirty, false);
    } finally {
      runMock.restore();
    }
  });

  test("test_commit_info_parses_commit_sha_correctly", () => {
    // Test that the commit SHA is correctly parsed.
    const runMock = patchRef("runCommand", () => ({ stdout: "v1.0.0-5-gabcd1234\n" }));
    try {
      const config = { tagName: "{new_version}", getVersionFromTag: () => null };

      const result = commitInfo(config);

      assert.equal(result.commit_sha, "abcd1234");
    } finally {
      runMock.restore();
    }
  });

  test("test_commit_info_parses_short_commit_sha_correctly", () => {
    // Test that the short commit SHA is correctly parsed.
    const runMock = patchRef("runCommand", () => ({ stdout: "v1.0.0-5-gabcd1234\n" }));
    try {
      const config = { tagName: "{new_version}", getVersionFromTag: () => null };

      const result = commitInfo(config);

      assert.equal(result.short_commit_sha, "abcd123");
    } finally {
      runMock.restore();
    }
  });

  test("test_commit_info_calculates_distance_to_latest_tag", () => {
    // Test that the function correctly calculates the distance to the latest tag.
    const runMock = patchRef("runCommand", () => ({ stdout: "v1.0.0-3-gabcd1234\n" }));
    try {
      const config = { tagName: "{new_version}", getVersionFromTag: () => null };

      const result = commitInfo(config);

      assert.equal(result.distance_to_latest_tag, 3);
    } finally {
      runMock.restore();
    }
  });

  test("test_commit_info_parses_current_tag_correctly", () => {
    // Test that the current tag is correctly parsed.
    const runMock = patchRef("runCommand", () => ({ stdout: "v1.0.0-0-gabcd1234\n" }));
    try {
      const config = { tagName: "{new_version}", getVersionFromTag: () => null };

      const result = commitInfo(config);

      assert.equal(result.current_tag, "v1.0.0");
    } finally {
      runMock.restore();
    }
  });

  test("test_commit_info_calls_get_version_from_tag", () => {
    // Test that the function calls get_version_from_tag with the correct arguments.
    const calls = [];
    const runMock = patchRef("runCommand", () => ({ stdout: "v1.0.0-0-gabcd1234\n" }));
    try {
      const config = {
        tagName: "{new_version}",
        getVersionFromTag: (...args) => {
          calls.push(args);
        },
      };

      commitInfo(config);

      assert.deepEqual(calls, [["v1.0.0"]]);
    } finally {
      runMock.restore();
    }
  });

  test("test_commit_info_handles_subprocess_error", () => {
    // Test that the function handles subprocess errors gracefully.
    const runMock = patchRef(
      "runCommand",
      () => {
        throw new CalledProcessError(1, "git describe");
      },
    );
    try {
      const config = { tagName: "{new_version}", getVersionFromTag: () => null };

      const result = commitInfo(config);

      assert.equal(result.dirty, null);
      assert.equal(result.commit_sha, null);
      assert.equal(result.distance_to_latest_tag, 0);
      assert.equal(result.current_version, null);
      assert.equal(result.current_tag, null);
    } finally {
      runMock.restore();
    }
  });
});
