/**
 * Tests for the legacy INI configuration files, ported from
 * `tests/test_config/test_files_legacy.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const { readIniFile, updateIniConfigFile } = require("../../lib/bumpversion/config/files_legacy.js");
const config = require("../../lib/bumpversion/config/index.js");
const { contextDiff } = require("../../lib/py/difflib.js");
const { assert, fixturesPath, insideDir, readFixture, tmpPath } = require("../helpers.js");

const CFG_FILE_KEYWORDS = [
  ["file", "file"],
  ["file(suffix)", "file(suffix)"],
  ["file (suffix with space)", "file (suffix with space)"],
  ["file (suffix lacking closing paren", "file (suffix lacking closing paren"],
];
const CFG_FILES = [".bumpversion.cfg", "setup.cfg"];

describe("TestReadIniFile", () => {
  for (const [confFile, expectedFile, id] of [
    ["basic_cfg.cfg", "basic_cfg_expected.json", "ini basic cfg"],
    ["legacy_multiline_search.cfg", "legacy_multiline_search_expected.json", "multiline search cfg"],
    [
      "legacy_multiline_search_comma.cfg",
      "legacy_multiline_search_comma_expected.json",
      "multiline search comma cfg",
    ],
  ]) {
    test(`test_read_ini_file[${id}]`, () => {
      // Parsing the config file should match the expected results.
      const result = readIniFile(path.join(fixturesPath, confFile));
      const expected = JSON.parse(readFixture(expectedFile));
      assert.deepEqual(result, expected);
    });
  }
});

test("test_independent_falsy_value_in_config_does_not_bump_independently", () => {
  const tmp = tmpPath();
  const configFile = path.join(tmp, ".bumpversion.cfg");
  fs.writeFileSync(
    configFile,
    [
      "[bumpversion]",
      "current_version: 2.1.0-5123",
      "parse = (?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)\\-(?P<build>\\d+)",
      "serialize = {major}.{minor}.{patch}-{build}",
      "",
      "[bumpversion:file:VERSION]",
      "",
      "[bumpversion:part:build]",
      "independent = 0",
      "",
    ].join("\n"),
    "utf8",
  );

  const conf = config.getConfiguration(configFile);
  assert.equal(conf.parts.build.independent, false);
});

test("test_correct_interpolation_for_setup_cfg_files", () => {
  // Reported here: https://github.com/c4urself/bump2version/issues/21.
  const testFixturesPath = path.join(fixturesPath, "interpolation");
  const setupCfg = config.getConfiguration(path.join(testFixturesPath, "setup.cfg"));
  const bumpversionCfg = config.getConfiguration(path.join(testFixturesPath, ".bumpversion.cfg"));
  const pyprojectToml = config.getConfiguration(path.join(testFixturesPath, "pyproject.toml"));

  assert.equal(setupCfg.replace, "{now:%m-%d-%Y} v. {new_version}");
  assert.equal(bumpversionCfg.replace, "{now:%m-%d-%Y} v. {new_version}");
  assert.equal(pyprojectToml.replace, "{now:%m-%d-%Y} v. {new_version}");
});

const CFG_EXPECTED_DIFF =
  "*** \n" +
  "--- \n" +
  "***************\n" +
  "*** 11 ****\n" +
  "! current_version = 1.0.0\n" +
  "--- 11 ----\n" +
  "! current_version = 1.0.1\n";

for (const [cfgFileName] of [[".bumpversion.cfg"], ["setup.cfg"]]) {
  test(`test_update_ini_config_file[${cfgFileName}]`, () => {
    // Make sure only the version string is updated in the config file.
    const expectedDiff = CFG_EXPECTED_DIFF;
    const tmp = tmpPath();
    const cfgPath = path.join(tmp, cfgFileName);
    const suffix = path.extname(cfgFileName);
    const origPath = path.join(fixturesPath, `basic_cfg${suffix}`);
    fs.writeFileSync(cfgPath, fs.readFileSync(origPath, "utf8"), "utf8");
    const originalContent = fs
      .readFileSync(origPath, "utf8")
      .split("\n")
      .map((line) => `${line}\n`);

    updateIniConfigFile(cfgPath, "1.0.0", "1.0.1");
    const newContent = fs
      .readFileSync(cfgPath, "utf8")
      .split("\n")
      .map((line) => `${line}\n`);
    const difference = contextDiff(originalContent, newContent, "", "", "", "", 0);
    assert.equal(difference.join(""), expectedDiff);
  });
}

for (const [cfgFile] of CFG_FILES.map((name) => [name])) {
  for (const [cfgFileKeyword] of CFG_FILE_KEYWORDS) {
    test(`test_file_keyword_with_suffix_is_accepted[${cfgFile}-${cfgFileKeyword}]`, () => {
      const tmp = tmpPath();
      const cfgFilePath = path.join(tmp, cfgFile);
      fs.writeFileSync(
        cfgFilePath,
        "[bumpversion]\n" +
          "current_version = 0.10.2\n" +
          "new_version = 0.10.3\n" +
          "[bumpversion:file (foobar):file2]\n" +
          "search = version {current_version}\n" +
          "replace = version {new_version}\n" +
          `[bumpversion:${cfgFileKeyword}:file2]\n` +
          "search = The current version is {current_version}\n" +
          "replace = The current version is {new_version}\n",
        "utf8",
      );
      const setupCfg = insideDir(tmp, () => config.getConfiguration(cfgFilePath));
      assert.equal(setupCfg.files.length, 2);
      assert.ok(setupCfg.files.every((f) => f.filename === "file2"));
    });
  }
}

for (const [cfgFile] of CFG_FILES.map((name) => [name])) {
  test(`test_utf8_message_from_config_file[${cfgFile}]`, () => {
    const tmp = tmpPath();
    const cfgPath = path.join(tmp, cfgFile);
    const initialConfig =
      "[bumpversion]\n" +
      "current_version = 500.0.0\n" +
      "commit = True\n" +
      "message = Nová verze: {current_version} ☃, {new_version} ☀\n";
    fs.writeFileSync(cfgPath, Buffer.from(initialConfig, "utf8"));

    const cfg = insideDir(tmp, () => config.getConfiguration(cfgPath));

    assert.equal(cfg.message, "Nová verze: {current_version} ☃, {new_version} ☀");
  });

  test(`test_current_version_is_always_a_string[${cfgFile}]`, () => {
    const tmp = tmpPath();
    const cfgPath = path.join(tmp, cfgFile);
    const initialConfig =
      "[bumpversion]\ncurrent_version = 2\ncommit = False\ntag = False\nparse = (?P<major>\\d+)\nserialize = \n       {major}\n";
    fs.writeFileSync(cfgPath, Buffer.from(initialConfig, "utf8"));

    const cfg = insideDir(tmp, () => config.getConfiguration(cfgPath));

    assert.equal(cfg.currentVersion, "2");
  });
}
