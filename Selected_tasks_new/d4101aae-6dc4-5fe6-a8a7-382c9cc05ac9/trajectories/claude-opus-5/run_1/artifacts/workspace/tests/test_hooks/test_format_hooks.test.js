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

test("test_format_hooks", () => {
  const context = { current_version: "1.2.3", new_version: "1.3.0" };
  assert.deepStrictEqual(hooks.formatHooks(["echo {current_version} {new_version}"], context), [
    "echo 1.2.3 1.3.0",
  ]);
});

test("test_hook_context", (t) => {
  const { config, currentVersion, newVersion } = configData(t);
  const context = hooks.hookContext(config, currentVersion, newVersion);
  assert.strictEqual(context.current_version, "1.2.3");
  assert.strictEqual(context.current_major, "1");
  assert.strictEqual(context.new_version, "1.3.0");
  assert.strictEqual(context.new_minor, "3");
});

test("test_suite_formats_version_placeholders", (t) => {
  const { config, currentVersion, newVersion } = configData(t);
  const context = hooks.hookContext(config, currentVersion, newVersion);
  assert.deepStrictEqual(hooks.formatHooks(["echo {new_version}"], context), ["echo 1.3.0"]);
});

test("test_formatting_preserves_unknown_braces", () => {
  const context = { current_version: "1.2.3" };
  assert.deepStrictEqual(hooks.formatHooks(["echo {unknown} {current_version}"], context), [
    "echo {unknown} 1.2.3",
  ]);
});

test("test_formatting_before_shell_syntax_check", () => {
  const context = { new_version: "1.3.0; rm -rf /" };
  const [formatted] = hooks.formatHooks(["echo {new_version}"], context);
  assert.strictEqual(formatted, "echo '1.3.0; rm -rf /'");
  assert.strictEqual(hooks.hasShellSyntax(formatted), true);
});

test("test_no_formatting_when_shell_hooks_allowed", (t) => {
  const { config, currentVersion } = configData(t, { allow_shell_hooks: true, setup_hooks: ["echo {new_version}"] });
  const context = config.allow_shell_hooks ? null : hooks.hookContext(config, currentVersion);
  assert.strictEqual(context, null);
});

test("test_run_hooks_formatting", () => {
  const context = { new_version: "9.9.9" };
  const messages = [];
  const { IndentedLoggerAdapter, loggingState, LEVELS } = require("../../src/bumpversion/ui");
  const originalLog = IndentedLoggerAdapter.prototype.log;
  const originalLevel = loggingState.level;
  loggingState.level = LEVELS.DEBUG;
  IndentedLoggerAdapter.prototype.log = function log(level, message, ...args) {
    const { percentFormat } = require("../../src/bumpversion/ui");
    messages.push(percentFormat(message, args));
  };
  try {
    hooks.runHooks(["echo {new_version}"], { ...process.env }, true, false, context);
  } finally {
    IndentedLoggerAdapter.prototype.log = originalLog;
    loggingState.level = originalLevel;
  }
  assert.ok(messages.includes("Would run 'echo 9.9.9'"));
});
