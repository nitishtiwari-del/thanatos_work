"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { runCli, tmpPath, writeFile } = require("../helpers");

/** Create a project with a configuration file and extra files. */
function project(t, config, files = {}) {
  const directory = tmpPath(t);
  writeFile(path.join(directory, ".bumpversion.toml"), config);
  for (const [name, contents] of Object.entries(files)) writeFile(path.join(directory, name), contents);
  return directory;
}

test("test_default_affects_all_configured_files", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "a.txt"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "b.txt"\n',
    { "a.txt": "1.2.3\n", "b.txt": "1.2.3\n" }
  );
  const result = runCli(["replace", "--new-version", "2.0.0"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "2.0.0\n");
  assert.strictEqual(fs.readFileSync(path.join(directory, "b.txt"), "utf-8"), "2.0.0\n");
});

test("test_can_limit_to_specific_files", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "a.txt"\n',
    { "a.txt": "1.2.3\n", "b.txt": "1.2.3\n" }
  );
  const result = runCli(["replace", "--no-configured-files", "--new-version", "2.0.0", "b.txt"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "1.2.3\n");
  assert.strictEqual(fs.readFileSync(path.join(directory, "b.txt"), "utf-8"), "2.0.0\n");
});

test("test_missing_newversion_is_set_to_none", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "a.txt"\n',
    { "a.txt": "1.2.3\n" }
  );
  const result = runCli(["replace"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "1.2.3\n");
});

test("test_unmatched_configured_glob_is_ignored_without_configured_files", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nglob = "docs/*.md"\n',
    { "a.txt": "1.2.3\n" }
  );
  const result = runCli(["replace", "--no-configured-files", "--new-version", "2.0.0", "a.txt"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "2.0.0\n");
});

test("test_ignores_missing_files_with_option", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "missing.txt"\n'
  );
  const result = runCli(["replace", "--ignore-missing-files", "--new-version", "2.0.0"], { cwd: directory });
  assert.strictEqual(result.status, 0);
});

test("TestSearchOption", async (t) => {
  await t.test("test_accepts_plain_string", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "a.txt"\n',
      { "a.txt": "do not change 1.2.3\nchange me\n" }
    );
    const result = runCli(["replace", "--search", "change me", "--replace", "changed", "--new-version", "2.0.0"], {
      cwd: directory,
    });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "do not change 1.2.3\nchanged\n");
  });

  await t.test("test_unintentional_valid_regex_still_found", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "a.txt"\n',
      { "a.txt": "[1.2.3]\n" }
    );
    const result = runCli(["replace", "--search", "[{current_version}]", "--replace", "[{new_version}]", "--new-version", "2.0.0"], {
      cwd: directory,
    });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "[2.0.0]\n");
  });
});

test("TestRegexOption", async (t) => {
  const configWithRegex = (value) =>
    `[tool.bumpversion]\ncurrent_version = "1.2.3"\nregex = ${value}\n\n` +
    '[[tool.bumpversion.files]]\nfilename = "a.txt"\nsearch = "version:\\\\s*{current_version}"\nreplace = "version: {new_version}"\n';

  await t.test("test_config_regex_true_preserved_when_flag_omitted", (subtest) => {
    const directory = project(subtest, configWithRegex("true"), { "a.txt": "version:   1.2.3\n" });
    const result = runCli(["replace", "--new-version", "2.0.0"], { cwd: directory });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "version: 2.0.0\n");
  });

  await t.test("test_config_regex_true_overridden_by_no_regex_flag", (subtest) => {
    const directory = project(subtest, configWithRegex("true"), { "a.txt": "version:   1.2.3\n" });
    const result = runCli(["replace", "--no-regex", "--ignore-missing-version", "--new-version", "2.0.0"], {
      cwd: directory,
    });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "version:   1.2.3\n");
  });

  await t.test("test_config_regex_false_overridden_by_regex_flag", (subtest) => {
    const directory = project(subtest, configWithRegex("false"), { "a.txt": "version:   1.2.3\n" });
    const result = runCli(["replace", "--regex", "--new-version", "2.0.0"], { cwd: directory });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "version: 2.0.0\n");
  });
});

test("TestReplaceOption", async (t) => {
  await t.test("test_accepts_empty_string", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "a.txt"\n',
      { "a.txt": "1.2.3\n" }
    );
    const result = runCli(["replace", "--replace", "", "--new-version", "2.0.0"], { cwd: directory });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "\n");
  });

  await t.test("test_accepts_plain_string", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "a.txt"\n',
      { "a.txt": "1.2.3\n" }
    );
    const result = runCli(["replace", "--replace", "static", "--new-version", "2.0.0"], { cwd: directory });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "static\n");
  });
});
