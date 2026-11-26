"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { runCommand } = require("../../src/bumpversion/hooks");

test("TestRunCommand", async (t) => {
  await t.test("test_runs_a_str_command", () => {
    const result = runCommand("echo Hello");
    assert.strictEqual(result.stdout, "Hello\n");
    assert.strictEqual(result.returncode, 0);
  });

  await t.test("test_env_is_passed_to_subprocess", () => {
    const result = runCommand(`${process.execPath} -p "process.env.TEST_ENV"`, { TEST_ENV: "Hello" });
    assert.strictEqual(result.stdout, "Hello\n");
  });

  await t.test("test_non_zero_exit", () => {
    const result = runCommand(`${process.execPath} -e "process.exit(1)"`);
    assert.strictEqual(result.returncode, 1);
  });

  await t.test("test_an_invalid_script_raises_type_error", () => {
    for (const invalid of [123, null, ["exit", "1"]]) {
      assert.throws(() => runCommand(invalid), TypeError);
    }
  });

  await t.test("test_an_invalid_env_raises_type_error", () => {
    for (const invalid of ["string", 123]) {
      assert.throws(() => runCommand("echo Hello", invalid), TypeError);
    }
  });

  await t.test("test_no_shell_expansion_of_args", () => {
    const result = runCommand("echo $TEST_ENV", { TEST_ENV: "Hello" });
    assert.strictEqual(result.stdout.trim(), "$TEST_ENV");
  });
});
