"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { buildCli } = require("../../src/bumpversion/cli");
const { runCli, tmpPath } = require("../helpers");

/** Find an option of a command by its primary name. */
function findOption(command, name) {
  return command.params.find((param) => param.opts.includes(name));
}

test("test_bad_option_raises_error", (t) => {
  const directory = tmpPath(t);
  const result = runCli(["show", "--bad-option"], { cwd: directory });
  assert.strictEqual(result.status, 2);
  assert.match(result.stderr, /No such option/);
});

test("TestRegisteredCommands", async (t) => {
  const cli = buildCli();

  await t.test("test_bump_registered", () => {
    assert.ok(cli.commands.has("bump"));
  });

  await t.test("test_show_registered", () => {
    assert.ok(cli.commands.has("show"));
  });

  await t.test("test_replace_registered", () => {
    assert.ok(cli.commands.has("replace"));
  });

  await t.test("test_sample_config_registered", () => {
    assert.ok(cli.commands.has("sample-config"));
  });

  await t.test("test_show_bump_registered", () => {
    assert.ok(cli.commands.has("show-bump"));
  });
});

test("TestBumpOptions", async (t) => {
  const bump = buildCli().commands.get("bump");

  await t.test("test_regex_default_is_none", () => {
    assert.strictEqual(findOption(bump, "--regex").default, null);
  });

  await t.test("test_ignore_missing_files_default_is_none", () => {
    assert.strictEqual(findOption(bump, "--ignore-missing-files").default, null);
  });

  await t.test("test_ignore_missing_version_default_is_none", () => {
    assert.strictEqual(findOption(bump, "--ignore-missing-version").default, null);
  });
});

test("TestReplaceOptions", async (t) => {
  const replace = buildCli().commands.get("replace");

  await t.test("test_regex_default_is_none", () => {
    assert.strictEqual(findOption(replace, "--regex").default, null);
  });

  await t.test("test_ignore_missing_files_is_flag", () => {
    const option = findOption(replace, "--ignore-missing-files");
    assert.strictEqual(option.isFlag, true);
    assert.deepStrictEqual(option.secondaryOpts, []);
  });

  await t.test("test_ignore_missing_version_is_flag", () => {
    const option = findOption(replace, "--ignore-missing-version");
    assert.strictEqual(option.isFlag, true);
    assert.deepStrictEqual(option.secondaryOpts, []);
  });
});
