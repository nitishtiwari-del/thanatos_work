/**
 * Tests for the run_command function, ported from
 * `tests/test_hooks/test_run_command.py`.
 */

const { describe, test } = require("node:test");
const process = require("node:process");

const { runHookCommand } = require("../../lib/bumpversion/hooks.js");
const { assert } = require("../helpers.js");

describe("TestRunCommand", () => {
  // Test the run_command function.
  test("test_runs_a_str_command", () => {
    // Runs the command formatted as a string.
    const result = runHookCommand("echo Hello");
    assert.equal(typeof result.stdout, "string");
    assert.equal(result.stdout, "Hello\n");
  });

  test("test_env_is_passed_to_subprocess", () => {
    // The subprocess receives custom environment variables via env, without shell expansion in args.
    const result = runHookCommand(
      `${process.execPath} -e "console.log(process.env.TEST_ENV)"`,
      { TEST_ENV: "Hello" },
    );
    assert.equal(typeof result.stdout, "string");
    assert.equal(result.stdout, "Hello\n");
  });

  test("test_non_zero_exit", () => {
    // The result shows a non-zero result code.
    const result = runHookCommand(`${process.execPath} -e "process.exit(1)"`);
    assert.equal(result.returncode, 1);
  });

  for (const [invalidScript, id] of [
    [[123], "123"],
    [[null], "None"],
    [[["exit", "1"]], "list"],
  ]) {
    test(`test_an_invalid_script_raises_type_error[${id}]`, () => {
      // The parametrize values are 1-tuples, so `script` is always a tuple.
      assert.throws(() => runHookCommand(invalidScript), { name: "TypeError" });
    });
  }

  for (const [invalidEnv, id] of [
    [["string"], "string"],
    [[123], "123"],
    [[null], "None"],
  ]) {
    test(`test_an_invalid_env_raises_type_error[${id}]`, () => {
      // The parametrize values are 1-tuples, so `environment` is always a tuple.
      assert.throws(() => runHookCommand("echo Hello", invalidEnv), { name: "TypeError" });
    });
  }

  test("test_no_shell_expansion_of_args", () => {
    // With shell=False, $VAR in command args is not expanded by the shell.
    const result = runHookCommand("echo $TEST_ENV", { TEST_ENV: "Hello" });
    // $TEST_ENV is passed literally to echo, not expanded
    assert.equal(result.stdout.trim(), "$TEST_ENV");
  });
});
