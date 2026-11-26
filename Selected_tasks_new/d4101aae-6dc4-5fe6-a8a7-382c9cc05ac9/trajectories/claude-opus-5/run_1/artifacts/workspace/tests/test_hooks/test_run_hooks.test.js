"use strict";

const test = require("node:test");
const assert = require("node:assert");
const hooks = require("../../src/bumpversion/hooks");
const { IndentedLoggerAdapter, loggingState, LEVELS } = require("../../src/bumpversion/ui");

/**
 * Record every message the hooks module logs while running a callback.
 *
 * @param {Function} callback The callback to run.
 * @returns {{info: string[], debug: string[], warning: string[]}} The messages.
 */
function captureLog(callback) {
  const messages = { info: [], debug: [], warning: [], error: [] };
  const originalLog = IndentedLoggerAdapter.prototype.log;
  const originalLevel = loggingState.level;
  loggingState.level = LEVELS.DEBUG;
  const names = { 10: "debug", 20: "info", 30: "warning", 40: "error" };
  IndentedLoggerAdapter.prototype.log = function log(level, message, ...args) {
    const { percentFormat } = require("../../src/bumpversion/ui");
    const kind = names[level];
    if (kind) messages[kind].push(percentFormat(message, args));
  };
  try {
    callback();
  } finally {
    IndentedLoggerAdapter.prototype.log = originalLog;
    loggingState.level = originalLevel;
  }
  return messages;
}

test("test_calls_each_hook", () => {
  const messages = captureLog(() => {
    hooks.runHooks(["echo script1", "echo script2"], { var: "value" });
  });
  assert.deepStrictEqual(messages.info, ["Running 'echo script1'", "Running 'echo script2'"]);
  assert.ok(messages.debug.includes("Exited with 0"));
});

test("test_raises_exception_if_hook_fails", () => {
  let messages;
  assert.throws(() => {
    messages = captureLog(() => {
      hooks.runHooks([`${process.execPath} -e "console.log('output');process.exit(1)"`], { var: "value" });
    });
  }, { name: "HookError" });
});

test("test_does_not_call_each_hook_when_dry_run", () => {
  const messages = captureLog(() => {
    hooks.runHooks(["false", "false"], { var: "value" }, true);
  });
  assert.deepStrictEqual(messages.info, ["Would run 'false'", "Would run 'false'"]);
});

test("test_shell_syntax_raises_hook_error_by_default", () => {
  assert.throws(() => hooks.runHooks(["echo hello | cat"], { var: "value" }, false, false), {
    name: "HookError",
    message: /allow_shell_hooks/,
  });
});

test("test_shell_variable_expansion_raises_hook_error_by_default", () => {
  assert.throws(() => hooks.runHooks(["echo $HOME"], { var: "value" }, false, false), {
    name: "HookError",
    message: /allow_shell_hooks/,
  });
});

test("test_shell_syntax_allowed_when_opt_in_enabled", () => {
  captureLog(() => {
    hooks.runHooks(["echo hello > /dev/null"], { ...process.env }, false, true);
  });
});

test("test_shell_pipe_runs_when_opt_in_enabled", () => {
  const messages = captureLog(() => {
    hooks.runHooks(["echo hello | tr a-z A-Z"], { ...process.env }, false, true);
  });
  assert.ok(messages.debug.includes("HELLO\n"));
});

test("test_shell_opt_in_emits_warning", () => {
  const messages = captureLog(() => {
    hooks.runHooks(["echo hello | cat"], { ...process.env }, false, true);
  });
  assert.ok(messages.warning.some((item) => item.includes("uses shell syntax")));
});
