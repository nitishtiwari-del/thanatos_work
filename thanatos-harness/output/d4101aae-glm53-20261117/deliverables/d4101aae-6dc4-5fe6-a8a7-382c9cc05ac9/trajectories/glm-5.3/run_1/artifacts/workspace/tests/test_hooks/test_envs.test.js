/**
 * Tests for environment generation for hooks, ported from
 * `tests/test_hooks/test_envs.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const hooks = require("../../lib/bumpversion/hooks.js");
const { PREFIX, baseEnv, getPreCommitHookEnv, getSetupHookEnv, newVersionEnv, scmEnv, versionEnv } = hooks;
const values = require("../../lib/py/values.js");
const { PyDateTime } = values;
const { assert, getConfigData, gitRepo, insideDir } = require("../helpers.js");

/**
 * Replace `pyNow` and `pyNowUTC` with fixed datetimes, like the original
 * test's `MockDatetime`, which returns a naive datetime for both calls.
 *
 * @param {PyDateTime} nowValue The value for `datetime.now()`.
 * @param {PyDateTime} utcValue The value for `datetime.now(timezone.utc)`.
 * @returns {Function} A function restoring the real clock functions.
 */
function patchDatetime(nowValue, utcValue) {
  const originalNow = values.pyNow;
  const originalNowUTC = values.pyNowUTC;
  values.pyNow = () => nowValue;
  values.pyNowUTC = () => utcValue;
  return () => {
    values.pyNow = originalNow;
    values.pyNowUTC = originalNowUTC;
  };
}

/**
 * Assert that the OS environment variables are in the result, like
 * `assert_os_environ_items_included`.
 *
 * @param {object} resultEnv The environment.
 */
function assertOsEnvironItemsIncluded(resultEnv) {
  for (const [key, value] of Object.entries(process.env)) {
    assert.ok(key in resultEnv);
    assert.equal(resultEnv[key], value);
  }
}

/**
 * Assert the SCM information is included in the result, like
 * `assert_scm_info_included`.
 *
 * @param {object} resultEnv The environment.
 */
function assertScmInfoIncluded(resultEnv) {
  assert.ok(`${PREFIX}COMMIT_SHA` in resultEnv);
  assert.ok(`${PREFIX}DISTANCE_TO_LATEST_TAG` in resultEnv);
  assert.ok(`${PREFIX}IS_DIRTY` in resultEnv);
  assert.ok(`${PREFIX}BRANCH_NAME` in resultEnv);
  assert.ok(`${PREFIX}SHORT_BRANCH_NAME` in resultEnv);
  assert.ok(`${PREFIX}CURRENT_VERSION` in resultEnv);
  assert.ok(`${PREFIX}CURRENT_TAG` in resultEnv);
}

/**
 * Assert the current version information is included, like
 * `assert_current_version_info_included`.
 *
 * @param {object} resultEnv The environment.
 */
function assertCurrentVersionInfoIncluded(resultEnv) {
  assert.ok(`${PREFIX}CURRENT_MAJOR` in resultEnv);
  assert.ok(`${PREFIX}CURRENT_MINOR` in resultEnv);
  assert.ok(`${PREFIX}CURRENT_PATCH` in resultEnv);
}

/**
 * Assert the new version information is included, like
 * `assert_new_version_info_included`.
 *
 * @param {object} resultEnv The environment.
 */
function assertNewVersionInfoIncluded(resultEnv) {
  assert.ok(`${PREFIX}NEW_MAJOR` in resultEnv);
  assert.ok(`${PREFIX}NEW_MINOR` in resultEnv);
  assert.ok(`${PREFIX}NEW_PATCH` in resultEnv);
  assert.ok(`${PREFIX}NEW_VERSION` in resultEnv);
  assert.ok(`${PREFIX}NEW_TAG` in resultEnv);
  assert.ok(`${PREFIX}NEW_VERSION_TAG` in resultEnv);
}

test("test_scm_env_returns_correct_info", () => {
  // Should return information about the latest tag.
  const repoPath = gitRepo();
  fs.writeFileSync(path.join(repoPath, "readme.md"), "");
  const tagPrefix = "v";
  const overrides = {
    current_version: "0.1.0",
    commit: true,
    tag: true,
    tag_name: `${tagPrefix}{{new_version}}`.replace("{{new_version}}", "{new_version}"),
  };

  const conf = insideDir(repoPath, () => {
    const { execFileSync } = require("node:child_process");
    execFileSync("git", ["add", "readme.md"]);
    execFileSync("git", ["commit", "-m", "first"]);
    execFileSync("git", ["tag", `${tagPrefix}0.1.0`]);
    return getConfigData(overrides)[0];
  });

  const result = scmEnv(conf);
  assert.equal(result[`${PREFIX}BRANCH_NAME`], "main");
  assert.equal(result[`${PREFIX}COMMIT_SHA`].length, 40);
  assert.equal(result[`${PREFIX}CURRENT_TAG`], "v0.1.0");
  assert.equal(result[`${PREFIX}CURRENT_VERSION`], "0.1.0");
  assert.equal(result[`${PREFIX}DISTANCE_TO_LATEST_TAG`], "0");
  assert.equal(result[`${PREFIX}IS_DIRTY`], "False");
  assert.equal(result[`${PREFIX}SHORT_BRANCH_NAME`], "main");
});

describe("TestBaseEnv", () => {
  // Tests for base_env function.
  test("test_includes_now_and_utcnow", () => {
    // The output includes NOW and UTCNOW.
    const restore = patchDatetime(new PyDateTime(2022, 2, 1, 12), new PyDateTime(2022, 2, 1, 17));
    try {
      const [config] = getConfigData({ current_version: "0.1.0" });
      const resultEnv = baseEnv(config);

      assert.ok(`${PREFIX}NOW` in resultEnv);
      assert.ok(`${PREFIX}UTCNOW` in resultEnv);
      assert.equal(resultEnv[`${PREFIX}NOW`], "2022-02-01T12:00:00");
      assert.equal(resultEnv[`${PREFIX}UTCNOW`], "2022-02-01T17:00:00");
    } finally {
      restore();
    }
  });

  test("test_includes_os_environ", () => {
    // The output includes the current process' environment.
    const [config] = getConfigData({ current_version: "0.1.0" });
    const resultEnv = baseEnv(config);

    assertOsEnvironItemsIncluded(resultEnv);
  });

  test("test_includes_scm_info", () => {
    // The output includes SCM information.
    const [config] = getConfigData({ current_version: "0.1.0" });
    const resultEnv = baseEnv(config);

    assertScmInfoIncluded(resultEnv);
  });
});

test("test_current_version_env_includes_correct_info", () => {
  // The version_env for a version should include all its parts.
  const [, , currentVersion] = getConfigData({
    current_version: "0.1.0",
    parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
  });
  const result = versionEnv(currentVersion, "CURRENT_");

  assert.equal(result[`${PREFIX}CURRENT_MAJOR`], "0");
  assert.equal(result[`${PREFIX}CURRENT_MINOR`], "1");
  assert.equal(result[`${PREFIX}CURRENT_PATCH`], "0");
});

test("test_new_version_env_includes_correct_info", () => {
  // The new_version_env should return the serialized version and tag name.
  const [config, , currentVersion] = getConfigData({
    current_version: "0.1.0",
    parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
  });
  const newVersion = currentVersion.bump("minor");
  const result = newVersionEnv(config, currentVersion, newVersion);

  assert.equal(result[`${PREFIX}NEW_VERSION`], "0.2.0");
  assert.equal(result[`${PREFIX}NEW_TAG`], "v0.2.0");
  assert.equal(result[`${PREFIX}NEW_VERSION_TAG`], "v0.2.0");
});

test("test_get_setup_hook_env_includes_correct_info", () => {
  // The setup hook environment should contain specific information.
  const [config, , currentVersion] = getConfigData({ current_version: "0.1.0" });
  const resultEnv = getSetupHookEnv(config, currentVersion);

  assertOsEnvironItemsIncluded(resultEnv);
  assertScmInfoIncluded(resultEnv);
  assertCurrentVersionInfoIncluded(resultEnv);
});

test("test_get_pre_commit_hook_env_includes_correct_info", () => {
  // The pre-commit hook environment should contain specific information.
  const [config, , currentVersion] = getConfigData({ current_version: "0.1.0" });
  const newVersion = currentVersion.bump("minor");
  const resultEnv = getPreCommitHookEnv(config, currentVersion, newVersion);

  assertOsEnvironItemsIncluded(resultEnv);
  assertScmInfoIncluded(resultEnv);
  assertCurrentVersionInfoIncluded(resultEnv);
  assertNewVersionInfoIncluded(resultEnv);
});
