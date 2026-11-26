"use strict";

const test = require("node:test");
const assert = require("node:assert");
const hooks = require("../../src/bumpversion/hooks");
const { getConfiguration } = require("../../src/bumpversion/config");
const { tmpPath, inDir } = require("../helpers");

/** Build a configuration with a parsed current and new version. */
function configData(t, overrides = {}) {
  const directory = tmpPath(t);
  return inDir(directory, () => {
    const config = getConfiguration(null, { current_version: "1.2.3", ...overrides });
    const currentVersion = config.versionConfig.parse(config.current_version);
    const newVersion = currentVersion.bump("minor");
    return { config, currentVersion, newVersion };
  });
}

test("TestScmEnv", async (t) => {
  await t.test("test_scm_env_returns_correct_info", (subtest) => {
    const { config } = configData(subtest);
    const env = hooks.scmEnv(config);
    assert.deepStrictEqual(Object.keys(env).sort(), [
      "BVHOOK_BRANCH_NAME",
      "BVHOOK_COMMIT_SHA",
      "BVHOOK_CURRENT_TAG",
      "BVHOOK_CURRENT_VERSION",
      "BVHOOK_DISTANCE_TO_LATEST_TAG",
      "BVHOOK_IS_DIRTY",
      "BVHOOK_SHORT_BRANCH_NAME",
      "BVHOOK_SHORT_COMMIT_SHA",
    ]);
    assert.strictEqual(env.BVHOOK_DISTANCE_TO_LATEST_TAG, "0");
  });
});

test("TestBaseEnv", async (t) => {
  await t.test("test_includes_now_and_utcnow", (subtest) => {
    const { config } = configData(subtest);
    const env = hooks.baseEnv(config);
    assert.match(env.BVHOOK_NOW, /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/);
    assert.match(env.BVHOOK_UTCNOW, /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/);
  });

  await t.test("test_includes_os_environ", (subtest) => {
    const { config } = configData(subtest);
    process.env.BUMPVERSION_TEST_VALUE = "present";
    const env = hooks.baseEnv(config);
    assert.strictEqual(env.BUMPVERSION_TEST_VALUE, "present");
    delete process.env.BUMPVERSION_TEST_VALUE;
  });

  await t.test("test_includes_scm_info", (subtest) => {
    const { config } = configData(subtest);
    const env = hooks.baseEnv(config);
    assert.ok("BVHOOK_COMMIT_SHA" in env);
    assert.ok("BVHOOK_IS_DIRTY" in env);
  });
});

test("TestVersionEnv", async (t) => {
  await t.test("test_current_version_env_includes_correct_info", (subtest) => {
    const { currentVersion } = configData(subtest);
    const env = hooks.versionEnv(currentVersion, "CURRENT_");
    assert.deepStrictEqual(env, {
      BVHOOK_CURRENT_MAJOR: "1",
      BVHOOK_CURRENT_MINOR: "2",
      BVHOOK_CURRENT_PATCH: "3",
    });
  });

  await t.test("test_new_version_env_includes_correct_info", (subtest) => {
    const { config, currentVersion, newVersion } = configData(subtest);
    const env = hooks.newVersionEnv(config, currentVersion, newVersion);
    assert.strictEqual(env.BVHOOK_NEW_VERSION, "1.3.0");
    assert.strictEqual(env.BVHOOK_NEW_TAG, "v1.3.0");
    assert.strictEqual(env.BVHOOK_NEW_VERSION_TAG, "v1.3.0");
  });
});

test("test_get_setup_hook_env_includes_correct_info", (t) => {
  const { config, currentVersion } = configData(t);
  const env = hooks.getSetupHookEnv(config, currentVersion);
  assert.strictEqual(env.BVHOOK_CURRENT_MAJOR, "1");
  assert.ok("BVHOOK_NOW" in env);
  assert.ok("BVHOOK_COMMIT_SHA" in env);
});

test("test_get_pre_commit_hook_env_includes_correct_info", (t) => {
  const { config, currentVersion, newVersion } = configData(t);
  const env = hooks.getPreCommitHookEnv(config, currentVersion, newVersion);
  assert.strictEqual(env.BVHOOK_CURRENT_MAJOR, "1");
  assert.strictEqual(env.BVHOOK_NEW_MINOR, "3");
  assert.strictEqual(env.BVHOOK_NEW_VERSION, "1.3.0");
});
