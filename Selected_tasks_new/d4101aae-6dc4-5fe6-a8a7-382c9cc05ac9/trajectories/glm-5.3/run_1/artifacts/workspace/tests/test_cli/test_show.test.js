/**
 * Tests for the show subcommand, ported from `tests/test_cli/test_show.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const { cli } = require("../../lib/bumpversion/cli.js");
const { invokeCli } = require("../runner.js");
const { assert, fixturesPath, insideDir, readFixture, tmpPath } = require("../helpers.js");

describe("test_cli_show", () => {
  test("test_show", () => {
    // The show subcommand should list the parts of the configuration.
    const tmp = tmpPath();
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));

    const result = insideDir(tmp, () => invokeCli(cli, ["show", "current_version"]));

    assert.equal(result.exitCode, 0);
    assert.deepEqual(result.output.split("\n").filter((line) => line !== ""), ["1.0.0"]);
  });

  test("test_show_and_increment", () => {
    // The show subcommand should increment the version and display it.
    const tmp = tmpPath();
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));

    const result = insideDir(tmp, () => invokeCli(cli, ["show", "new_version", "--increment", "minor"]));

    assert.equal(result.exitCode, 0);
    assert.deepEqual(result.output.split("\n").filter((line) => line !== ""), ["1.1.0-dev"]);
  });

  test("test_show_no_args", () => {
    // The show subcommand should list the entire configuration.
    const tmp = tmpPath();
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));
    const expectedOutput = readFixture("basic_cfg_expected.yaml");

    const result = insideDir(tmp, () => invokeCli(cli, ["show", "--format", "yaml"]));

    assert.equal(result.exitCode, 0);
    assert.equal(result.output.trim(), expectedOutput.trim());
  });
});
