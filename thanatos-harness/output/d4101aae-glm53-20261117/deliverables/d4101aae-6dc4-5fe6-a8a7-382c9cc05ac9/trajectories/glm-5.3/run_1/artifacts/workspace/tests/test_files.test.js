/**
 * File processing tests, ported from `tests/test_files.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const bump = require("../lib/bumpversion/bump.js");
const config = require("../lib/bumpversion/config/index.js");
const filesModule = require("../lib/bumpversion/files.js");
const { ConfiguredFile, DataFileUpdater, FileChange } = filesModule;
const { getContext } = require("../lib/bumpversion/context.js");
const { VersionNotFoundError } = require("../lib/bumpversion/exceptions.js");
const { VersionConfig } = require("../lib/bumpversion/versioning/version_config.js");
const { contextDiff } = require("../lib/py/difflib.js");
const { pyNow } = require("../lib/py/values.js");
const toml = require("../lib/toml/index.js");
const {
  assert,
  captureLog,
  fixturesPath,
  getConfigData,
  gitRepo,
  insideDir,
  tmpPath,
} = require("./helpers.js");

test("test_do_bump_uses_correct_serialization_for_tag_and_commit_messages", () => {
  // The tag and commit messages should use the root configured serialization.
  const { execFileSync } = require("node:child_process");
  const repo = gitRepo();
  fs.cpSync(path.join(fixturesPath, "csharp"), path.join(repo, "csharp"), { recursive: true });
  execFileSync("git", ["add", "."], { cwd: repo });
  execFileSync("git", ["commit", "-m", "Initial commit"], { cwd: repo });
  execFileSync("git", ["tag", "3.1.0-rc+build.1031"], { cwd: repo });

  const dstPath = path.join(repo, "csharp");
  const { records, text } = insideDir(dstPath, () =>
    captureLog(() => {
      const conf = config.getConfiguration(path.join(dstPath, ".bumpversion.toml"));
      bump.doBump("patch", null, conf, path.join(dstPath, ".bumpversion.toml"), true);
    }, "INFO"),
  );
  assert.ok(records.length > 0);
  assert.ok(text.includes("Bump version: 3.1.0-rc+build.1031 -> 3.1.1"), text);
});

describe("TestModifyFiles", () => {
  // Tests for the modify_files function.
  test("test_raises_correct_missing_version_string", () => {
    // When a file is missing the version string, the error should indicate the correct serialization missing.
    const dstPath = path.join(tmpPath(), "csharp");
    fs.cpSync(path.join(fixturesPath, "csharp"), dstPath, { recursive: true });

    insideDir(dstPath, () => {
      const conf = config.getConfiguration(path.join(dstPath, ".bumpversion.toml"));
      const versionConfig = new VersionConfig(conf.parse, conf.serialize, conf.search, conf.replace, conf.parts);
      const currentVersion = versionConfig.parse(conf.currentVersion);
      fs.writeFileSync(path.join(dstPath, "Version.csv"), "1;3-1;0;rc;build.1031", "utf8");

      const majorVersion = currentVersion.bump("patch");
      const ctx = getContext(conf);

      const configuredFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

      assert.throws(() => filesModule.modifyFiles(configuredFiles, currentVersion, majorVersion, ctx), {
        name: "VersionNotFoundError",
      });
    });
  });

  test("test_non_matching_search_does_not_modify_file", () => {
    // If the search string is not found in the file, do nothing.
    const changelogPath = path.join(tmpPath(), "CHANGELOG.md");
    const changelogContent = [
      "",
      "# Unreleased",
      "",
      "* bullet point A prep for 1.0.3",
      "",
      "# Release v'older' (2019-09-17)",
      "",
      "* bullet point B",
      "",
    ].join("\n");
    fs.writeFileSync(changelogPath, changelogContent, "utf8");

    const overrides = {
      current_version: "1.0.3",
      files: [
        {
          filename: changelogPath,
          search: "Not-yet-released",
          replace: "Release v{new_version} ({now:%Y-%m-%d})",
        },
      ],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);
    assert.throws(
      () => filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf)),
      (err) => err instanceof VersionNotFoundError && /Did not find 'Not-yet-released' in file:/.test(err.message),
    );

    assert.equal(fs.readFileSync(changelogPath, "utf8"), changelogContent);
  });

  test("test_failing_file_leaves_every_file_untouched", () => {
    // When a later file cannot be changed, the files before it are not written either.
    // Arrange
    const versionPath = path.join(tmpPath(), "VERSION");
    fs.writeFileSync(versionPath, "1.2.3", "utf8");
    const changelogPath = path.join(tmpPath(), "CHANGELOG.md");
    fs.writeFileSync(changelogPath, "# 1.2.3\n", "utf8");

    const overrides = {
      current_version: "1.2.3",
      files: [
        { filename: versionPath },
        { filename: changelogPath, search: "# Unreleased", replace: "# {new_version}" },
      ],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

    // Act
    assert.throws(
      () => filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf)),
      (err) => err instanceof VersionNotFoundError && /Did not find '# Unreleased'/.test(err.message),
    );

    // Assert
    assert.equal(fs.readFileSync(versionPath, "utf8"), "1.2.3");
    assert.equal(fs.readFileSync(changelogPath, "utf8"), "# 1.2.3\n");
  });

  test("test_missing_file_leaves_every_file_untouched", () => {
    // When a later file does not exist, the files before it are not written either.
    // Arrange
    const dir = tmpPath();
    const versionPath = path.join(dir, "VERSION");
    fs.writeFileSync(versionPath, "1.2.3", "utf8");

    const overrides = {
      current_version: "1.2.3",
      files: [{ filename: versionPath }, { filename: path.join(dir, "missing.txt") }],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

    // Act
    assert.throws(() => filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf)), {
      name: "FileNotFoundError",
    });

    // Assert
    assert.equal(fs.readFileSync(versionPath, "utf8"), "1.2.3");
  });

  test("test_changes_to_the_same_file_are_chained", () => {
    // A change may search for what an earlier change to the same file has just written.
    // Arrange
    const changelogPath = path.join(tmpPath(), "CHANGELOG.md");
    fs.writeFileSync(changelogPath, "# Unreleased\n\n# 1.2.3\n", "utf8");

    const overrides = {
      current_version: "1.2.3",
      files: [
        { filename: changelogPath, search: "# Unreleased", replace: "# Pending {new_version}" },
        { filename: changelogPath, search: "# Pending {new_version}", replace: "# {new_version}" },
      ],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

    // Act
    filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf));

    // Assert
    assert.equal(fs.readFileSync(changelogPath, "utf8"), "# 1.2.4\n\n# 1.2.3\n");
  });

  test("test_dry_run_writes_nothing", () => {
    // A dry run computes the changes but does not write them.
    // Arrange
    const versionPath = path.join(tmpPath(), "VERSION");
    fs.writeFileSync(versionPath, "1.2.3", "utf8");

    const [conf, versionConfig, currentVersion] = getConfigData({
      current_version: "1.2.3",
      files: [{ filename: versionPath }],
    });
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

    // Act
    filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf), true);

    // Assert
    assert.equal(fs.readFileSync(versionPath, "utf8"), "1.2.3");
  });

  for (const [ignoreOption, id] of [
    [{ ignore_missing_file: true }, "missing-file"],
    [{ ignore_missing_version: true }, "no-version"],
  ]) {
    test(`test_ignored_files_do_not_stop_the_other_files_from_being_written[${id}]`, () => {
      // A file that is ignored (missing, or without the version) is skipped; the others are still changed.
      // Arrange
      const dir = tmpPath();
      const firstPath = path.join(dir, "FIRST");
      fs.writeFileSync(firstPath, "1.2.3", "utf8");
      const ignoredPath = path.join(dir, "IGNORED");
      if ("ignore_missing_version" in ignoreOption) {
        fs.writeFileSync(ignoredPath, "nothing here", "utf8");
      }
      const lastPath = path.join(dir, "LAST");
      fs.writeFileSync(lastPath, "1.2.3", "utf8");

      const overrides = {
        current_version: "1.2.3",
        files: [
          { filename: firstPath },
          { filename: ignoredPath, ...ignoreOption },
          { filename: lastPath },
        ],
      };
      const [conf, versionConfig, currentVersion] = getConfigData(overrides);
      const newVersion = currentVersion.bump("patch");
      const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

      // Act
      filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf));

      // Assert
      assert.equal(fs.readFileSync(firstPath, "utf8"), "1.2.4");
      assert.equal(fs.readFileSync(lastPath, "utf8"), "1.2.4");
    });
  }

  test("test_failing_write_restores_the_files_already_written", () => {
    // When writing a file fails, the files written before it get their original contents back.
    // Arrange
    const dir = tmpPath();
    const firstPath = path.join(dir, "FIRST");
    fs.writeFileSync(firstPath, "1.2.3", "utf8");
    const secondPath = path.join(dir, "SECOND");
    fs.writeFileSync(secondPath, "1.2.3", "utf8");

    const overrides = {
      current_version: "1.2.3",
      files: [{ filename: firstPath }, { filename: secondPath }],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

    const realWrite = ConfiguredFile.prototype.writeFileContents;
    const { PyOSError } = require("../lib/bumpversion/utils.js");

    /**
     * A write that fails for the second file, like the original test's `failing_write`.
     *
     * @param {string} contents The new contents.
     */
    function failingWrite(contents) {
      if (this.fileChange.filename === secondPath && contents === "1.2.4") {
        throw new PyOSError("disk full");
      }
      realWrite.call(this, contents);
    }
    ConfiguredFile.prototype.writeFileContents = failingWrite;

    // Act
    try {
      assert.throws(
        () => filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf)),
        (err) => err instanceof PyOSError && /disk full/.test(err.message),
      );
    } finally {
      ConfiguredFile.prototype.writeFileContents = realWrite;
    }

    // Assert
    assert.equal(fs.readFileSync(firstPath, "utf8"), "1.2.3");
    assert.equal(fs.readFileSync(secondPath, "utf8"), "1.2.3");
  });

  test("test_failing_restore_is_logged_and_the_write_error_is_raised", () => {
    // When restoring a file also fails, the file is named in the log and the original error still propagates.
    // Arrange
    const dir = tmpPath();
    const firstPath = path.join(dir, "FIRST");
    fs.writeFileSync(firstPath, "1.2.3", "utf8");
    const secondPath = path.join(dir, "SECOND");
    fs.writeFileSync(secondPath, "1.2.3", "utf8");

    const overrides = {
      current_version: "1.2.3",
      files: [{ filename: firstPath }, { filename: secondPath }],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const configuredFiles = filesModule.resolveFileConfig(conf.files, versionConfig);

    const realWrite = ConfiguredFile.prototype.writeFileContents;
    const { PyOSError } = require("../lib/bumpversion/utils.js");

    /**
     * A write that fails for the second file and for restores, like the original's `failing_write`.
     *
     * @param {string} contents The new contents.
     */
    function failingWrite(contents) {
      if (this.fileChange.filename === secondPath || contents === "1.2.3") {
        throw new PyOSError("disk full");
      }
      realWrite.call(this, contents);
    }
    ConfiguredFile.prototype.writeFileContents = failingWrite;

    // Act
    let text;
    try {
      ({ text } = captureLog(() => {
        assert.throws(
          () => filesModule.modifyFiles(configuredFiles, currentVersion, newVersion, getContext(conf)),
          (err) => err instanceof PyOSError && /disk full/.test(err.message),
        );
      }));
    } finally {
      ConfiguredFile.prototype.writeFileContents = realWrite;
    }

    // Assert
    assert.ok(text.includes(`Could not restore '${firstPath}'`), text);
  });

  for (const [globalValue, fileValue, shouldRaise, id] of [
    [true, true, false, "ignore global and file"],
    [true, false, true, "ignore global only"],
    [false, true, false, "ignore file only"],
    [false, false, true, "ignore none"],
  ]) {
    test(`test_ignore_missing_version_ignores_correctly[${id}]`, () => {
      // Evaluate the various configurations of ignore_missing_version.
      // Arrange
      const dir = tmpPath();
      const versionPath = path.join(dir, "VERSION");
      fs.writeFileSync(versionPath, "1.2.3", "utf8");

      const overrides = {
        current_version: "1.2.5",
        ignore_missing_version: globalValue,
        files: [{ filename: versionPath, ignore_missing_version: fileValue }],
      };
      insideDir(dir, () => {
        const [conf, versionConfig, currentVersion] = getConfigData(overrides);
        const newVersion = currentVersion.bump("patch");
        const cfgFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

        // Act
        if (shouldRaise) {
          assert.throws(
            () => filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf)),
            VersionNotFoundError,
          );
        } else {
          filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf));
        }
      });

      // Assert
      assert.equal(fs.readFileSync(versionPath, "utf8"), "1.2.3");
    });
  }
});

describe("TestModifyFilesRegex", () => {
  // Tests of regular expression search and replace in modify_files.

  test("test_regex_search_string_is_replaced", () => {
    // A regex search string is found and replaced.
    // Arrange
    const versionPath = path.join(tmpPath(), "VERSION");
    fs.writeFileSync(versionPath, "Release: 1234-56-78 '1.2.3'", "utf8");

    const overrides = {
      regex: true,
      current_version: "1.2.3",
      search: "Release: \\d{{4}}-\\d{{2}}-\\d{{2}} '{current_version}'",
      replace: "Release {now:%Y-%m-%d} '{new_version}'",
      files: [{ filename: versionPath }],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const cfgFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

    // Act
    filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf));

    // Assert
    const now = pyNow().isoformat().slice(0, 10);
    assert.equal(fs.readFileSync(versionPath, "utf8"), `Release ${now} '1.2.4'`);
  });

  test("test_escaped_chars_are_respected", () => {
    // A search that uses escaped characters is respected in a regex search and replaces.
    // Arrange
    const versionPath = path.join(tmpPath(), "VERSION");
    fs.writeFileSync(versionPath, "## [Release] 1.2.3 1234-56-78", "utf8");

    const overrides = {
      regex: true,
      current_version: "1.2.3",
      search: "## \\[Release\\] {current_version} \\d{{4}}-\\d{{2}}-\\d{{2}}",
      replace: "## [Release] {new_version} {now:%Y-%m-%d}",
      files: [{ filename: versionPath }],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const cfgFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

    // Act
    filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf));

    // Assert
    const now = pyNow().isoformat().slice(0, 10);
    assert.equal(fs.readFileSync(versionPath, "utf8"), `## [Release] 1.2.4 ${now}`);
  });

  test("test_search_in_toml", () => {
    // Tests how-to doc 'update-a-date.md'.
    // Arrange
    const dir = tmpPath();
    const versionPath = path.join(dir, "VERSION");
    fs.writeFileSync(versionPath, "__date__ = '1234-56-78'\n__version__ = '1.2.3'", "utf8");
    const configPath = path.join(dir, ".bumpversion.toml");
    fs.copyFileSync(path.join(fixturesPath, "replace-date-config.toml"), configPath);
    insideDir(dir, () => {
      const conf = config.getConfiguration(configPath);
      const versionConfig = new VersionConfig(conf.parse, conf.serialize, conf.search, conf.replace, conf.parts);
      const currentVersion = versionConfig.parse(conf.currentVersion);

      const newVersion = currentVersion.bump("patch");
      const cfgFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

      // Act
      filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf));
    });

    // Assert
    const now = pyNow().isoformat().slice(0, 10);
    assert.equal(fs.readFileSync(versionPath, "utf8"), `__date__ = '${now}'\n__version__ = '1.2.4'`);
  });

  test("test_caret_matches_beginning_of_line", () => {
    // A search that uses a caret to indicate the beginning of the line works correctly.
    // Arrange
    const dir = tmpPath();
    const configPath = path.join(dir, ".bumpversion.toml");
    const thingyPath = path.join(dir, "thingy.yaml");
    fs.copyFileSync(path.join(fixturesPath, "regex_with_caret.yaml"), thingyPath);
    fs.copyFileSync(path.join(fixturesPath, "regex_with_caret_config.toml"), configPath);

    const conf = config.getConfiguration(configPath);
    const versionConfig = new VersionConfig(conf.parse, conf.serialize, conf.search, conf.replace, conf.parts);
    const currentVersion = versionConfig.parse(conf.currentVersion);
    const newVersion = currentVersion.bump("patch");

    insideDir(dir, () => {
      const cfgFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

      // Act
      filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf));
    });

    // Assert
    assert.equal(
      fs.readFileSync(thingyPath, "utf8"),
      "version: 1.0.1\ndependencies:\n- name: kube-prometheus-stack\n  version: 1.0.0\n",
    );
  });

  test("test_bad_regex_falls_back_to_string_search", () => {
    // A search string not meant to be a regex is still found and replaced.
    // Arrange
    const versionPath = path.join(tmpPath(), "VERSION");
    fs.writeFileSync(versionPath, "Score: A+ ( '1.2.3'", "utf8");

    const overrides = {
      regex: true,
      current_version: "1.2.3",
      search: "Score: A+ ( '{current_version}'",
      replace: "Score: A+ ( '{new_version}'",
      files: [{ filename: versionPath }],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const cfgFiles = conf.files.map((fileCfg) => new ConfiguredFile(fileCfg, versionConfig));

    // Act
    const { text } = captureLog(() => {
      filesModule.modifyFiles(cfgFiles, currentVersion, newVersion, getContext(conf));
    });

    // Assert
    assert.equal(fs.readFileSync(versionPath, "utf8"), "Score: A+ ( '1.2.4'");
    assert.ok(text.includes("Invalid regex"), text);
  });
});

describe("TestDataFileUpdater", () => {
  // Tests for the DataFileUpdater class.

  test("test_update_file_does_not_modify_non_toml_files", () => {
    // A non-TOML file is not modified.
    // Arrange
    const versionPath = path.join(tmpPath(), "VERSION");
    fs.writeFileSync(versionPath, "1.2.3", "utf8");

    const overrides = { current_version: "1.2.3", files: [{ filename: versionPath }] };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const datafileConfig = new FileChange({
      filename: versionPath,
      keyPath: "",
      search: conf.search,
      replace: conf.replace,
      regex: conf.regex,
      ignoreMissingVersion: conf.ignoreMissingVersion,
      ignoreMissingFile: conf.ignoreMissingFiles,
      serialize: conf.serialize,
      parse: conf.parse,
    });

    // Act
    new DataFileUpdater(datafileConfig, versionConfig.partConfigs).updateFile(
      currentVersion,
      newVersion,
      getContext(conf),
    );

    // Assert
    assert.equal(fs.readFileSync(versionPath, "utf8"), "1.2.3");
  });

  test("test_update_replaces_key", () => {
    // A key specific key is replaced and nothing else is touched.
    // Arrange
    const dir = tmpPath();
    const configPath = path.join(dir, "pyproject.toml");
    fs.copyFileSync(path.join(fixturesPath, "partial_version_strings.toml"), configPath);

    const contentsBefore = fs.readFileSync(configPath, "utf8");
    const conf = config.getConfiguration(configPath, { files: [{ filename: configPath }] });
    const versionConfig = new VersionConfig(conf.parse, conf.serialize, conf.search, conf.replace, conf.parts);
    const currentVersion = versionConfig.parse(conf.currentVersion);
    const newVersion = currentVersion.bump("minor");
    const datafileConfig = new FileChange({
      filename: configPath,
      keyPath: "tool.bumpversion.current_version",
      search: conf.search,
      replace: conf.replace,
      regex: conf.regex,
      ignoreMissingVersion: conf.ignoreMissingVersion,
      ignoreMissingFile: conf.ignoreMissingFiles,
      serialize: conf.serialize,
      parse: conf.parse,
    });

    // Act
    new DataFileUpdater(datafileConfig, versionConfig.partConfigs).updateFile(
      currentVersion,
      newVersion,
      getContext(conf),
    );

    // Assert
    const contentsAfter = fs.readFileSync(configPath, "utf8");
    const tomlData = toml.parse(fs.readFileSync(configPath, "utf8")).unwrap();
    const actualDifference = Array.from(
      contextDiff(contentsBefore.split("\n"), contentsAfter.split("\n"), "before", "after", "", "", 0, ""),
    );
    const expectedDifference = [
      "*** before",
      "--- after",
      "***************",
      "*** 28 ****",
      '! current_version = "0.0.2"',
      "--- 28 ----",
      '! current_version = "0.1.0"',
    ];
    assert.deepEqual(actualDifference, expectedDifference);
    assert.deepEqual(tomlData.tool.pdm["dev-dependencies"].lint, ["ruff==0.0.292"]);
    assert.equal(tomlData.tool.bumpversion.current_version, "0.1.0");
  });
});
