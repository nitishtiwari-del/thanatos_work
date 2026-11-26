/**
 * Tests for the bump module, ported from `tests/test_bump.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const bump = require("../lib/bumpversion/bump.js");
const { cli } = require("../lib/bumpversion/cli.js");
const { getConfiguration, DEFAULTS } = require("../lib/bumpversion/config/index.js");
const configFilesModule = require("../lib/bumpversion/config/files.js");
const { ConfigurationError, VersionNotFoundError } = require("../lib/bumpversion/exceptions.js");
const filesModule = require("../lib/bumpversion/files.js");
const { ConfiguredFile } = filesModule;
const { SCMConfig, SCMInfo } = require("../lib/bumpversion/scm/models.js");
const { runCommand } = require("../lib/bumpversion/utils.js");
const {
  assert,
  assertRaises,
  fixturesPath,
  getConfigData,
  gitRepo,
  insideDir,
  patchRef,
  tmpPath,
} = require("./helpers.js");
const { invokeInProcess } = require("./runner.js");

/**
 * The mock context fixture, like `mock_context`.
 *
 * @returns {object} The context.
 */
function mockContext() {
  return { current_version: "1.2.3", new_version: "1.2.4" };
}

/**
 * The SCMConfig fixture, like `scm_config`.
 *
 * @returns {SCMConfig} The configuration.
 */
function scmConfig() {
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
 * A mock that records calls to a function, like `MagicMock`.
 *
 * @returns {{calls: Array, fn: Function}} The recorded calls and the function.
 */
function mockFn() {
  const calls = [];
  const fn = (...args) => {
    calls.push(args);
  };
  return { calls, fn };
}

describe("TestGetNextVersion", () => {
  // Tests for the get_next_version function.

  test("test_passing_a_new_version_should_override_a_version_part", () => {
    // Passing a new version should return that version, even if a version part is provided.
    // Arrange
    const dir = tmpPath();
    insideDir(dir, () => {
      const [conf, versionConfig, currentVersion] = getConfigData({ current_version: "0.1.0" });
      const versionPart = "patch";
      const newVersion = "1.2.3";
      const expectedNextVersion = versionConfig.parse("1.2.3");

      // Act
      const actualNextVersion = bump.getNextVersion(currentVersion, conf, versionPart, newVersion);

      // Assert
      assert.ok(actualNextVersion.equals(expectedNextVersion));
    });
  });

  test("test_passing_version_part_should_increment_part", () => {
    // If a version part is provided, it should return the increment of that part.
    // Arrange
    const [conf, versionConfig, currentVersion] = getConfigData({ current_version: "0.1.0" });
    const versionPart = "major";
    const newVersion = null;
    const expectedNextVersion = versionConfig.parse("1.0.0");

    // Act
    const actualNextVersion = bump.getNextVersion(currentVersion, conf, versionPart, newVersion);

    // Assert
    assert.ok(actualNextVersion.equals(expectedNextVersion));
  });

  test("test_passing_no_arguments_raises_error", () => {
    // If no arguments are provided, an error should be raised.
    // Arrange
    const currentVersion = mockFn().fn;
    const conf = mockFn().fn;
    const versionPart = null;
    const newVersion = null;

    // Act/Assert
    assert.throws(() => bump.getNextVersion(currentVersion, conf, versionPart, newVersion), ConfigurationError);
  });
});

describe("TestDoBump", () => {
  // Tests for the do_bump function.

  test("test_passing_version_part_increments_part", () => {
    // If a version part is provided, and no new version, it should increment that part.
    // Arrange
    const versionPart = "major";
    const newVersion = null;
    const [conf, , currentVersion] = getConfigData({
      current_version: "1.2.3",
      files: [{ filename: "foo.txt" }, { filename: "bar.txt" }],
    });
    conf.scmInfo = new SCMInfo(scmConfig());
    const dryRun = false;

    const modifyRef = patchRef(filesModule, "modifyFiles", null);
    const updateRef = patchRef(configFilesModule, "updateConfigFile", null);

    // Act
    try {
      bump.doBump(versionPart, newVersion, conf, null, dryRun);
    } finally {
      modifyRef.restore();
      updateRef.restore();
    }

    // Assert
    assert.equal(modifyRef.calls.length, 1);
    assert.equal(updateRef.calls.length, 1);
    assert.deepEqual(
      new Set(modifyRef.calls[0][0].map((f) => f.fileChange.filename)),
      new Set(["foo.txt", "bar.txt"]),
    );
    const [configFile, updatedConf, oldVersion, nextVersion, , dry] = updateRef.calls[0];
    assert.equal(configFile, null);
    assert.equal(updatedConf, conf);
    assert.ok(oldVersion.equals(currentVersion));
    assert.ok(nextVersion.equals(currentVersion.bump(versionPart)));
    assert.equal(dry, false);
  });

  test("test_passing_new_version_sets_version", () => {
    // If a new version is provided, it should set the version to that new version.
    // Arrange
    const versionPart = null;
    const newVersion = "2.0.0";
    const [conf, versionConfig, currentVersion] = getConfigData({
      current_version: "1.2.3",
    });
    conf.scmInfo = new SCMInfo(scmConfig());
    const dryRun = true;

    const modifyRef = patchRef(filesModule, "modifyFiles", null);
    const updateRef = patchRef(configFilesModule, "updateConfigFile", null);

    // Act
    try {
      bump.doBump(versionPart, newVersion, conf, null, dryRun);
    } finally {
      modifyRef.restore();
      updateRef.restore();
    }

    // Assert
    assert.equal(modifyRef.calls.length, 1);
    assert.deepEqual(modifyRef.calls[0][0], []);
    assert.ok(modifyRef.calls[0][1].equals(currentVersion));
    assert.ok(modifyRef.calls[0][2].equals(versionConfig.parse(newVersion)));

    assert.equal(updateRef.calls.length, 1);
    const [configFile, updatedConf, oldVersion, nextVersion, , dry] = updateRef.calls[0];
    assert.equal(configFile, null);
    assert.equal(updatedConf, conf);
    assert.ok(oldVersion.equals(currentVersion));
    assert.ok(nextVersion.equals(versionConfig.parse(newVersion)));
    assert.equal(dry, dryRun);
  });

  test("test_doesnt_commit_if_modify_error", () => {
    // If there is an error modifying a file, the commit should not happen.
    // Arrange
    const dir = tmpPath();
    fs.writeFileSync(path.join(dir, "setup.py"), "", "utf8");
    fs.mkdirSync(path.join(dir, "bumpversion"), { recursive: true });
    fs.writeFileSync(path.join(dir, "bumpversion", "__init__.py"), "", "utf8");
    const destConfigPath = path.join(dir, "pyproject.toml");
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), destConfigPath);
    const versionPart = "patch";

    const commitRef = patchRef(bump, "commitAndTag", null);
    const updateRef = patchRef(configFilesModule, "updateConfigFile", null);

    // Act
    try {
      insideDir(dir, () => {
        const conf = getConfiguration(destConfigPath);
        assert.throws(() => bump.doBump(versionPart, null, conf), VersionNotFoundError);
      });
    } finally {
      commitRef.restore();
      updateRef.restore();
    }

    // Assert
    assert.equal(commitRef.calls.length, 0);
    assert.equal(updateRef.calls.length, 0);
  });

  test("test_modify_error_leaves_files_and_config_current_version_untouched", () => {
    // If a file cannot be changed, no file and not the config's current_version is changed.
    // Arrange
    const dir = tmpPath();
    const versionPath = path.join(dir, "VERSION");
    fs.writeFileSync(versionPath, "1.2.3", "utf8");
    const changelogPath = path.join(dir, "CHANGELOG.md");
    fs.writeFileSync(changelogPath, "# 1.2.3\n", "utf8");
    const configPath = path.join(dir, ".bumpversion.toml");
    const configContent = [
      "[tool.bumpversion]",
      'current_version = "1.2.3"',
      "",
      "[[tool.bumpversion.files]]",
      'filename = "VERSION"',
      "",
      "[[tool.bumpversion.files]]",
      'filename = "CHANGELOG.md"',
      'search = "# Unreleased"',
      'replace = "# {new_version}"',
      "",
    ].join("\n");
    fs.writeFileSync(configPath, configContent, "utf8");

    // Act
    insideDir(dir, () => {
      const conf = getConfiguration(configPath);
      assert.throws(() => bump.doBump("patch", null, conf, configPath), VersionNotFoundError);
    });

    // Assert
    assert.equal(fs.readFileSync(versionPath, "utf8"), "1.2.3");
    assert.equal(fs.readFileSync(changelogPath, "utf8"), "# 1.2.3\n");
    assert.equal(fs.readFileSync(configPath, "utf8"), configContent);
  });

  test("test_when_new_equals_current_nothing_happens", () => {
    // When the new version is the same as the current version, nothing should happen.
    // Arrange
    const versionPart = null;
    const newVersion = "1.2.3";

    const modifyRef = patchRef(filesModule, "modifyFiles", null);
    const updateRef = patchRef(configFilesModule, "updateConfigFile", null);

    // Act
    const dir = tmpPath();
    try {
      insideDir(dir, () => {
        const [conf] = getConfigData({ current_version: "1.2.3" });
        bump.doBump(versionPart, newVersion, conf);
      });
    } finally {
      modifyRef.restore();
      updateRef.restore();
    }

    // Assert
    assert.equal(modifyRef.calls.length, 0);
    assert.equal(updateRef.calls.length, 0);
  });

  test("test_passing_no_arguments_raises_error", () => {
    // If no arguments are provided, an error should be raised.
    // Arrange
    const versionPart = null;
    const newVersion = null;
    const [conf] = getConfigData({ current_version: "1.2.3" });
    conf.scmInfo = new SCMInfo(scmConfig());
    const dryRun = false;

    // Act/Assert
    assert.throws(() => bump.doBump(versionPart, newVersion, conf, null, dryRun), ConfigurationError);
  });

  test("test_includes_files_with_include_bumps", () => {
    // Files that have include_bumps are included when those bumps happen.
    // Arrange
    const newVersion = null;
    const [conf] = getConfigData({
      current_version: "1.2.3",
      files: [{ filename: "foo.txt", include_bumps: ["major", "minor"] }, { filename: "bar.txt" }],
    });
    conf.scmInfo = new SCMInfo(scmConfig());
    const dryRun = false;

    const modifyRef = patchRef(filesModule, "modifyFiles", null);
    const updateRef = patchRef(configFilesModule, "updateConfigFile", null);

    // Act
    try {
      bump.doBump("patch", newVersion, conf, null, dryRun);
      // Assert
      assert.deepEqual(
        new Set(modifyRef.calls[0][0].map((f) => f.fileChange.filename)),
        new Set(["bar.txt"]),
      );

      bump.doBump("minor", newVersion, conf, null, dryRun);
      // Assert
      assert.deepEqual(
        new Set(modifyRef.calls[modifyRef.calls.length - 1][0].map((f) => f.fileChange.filename)),
        new Set(["foo.txt", "bar.txt"]),
      );
    } finally {
      modifyRef.restore();
      updateRef.restore();
    }
  });

  test("test_excludes_files_with_exclude_bumps", () => {
    // Files that have exclude_bumps are excluded when those bumps happen.
    // Arrange
    const newVersion = null;
    const [conf] = getConfigData({
      current_version: "1.2.3",
      files: [{ filename: "foo.txt", exclude_bumps: ["patch"] }, { filename: "bar.txt" }],
    });
    conf.scmInfo = new SCMInfo(scmConfig());
    const dryRun = false;

    const modifyRef = patchRef(filesModule, "modifyFiles", null);
    const updateRef = patchRef(configFilesModule, "updateConfigFile", null);

    // Act
    try {
      bump.doBump("patch", newVersion, conf, null, dryRun);
      // Assert
      assert.deepEqual(
        new Set(modifyRef.calls[0][0].map((f) => f.fileChange.filename)),
        new Set(["bar.txt"]),
      );

      bump.doBump("minor", newVersion, conf, null, dryRun);
      // Assert
      assert.deepEqual(
        new Set(modifyRef.calls[modifyRef.calls.length - 1][0].map((f) => f.fileChange.filename)),
        new Set(["foo.txt", "bar.txt"]),
      );
    } finally {
      modifyRef.restore();
      updateRef.restore();
    }
  });
});

describe("TestCommitAndTag", () => {
  // Tests for the commit_and_tag function.

  test("test_does_nothing_if_no_scm_tool", () => {
    // If there is no SCM tool, nothing should happen.
    // Arrange
    const [conf] = getConfigData({
      current_version: "1.2.3",
    });
    conf.scmInfo = new SCMInfo(scmConfig());
    conf.scmInfo.tool = null;
    const commitAndTag = mockFn();
    conf.scmInfo.commitAndTag = commitAndTag.fn;

    // Act
    bump.commitAndTag(conf, null, [], mockContext(), false);

    // Assert
    assert.equal(commitAndTag.calls.length, 0);
  });

  test("test_calls_scm_tool_commit_and_tag_with_files", () => {
    // When there is an SCM tool, the files should be passed to the SCM tool.
    // Arrange
    const [conf, versionConfig] = getConfigData({
      current_version: "1.2.3",
      files: [{ filename: "foo.txt" }, { filename: "bar.txt" }],
    });
    const commitAndTag = mockFn();
    conf.scmInfo = { tool: {}, commitAndTag: commitAndTag.fn };
    const configuredFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

    // Act
    bump.commitAndTag(conf, null, configuredFiles, mockContext(), false);

    // Assert
    assert.equal(commitAndTag.calls.length, 1);
    assert.deepEqual(new Set(commitAndTag.calls[0][0]), new Set(["foo.txt", "bar.txt"]));
  });

  test("test_includes_config_file_in_files", () => {
    // If the config file is passed to commit_and_tag, it should be included in the files list.
    // Arrange
    const [conf, versionConfig] = getConfigData({
      current_version: "1.2.3",
      files: [{ filename: "foo.txt" }, { filename: "bar.txt" }],
    });
    const commitAndTag = mockFn();
    conf.scmInfo = { tool: {}, commitAndTag: commitAndTag.fn };
    const configuredFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

    // Act
    bump.commitAndTag(conf, "pyproject.toml", configuredFiles, mockContext(), false);

    // Assert
    assert.equal(commitAndTag.calls.length, 1);
    assert.deepEqual(new Set(commitAndTag.calls[0][0]), new Set(["foo.txt", "bar.txt", "pyproject.toml"]));
  });
});

test("test_key_path_required_for_toml_change", () => {
  // If the key_path is not provided, the toml file should use standard search and replace.
  // Arrange
  const dir = tmpPath();
  const configPath = path.join(dir, "pyproject.toml");
  const configContent = [
    "",
    "[project]",
    'version = "0.1.26"',
    "",
    "[tool.bumpversion]",
    'current_version = "0.1.26"',
    "allow_dirty = true",
    "commit = true",
    "",
    "[[tool.bumpversion.files]]",
    'filename = "pyproject.toml"',
    'search = "version = \\"{current_version}\\""',
    'replace = "version = \\"{new_version}\\""',
    "",
    "[tool.othertool]",
    "bake_cookies = true",
    'ignore-words-list = "sugar, salt, flour"',
    "",
  ].join("\n");
  fs.writeFileSync(configPath, configContent, "utf8");

  // Act
  const result = insideDir(dir, () => invokeInProcess(cli, ["bump", "-vv", "minor"]));

  // Assert
  assert.equal(result.exitCode, 0, result.output);
  assert.equal(
    fs.readFileSync(configPath, "utf8"),
    [
      "",
      "[project]",
      'version = "0.2.0"',
      "",
      "[tool.bumpversion]",
      'current_version = "0.2.0"',
      "allow_dirty = true",
      "commit = true",
      "",
      "[[tool.bumpversion.files]]",
      'filename = "pyproject.toml"',
      'search = "version = \\"{current_version}\\""',
      'replace = "version = \\"{new_version}\\""',
      "",
      "[tool.othertool]",
      "bake_cookies = true",
      'ignore-words-list = "sugar, salt, flour"',
      "",
    ].join("\n"),
  );
});

describe("TestPep621Fallback", () => {
  // Tests around the PEP-621 fallback mechanism.

  test("test_uses_static_pep261_when_missing_current_version", () => {
    // If tool.bumpversion.current_version is not defined, but static project.version is, use that.
    // Arrange
    const dir = tmpPath();
    const configPath = path.join(dir, "pyproject.toml");
    const configContent = [
      "",
      "[project]",
      'version = "0.1.26"',
      "",
      "[tool.bumpversion]",
      "allow_dirty = true",
      "commit = true",
      "",
      "[tool.othertool]",
      "bake_cookies = true",
      'ignore-words-list = "sugar, salt, flour"',
      "",
      "[tool.other-othertool]",
      'version = "0.1.26"',
      "",
    ].join("\n");
    fs.writeFileSync(configPath, configContent, "utf8");

    // Act
    const result = insideDir(dir, () => invokeInProcess(cli, ["bump", "-vv", "minor"]));

    // Assert
    assert.equal(result.exitCode, 0, result.output);
    assert.equal(
      fs.readFileSync(configPath, "utf8"),
      [
        "",
        "[project]",
        'version = "0.2.0"',
        "",
        "[tool.bumpversion]",
        "allow_dirty = true",
        "commit = true",
        "",
        "[tool.othertool]",
        "bake_cookies = true",
        'ignore-words-list = "sugar, salt, flour"',
        "",
        "[tool.other-othertool]",
        'version = "0.1.26"',
        "",
      ].join("\n"),
    );
  });

  test("test_does_not_use_dynamic_pep621", () => {
    // A dynamic pep621 version is ignored, so when current_version is also missing, raise an error.
    // Arrange
    const dir = tmpPath();
    const configPath = path.join(dir, "pyproject.toml");
    const configContent = [
      "",
      "[project]",
      'dynamic = ["version"]',
      "",
      "[tool.bumpversion]",
      "allow_dirty = true",
      "commit = true",
      "",
      "[tool.othertool]",
      "bake_cookies = true",
      'ignore-words-list = "sugar, salt, flour"',
      "",
      "[tool.other-othertool]",
      'version = "0.1.26"',
      "",
    ].join("\n");
    fs.writeFileSync(configPath, configContent, "utf8");

    insideDir(dir, () => {
      assert.throws(() => getConfiguration(configPath), ConfigurationError);
    });
  });

  test("test_static_pep621_value_always_updated", () => {
    // Always update project.version if it is static.
    // Arrange
    const dir = tmpPath();
    const configPath = path.join(dir, "pyproject.toml");
    const configContent = [
      "",
      "[project]",
      'version = "0.1.26"',
      "",
      "[tool.bumpversion]",
      'current_version = "0.1.26"',
      "allow_dirty = true",
      "commit = true",
      "",
      "[tool.othertool]",
      "bake_cookies = true",
      'ignore-words-list = "sugar, salt, flour"',
      "",
      "[tool.other-othertool]",
      'version = "0.1.26"',
      "",
    ].join("\n");
    fs.writeFileSync(configPath, configContent, "utf8");

    // Act
    const result = insideDir(dir, () => invokeInProcess(cli, ["bump", "-vv", "minor"]));

    // Assert
    assert.equal(result.exitCode, 0, result.output);
    assert.equal(
      fs.readFileSync(configPath, "utf8"),
      [
        "",
        "[project]",
        'version = "0.2.0"',
        "",
        "[tool.bumpversion]",
        'current_version = "0.2.0"',
        "allow_dirty = true",
        "commit = true",
        "",
        "[tool.othertool]",
        "bake_cookies = true",
        'ignore-words-list = "sugar, salt, flour"',
        "",
        "[tool.other-othertool]",
        'version = "0.1.26"',
        "",
      ].join("\n"),
    );
  });

  test("test_dynamic_pep621_value_never_updated", () => {
    // Never update project.version if it is dynamic.
    // Arrange
    const dir = tmpPath();
    const configPath = path.join(dir, "pyproject.toml");
    const configContent = [
      "",
      "[project]",
      'dynamic = ["version"]',
      "",
      "[tool.bumpversion]",
      'current_version = "0.1.26"',
      "allow_dirty = true",
      "commit = true",
      "",
      "[tool.othertool]",
      "bake_cookies = true",
      'ignore-words-list = "sugar, salt, flour"',
      "",
      "[tool.other-othertool]",
      'version = "0.1.26"',
      "",
    ].join("\n");
    fs.writeFileSync(configPath, configContent, "utf8");

    // Act
    const result = insideDir(dir, () => invokeInProcess(cli, ["bump", "-vv", "minor"]));

    // Assert
    assert.equal(result.exitCode, 0, result.output);
    assert.equal(
      fs.readFileSync(configPath, "utf8"),
      [
        "",
        "[project]",
        'dynamic = ["version"]',
        "",
        "[tool.bumpversion]",
        'current_version = "0.2.0"',
        "allow_dirty = true",
        "commit = true",
        "",
        "[tool.othertool]",
        "bake_cookies = true",
        'ignore-words-list = "sugar, salt, flour"',
        "",
        "[tool.other-othertool]",
        'version = "0.1.26"',
        "",
      ].join("\n"),
    );
  });
});

test("test_changes_to_files_are_committed", () => {
  // Any files changed during the bump are committed.
  // Arrange
  const repo = gitRepo();
  const configPath = path.join(repo, ".bumpversion.toml");
  const configContent = [
    "",
    "[tool.bumpversion]",
    'current_version = "0.1.26"',
    'tag_name = "{new_version}"',
    "commit = true",
    "",
    "[[tool.bumpversion.files]]",
    'glob = "helm/charts/*/Chart.yaml"',
    "",
    "",
  ].join("\n");
  fs.writeFileSync(configPath, configContent, "utf8");
  const chartContents = ["", "appVersion: 0.1.26", "version: 0.1.26", "", ""].join("\n");
  const chart1Path = path.join(repo, "helm", "charts", "somechart", "Chart.yaml");
  const chart2Path = path.join(repo, "helm", "charts", "otherchart", "Chart.yaml");
  fs.mkdirSync(path.dirname(chart1Path), { recursive: true });
  fs.writeFileSync(chart1Path, chartContents, "utf8");
  fs.mkdirSync(path.dirname(chart2Path), { recursive: true });
  fs.writeFileSync(chart2Path, chartContents, "utf8");

  insideDir(repo, () => {
    runCommand(["git", "add", chart1Path, chart2Path, configPath]);
    runCommand(["git", "commit", "-m", "Initial commit"]);
    runCommand(["git", "tag", "0.1.26"]);
  });

  // Act
  const result = insideDir(repo, () => invokeInProcess(cli, ["bump", "-vv", "minor"]));

  // Assert
  assert.equal(result.exitCode, 0, result.output);
  assert.equal(
    fs.readFileSync(configPath, "utf8"),
    [
      "",
      "[tool.bumpversion]",
      'current_version = "0.2.0"',
      'tag_name = "{new_version}"',
      "commit = true",
      "",
      "[[tool.bumpversion.files]]",
      'glob = "helm/charts/*/Chart.yaml"',
      "",
      "",
    ].join("\n"),
  );
  const expectedChart = ["", "appVersion: 0.2.0", "version: 0.2.0", "", ""].join("\n");
  assert.equal(fs.readFileSync(chart1Path, "utf8"), expectedChart);
  assert.equal(fs.readFileSync(chart2Path, "utf8"), expectedChart);
  const status = insideDir(repo, () => runCommand(["git", "status", "--porcelain"]));
  assert.equal(status.stdout, "");
});

test("test_empty_files_config_is_ignored", () => {
  // An empty files config should be ignored.
  // Arrange
  const repo = gitRepo();
  const configPath = path.join(repo, ".bumpversion.toml");
  const configContent = [
    "",
    "[tool.bumpversion]",
    'current_version = "0.1.26"',
    'tag_name = "{new_version}"',
    "commit = true",
    "",
    "[[tool.bumpversion.files]]",
    "",
    "",
  ].join("\n");
  fs.writeFileSync(configPath, configContent, "utf8");

  insideDir(repo, () => {
    runCommand(["git", "add", configPath]);
    runCommand(["git", "commit", "-m", "Initial commit"]);
    runCommand(["git", "tag", "0.1.26"]);
  });

  // Act
  const result = insideDir(repo, () => invokeInProcess(cli, ["bump", "-vv", "minor"]));

  // Assert
  assert.equal(result.exitCode, 0, result.output);
});

test("test_changes_are_committed_on_a_detached_head", () => {
  // A CI checkout is usually a detached HEAD, the changed files must still be committed.
  // Arrange
  const repo = gitRepo();
  const configPath = path.join(repo, ".bumpversion.toml");
  const configContent = [
    "",
    "[tool.bumpversion]",
    'current_version = "0.1.26"',
    "commit = true",
    "",
  ].join("\n");
  fs.writeFileSync(configPath, configContent, "utf8");

  insideDir(repo, () => {
    runCommand(["git", "add", configPath]);
    runCommand(["git", "commit", "-m", "Initial commit"]);
    runCommand(["git", "checkout", "--detach"]);
  });

  // Act
  const result = insideDir(repo, () => invokeInProcess(cli, ["bump", "minor"]));

  // Assert
  assert.equal(result.exitCode, 0, result.output);
  assert.ok(fs.readFileSync(configPath, "utf8").includes('current_version = "0.2.0"'));
  const status = insideDir(repo, () => runCommand(["git", "status", "--porcelain"]));
  assert.equal(status.stdout, "");
  const subject = insideDir(repo, () => runCommand(["git", "log", "-1", "--format=%s"]));
  assert.equal(subject.stdout.trim(), "Bump version: 0.1.26 → 0.2.0");
});
