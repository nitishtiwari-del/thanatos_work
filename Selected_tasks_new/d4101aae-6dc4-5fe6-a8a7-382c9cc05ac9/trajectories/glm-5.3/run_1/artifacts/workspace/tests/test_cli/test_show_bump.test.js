/**
 * Tests the show_bump command, ported from `tests/test_cli/test_show_bump.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const { cli } = require("../../lib/bumpversion/cli.js");
const { invokeCli } = require("../runner.js");
const { assert, fixturesPath, insideDir, tmpPath } = require("../helpers.js");

describe("test_cli_show_bump", () => {
  test("test_show_bump_uses_current_version", () => {
    // The show_bump subcommand should list the parts of the configuration.
    const tmp = tmpPath();
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));

    const result = insideDir(tmp, () => invokeCli(cli, ["show-bump"]));

    assert.equal(result.exitCode, 0);
    assert.equal(
      result.output,
      [
        "1.0.0 ── bump ─┬─ major ─── 2.0.0-dev",
        "               ├─ minor ─── 1.1.0-dev",
        "               ├─ patch ─── 1.0.1-dev",
        "               ╰─ release ─ invalid: The part has already the maximum value among " +
          "['dev', 'gamma'] and cannot be bumped.\n",
      ].join("\n"),
    );
  });

  test("test_show_bump_uses_passed_version", () => {
    // The show_bump subcommand should list the parts of the configuration.
    const tmp = tmpPath();
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));

    const result = insideDir(tmp, () => invokeCli(cli, ["show-bump", "1.2.3"]));

    assert.equal(result.exitCode, 0);
    assert.equal(
      result.output,
      [
        "1.2.3 ── bump ─┬─ major ─── 2.0.0-dev",
        "               ├─ minor ─── 1.3.0-dev",
        "               ├─ patch ─── 1.2.4-dev",
        "               ╰─ release ─ invalid: The part has already the maximum value among ['dev', 'gamma'] " +
          "and cannot be bumped.\n",
      ].join("\n"),
    );
  });
});
