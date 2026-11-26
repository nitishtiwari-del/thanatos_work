/**
 * Tests for the run_hooks function, ported from `tests/test_hooks/test_run_hooks.py`.
 */

const { test } = require("node:test");
const process = require("node:process");

const hooks = require("../../lib/bumpversion/hooks.js");
const { refs } = hooks;
const { HookError } = require("../../lib/bumpversion/exceptions.js");
const { assert, assertAnyCall, assertHasCalls, mockLogger, patchRef, patchValue } = require("../helpers.js");

test("test_calls_each_hook", () => {
  // It should call each hook passed to it.
  const mockLoggerObj = mockLogger();
  const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
  const mockRunCommand = patchRef(refs, "runHookCommand", () => ({
    stdout: "output",
    stderr: "error",
    returncode: 0,
  }));
  try {
    const hooksList = ["script1", "script2"];
    const env = { var: "value" };

    hooks.runHooks(hooksList, env);

    assertHasCalls(mockLoggerObj.calls.info, [["Running 'script1'"], ["Running 'script2'"]]);
    assertHasCalls(mockLoggerObj.calls.debug, [
      ["Exited with 0"],
      ["output"],
      ["error"],
      ["Exited with 0"],
      ["output"],
      ["error"],
    ]);
    assertAnyCall(mockRunCommand.calls, ["script1", env]);
    assertAnyCall(mockRunCommand.calls, ["script2", env]);
  } finally {
    loggerPatch.restore();
    mockRunCommand.restore();
  }
});

test("test_raises_exception_if_hook_fails", () => {
  // If a hook responds with an error, an exception should be raised.
  const mockLoggerObj = mockLogger();
  const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
  const mockRunCommand = patchRef(refs, "runHookCommand", () => ({
    stdout: "output",
    stderr: "error",
    returncode: 1,
  }));
  try {
    const hooksList = ["script1", "script2"];
    const env = { var: "value" };

    assert.throws(() => hooks.runHooks(hooksList, env), HookError);

    assertHasCalls(mockLoggerObj.calls.info, [["Running 'script1'"]]);
    assertHasCalls(mockLoggerObj.calls.warning, [["output"], ["error"]]);
    assertAnyCall(mockRunCommand.calls, ["script1", env]);
  } finally {
    loggerPatch.restore();
    mockRunCommand.restore();
  }
});

test("test_does_not_call_each_hook_when_dry_run", () => {
  // It should not call each hook passed to it when dry_run is True.
  const mockLoggerObj = mockLogger();
  const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
  const mockRunCommand = patchRef(refs, "runHookCommand", null);
  try {
    const hooksList = ["script1", "script2"];
    const env = { var: "value" };

    hooks.runHooks(hooksList, env, true);

    assertHasCalls(mockLoggerObj.calls.info, [["Would run 'script1'"], ["Would run 'script2'"]]);
    assert.equal(mockRunCommand.calls.length, 0);
  } finally {
    loggerPatch.restore();
    mockRunCommand.restore();
  }
});

test("test_shell_syntax_raises_hook_error_by_default", () => {
  // A hook with shell syntax raises HookError when allow_shell_hooks is False.
  const env = { var: "value" };
  const shellHooks = ["echo hello | cat"];

  assert.throws(
    () => hooks.runHooks(shellHooks, env, false, false),
    (err) => err instanceof HookError && /allow_shell_hooks/.test(err.message),
  );
});

test("test_shell_variable_expansion_raises_hook_error_by_default", () => {
  // A hook using $VAR expansion raises HookError when allow_shell_hooks is False.
  const env = { var: "value" };
  const shellHooks = ["echo $MY_VAR"];

  assert.throws(
    () => hooks.runHooks(shellHooks, env, false, false),
    (err) => err instanceof HookError && /allow_shell_hooks/.test(err.message),
  );
});

test("test_shell_syntax_allowed_when_opt_in_enabled", () => {
  // A hook with shell syntax runs successfully when allow_shell_hooks=True.
  const env = {};
  const shellHooks = [`${process.execPath} -e "process.exit(0)"`];

  // No error raised; pipe-free hook with allow_shell_hooks just runs normally.
  hooks.runHooks(shellHooks, env, false, true);
});

test("test_shell_pipe_runs_when_opt_in_enabled", () => {
  // A hook using a pipe executes with shell=True when allow_shell_hooks=True.
  const loggerPatch = patchValue(refs, "logger", mockLogger());
  const mockSubprocess = patchRef(refs, "runShellCommand", () => ({
    stdout: "output",
    stderr: "",
    returncode: 0,
  }));
  try {
    const env = {};
    hooks.runHooks(["echo hello | cat"], env, false, true);

    assert.equal(mockSubprocess.calls.length, 1);
    assert.deepEqual(mockSubprocess.calls[0], ["echo hello | cat", env]);
  } finally {
    loggerPatch.restore();
    mockSubprocess.restore();
  }
});

test("test_shell_opt_in_emits_warning", () => {
  // When a shell-syntax hook runs under allow_shell_hooks=True, a warning is logged.
  const mockLoggerObj = mockLogger();
  const loggerPatch = patchValue(refs, "logger", mockLoggerObj);
  const mockSubprocess = patchRef(refs, "runShellCommand", () => ({
    stdout: "",
    stderr: "",
    returncode: 0,
  }));
  try {
    hooks.runHooks(["echo $VAR"], {}, false, true);

    assertAnyCall(mockLoggerObj.calls.warning, [
      "Hook 'echo $VAR' uses shell syntax. Consider rewriting as an explicit command.",
    ]);
  } finally {
    loggerPatch.restore();
    mockSubprocess.restore();
  }
});
