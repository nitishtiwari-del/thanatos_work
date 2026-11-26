/**
 * Run each hook suite through the same set of tests, ported from
 * `tests/test_hooks/test_run_hook_suites.py`.
 */

const { describe, test } = require("node:test");

const hooks = require("../../lib/bumpversion/hooks.js");
const { refs } = hooks;
const { assert, assertHasCalls, assertAnyCall, getConfigData, getSemver, mockLogger, patchRef, patchValue } = require("../helpers.js");

const CURRENT_VERSION = getSemver("1.0.0");
const NEW_VERSION = getSemver("1.1.0");

/** The suites under test, like the `suites` class attribute. */
const suites = [
  { suiteName: "setup", suiteFunc: hooks.runSetupHooks, suiteArgs: [CURRENT_VERSION], id: "setup" },
  {
    suiteName: "pre_commit",
    suiteFunc: hooks.runPreCommitHooks,
    suiteArgs: [CURRENT_VERSION, NEW_VERSION],
    id: "pre_commit",
  },
  {
    suiteName: "post_commit",
    suiteFunc: hooks.runPostCommitHooks,
    suiteArgs: [CURRENT_VERSION, NEW_VERSION],
    id: "post_commit",
  },
];

/** The environment getter reference name for a suite. */
const envRefBySuite = {
  setup: "getSetupHookEnv",
  pre_commit: "getPreCommitHookEnv",
  post_commit: "getPostCommitHookEnv",
};

describe("TestHookSuites", () => {
  // Run each hook suite through the same set of tests.
  for (const { suiteName, suiteFunc, suiteArgs, id } of suites) {
    test(`test_calls_each_hook[${id}]`, () => {
      // The suite hook runs each hook.
      const env = { var: "value" };
      const mockLoggerObj = mockLogger();
      const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
      const mockEnv = patchRef(refs, envRefBySuite[suiteName], () => env);
      const mockRunCommand = patchRef(refs, "runHookCommand", () => ({
        stdout: "output",
        stderr: "error",
        returncode: 0,
      }));
      try {
        const [config] = getConfigData({
          current_version: "1.0.0",
          [`${suiteName}_hooks`]: ["script1", "script2"],
        });

        suiteFunc(config, ...suiteArgs);

        const expectedInfoCalls = [
          [`Running ${suiteName} hooks:`.replace("_", "-")],
          ["Running 'script1'"],
          ["Running 'script2'"],
        ];
        assertHasCalls(mockLoggerObj.calls.info, expectedInfoCalls);
        assert.equal(mockEnv.calls.length, 1);
        assert.deepEqual(mockEnv.calls[0], [config, ...suiteArgs]);
        assertHasCalls(mockRunCommand.calls, [["script1", env], ["script2", env]]);
      } finally {
        loggerPatch.restore();
        mockEnv.restore();
        mockRunCommand.restore();
      }
    });

    test(`test_does_not_run_hooks_if_none_are_specified[${id}]`, () => {
      // If no hooks are defined, nothing is run.
      const env = { var: "value" };
      const mockLoggerObj = mockLogger();
      const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
      const mockEnv = patchRef(refs, envRefBySuite[suiteName], () => env);
      const mockRunCommand = patchRef(refs, "runHookCommand", null);
      try {
        const [config] = getConfigData({
          current_version: "1.0.0",
          [`${suiteName}_hooks`]: [],
        });

        suiteFunc(config, ...suiteArgs);

        assert.deepEqual(mockLoggerObj.calls.info, [[`No ${suiteName} hooks defined`.replace("_", "-")]]);
        assert.equal(mockEnv.calls.length, 1);
        assert.deepEqual(mockEnv.calls[0], [config, ...suiteArgs]);
        assert.equal(mockRunCommand.calls.length, 0);
      } finally {
        loggerPatch.restore();
        mockEnv.restore();
        mockRunCommand.restore();
      }
    });

    test(`test_does_not_run_hooks_if_dry_run_is_true[${id}]`, () => {
      // If dry_run is True, nothing is run.
      const env = { var: "value" };
      const mockLoggerObj = mockLogger();
      const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
      const mockEnv = patchRef(refs, envRefBySuite[suiteName], () => env);
      const mockRunHooks = patchRef(refs, "runHooks", () => undefined);
      try {
        const [config] = getConfigData({
          current_version: "1.0.0",
          [`${suiteName}_hooks`]: ["script1", "script2"],
        });

        const args = [...suiteArgs, true];
        suiteFunc(config, ...args);

        assert.deepEqual(mockLoggerObj.calls.info, [[`Would run ${suiteName} hooks:`.replace("_", "-")]]);
        assert.equal(mockEnv.calls.length, 1);
        assert.deepEqual(mockEnv.calls[0], [config, ...suiteArgs]);
        assert.equal(mockRunHooks.calls.length, 1);
      } finally {
        loggerPatch.restore();
        mockEnv.restore();
        mockRunHooks.restore();
      }
    });

    test(`test_allow_shell_hooks_is_passed_from_config[${id}]`, () => {
      // The allow_shell_hooks value from config is forwarded to run_hooks.
      const env = { var: "value" };
      const mockEnv = patchRef(refs, envRefBySuite[suiteName], () => env);
      const mockRunHooks = patchRef(refs, "runHooks", () => undefined);
      try {
        const [config] = getConfigData({
          current_version: "1.0.0",
          [`${suiteName}_hooks`]: ["script1"],
          allow_shell_hooks: true,
        });

        suiteFunc(config, ...suiteArgs);

        assert.equal(mockRunHooks.calls.length, 1);
        assert.deepEqual(mockRunHooks.calls[0], [["script1"], env, false, true, null]);
      } finally {
        mockEnv.restore();
        mockRunHooks.restore();
      }
    });
  }
});
