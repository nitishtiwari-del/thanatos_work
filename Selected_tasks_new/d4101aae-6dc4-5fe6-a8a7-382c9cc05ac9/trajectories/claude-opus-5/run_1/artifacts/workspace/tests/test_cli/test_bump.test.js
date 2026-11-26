"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { runCli, tmpPath, writeFile, gitInit } = require("../helpers");

/** Create a project with a configuration file and extra files. */
function project(t, config, files = {}) {
  const directory = tmpPath(t);
  writeFile(path.join(directory, ".bumpversion.toml"), config);
  for (const [name, contents] of Object.entries(files)) writeFile(path.join(directory, name), contents);
  return directory;
}

const SIMPLE = '[tool.bumpversion]\ncurrent_version = "1.2.3"\n';

test("test_no_files_marked_to_modify", (t) => {
  const directory = project(t, SIMPLE);
  const result = runCli(["bump", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.match(fs.readFileSync(path.join(directory, ".bumpversion.toml"), "utf-8"), /current_version = "1\.2\.4"/);
});

test("test_file_args_marked_to_modify", (t) => {
  const directory = project(t, SIMPLE, { "VERSION": "1.2.3\n" });
  const result = runCli(["bump", "patch", "VERSION"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.4\n");
});

test("test_unmatched_configured_glob_is_ignored", (t) => {
  const directory = project(
    t,
    `${SIMPLE}\n[[tool.bumpversion.files]]\nglob = "docs/*.md"\n`,
    { "VERSION": "1.2.3\n" }
  );
  const result = runCli(["bump", "patch", "VERSION", "--no-configured-files"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.4\n");
});

test("test_bump_nested_regex", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\nregex = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "version(\\\\s*)=(\\\\s*){current_version}"\n' +
      'replace = "version\\\\g<1>=\\\\g<2>{new_version}"\n',
    { "VERSION": "version  =  1.2.3\n" }
  );
  const result = runCli(["bump", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "version  =  1.2.4\n");
});

test("test_missing_explicit_config_file", (t) => {
  const directory = tmpPath(t);
  const result = runCli(["bump", "--config-file", "missing.toml", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 2);
  assert.match(result.stderr, /'missing\.toml' does not exist/);
});

test("test_cli_options_override_config", (t) => {
  const directory = project(t, `${SIMPLE}tag = false\n`, { "VERSION": "1.2.3\n" });
  gitInit(directory);
  const result = runCli(["bump", "patch", "--tag", "--no-commit", "--current-version", "1.2.3"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.match(execFileSync("git", ["tag", "--list"], { cwd: directory, encoding: "utf-8" }), /v1\.2\.4/);
});

test("test_dirty_work_dir_raises_error", (t) => {
  const directory = project(t, `${SIMPLE}commit = true\n`, { "VERSION": "1.2.3\n" });
  gitInit(directory);
  fs.writeFileSync(path.join(directory, "VERSION"), "dirty\n");
  const result = runCli(["bump", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 2);
  assert.match(result.stderr, /working directory is not clean/);
});

test("test_non_scm_operations_if_scm_not_installed", (t) => {
  const directory = project(t, SIMPLE, { "VERSION": "1.2.3\n" });
  const result = runCli(["bump", "patch", "VERSION"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.4\n");
});

test("test_detects_bad_or_missing_version_component", (t) => {
  const directory = project(t, SIMPLE);
  const result = runCli(["bump", "bogus"], { cwd: directory });
  assert.strictEqual(result.status, 2);
  assert.match(result.stderr, /Unknown version component: bogus/);
});

test("test_ignores_missing_files_with_option", (t) => {
  const directory = project(t, `${SIMPLE}\n[[tool.bumpversion.files]]\nfilename = "missing.txt"\n`);
  const result = runCli(["bump", "patch", "--ignore-missing-files"], { cwd: directory });
  assert.strictEqual(result.status, 0);
});

test("test_dash_in_tag_matches_current_version", (t) => {
  const directory = project(t, '[tool.bumpversion]\ntag_name = "release-{new_version}"\n', { "VERSION": "1.2.3\n" });
  gitInit(directory);
  execFileSync("git", ["tag", "release-1.2.3"], { cwd: directory });
  const result = runCli(["show", "current_version"], { cwd: directory });
  assert.strictEqual(result.stdout, "1.2.3\n");
});

test("test_current_version_not_required_in_config", (t) => {
  const directory = project(t, '[tool.bumpversion]\n\n[[tool.bumpversion.files]]\nfilename = "VERSION"\n', {
    "VERSION": "1.2.3\n",
  });
  gitInit(directory);
  execFileSync("git", ["tag", "v1.2.3"], { cwd: directory });
  const result = runCli(["bump", "patch", "--allow-dirty"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.4\n");
});

test("test_remote_config_doesnt_update", (t) => {
  const directory = tmpPath(t);
  const result = runCli(["bump", "--config-file", "https://example.com/config.toml", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 2);
  assert.match(result.stderr, /Unable to download configuration/);
});

test("test_moveable_tags", (t) => {
  const directory = project(
    t,
    `${SIMPLE}commit = true\ntag = true\nmoveable_tags = ["v{new_major}"]\n`,
    { "VERSION": "1.2.3\n" }
  );
  gitInit(directory);
  const result = runCli(["bump", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  const tags = execFileSync("git", ["tag", "--list"], { cwd: directory, encoding: "utf-8" });
  assert.match(tags, /v1\.2\.4/);
  assert.match(tags, /^v1$/m);
});

test("TestToOption", async (t) => {
  await t.test("test_sets_part_to_value", (subtest) => {
    const directory = project(subtest, SIMPLE, { "VERSION": "1.2.3\n" });
    const result = runCli(["bump", "--to", "9", "patch", "VERSION"], { cwd: directory });
    assert.strictEqual(result.status, 0);
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.9\n");
  });

  await t.test("test_conflicts_with_new_version", (subtest) => {
    const directory = project(subtest, SIMPLE);
    const result = runCli(["bump", "--to", "9", "--new-version", "2.0.0", "patch"], { cwd: directory });
    assert.strictEqual(result.status, 2);
    assert.match(result.stderr, /--to cannot be used with --new-version/);
  });

  await t.test("test_requires_a_part", (subtest) => {
    const directory = project(subtest, SIMPLE);
    const result = runCli(["bump", "--to", "9"], { cwd: directory });
    assert.strictEqual(result.status, 2);
    assert.match(result.stderr, /--to requires a VERSION_PART argument/);
  });

  await t.test("test_unknown_part", (subtest) => {
    const directory = project(subtest, SIMPLE);
    const result = runCli(["bump", "--to", "9", "bogus"], { cwd: directory });
    assert.strictEqual(result.status, 2);
    assert.match(result.stderr, /Unknown version component: bogus/);
  });
});

test("test_include_bumps_filters_files", (t) => {
  const directory = project(
    t,
    `${SIMPLE}\n[[tool.bumpversion.files]]\nfilename = "VERSION"\ninclude_bumps = ["major"]\n`,
    { "VERSION": "1.2.3\n" }
  );
  const result = runCli(["bump", "patch"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.3\n");
});
