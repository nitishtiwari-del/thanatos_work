"use strict";

const test = require("node:test");
const assert = require("node:assert");
const path = require("node:path");
const { DEFAULTS, setConfigDefaults } = require("../../src/bumpversion/config");
const { FileChange } = require("../../src/bumpversion/config/models");
const { resolveGlobFiles } = require("../../src/bumpversion/config/utils");
const { PyTuple } = require("../../src/py/values");
const { tmpPath, inDir, writeFile, captureOutput } = require("../helpers");

test("TestSetConfigDefaults", async (t) => {
  await t.test("test_uses_defaults_for_missing_keys", () => {
    const config = setConfigDefaults({});
    assert.strictEqual(config.current_version, null);
    assert.strictEqual(config.parse, DEFAULTS.parse);
    assert.strictEqual(config.commit, false);
  });

  await t.test("test_overrides_defaults", () => {
    const config = setConfigDefaults({ current_version: "1.2.3" }, { commit: true });
    assert.strictEqual(config.current_version, "1.2.3");
    assert.strictEqual(config.commit, true);
  });

  await t.test("test_all_attributes_are_copied", () => {
    const config = setConfigDefaults({ unknown_key: "ignored" });
    assert.ok(!("unknown_key" in config));
    assert.deepStrictEqual(Object.keys(config).sort(), Object.keys(DEFAULTS).sort());
  });
});

/** Build a file change with a glob pattern. */
function globFileChange(pattern, options = {}) {
  return new FileChange({
    parse: DEFAULTS.parse,
    serialize: DEFAULTS.serialize,
    search: DEFAULTS.search,
    replace: DEFAULTS.replace,
    regex: false,
    ignore_missing_version: false,
    ignore_missing_file: false,
    glob: pattern,
    ...options,
  });
}

test("TestResolveGlobFiles", async (t) => {
  /** Create a directory tree used by the glob tests. */
  const tree = (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, "file1.txt"), "1.0.0\n");
    writeFile(path.join(directory, "file2.txt"), "1.0.0\n");
    writeFile(path.join(directory, "directory", "file3.txt"), "1.0.0\n");
    writeFile(path.join(directory, "not-text.md"), "1.0.0\n");
    return directory;
  };

  await t.test("test_finds_all_files", (subtest) => {
    const directory = tree(subtest);
    inDir(directory, () => {
      const files = resolveGlobFiles(globFileChange("**/*.txt"));
      assert.deepStrictEqual(files.map((item) => item.filename).sort(), [
        "directory/file3.txt",
        "file1.txt",
        "file2.txt",
      ]);
    });
  });

  await t.test("test_excludes_configured_patterns", (subtest) => {
    const directory = tree(subtest);
    inDir(directory, () => {
      const files = resolveGlobFiles(globFileChange("**/*.txt", { glob_exclude: new PyTuple(["directory/*"]) }));
      assert.deepStrictEqual(files.map((item) => item.filename).sort(), ["file1.txt", "file2.txt"]);
    });
  });

  await t.test("test_combination_glob_patterns", (subtest) => {
    const directory = tree(subtest);
    inDir(directory, () => {
      const files = resolveGlobFiles(globFileChange("*.txt|*.md"));
      assert.deepStrictEqual(files.map((item) => item.filename).sort(), ["file1.txt", "file2.txt", "not-text.md"]);
    });
  });

  await t.test("test_no_matches_raises_file_not_found", (subtest) => {
    const directory = tree(subtest);
    inDir(directory, () => {
      assert.throws(() => resolveGlobFiles(globFileChange("*.nope")), { name: "FileNotFoundError" });
    });
  });

  await t.test("test_no_matches_ignored_when_ignore_missing_file", (subtest) => {
    const directory = tree(subtest);
    inDir(directory, () => {
      const { value } = captureOutput(() =>
        resolveGlobFiles(globFileChange("*.nope", { ignore_missing_file: true }))
      );
      assert.deepStrictEqual(value, []);
    });
  });

  await t.test("test_no_matches_follows_global_ignore_missing_files", (subtest) => {
    const directory = tree(subtest);
    inDir(directory, () => {
      const { value } = captureOutput(() => resolveGlobFiles(globFileChange("*.nope"), true));
      assert.deepStrictEqual(value, []);
    });
  });
});
