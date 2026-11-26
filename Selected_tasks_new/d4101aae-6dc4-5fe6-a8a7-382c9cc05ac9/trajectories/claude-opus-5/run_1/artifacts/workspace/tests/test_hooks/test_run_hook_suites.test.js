"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const hooks = require("../../src/bumpversion/hooks");
const { getConfiguration } = require("../../src/bumpversion/config");
const { tmpPath, inDir } = require("../helpers");

/** Build a configuration with a parsed current and new version. */
function configData(t, overrides = {}) {
  const directory = tmpPath(t);
  const data = inDir(directory, () => {
    const config = getConfiguration(null, { current_version: "1.2.3", ...overrides });
    const currentVersion = config.versionConfig.parse(config.current_version);
    const newVersion = currentVersion.bump("minor");
    return { config, currentVersion, newVersion };
  });
  return { ...data, directory };
}

test("test_calls_each_hook", (t) => {
  const marker = path.join(tmpPath(t), "marker.txt");
  const { config, currentVersion, newVersion, directory } = configData(t, {
    setup_hooks: [`cp ${__filename} ${marker}`],
    pre_commit_hooks: [`touch ${marker}.pre`],
    post_commit_hooks: [`touch ${marker}.post`],
  });
  inDir(directory, () => {
    hooks.runSetupHooks(config, currentVersion);
    hooks.runPreCommitHooks(config, currentVersion, newVersion);
    hooks.runPostCommitHooks(config, currentVersion, newVersion);
  });
  assert.ok(fs.existsSync(marker));
  assert.ok(fs.existsSync(`${marker}.pre`));
  assert.ok(fs.existsSync(`${marker}.post`));
});

test("test_does_not_run_hooks_if_none_are_specified", (t) => {
  const { config, currentVersion, newVersion, directory } = configData(t);
  inDir(directory, () => {
    hooks.runSetupHooks(config, currentVersion);
    hooks.runPreCommitHooks(config, currentVersion, newVersion);
    hooks.runPostCommitHooks(config, currentVersion, newVersion);
  });
  assert.deepStrictEqual(config.setup_hooks, []);
});

test("test_does_not_run_hooks_if_dry_run_is_true", (t) => {
  const marker = path.join(tmpPath(t), "marker.txt");
  const { config, currentVersion, directory } = configData(t, {
    setup_hooks: [`touch ${marker}`],
  });
  inDir(directory, () => hooks.runSetupHooks(config, currentVersion, true));
  assert.strictEqual(fs.existsSync(marker), false);
});

test("test_allow_shell_hooks_is_passed_from_config", (t) => {
  const { config, currentVersion, directory } = configData(t, {
    allow_shell_hooks: false,
    setup_hooks: ["echo one | cat"],
  });
  assert.throws(() => inDir(directory, () => hooks.runSetupHooks(config, currentVersion)), {
    name: "HookError",
  });

  const allowed = configData(t, { allow_shell_hooks: true, setup_hooks: ["echo one | cat"] });
  inDir(allowed.directory, () => hooks.runSetupHooks(allowed.config, allowed.currentVersion));
});
