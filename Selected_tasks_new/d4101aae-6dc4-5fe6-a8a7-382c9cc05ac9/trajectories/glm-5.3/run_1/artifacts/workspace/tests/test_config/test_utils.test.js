/**
 * Tests of the configuration utilities, ported from
 * `tests/test_config/test_utils.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const toml = require("../../lib/toml/index.js");
const { getAllFileConfigs, getAllPartConfigs, resolveGlobFiles } = require("../../lib/bumpversion/config/utils.js");
const { FileChange } = require("../../lib/bumpversion/config/models.js");
const { DEFAULTS, setConfigDefaults } = require("../../lib/bumpversion/config/index.js");
const { assert, fixturesPath, getConfigData, insideDir, tmpPath } = require("../helpers.js");

/**
 * Write a configuration file, like `write_config`.
 *
 * @param {string} tmp The temporary directory.
 * @param {object} overrides The configuration overrides.
 * @returns {string} The configuration file path.
 */
function writeConfig(tmp, overrides) {
  const defaults = { ...DEFAULTS };
  delete defaults.parts;
  delete defaults.scm_info;
  delete defaults.pep621_info;
  defaults.current_version = defaults.current_version || "1.2.3";
  defaults.commit_args = "";
  const config = { tool: { bumpversion: { ...defaults, ...overrides } } };
  const configFile = path.join(tmp, ".bumpversion.toml");
  fs.writeFileSync(configFile, toml.dumps(toml.item(config)), "utf8");
  return configFile;
}

/**
 * Convert a pydantic field name to the port's property name.
 *
 * @param {string} name The snake_case field name.
 * @returns {string} The camelCase property name.
 */
function camel(name) {
  return name.replace(/_(.)/g, (_, ch) => ch.toUpperCase());
}

describe("TestGetAllFileConfigs", () => {
  // Tests for the get_all_file_configs function.
  test("test_uses_defaults_for_missing_keys", () => {
    // Test the get_all_file_configs function.
    const tmp = tmpPath();
    const configFile = writeConfig(tmp, { files: [{ filename: "setup.cfg" }] });
    const parsedConfig = toml.parse(fs.readFileSync(configFile, "utf8")).get("tool").get("bumpversion");
    const parsedPlain = toml.toPlain(parsedConfig);
    const configDict = setConfigDefaults(parsedPlain);

    for (const [key, val] of Object.entries(parsedPlain)) {
      if (key in DEFAULTS) configDict[key] = val;
    }

    // Set any missing version parts
    configDict.parts = getAllPartConfigs(configDict);

    const fileConfigs = getAllFileConfigs(configDict);

    for (const key of new FileChange({ ...DEFAULTS }).modelFields) {
      const globalKey = key !== "ignore_missing_file" ? key : "ignore_missing_files";
      const variableFields = ["filename", "glob", "key_path", "glob_exclude", "include_bumps", "exclude_bumps"];

      if (!variableFields.includes(key)) {
        assert.deepEqual(fileConfigs[0][camel(key)], DEFAULTS[globalKey]);
      }
    }
  });

  for (const [attribute, globalValue, fileValue, id] of [
    ["parse", DEFAULTS.parse, "v(?P<major>\\d+)", "parse"],
    ["serialize", DEFAULTS.serialize, ["v{major}"], "serialize"],
    ["search", DEFAULTS.search, "v{current_version}", "search"],
    ["replace", DEFAULTS.replace, "v{new_version}", "replace"],
    ["ignore_missing_version", true, false, "ignore_missing_version"],
    ["ignore_missing_files", true, false, "ignore_missing_files"],
    ["regex", true, false, "regex"],
  ]) {
    test(`test_overrides_defaults[${id}]`, () => {
      // Configured attributes in the file should override global options.
      const fileAttribute = attribute !== "ignore_missing_files" ? attribute : "ignore_missing_file";
      const tmp = tmpPath();
      const configFile = writeConfig(tmp, {
        [attribute]: globalValue,
        files: [{ filename: "setup.cfg", [fileAttribute]: fileValue }],
      });
      const parsedConfig = toml.toPlain(toml.parse(fs.readFileSync(configFile, "utf8")).get("tool").get("bumpversion"));
      const configDict = setConfigDefaults(parsedConfig);
      const fileConfigs = getAllFileConfigs(configDict);
      assert.equal(fileConfigs.length, 1);
      assert.equal(fileConfigs[0].filename, "setup.cfg");
      assert.deepEqual(fileConfigs[0][camel(fileAttribute)], fileValue);
    });
  }
});

const NO_MATCH_CASES = [
  ["**/*requirements.txt", [], "no matches"],
  ["**/*.cfg", ["**/*.cfg"], "all matches excluded"],
];

describe("TestResolveGlobFiles", () => {
  // Tests for the resolve_glob_files function.
  test("test_all_attributes_are_copied", () => {
    // Test that all attributes are copied.
    const tmp = tmpPath();
    fs.writeFileSync(path.join(tmp, "setup.cfg"), "");
    fs.mkdirSync(path.join(tmp, "subdir"));
    fs.writeFileSync(path.join(tmp, "subdir", "setup.cfg"), "");

    const fileCfg = new FileChange({
      filename: null,
      glob: "**/*.cfg",
      keyPath: null,
      parse: "v(?P<major>\\d+)",
      serialize: ["v{major}"],
      search: "v{current_version}",
      replace: "v{new_version}",
      ignoreMissingVersion: true,
      ignoreMissingFile: true,
      regex: true,
    });
    const resolvedFiles = insideDir(tmp, () => resolveGlobFiles(fileCfg));

    assert.equal(resolvedFiles.length, 2);
    for (const resolvedFile of resolvedFiles) {
      assert.ok(resolvedFile.filename.endsWith("setup.cfg"));
      assert.equal(resolvedFile.glob, null);
      assert.equal(resolvedFile.keyPath, null);
      assert.equal(resolvedFile.parse, "v(?P<major>\\d+)");
      assert.deepEqual([...resolvedFile.serialize], ["v{major}"]);
      assert.equal(resolvedFile.search, "v{current_version}");
      assert.equal(resolvedFile.replace, "v{new_version}");
      assert.equal(resolvedFile.ignoreMissingVersion, true);
      assert.equal(resolvedFile.ignoreMissingFile, true);
      assert.equal(resolvedFile.regex, true);
    }
  });

  test("test_finds_all_files", () => {
    // Test that all files are found.
    const overrides = {
      current_version: "1.2.3",
      files: [{ glob: "glob/**/*.txt", ignore_missing_file: true, ignore_missing_version: true }],
    };
    insideDir(fixturesPath, () => {
      const [conf, , ] = getConfigData(overrides);
      assert.equal(conf.filesToModify.length, 3);
    });
  });

  for (const [globExclude, expectedNumber, id] of [
    [["**/*.cfg"], 0, "recursive cfg excludes all"],
    [["*.cfg"], 1, "top level cfg excludes 1"],
    [["subdir/*.cfg"], 1, "subdir cfg excludes 1"],
    [["subdir/adir/*.cfg"], 2, "non-matching excludes 0"],
    [["subdir/"], 2, "raw subdir excludes 0"],
    [["*.cfg", "subdir/*.cfg"], 0, "combined top level and subdir cfg excludes all"],
  ]) {
    test(`test_excludes_configured_patterns[${id}]`, () => {
      // Test that excludes configured patterns work.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "setup.cfg"), "");
      fs.mkdirSync(path.join(tmp, "subdir"));
      fs.writeFileSync(path.join(tmp, "subdir", "setup.cfg"), "");

      const fileCfg = new FileChange({
        filename: null,
        glob: "**/*.cfg",
        globExclude: [...globExclude],
        keyPath: null,
        parse: "v(?P<major>\\d+)",
        serialize: ["v{major}"],
        search: "v{current_version}",
        replace: "v{new_version}",
        ignoreMissingVersion: true,
        ignoreMissingFile: true,
        regex: true,
      });
      const resolvedFiles = insideDir(tmp, () => resolveGlobFiles(fileCfg));

      assert.equal(resolvedFiles.length, expectedNumber);
    });
  }

  for (const [globPattern, expectedNumber, id] of [
    ["**/*.cfg|*.txt", 3, "recursive cfg and text finds 3"],
    ["*.cfg|*.txt", 2, "top level cfg and txt finds 2"],
    ["subdir/adir/*.cfg|*.toml", 0, "non-matching finds 0"],
    ["subdir/|*.txt", 2, "raw subdir and text finds 2"],
  ]) {
    test(`test_combination_glob_patterns[${id}]`, () => {
      // Test that excludes configured patterns work.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "setup.cfg"), "");
      fs.mkdirSync(path.join(tmp, "subdir"));
      fs.writeFileSync(path.join(tmp, "subdir", "setup.cfg"), "");
      fs.writeFileSync(path.join(tmp, "config.txt"), "");

      const fileCfg = new FileChange({
        filename: null,
        glob: globPattern,
        globExclude: [],
        keyPath: null,
        parse: "v(?P<major>\\d+)",
        serialize: ["v{major}"],
        search: "v{current_version}",
        replace: "v{new_version}",
        ignoreMissingVersion: true,
        ignoreMissingFile: true,
        regex: true,
      });
      const resolvedFiles = insideDir(tmp, () => resolveGlobFiles(fileCfg));
      assert.equal(resolvedFiles.length, expectedNumber);
    });
  }

  for (const [globPattern, globExclude, id] of NO_MATCH_CASES) {
    test(`test_no_matches_raises_file_not_found[${id}]`, () => {
      // A glob that matches no files raises FileNotFoundError, like a missing filename.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "setup.cfg"), "");
      const fileCfg = globFileChange(globPattern, false, globExclude);

      insideDir(tmp, () => {
        assert.throws(() => resolveGlobFiles(fileCfg), (err) => {
          assert.equal(err.name, "FileNotFoundError");
          assert.ok(err.message.includes("No files found matching glob"));
          return true;
        });
      });
    });

    test(`test_no_matches_ignored_when_ignore_missing_file[${id}]`, () => {
      // A glob that matches no files is skipped when ignore_missing_file is set.
      const tmp = tmpPath();
      fs.writeFileSync(path.join(tmp, "setup.cfg"), "");
      const fileCfg = globFileChange(globPattern, true, globExclude);

      insideDir(tmp, () => {
        assert.deepEqual(resolveGlobFiles(fileCfg), []);
      });
    });
  }

  test("test_no_matches_follows_global_ignore_missing_files", () => {
    // The global ignore_missing_files setting applies to glob entries.
    const overrides = { current_version: "1.2.3", files: [{ glob: "**/*requirements.txt" }] };
    insideDir(tmpPath(), () => {
      const [conf] = getConfigData(overrides);
      assert.throws(() => conf.filesToModify, { name: "FileNotFoundError" });

      const [conf2] = getConfigData({ ...overrides, ignore_missing_files: true });
      assert.deepEqual(conf2.filesToModify, []);
    });
  });
});

/**
 * Build a glob file configuration, like `_glob_file_change`.
 *
 * @param {string} globPattern The glob pattern.
 * @param {boolean} ignoreMissingFile Whether a missing file is ignored.
 * @param {string[]} globExclude The excluded globs.
 * @returns {FileChange} The file configuration.
 */
function globFileChange(globPattern, ignoreMissingFile, globExclude = []) {
  return new FileChange({
    glob: globPattern,
    globExclude,
    parse: "v(?P<major>\\d+)",
    serialize: ["v{major}"],
    search: "v{current_version}",
    replace: "v{new_version}",
    ignoreMissingVersion: false,
    ignoreMissingFile,
    regex: false,
  });
}
