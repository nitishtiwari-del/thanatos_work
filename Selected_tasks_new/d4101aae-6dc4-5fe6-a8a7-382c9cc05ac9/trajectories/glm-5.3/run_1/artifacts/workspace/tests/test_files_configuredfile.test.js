/**
 * Tests for the ConfiguredFile class, ported from
 * `tests/test_files_configuredfile.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const filesModule = require("../lib/bumpversion/files.js");
const { ConfiguredFile, FileChange } = filesModule;
const { getContext } = require("../lib/bumpversion/context.js");
const { getIndentedLogger, setupLogging } = require("../lib/bumpversion/ui.js");
const { VersionComponentSpec } = require("../lib/bumpversion/versioning/models.js");
const { VersionConfig } = require("../lib/bumpversion/versioning/version_config.js");
const { pyNowUTC } = require("../lib/py/values.js");
const { strftime } = require("../lib/py/strftime.js");
const { assert, captureLog, fixturesPath, getConfigData, insideDir, tmpPath } = require("./helpers.js");

/**
 * Set up a configured file for testing, like `setup_configured_file`.
 *
 * @param {string} filepath The file path.
 * @returns {ConfiguredFile} The configured file.
 */
function setupConfiguredFile(filepath) {
  const overrides = {
    current_version: "1.2.3",
    files: [{ filename: filepath }],
  };
  const [conf, versionConfig] = getConfigData(overrides);
  assert.equal(conf.filesToModify.length, 1);
  assert.equal(conf.filesToModify[0].filename, filepath);
  return new ConfiguredFile(conf.filesToModify[0], versionConfig);
}

describe("TestConfiguredFile", () => {
  // Tests for the ConfiguredFile class.

  describe("TestClassCreation", () => {
    // Tests for the creation of the ConfiguredFile class.

    /**
     * A file change with its own parse and serialization, like the test's `change`.
     *
     * @returns {FileChange} The file change.
     */
    function makeChange() {
      return new FileChange({
        filename: "boobar.txt",
        search: "dashes: {current_version}",
        replace: "dashes: {new_version}",
        parse: "(?P<major>\\d+)-(?P<minor>\\d+)-(?P<patch>\\d+)",
        serialize: ["{major}-{minor}-{patch}"],
        regex: true,
        ignoreMissingVersion: false,
        ignoreMissingFile: false,
      });
    }

    /**
     * A version config with part configs, like the test's `version_config`.
     *
     * @returns {VersionConfig} The version config.
     */
    function makeVersionConfig() {
      return new VersionConfig(
        "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)(\\-(?P<release>[a-z]+))?",
        ["{major}.{minor}.{patch}"],
        "{current_version}",
        "{new_version}",
        {
          major: new VersionComponentSpec({}),
          minor: new VersionComponentSpec({}),
          patch: new VersionComponentSpec({}),
        },
      );
    }

    test("test_file_change_is_identical_to_input", () => {
      // Test that the file change is identical to the input but a different object.
      // Arrange
      const change = makeChange();
      const versionConfig = makeVersionConfig();

      // Act
      const cfgFile = new ConfiguredFile(change, versionConfig);

      // Assert
      assert.deepEqual(cfgFile.fileChange, change);
      assert.notEqual(cfgFile.fileChange, change);
    });

    test("test_version_config_uses_file_change_attrs", () => {
      // Test that the version config uses the file change attributes and the original part configs.
      // Arrange
      const change = makeChange();
      const versionConfig = makeVersionConfig();
      const expected = new VersionConfig(
        change.parse,
        change.serialize,
        change.search,
        change.replace,
        versionConfig.partConfigs,
      );

      // Act
      const cfgFile = new ConfiguredFile(change, versionConfig);

      // Assert
      assert.deepEqual(cfgFile.versionConfig, expected);
    });
  });

  describe("TestGetFileContents", () => {
    // Tests of the get_file_content method.

    test("test_returns_contents_of_existing_file", () => {
      // The get_file_content method returns the contents of an existing file.
      // Arrange
      const dir = tmpPath();
      const filepath = path.join(dir, "file.md");
      const expectedData = "My current version is 1.2.3";
      fs.writeFileSync(filepath, expectedData, "utf8");
      const configuredFile = setupConfiguredFile(filepath);

      // Assert
      assert.equal(configuredFile.getFileContents(), expectedData);
    });

    test("test_raises_exception_if_file_not_found", () => {
      // The get_file_content method raises an exception if the file does not exist.
      const filepath = path.join(tmpPath(), "file.md");
      const configuredFile = setupConfiguredFile(filepath);

      // Act
      assert.throws(() => configuredFile.getFileContents(), { name: "FileNotFoundError" });
    });
  });

  describe("TestMakeFileChange", () => {
    // Tests of the make_file_change function.

    /**
     * Set up logging for the log assertions, like the original `_setup_logging`.
     *
     * @param {Function} fn The function to run with logging captured at INFO level.
     * @returns {{records: Array, messages: Array, text: string, value: *}} The captured logs.
     */
    function withLogging(fn) {
      setupLogging(1);
      const logger = getIndentedLogger("tests.test_files_configuredfile");
      logger.reset();
      return captureLog(fn, "INFO");
    }

    test("test_raises_exception_if_file_not_found", () => {
      // The make_file_change method raises an exception if the file does not exist.
      // Arrange
      const dir = tmpPath();
      const filepath = path.join(dir, "file.md");
      const overrides = {
        current_version: "1.2.3",
        files: [{ filename: filepath }],
      };
      insideDir(dir, () => {
        const [conf, versionConfig, currentVersion] = getConfigData(overrides);
        const configuredFile = new ConfiguredFile(conf.filesToModify[0], versionConfig);
        const newVersion = currentVersion.bump("patch");
        const ctx = getContext(conf);

        // Act
        assert.throws(() => configuredFile.makeFileChange(currentVersion, newVersion, ctx, true), {
          name: "FileNotFoundError",
        });
      });
    });

    test("test_writes_the_changed_file_unless_dry_run", () => {
      // The make_file_change method writes the new version, except in a dry run.
      // Arrange
      const dir = tmpPath();
      const filepath = path.join(dir, "VERSION");
      fs.writeFileSync(filepath, "1.2.3", "utf8");
      const overrides = { current_version: "1.2.3", files: [{ filename: filepath }] };
      const [conf, versionConfig, currentVersion] = getConfigData(overrides);
      const configuredFile = new ConfiguredFile(conf.filesToModify[0], versionConfig);
      const newVersion = currentVersion.bump("patch");
      const ctx = getContext(conf);

      // Act
      configuredFile.makeFileChange(currentVersion, newVersion, ctx, true);
      const unchanged = fs.readFileSync(filepath, "utf8");
      configuredFile.makeFileChange(currentVersion, newVersion, ctx);

      // Assert
      assert.equal(unchanged, "1.2.3");
      assert.equal(fs.readFileSync(filepath, "utf8"), "1.2.4");
    });

    test("test_get_changed_contents_without_new_version_keeps_the_version", () => {
      // Without a new version, get_changed_contents uses the current version as the new one.
      // Arrange
      const dir = tmpPath();
      const filepath = path.join(dir, "VERSION");
      fs.writeFileSync(filepath, "1.2.3", "utf8");
      const overrides = { current_version: "1.2.3", files: [{ filename: filepath }] };
      const [conf, versionConfig, currentVersion] = getConfigData(overrides);
      const configuredFile = new ConfiguredFile(conf.filesToModify[0], versionConfig);

      // Act
      const changed = configuredFile.getChangedContents(currentVersion, null, getContext(conf));

      // Assert
      assert.equal(changed, "1.2.3");
      assert.equal(fs.readFileSync(filepath, "utf8"), "1.2.3");
    });

    test("test_contains_change_pattern_reads_the_file_when_no_contents_are_given", () => {
      // The file on disk is searched when no pending contents are passed.
      // Arrange
      const dir = tmpPath();
      const filepath = path.join(dir, "VERSION");
      fs.writeFileSync(filepath, "1.2.3", "utf8");
      const overrides = { current_version: "1.2.3", files: [{ filename: filepath }] };
      const [conf, versionConfig, currentVersion] = getConfigData(overrides);
      const configuredFile = new ConfiguredFile(conf.filesToModify[0], versionConfig);
      const [searchFor, rawSearch] = configuredFile.fileChange.getSearchPattern(getContext(conf));

      // Act
      const result = configuredFile._containsChangePattern(searchFor, rawSearch, currentVersion);

      // Assert
      assert.equal(result, true);
    });

    test("test_logs_missing_file_when_ignore_missing_file_set", () => {
      // The make_file_change method logs missing file when ignore_missing_file set to True.
      const dir = tmpPath();
      const filepath = path.join(dir, "file.md");
      const overrides = {
        current_version: "1.2.3",
        files: [{ filename: filepath, ignore_missing_file: true }],
      };
      const { records } = insideDir(dir, () =>
        withLogging(() => {
          const [conf, versionConfig, currentVersion] = getConfigData(overrides);
          const configuredFile = new ConfiguredFile(conf.filesToModify[0], versionConfig);
          const newVersion = currentVersion.bump("patch");
          const ctx = getContext(conf);

          // Act
          configuredFile.makeFileChange(currentVersion, newVersion, ctx, true);
        }),
      );

      // Assert
      const logs = records.map((record) => record.message);
      assert.equal(logs[0], "Reading configuration");
      assert.equal(logs[1], "  Configuration file not found: missing.");
      assert.equal(logs[2], `\nFile ${filepath}: replace \`{current_version}\` with \`{new_version}\``);
      assert.equal(logs[3], "  File not found, but ignoring");
    });

    test("test_dedents_properly_when_file_does_not_contain_pattern", () => {
      // The make_file_change method dedents the logging context when it does not contain a pattern.
      const dir = tmpPath();
      const overrides = {
        current_version: "1.2.3",
        files: [{ glob: "glob/**/*.txt", ignore_missing_file: true, ignore_missing_version: true }],
      };
      fs.cpSync(path.join(fixturesPath, "glob"), path.join(dir, "glob"), { recursive: true });

      // The configuration is read inside the directory, but the changes are made
      // outside it, so the configured files are not found, like the original test.
      const { records, value } = withLogging(() => {
        const [configuredFile1, configuredFile2, configuredFile3, currentVersion, ctx] = insideDir(dir, () => {
          const [conf, versionConfig, currentVersion] = getConfigData(overrides);
          return [
            new ConfiguredFile(conf.filesToModify[0], versionConfig),
            new ConfiguredFile(conf.filesToModify[1], versionConfig),
            new ConfiguredFile(conf.filesToModify[2], versionConfig),
            currentVersion,
            getContext(conf),
          ];
        });
        const newVersion = currentVersion.bump("patch");

        // Act: outside the directory, so the files are not found.
        configuredFile1.makeFileChange(currentVersion, newVersion, ctx, true);
        configuredFile2.makeFileChange(currentVersion, newVersion, ctx, true);
        configuredFile3.makeFileChange(currentVersion, newVersion, ctx, true);
        return [configuredFile1, configuredFile2, configuredFile3];
      });
      const [configuredFile1, configuredFile2, configuredFile3] = value;

      // Assert
      const logs = records.map((record) => record.message);
      assert.equal(logs[0], "Reading configuration");
      assert.equal(logs[1], "  Configuration file not found: missing.");
      assert.equal(
        logs[2],
        `\nFile ${configuredFile1.fileChange.filename}: replace \`{current_version}\` with \`{new_version}\``,
      );
      assert.equal(logs[3], "  File not found, but ignoring");
      assert.equal(
        logs[4],
        `\nFile ${configuredFile2.fileChange.filename}: replace \`{current_version}\` with \`{new_version}\``,
      );
      assert.equal(logs[5], "  File not found, but ignoring");
      assert.equal(
        logs[6],
        `\nFile ${configuredFile3.fileChange.filename}: replace \`{current_version}\` with \`{new_version}\``,
      );
      assert.equal(logs[7], "  File not found, but ignoring");
    });
  });

  test("test_can_process_single_file_twice", () => {
    // Verify that a single file can be processed twice with different configurations.
    // Arrange
    const dir = tmpPath();
    const filepath = path.join(dir, "file2");
    fs.writeFileSync(filepath, "dots: 0.10.2\ndashes: 0-10-2", "utf8");
    const overrides = {
      current_version: "0.10.2",
      files: [
        {
          filename: filepath,
          search: "dots: {current_version}",
          replace: "dots: {new_version}",
        },
        {
          filename: filepath,
          search: "dashes: {current_version}",
          replace: "dashes: {new_version}",
          parse: "(?P<major>\\d+)-(?P<minor>\\d+)-(?P<patch>\\d+)",
          serialize: ["{major}-{minor}-{patch}"],
        },
      ],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");
    const ctx = getContext(conf);

    // Act
    for (const fileCfg of conf.files) {
      const cfgFile = new ConfiguredFile(fileCfg, versionConfig);
      cfgFile.makeFileChange(currentVersion, newVersion, ctx);
    }

    // Assert
    assert.equal(conf.files.length, 2);
    assert.equal(fs.readFileSync(filepath, "utf8"), "dots: 0.10.3\ndashes: 0-10-3");
  });

  test("test_can_multi_file_configuration", () => {
    const dir = tmpPath();
    const fullVersPath = path.join(dir, "FULL_VERSION.txt");
    fs.writeFileSync(fullVersPath, "1.0.3", "utf8");
    const majVersPath = path.join(dir, "MAJOR_VERSION.txt");
    fs.writeFileSync(majVersPath, "1", "utf8");
    const readmePath = path.join(dir, "README.txt");
    fs.writeFileSync(readmePath, "MyAwesomeSoftware(TM) v1.0", "utf8");
    const buildNumPath = path.join(dir, "BUILD_NUMBER");
    fs.writeFileSync(buildNumPath, "1.0.3+joe+38943", "utf8");

    const overrides = {
      current_version: "1.0.3+joe+38943",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)(?:\\+.*)?",
      serialize: ["{major}.{minor}.{patch}+{$USER}+{$BUILD_NUMBER}", "{major}.{minor}.{patch}"],
      files: [
        { filename: fullVersPath },
        { filename: majVersPath, parse: "\\d+", serialize: ["{major}"] },
        { filename: readmePath, parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)", serialize: ["{major}.{minor}"] },
        { filename: buildNumPath, serialize: ["{major}.{minor}.{patch}+{$USER}+{$BUILD_NUMBER}"] },
      ],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const majorVersion = currentVersion.bump("major");

    process.env.BUILD_NUMBER = "38944";
    process.env.USER = "bob";
    const ctx = getContext(conf);
    delete process.env.BUILD_NUMBER;
    delete process.env.USER;

    for (const fileCfg of conf.files) {
      const cfgFile = new ConfiguredFile(fileCfg, versionConfig);
      cfgFile.makeFileChange(currentVersion, majorVersion, ctx);
    }

    assert.equal(fs.readFileSync(fullVersPath, "utf8"), "2.0.0");
    assert.equal(fs.readFileSync(majVersPath, "utf8"), "2");
    assert.equal(fs.readFileSync(readmePath, "utf8"), "MyAwesomeSoftware(TM) v2.0");
    assert.equal(fs.readFileSync(buildNumPath, "utf8"), "2.0.0+bob+38944");

    process.env.BUILD_NUMBER = "38945";
    process.env.USER = "jane";
    conf.currentVersion = "2.0.0+bob+38944";
    const ctx2 = getContext(conf);
    delete process.env.BUILD_NUMBER;
    delete process.env.USER;
    const majorVersion2 = versionConfig.parse(conf.currentVersion);
    const majorPatchVersion = majorVersion2.bump("patch");
    for (const fileCfg of conf.files) {
      const cfgFile = new ConfiguredFile(fileCfg, versionConfig);
      cfgFile.makeFileChange(majorVersion2, majorPatchVersion, ctx2);
    }

    assert.equal(fs.readFileSync(fullVersPath, "utf8"), "2.0.1");
    assert.equal(fs.readFileSync(majVersPath, "utf8"), "2");
    assert.equal(fs.readFileSync(readmePath, "utf8"), "MyAwesomeSoftware(TM) v2.0");
    assert.equal(fs.readFileSync(buildNumPath, "utf8"), "2.0.1+jane+38945");
  });
});

test("test_make_file_change_search_replace_to_avoid_updating_unconcerned_lines", () => {
  const dir = tmpPath();
  const reqPath = path.join(dir, "requirements.txt");
  fs.writeFileSync(reqPath, "Django>=1.5.6,<1.6\nMyProject==1.5.6", "utf8");

  const changelogPath = path.join(dir, "CHANGELOG.md");
  const changelog = [
    "",
    "# https://keepachangelog.com/en/1.0.0/",
    "",
    "## [Unreleased]",
    "### Added",
    "- Foobar",
    "",
    "## [0.0.1] - 2014-05-31",
    "### Added",
    "- This CHANGELOG file to hopefully serve as an evolving example of a",
    "  standardized open source project CHANGELOG.",
    "",
  ].join("\n");
  fs.writeFileSync(changelogPath, changelog, "utf8");

  const overrides = {
    current_version: "1.5.6",
    files: [
      {
        filename: reqPath,
        search: "MyProject=={current_version}",
        replace: "MyProject=={new_version}",
      },
      {
        filename: changelogPath,
        search: "## [Unreleased]",
        replace: "## [Unreleased]\n\n## [{new_version}] - {utcnow:%Y-%m-%d}",
        no_regex: true,
      },
    ],
  };

  const [conf, versionConfig, currentVersion] = getConfigData(overrides);
  const newVersion = currentVersion.bump("minor");

  for (const fileCfg of conf.files) {
    const cfgFile = new ConfiguredFile(fileCfg, versionConfig);
    cfgFile.makeFileChange(currentVersion, newVersion, getContext(conf));
  }

  const utcToday = strftime(pyNowUTC(), "%Y-%m-%d");
  const expectedChglog = [
    "",
    "# https://keepachangelog.com/en/1.0.0/",
    "",
    "## [Unreleased]",
    "",
    `## [1.6.0] - ${utcToday}`,
    "### Added",
    "- Foobar",
    "",
    "## [0.0.1] - 2014-05-31",
    "### Added",
    "- This CHANGELOG file to hopefully serve as an evolving example of a",
    "  standardized open source project CHANGELOG.",
    "",
  ].join("\n");
  assert.equal(fs.readFileSync(reqPath, "utf8"), "Django>=1.5.6,<1.6\nMyProject==1.6.0");
  assert.equal(fs.readFileSync(changelogPath, "utf8"), expectedChglog);
});

test("test_make_file_change_simple_replacement_in_utf8_file", () => {
  // Changing a file in UTF-8 should not change the non-ASCII characters.
  // Arrange
  const dir = tmpPath();
  const versionPath = path.join(dir, "VERSION");
  fs.writeFileSync(versionPath, Buffer.from("Kröt1.3.0", "utf8"));

  const overrides = { current_version: "1.3.0", files: [{ filename: versionPath }] };
  insideDir(dir, () => {
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("patch");

    // Act
    for (const fileCfg of conf.files) {
      const cfgFile = new ConfiguredFile(fileCfg, versionConfig);
      cfgFile.makeFileChange(currentVersion, newVersion, getContext(conf));
    }
  });

  // Assert
  assert.equal(fs.readFileSync(versionPath, "utf8"), "Kröt1.3.1");
});

test("test_make_file_change_multi_line_search_is_found", () => {
  // A multiline search string is found and replaced.
  // Arrange
  const dir = tmpPath();
  const alphabetPath = path.join(dir, "the_alphabet.txt");
  fs.writeFileSync(alphabetPath, "A\nB\nC\n", "utf8");

  const overrides = {
    current_version: "9.8.7",
    search: "A\nB\nC",
    replace: "A\nB\nC\n{new_version}",
    files: [{ filename: alphabetPath }],
  };
  insideDir(dir, () => {
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const newVersion = currentVersion.bump("major");

    // Act
    for (const fileCfg of conf.files) {
      const cfgFile = new ConfiguredFile(fileCfg, versionConfig);
      cfgFile.makeFileChange(currentVersion, newVersion, getContext(conf));
    }
  });

  // Assert
  assert.equal(fs.readFileSync(alphabetPath, "utf8"), "A\nB\nC\n10.0.0\n");
});
