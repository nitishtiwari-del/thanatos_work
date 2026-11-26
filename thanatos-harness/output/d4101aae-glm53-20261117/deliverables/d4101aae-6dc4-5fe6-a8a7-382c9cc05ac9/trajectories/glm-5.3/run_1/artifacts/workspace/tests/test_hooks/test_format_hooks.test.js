/**
 * Tests for version placeholder substitution in hook commands, ported from
 * `tests/test_hooks/test_format_hooks.py`.
 */

const { describe, test } = require("node:test");

const hooks = require("../../lib/bumpversion/hooks.js");
const { refs } = hooks;
const {
  assert,
  assertHasCalls,
  assertRaises,
  getConfigData,
  patchRef,
} = require("../helpers.js");

describe("TestFormatHooks", () => {
  // Tests for the format_hooks helper.
  for (const [hooksList, context, expected, id] of [
    [["echo {major}.{minor}.{patch}"], { major: "1", minor: "2", patch: "3" }, ["echo 1.2.3"], "known_placeholders"],
    [
      ["echo {major} {unknown} {not_a_key}"],
      { major: "1" },
      ["echo 1 {unknown} {not_a_key}"],
      "unknown_placeholders",
    ],
    [
      ["git log --pretty=format:'%h %s'", "echo {%not_a_key%}"],
      { major: "1" },
      ["git log --pretty=format:'%h %s'", "echo {%not_a_key%}"],
      "unrelated_braces",
    ],
    [["echo {major}", "script2"], {}, ["echo {major}", "script2"], "empty_context"],
    [["echo {v}"], { v: "a b" }, ["echo 'a b'"], "value_with_space_is_quoted"],
  ]) {
    test(`test_format_hooks[${id}]`, () => {
      // Replace known placeholders and preserve unknown ones.
      assert.deepEqual(hooks.formatHooks(hooksList, context), expected);
    });
  }
});

describe("TestHookContext", () => {
  // Tests for the hook_context helper.
  for (const [bumpPart, expectNewVersion, id] of [
    [null, false, "current_only"],
    ["minor", true, "current_and_new"],
  ]) {
    test(`test_hook_context[${id}]`, () => {
      // Build a context with the expected version components.
      const [config, , currentVersion] = getConfigData({ current_version: "1.2.3" });
      const newVersion = bumpPart ? currentVersion.bump(bumpPart) : null;
      const ctx = hooks.hookContext(config, currentVersion, newVersion);

      assert.equal(ctx.current_version, "1.2.3");
      assert.equal(ctx.current_major, "1");
      assert.equal(ctx.current_minor, "2");
      assert.equal(ctx.current_patch, "3");
      if (expectNewVersion) {
        assert.equal(ctx.new_version, "1.3.0");
        assert.equal(ctx.new_major, "1");
        assert.equal(ctx.new_minor, "3");
        assert.equal(ctx.new_patch, "0");
      } else {
        assert.ok(!("new_version" in ctx));
      }
    });
  }
});

const SUITE_CASES = [
  {
    suiteName: "setup",
    suiteFunc: hooks.runSetupHooks,
    envRef: "getSetupHookEnv",
    bumpPart: null,
    overrides: { setup_hooks: ["echo {current_version} {current_major}"] },
    expected: "echo 1.2.3 1",
    id: "setup",
  },
  {
    suiteName: "pre_commit",
    suiteFunc: hooks.runPreCommitHooks,
    envRef: "getPreCommitHookEnv",
    bumpPart: "minor",
    overrides: { pre_commit_hooks: ["echo {new_version} {new_major}.{new_minor}"] },
    expected: "echo 1.3.0 1.3",
    id: "pre_commit",
  },
  {
    suiteName: "post_commit",
    suiteFunc: hooks.runPostCommitHooks,
    envRef: "getPostCommitHookEnv",
    bumpPart: "patch",
    overrides: { post_commit_hooks: ["git tag release/{new_version}"] },
    expected: "git tag release/1.2.4",
    id: "post_commit",
  },
];

/**
 * The common objects for pre-commit formatting tests, like the `pre_commit_setup` fixture.
 *
 * @returns {Array} The config, current version, new version and environment.
 */
function preCommitSetup() {
  const env = { var: "value" };
  const patched = patchRef(refs, "getPreCommitHookEnv", () => env);
  try {
    const [config, , currentVersion] = getConfigData({ current_version: "1.2.3" });
    const newVersion = currentVersion.bump("minor");
    return [config, currentVersion, newVersion, env, patched];
  } catch (err) {
    patched.restore();
    throw err;
  }
}

describe("TestSuiteFormatting", () => {
  // Tests that each hook suite formats commands before running them.

  for (const { suiteName, suiteFunc, envRef, bumpPart, overrides, expected, id } of SUITE_CASES) {
    test(`test_suite_formats_version_placeholders[${id}]`, () => {
      // Each hook suite formats version placeholders before execution.
      const env = { var: "value" };
      const mockEnv = patchRef(refs, envRef, () => env);
      const mockRunCommand = patchRef(refs, "runHookCommand", () => ({
        stdout: "",
        stderr: "",
        returncode: 0,
      }));
      try {
        const [config, , currentVersion] = getConfigData({ current_version: "1.2.3", ...overrides });

        const args =
          bumpPart === null
            ? [config, currentVersion]
            : [config, currentVersion, currentVersion.bump(bumpPart)];
        suiteFunc(...args);

        assert.equal(mockRunCommand.calls.length, 1);
        assert.deepEqual(mockRunCommand.calls[0], [expected, env]);
        assert.equal(mockEnv.calls.length, 1);
      } finally {
        mockEnv.restore();
        mockRunCommand.restore();
      }
    });
  }

  test("test_formatting_preserves_unknown_braces", () => {
    // Hooks containing braces that are not version placeholders keep them.
    const [config, currentVersion, newVersion, env, patched] = preCommitSetup();
    const mockRunCommand = patchRef(refs, "runHookCommand", () => ({
      stdout: "",
      stderr: "",
      returncode: 0,
    }));
    try {
      config.preCommitHooks = ["git log --pretty=format:'%h'", "echo {not_a_placeholder}"];

      hooks.runPreCommitHooks(config, currentVersion, newVersion);

      assertHasCalls(mockRunCommand.calls, [["git log --pretty=format:'%h'", env]]);
      assertHasCalls(mockRunCommand.calls, [["echo {not_a_placeholder}", env]]);
    } finally {
      mockRunCommand.restore();
      patched.restore();
    }
  });

  test("test_formatting_before_shell_syntax_check", () => {
    // Shell syntax in a formatted hook is still detected and rejected by default.
    const [config, currentVersion, newVersion, , patched] = preCommitSetup();
    try {
      config.preCommitHooks = ["echo {new_version} | cat"];

      assertRaises(() => hooks.runPreCommitHooks(config, currentVersion, newVersion), /shell syntax/);
    } finally {
      patched.restore();
    }
  });

  test("test_no_formatting_when_shell_hooks_allowed", () => {
    // When allow_shell_hooks is True, the original hook command is passed to run_hooks.
    const [config, currentVersion, newVersion, env, patched] = preCommitSetup();
    const mockRunHooks = patchRef(refs, "runHooks", () => undefined);
    try {
      config.allowShellHooks = true;
      config.preCommitHooks = ["echo {new_version}"];

      hooks.runPreCommitHooks(config, currentVersion, newVersion);

      assert.equal(mockRunHooks.calls.length, 1);
      assert.deepEqual(mockRunHooks.calls[0], [["echo {new_version}"], env, false, true, null]);
    } finally {
      mockRunHooks.restore();
      patched.restore();
    }
  });
});

describe("TestRunHooksFormatting", () => {
  // Tests that run_hooks formats commands according to allow_shell_hooks.
  for (const [allowShellHooks, expectedCommand, id] of [
    [false, "echo 1.3.0", "formats_when_safe"],
    [true, "echo {new_version}", "passes_through_when_shell_allowed"],
  ]) {
    test(`test_run_hooks_formatting[${id}]`, () => {
      // run_hooks formats placeholders only when shell hooks are disabled.
      const env = { var: "value" };
      const mockRunCommand = patchRef(refs, "runHookCommand", () => ({
        stdout: "",
        stderr: "",
        returncode: 0,
      }));
      try {
        const context = { new_version: "1.3.0" };

        hooks.runHooks(["echo {new_version}"], env, false, allowShellHooks, context);

        assert.equal(mockRunCommand.calls.length, 1);
        assert.deepEqual(mockRunCommand.calls[0], [expectedCommand, env]);
      } finally {
        mockRunCommand.restore();
      }
    });
  }
});
