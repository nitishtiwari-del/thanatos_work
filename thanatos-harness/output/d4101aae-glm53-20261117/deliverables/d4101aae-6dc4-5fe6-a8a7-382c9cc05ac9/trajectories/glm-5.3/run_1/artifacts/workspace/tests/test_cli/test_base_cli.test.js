/**
 * Tests for the base CLI commands, ported from `tests/test_cli/test_base_cli.py`.
 */

const { describe, test } = require("node:test");

const { cli } = require("../../lib/bumpversion/cli.js");
const { invokeCli } = require("../runner.js");

/**
 * Return the Click parameter object for *paramName* on *commandName*.
 *
 * @param {string} commandName The command name.
 * @param {string} paramName The parameter name.
 * @returns {object|null} The parameter.
 */
function getParam(commandName, paramName) {
  const cmd = cli.commands.get(commandName);
  return cmd.params.find((p) => p.name === paramName) ?? null;
}

describe("TestBadOptionRaisesError", () => {
  test("test_bad_option_raises_error", () => {
    // Passing an invalid option should raise an error.
    const result = invokeCli(cli, ["--bad-option", "bump", "--current-version", "1.0.0", "patch"]);
    if (result.exitCode === 0) throw new Error(`exit code was 0, output: ${result.output}`);
    if (!result.output.includes("No such option")) {
      throw new Error(`"No such option" not in ${JSON.stringify(result.output)}`);
    }
  });
});

describe("TestCommandRegistration", () => {
  // Ensure all expected commands are registered on the root CLI group.
  test("test_bump_registered", () => {
    if (!cli.commands.has("bump")) throw new Error("bump command not registered");
  });

  test("test_show_registered", () => {
    if (!cli.commands.has("show")) throw new Error("show command not registered");
  });

  test("test_replace_registered", () => {
    if (!cli.commands.has("replace")) throw new Error("replace command not registered");
  });

  test("test_sample_config_registered", () => {
    if (!cli.commands.has("sample-config")) throw new Error("sample-config command not registered");
  });

  test("test_show_bump_registered", () => {
    if (!cli.commands.has("show-bump")) throw new Error("show-bump command not registered");
  });
});

describe("TestBumpDefaults", () => {
  // Critical default-value assertions for the bump command.
  test("test_regex_default_is_none", () => {
    // bump --regex/--no-regex must default to None (tri-state, not True/False).
    const param = getParam("bump", "regex");
    if (param === null) throw new Error("regex param not found on bump");
    if (param.default !== null) throw new Error(`regex default is ${param.default}, not None`);
  });

  test("test_ignore_missing_files_default_is_none", () => {
    // bump --ignore-missing-files must be a tri-state flag defaulting to None.
    const param = getParam("bump", "ignore_missing_files");
    if (param === null) throw new Error("ignore_missing_files param not found on bump");
    if (param.default !== null) throw new Error(`ignore_missing_files default is ${param.default}, not None`);
  });

  test("test_ignore_missing_version_default_is_none", () => {
    // bump --ignore-missing-version must be a tri-state flag defaulting to None.
    const param = getParam("bump", "ignore_missing_version");
    if (param === null) throw new Error("ignore_missing_version param not found on bump");
    if (param.default !== null) throw new Error(`ignore_missing_version default is ${param.default}, not None`);
  });
});

describe("TestReplaceDefaults", () => {
  // Critical default-value assertions for the replace command.
  test("test_regex_default_is_none", () => {
    // replace --regex/--no-regex must default to None (tri-state).
    const param = getParam("replace", "regex");
    if (param === null) throw new Error("regex param not found on replace");
    if (param.default !== null) throw new Error(`regex default is ${param.default}, not None`);
  });

  test("test_ignore_missing_files_is_flag", () => {
    // replace --ignore-missing-files must be a simple boolean flag (no --no- counterpart).
    const param = getParam("replace", "ignore_missing_files");
    if (param === null) throw new Error("ignore_missing_files param not found on replace");
    if (!param.isFlag) throw new Error("ignore_missing_files is not a flag");
  });

  test("test_ignore_missing_version_is_flag", () => {
    // replace --ignore-missing-version must be a simple boolean flag (no --no- counterpart).
    const param = getParam("replace", "ignore_missing_version");
    if (param === null) throw new Error("ignore_missing_version param not found on replace");
    if (!param.isFlag) throw new Error("ignore_missing_version is not a flag");
  });
});
