/**
 * Test configuration parsing, ported from `tests/test_config/test_files.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const configFiles = require("../../lib/bumpversion/config/files.js");
const config = require("../../lib/bumpversion/config/index.js");
const configUtils = require("../../lib/bumpversion/config/utils.js");
const { getContext } = require("../../lib/bumpversion/context.js");
const { contextDiff } = require("../../lib/py/difflib.js");
const { getNextVersion } = require("../../lib/bumpversion/bump.js");
const { cli } = require("../../lib/bumpversion/cli.js");
const { invokeInProcess } = require("../runner.js");
const { assert, captureLog, fixturesPath, getConfigData, gitRepo, insideDir, readFixture, run, tmpPath } = require("../helpers.js");

const { CONFIG_FILE_SEARCH_ORDER, findConfigFile, updateConfigFile } = configFiles;

describe("TestFindConfigFile", () => {
  // Tests for finding the config file.
  describe("TestWhenExplictConfigFileIsPassed", () => {
    // Tests for when an explicit config file is passed.
    test("test_returns_path_to_existing_file", () => {
      // If an explicit config file is passed, it should be returned.
      const tmp = tmpPath();
      const cfgFile = path.join(tmp, "bump.toml");
      fs.writeFileSync(cfgFile, '[tool.bumpversion]\ncurrent_version = "1.0.0"', "utf8");
      assert.equal(findConfigFile(cfgFile), cfgFile);
    });

    test("test_returns_none_when_missing_file", () => {
      // If an explicit config file is passed, it should be returned.
      const tmp = tmpPath();
      const cfgFile = path.join(tmp, "bump.toml");
      assert.equal(findConfigFile(cfgFile), null);
    });
  });

  describe("TestWhenNoExplicitConfigFileIsPassed", () => {
    // Tests for when no explicit config file is passed.
    for (const cfgFileName of CONFIG_FILE_SEARCH_ORDER) {
      test(`test_returns_path_to_existing_default_file[${cfgFileName}]`, () => {
        // If no explicit config file is passed, it returns the path to an existing expected file.
        const tmp = tmpPath();
        const cfgFile = path.join(tmp, cfgFileName);
        fs.writeFileSync(cfgFile, '[tool.bumpversion]\ncurrent_version = "1.0.0"', "utf8");
        insideDir(tmp, () => {
          assert.equal(findConfigFile(), cfgFile);
        });
      });
    }

    test("test_returns_none_when_missing_file", () => {
      // If an explicit config file is passed, it should be returned.
      const tmp = tmpPath();
      insideDir(tmp, () => {
        assert.equal(findConfigFile(), null);
      });
    });

    test("test_returns_path_to_existing_file_in_correct_order", () => {
      // If no explicit config file is passed, it returns the path to an existing expected file.
      const tmp = tmpPath();
      const expectedOrder = [...CONFIG_FILE_SEARCH_ORDER]; // make a copy so we can mutate it
      const cfgFilePaths = expectedOrder.map((cfgFileName) => path.join(tmp, cfgFileName));
      for (const cfgFile of cfgFilePaths) {
        // create all the files
        fs.writeFileSync(cfgFile, '[tool.bumpversion]\ncurrent_version = "1.0.0"', "utf8");
      }

      insideDir(tmp, () => {
        while (expectedOrder.length > 0) {
          const expectedFile = expectedOrder.shift(); // the top item in the list is the next expected file
          const expectedPath = path.join(tmp, expectedFile);
          assert.equal(findConfigFile(), expectedPath);
          fs.unlinkSync(expectedPath); // remove the file so it doesn't get found again
        }
      });
    });
  });
});

describe("TestFindPyprojectConfig", () => {
  // Tests for discovering pyproject.toml by parsing it.
  test("test_files_only_table_is_discovered", () => {
    // A pyproject.toml containing only `[[tool.bumpversion.files]]` is found.
    const tmp = tmpPath();
    const pyproject = path.join(tmp, "pyproject.toml");
    fs.writeFileSync(pyproject, '[[tool.bumpversion.files]]\nfilename = "README.md"\n', "utf8");
    insideDir(tmp, () => {
      assert.equal(findConfigFile(), pyproject);
    });
  });

  test("test_bare_static_version_is_used_for_current_version", () => {
    // A bare pyproject.toml with a static `project.version` supplies the current version.
    const tmp = tmpPath();
    const pyproject = path.join(tmp, "pyproject.toml");
    fs.writeFileSync(pyproject, '[project]\nname = "x"\nversion = "1.3.1"\n', "utf8");
    insideDir(tmp, () => {
      const found = findConfigFile();
      assert.equal(found, pyproject);
      assert.equal(config.getConfiguration(found).currentVersion, "1.3.1");
    });
  });

  test("test_dynamic_version_is_not_a_source", () => {
    // A pyproject.toml with a dynamic version and no bumpversion config is ignored.
    const tmp = tmpPath();
    fs.writeFileSync(path.join(tmp, "pyproject.toml"), '[project]\nname = "x"\ndynamic = ["version"]\n', "utf8");
    insideDir(tmp, () => {
      assert.equal(findConfigFile(), null);
    });
  });

  test("test_bumpversion_toml_takes_precedence", () => {
    // A `.bumpversion.toml` wins over a pyproject.toml with a static version.
    const tmp = tmpPath();
    fs.writeFileSync(path.join(tmp, "pyproject.toml"), '[project]\nversion = "1.3.1"\n', "utf8");
    const bump = path.join(tmp, ".bumpversion.toml");
    fs.writeFileSync(bump, '[tool.bumpversion]\ncurrent_version = "1.0.0"\n', "utf8");
    insideDir(tmp, () => {
      assert.equal(findConfigFile(), bump);
    });
  });

  const malformed = [
    ["this is [not toml", "this is [not toml"],
    ["tool = 1\\nproject = 1\\n", "tool-int"],
    ["tool = []\\nproject = []\\n", "tool-array"],
    ["project = []\\n[tool]\\nbumpversion = 3\\n", "bumpversion-int"],
    ["[tool]\\nbumpversion = []\\n", "bumpversion-array"],
    ['project = "x"\\n', "project-string"],
  ];
  for (const [content, id] of malformed) {
    test(`test_malformed_input_does_not_raise[${id}]`, () => {
      // Invalid TOML or non-mapping `tool`/`project` values are treated as no match.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "pyproject.toml"), content, "utf8");
      insideDir(tmp, () => {
        assert.equal(findConfigFile(), null);
      });
    });
  }
});

describe("TestReadConfigFile", () => {
  // Tests for reading the config file.
  describe("TestWhenExplictConfigFileIsPassed", () => {
    test("test_returns_empty_dict_when_missing_file", () => {
      // If an explicit config file is passed and doesn't exist, it returns an empty dict.
      const tmp = tmpPath();
      const cfgFile = path.join(tmp, "bump.toml");
      const { text } = insideDir(tmp, () =>
        captureLog(() => config.readConfigFile(cfgFile), "INFO"),
      );
      const value = insideDir(tmp, () => config.readConfigFile(cfgFile));
      assert.deepEqual(value, {});
      assert.ok(text.includes("Configuration file not found"));
    });

    test("test_emits_warning_when_missing_file", () => {
      // If an explicit config file is passed, it should be returned.
      const { records } = captureLog(() => config.readConfigFile(), "INFO");
      assert.equal(records[0].level, "WARNING");
      assert.ok(records[0].message.includes("No configuration file found"));
    });

    test("test_returns_dict_of_cfg_file", () => {
      // Files with a .cfg suffix is parsed into a dict and returned.
      const cfgFile = path.join(fixturesPath, "basic_cfg.cfg");
      const expected = JSON.parse(readFixture("basic_cfg_expected.json"));
      assert.deepEqual(config.readConfigFile(cfgFile), expected);
    });

    test("test_returns_dict_of_toml_file", () => {
      // Files with a .toml suffix is parsed into a dict and returned.
      const cfgFile = path.join(fixturesPath, "basic_cfg.toml");
      const expected = JSON.parse(readFixture("basic_cfg_expected.json"));
      assert.deepEqual(config.readConfigFile(cfgFile), expected);
    });

    test("test_returns_empty_dict_with_unknown_suffix", () => {
      // Files with an unknown suffix return an empty dict.
      const tmp = tmpPath();
      const cfgFile = path.join(tmp, "basic_cfg.unknown");
      fs.writeFileSync(cfgFile, '[tool.bumpversion]\ncurrent_version = "1.0.0"', "utf8");
      const { text } = insideDir(tmp, () =>
        captureLog(() => config.readConfigFile(cfgFile), "INFO"),
      );
      insideDir(tmp, () => {
        assert.deepEqual(config.readConfigFile(cfgFile), {});
      });
      assert.ok(text.includes("Unknown config file suffix"));
    });
  });

  describe("TestWhenNoConfigFileIsPassed", () => {
    // Tests for when no explicit config file is passed.
    test("test_returns_empty_dict", () => {
      // If no explicit config file is passed, it returns an empty dict.
      const { text } = captureLog(() => config.readConfigFile(), "INFO");
      assert.deepEqual(config.readConfigFile(), {});
      assert.ok(text.includes("No configuration file found."));
    });

    test("test_finds_correct_file_from_multiple_options", () => {
      // If there are multiple config files, the first one with content wins.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "setup.cfg"), "[metadata]\nname: just-a-name\n", "utf8");
      fs.writeFileSync(path.join(tmp, ".bumpversion.cfg"), "\n", "utf8");
      fs.writeFileSync(
        path.join(tmp, "pyproject.toml"),
        "[tool.bumpversion]\n" +
          'current_version = "0.10.5"\n' +
          'parse = "(?P<major>\\\\d+)\\\\.(?P<minor>\\\\d+)\\\\.(?P<patch>\\\\d+)(\\\\-(?P<release>[a-z]+))?"\n' +
          "serialize = [\n" +
          '    "{major}.{minor}.{patch}-{release}",\n' +
          '    "{major}.{minor}.{patch}"\n' +
          "]\n",
        "utf8",
      );
      const cfg = insideDir(tmp, () => {
        const cfgFile = configFiles.findConfigFile();
        return config.getConfiguration(cfgFile);
      });

      assert.equal(cfg.currentVersion, "0.10.5");
      assert.equal(cfg.parse, "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)(\\-(?P<release>[a-z]+))?");
      assert.deepEqual([...cfg.serialize], ["{major}.{minor}.{patch}-{release}", "{major}.{minor}.{patch}"]);
    });
  });
});

const TOML_EXPECTED_DIFF =
  "*** \n" +
  "--- \n" +
  "***************\n" +
  "*** 23 ****\n" +
  '! current_version = "1.0.0"\n' +
  "--- 23 ----\n" +
  '! current_version = "1.0.1"\n';

for (const [cfgFileName] of [["pyproject.toml"]]) {
  test(`test_update_config_file[${cfgFileName}]`, () => {
    // Make sure only the version string is updated in the config file.
    const expectedDiff = TOML_EXPECTED_DIFF;
    const tmp = tmpPath();
    const cfgPath = path.join(tmp, cfgFileName);
    const suffix = path.extname(cfgFileName);
    const origPath = path.join(fixturesPath, `basic_cfg${suffix}`);
    fs.writeFileSync(cfgPath, fs.readFileSync(origPath, "utf8"), "utf8");
    const originalContent = fs.readFileSync(origPath, "utf8").split("\n").map((line) => `${line}\n`);
    const { cfg, ctx } = insideDir(tmp, () => {
      const c = config.getConfiguration(cfgPath);
      return { cfg: c, ctx: getContext(c) };
    });
    const currentVersion = cfg.versionConfig.parse("1.0.0");
    const newVersion = cfg.versionConfig.parse("1.0.1");
    updateConfigFile(cfgPath, cfg, currentVersion, newVersion, ctx);
    const newContent = fs.readFileSync(cfgPath, "utf8").split("\n").map((line) => `${line}\n`);
    const difference = contextDiff(originalContent, newContent, "", "", "", "", 0);
    assert.equal(difference.join(""), expectedDiff);
  });
}

describe("TestPep440Config", () => {
  test("test_pep440_config", () => {
    // Check the PEP440 config file.
    const repoPath = gitRepo();
    const cfgPath = path.join(repoPath, "pyproject.toml");
    fs.writeFileSync(cfgPath, fs.readFileSync(path.join(fixturesPath, "pep440.toml"), "utf8"), "utf8");
    const versionPath = path.join(repoPath, "VERSION");
    fs.writeFileSync(versionPath, "1.0.0", "utf8");

    const result = insideDir(repoPath, () => {
      run(["git", "add", "VERSION"], repoPath);
      run(["git", "commit", "-m", "initial commit"], repoPath);
      run(["git", "tag", "v1.0.0"], repoPath);

      const cfg = config.getConfiguration(cfgPath);
      const ctx = getContext(cfg);
      const version = cfg.versionConfig.parse(cfg.currentVersion);
      const nextVersion = getNextVersion(version, cfg, "patch", null);
      const nextVersionStr = cfg.versionConfig.serialize(nextVersion, ctx);
      assert.equal(nextVersionStr, "1.0.1");

      run(["git", "checkout", "-b", "my-really-LONG-branch_name"], repoPath);
      fs.writeFileSync(path.join(repoPath, "README.md"), "This is my branch!", "utf8");
      const res = invokeInProcess(cli, ["bump", "dev_label", "--no-tag"]);
      assert.equal(res.exitCode, 0);
      const newCfg = config.getConfiguration(cfgPath);
      return newCfg.currentVersion;
    });

    assert.equal(result, "1.0.0.dev0+myreallylongbranchna");
  });
});

for (const [globPattern, fileList, id] of [
  ["*.txt", new Set(["file1.txt", "file2.txt"]), "simple-glob"],
  ["**/*.txt", new Set(["file1.txt", "file2.txt", "directory/file3.txt"]), "recursive-glob"],
]) {
  test(`test_get_glob_files[${id}]`, () => {
    // Get glob files should return all the globbed files and nothing else.
    const overrides = {
      current_version: "1.0.0",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)(\\.(?P<release>[a-z]+))?",
      serialize: ["{major}.{minor}.{release}", "{major}.{minor}"],
      files: [{ glob: globPattern }],
    };
    const [conf] = getConfigData(overrides);
    const result = insideDir(path.join(fixturesPath, "glob"), () => configUtils.resolveGlobFiles(conf.files[0]));

    assert.equal(result.length, fileList.size);
    for (const f of result) {
      assert.ok(fileList.has(f.filename));
    }
  });
}

test("test_file_overrides_config", () => {
  // If a file has a different config, it should override the main config.
  const cfgFile = path.join(fixturesPath, "file_config_overrides.toml");
  const conf = insideDir(fixturesPath, () => config.getConfiguration(cfgFile));
  const fileMap = {};
  for (const f of conf.files) fileMap[f.filename] = f;
  assert.equal(fileMap["should_contain_defaults.txt"].parse, conf.parse);
  assert.deepEqual([...fileMap["should_contain_defaults.txt"].serialize], [...conf.serialize]);
  assert.equal(fileMap["should_contain_defaults.txt"].search, conf.search);
  assert.equal(fileMap["should_contain_defaults.txt"].replace, conf.replace);
  assert.equal(fileMap["should_contain_defaults.txt"].regex, conf.regex);
  assert.equal(fileMap["should_contain_defaults.txt"].ignoreMissingVersion, conf.ignoreMissingVersion);

  assert.equal(fileMap["should_override_search.txt"].parse, conf.parse);
  assert.deepEqual([...fileMap["should_override_search.txt"].serialize], [...conf.serialize]);
  assert.equal(fileMap["should_override_search.txt"].search, "**unreleased**");
  assert.equal(fileMap["should_override_search.txt"].replace, conf.replace);
  assert.equal(fileMap["should_override_search.txt"].regex, conf.regex);
  assert.equal(fileMap["should_override_search.txt"].ignoreMissingVersion, conf.ignoreMissingVersion);

  assert.equal(fileMap["should_override_replace.txt"].parse, conf.parse);
  assert.deepEqual([...fileMap["should_override_replace.txt"].serialize], [...conf.serialize]);
  assert.equal(fileMap["should_override_replace.txt"].search, conf.search);
  assert.equal(fileMap["should_override_replace.txt"].replace, "**unreleased**");
  assert.equal(fileMap["should_override_replace.txt"].regex, conf.regex);
  assert.equal(fileMap["should_override_replace.txt"].ignoreMissingVersion, conf.ignoreMissingVersion);

  assert.equal(fileMap["should_override_parse.txt"].parse, "version(?P<major>\\d+)");
  assert.deepEqual([...fileMap["should_override_parse.txt"].serialize], [...conf.serialize]);
  assert.equal(fileMap["should_override_parse.txt"].search, conf.search);
  assert.equal(fileMap["should_override_parse.txt"].replace, conf.replace);
  assert.equal(fileMap["should_override_parse.txt"].regex, conf.regex);
  assert.equal(fileMap["should_override_parse.txt"].ignoreMissingVersion, conf.ignoreMissingVersion);

  assert.equal(fileMap["should_override_serialize.txt"].parse, conf.parse);
  assert.deepEqual([...fileMap["should_override_serialize.txt"].serialize], ["{major}"]);
  assert.equal(fileMap["should_override_serialize.txt"].search, conf.search);
  assert.equal(fileMap["should_override_serialize.txt"].replace, conf.replace);
  assert.equal(fileMap["should_override_serialize.txt"].regex, conf.regex);
  assert.equal(fileMap["should_override_serialize.txt"].ignoreMissingVersion, conf.ignoreMissingVersion);

  assert.equal(fileMap["should_override_ignore_missing.txt"].parse, conf.parse);
  assert.deepEqual([...fileMap["should_override_ignore_missing.txt"].serialize], [...conf.serialize]);
  assert.equal(fileMap["should_override_ignore_missing.txt"].search, conf.search);
  assert.equal(fileMap["should_override_ignore_missing.txt"].replace, conf.replace);
  assert.equal(fileMap["should_override_ignore_missing.txt"].regex, conf.regex);
  assert.equal(fileMap["should_override_ignore_missing.txt"].ignoreMissingVersion, false);

  assert.equal(fileMap["should_override_regex.txt"].parse, conf.parse);
  assert.deepEqual([...fileMap["should_override_regex.txt"].serialize], [...conf.serialize]);
  assert.equal(fileMap["should_override_regex.txt"].search, conf.search);
  assert.equal(fileMap["should_override_regex.txt"].replace, conf.replace);
  assert.equal(fileMap["should_override_regex.txt"].regex, false);
  assert.equal(fileMap["should_override_regex.txt"].ignoreMissingVersion, conf.ignoreMissingVersion);
});
