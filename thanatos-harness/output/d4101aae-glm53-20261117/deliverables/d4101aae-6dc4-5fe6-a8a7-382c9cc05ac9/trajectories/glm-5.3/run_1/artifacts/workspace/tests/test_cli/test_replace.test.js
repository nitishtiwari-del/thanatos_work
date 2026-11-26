/**
 * Tests for the replace CLI subcommand, ported from
 * `tests/test_cli/test_replace.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const { cli } = require("../../lib/bumpversion/cli.js");
const filesModule = require("../../lib/bumpversion/files.js");
const { invokeInProcess } = require("../runner.js");
const { assert, fixturesPath, gitRepo, insideDir, tmpPath } = require("../helpers.js");

/**
 * The test configuration as TOML, like `tomlkit.dumps(TEST_REPLACE_CONFIG)`.
 */
const TEST_REPLACE_CONFIG_TOML = `[tool.bumpversion]
allow_dirty = true
commit = false
current_version = "2.17.7"
files = []
message = "Bump version: {current_version} \u2192 {new_version}"
parse = "(?P<major>\\\\d+)\\\\.(?P<minor>\\\\d+)\\\\.(?P<patch>\\\\d+)"
replace = "{new_version}"
search = "{current_version}"
serialize = ["{major}.{minor}.{patch}"]
sign_tags = false
tag = false
tag_message = "Bump version: {current_version} \u2192 {new_version}"
tag_name = "v{new_version}"

[tool.bumpversion.parts.major]

[tool.bumpversion.parts.minor]

[tool.bumpversion.parts.patch]
`;

/**
 * Patch `bumpversion.commands.replace.modify_files`, like `mocker.patch`.
 *
 * @returns {{calls: Array, restore: Function}} The recorded calls.
 */
function patchModifyFiles() {
  const calls = [];
  const original = filesModule.modifyFiles;
  filesModule.modifyFiles = (...args) => {
    calls.push(args);
  };
  return {
    calls,
    restore: () => {
      filesModule.modifyFiles = original;
    },
  };
}

describe("TestReplaceCLI", () => {
  // Test the replace CLI subcommand.
  describe("TestDefaultReplacesVersion", () => {
    // Test the default behavior of the replace subcommand.
    test("test_default_affects_all_configured_files", () => {
      // The replace subcommand should replace the version in all configured files.
      const tmp = tmpPath();
      fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));

      const mock = patchModifyFiles();
      try {
        const result = insideDir(tmp, () => invokeInProcess(cli, ["replace", "--new-version", "1.1.0"]));
        assert.equal(result.exitCode, 0);

        const configuredFiles = mock.calls[0][0];
        assert.equal(configuredFiles.length, 3);
        assert.deepEqual(
          new Set(configuredFiles.map((f) => f.fileChange.filename)),
          new Set(["setup.py", "CHANGELOG.md", "bumpversion/__init__.py"]),
        );
      } finally {
        mock.restore();
      }
    });

    test("test_can_limit_to_specific_files", () => {
      // The replace subcommand should set the files to only the specified files.
      const repoPath = gitRepo();
      fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(repoPath, "pyproject.toml"));

      const mock = patchModifyFiles();
      try {
        const result = insideDir(repoPath, () =>
          invokeInProcess(cli, ["replace", "--no-configured-files", "VERSION"]),
        );
        assert.equal(result.exitCode, 0);

        const configuredFiles = mock.calls[0][0];
        assert.equal(configuredFiles.length, 1);
        assert.equal(configuredFiles[0].fileChange.filename, "VERSION");
      } finally {
        mock.restore();
      }
    });
  });

  describe("TestOptions", () => {
    // Test the options of the replace subcommand.
    test("test_missing_newversion_is_set_to_none", () => {
      // The replace subcommand should set new_version to None in the context.
      const tmp = tmpPath();
      fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));

      const mock = patchModifyFiles();
      try {
        const result = insideDir(tmp, () => invokeInProcess(cli, ["replace"]));
        assert.equal(result.exitCode, 0);

        assert.equal(mock.calls[0][2], null);
      } finally {
        mock.restore();
      }
    });

    test("test_unmatched_configured_glob_is_ignored_without_configured_files", () => {
      // A configured glob that matches nothing doesn't fail when configured files aren't used.
      const tmp = tmpPath();
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        "[tool.bumpversion]\n" +
          'current_version = "0.0.1"\n' +
          "allow_dirty = true\n\n" +
          "[[tool.bumpversion.files]]\n" +
          'glob = "**/*requirements.txt"\n',
        "utf8",
      );
      fs.writeFileSync(path.join(tmp, "VERSION"), "0.0.1", "utf8");

      const mock = patchModifyFiles();
      try {
        const result = insideDir(tmp, () =>
          invokeInProcess(cli, ["replace", "--no-configured-files", "--new-version", "0.0.2", "VERSION"]),
        );
        assert.equal(result.exitCode, 0);

        const configuredFiles = mock.calls[0][0];
        assert.deepEqual(
          configuredFiles.map((f) => f.fileChange.filename),
          ["VERSION"],
        );
      } finally {
        mock.restore();
      }
    });

    test("test_ignores_missing_files_with_option", () => {
      // The replace subcommand should ignore missing.
      const tmp = tmpPath();
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        "[tool.bumpversion]\n" +
          'current_version = "0.0.1"\n' +
          "allow_dirty = true\n\n" +
          "[[tool.bumpversion.files]]\n" +
          'filename = "VERSION"\n' +
          "regex = false\n",
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--verbose",
          "--no-regex",
          "--no-configured-files",
          "--ignore-missing-files",
          "VERSION",
        ]),
      );

      assert.equal(result.exitCode, 0);
    });
  });

  describe("TestSearchInputs", () => {
    // Test the search inputs of the replace subcommand.
    test("test_accepts_plain_string", () => {
      // Replace should not worry if the search values have version info.
      const tmp = tmpPath();
      const configPath = path.join(tmp, "pyproject.toml");
      fs.writeFileSync(configPath, TEST_REPLACE_CONFIG_TOML, "utf8");
      const docPath = path.join(tmp, "docs.yaml");
      fs.writeFileSync(
        docPath,
        "url: https://github.com/sampleuser/workflows/main/.github/update_mailmap.py",
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--no-configured-files",
          "--search",
          "/workflows/main/",
          "--replace",
          "/workflows/v{current_version}/",
          "./docs.yaml",
        ]),
      );

      assert.equal(result.exitCode, 0);
    });

    test("test_unintentional_valid_regex_still_found", () => {
      // A search string not meant to be a regex (but is) is still found and replaced correctly.
      const search = "(unreleased)";
      const replace = "(2023-01-01)";

      const tmp = tmpPath();
      const versionPath = path.join(tmp, "VERSION");
      fs.writeFileSync(
        versionPath,
        "# Changelog\n\n## [0.0.1 (unreleased)](https://cool.url)\n\n- Test unreleased package.\n",
        "utf8",
      );
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        '[tool.bumpversion]\ncurrent_version = "0.0.1"\nallow_dirty = true\n\n',
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "-vv",
          "--no-regex",
          "--no-configured-files",
          "--search",
          search,
          "--replace",
          replace,
          "VERSION",
        ]),
      );

      assert.equal(result.exitCode, 0);
      assert.equal(
        fs.readFileSync(versionPath, "utf8"),
        "# Changelog\n\n## [0.0.1 (2023-01-01)](https://cool.url)\n\n- Test unreleased package.\n",
      );
    });
  });

  describe("TestRegexConfigPrecedence", () => {
    // Test that --regex/--no-regex CLI flags interact correctly with config.
    test("test_config_regex_true_preserved_when_flag_omitted", () => {
      // When config has regex=true and no CLI flag is given, regex behavior is applied.
      const tmp = tmpPath();
      const versionPath = path.join(tmp, "VERSION");
      fs.writeFileSync(versionPath, "version: 1.0.0\n", "utf8");
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        '[tool.bumpversion]\ncurrent_version = "1.0.0"\nallow_dirty = true\nregex = true\n',
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--no-configured-files",
          "--search",
          "version: \\d+\\.\\d+\\.\\d+",
          "--replace",
          "version: 2.0.0",
          "VERSION",
        ]),
      );

      assert.equal(result.exitCode, 0);
      assert.equal(fs.readFileSync(versionPath, "utf8"), "version: 2.0.0\n");
    });

    test("test_config_regex_true_overridden_by_no_regex_flag", () => {
      // When config has regex=true but --no-regex is passed, literal behavior is applied.
      const tmp = tmpPath();
      const versionPath = path.join(tmp, "VERSION");
      fs.writeFileSync(versionPath, "version: \\d+\\.\\d+\\.\\d+\n", "utf8");
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        '[tool.bumpversion]\ncurrent_version = "1.0.0"\nallow_dirty = true\nregex = true\n',
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--no-configured-files",
          "--no-regex",
          "--search",
          "version: \\d+\\.\\d+\\.\\d+",
          "--replace",
          "version: 2.0.0",
          "VERSION",
        ]),
      );

      assert.equal(result.exitCode, 0);
      assert.equal(fs.readFileSync(versionPath, "utf8"), "version: 2.0.0\n");
    });

    test("test_config_regex_false_overridden_by_regex_flag", () => {
      // When config has regex=false but --regex is passed, regex behavior is applied.
      const tmp = tmpPath();
      const versionPath = path.join(tmp, "VERSION");
      fs.writeFileSync(versionPath, "version: 1.0.0\n", "utf8");
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        '[tool.bumpversion]\ncurrent_version = "1.0.0"\nallow_dirty = true\nregex = false\n',
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--no-configured-files",
          "--regex",
          "--search",
          "version: \\d+\\.\\d+\\.\\d+",
          "--replace",
          "version: 2.0.0",
          "VERSION",
        ]),
      );

      assert.equal(result.exitCode, 0);
      assert.equal(fs.readFileSync(versionPath, "utf8"), "version: 2.0.0\n");
    });
  });

  describe("TestReplaceInputs", () => {
    // Test the replace inputs of the replace subcommand.
    test("test_accepts_empty_string", () => {
      // Replace should be able to replace strings with an empty string.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "pyproject.toml"), TEST_REPLACE_CONFIG_TOML, "utf8");
      const docPath = path.join(tmp, "docs.yaml");
      fs.writeFileSync(docPath, "We should censor profanity\n\n", "utf8");

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--verbose",
          "--no-configured-files",
          "--allow-dirty",
          "--search",
          "profanity",
          "--replace",
          "",
          "./docs.yaml",
        ]),
      );

      assert.equal(result.exitCode, 0);
      assert.equal(fs.readFileSync(docPath, "utf8"), "We should censor \n\n");
    });

    test("test_accepts_plain_string", () => {
      // Replace should not worry if the replace values have version info.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "pyproject.toml"), TEST_REPLACE_CONFIG_TOML, "utf8");
      const docPath = path.join(tmp, "docs.yaml");
      fs.writeFileSync(
        docPath,
        "url: https://github.com/sampleuser/workflows/v2.17.7/.github/update_mailmap.py",
        "utf8",
      );

      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "replace",
          "--no-configured-files",
          "--search",
          "/workflows/v{current_version}/",
          "--replace",
          "/workflows/main/",
          "./docs.yaml",
        ]),
      );

      assert.equal(result.exitCode, 0);
      assert.equal(
        fs.readFileSync(docPath, "utf8"),
        "url: https://github.com/sampleuser/workflows/main/.github/update_mailmap.py",
      );
    });
  });
});
