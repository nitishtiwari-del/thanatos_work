/**
 * Tests the version display, ported from `tests/test_cli/test_version_display.py`.
 */

const { describe, test } = require("node:test");

const { cli } = require("../../lib/bumpversion/cli.js");
const { invokeCli } = require("../runner.js");
const { assert } = require("../helpers.js");
const { version } = require("../../package.json");

describe("test_cli_version_display", () => {
  test("test_version_displays_library_version", () => {
    // Run the `version` subcommand and check the output matches the library version.
    const result = invokeCli(cli, ["--version"]);
    assert.ok(result.output.trim().includes(version), "Version number should match library version.");
  });
});
