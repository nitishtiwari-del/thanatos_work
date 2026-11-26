/**
 * Tests of the visualize module, ported from `tests/test_visualize.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const { Border, BOX_CHARS, connectionStr, labeledLine, leadString, visualize } = require("../lib/bumpversion/visualize.js");
const { getConfiguration } = require("../lib/bumpversion/config/index.js");
const { assert, captureStdout, fixturesPath, tmpPath } = require("./helpers.js");

describe("TestLeadString", () => {
  // Tests of the lead_string function.
  test("test_returns_string_with_bump", () => {
    assert.equal(leadString("1.0.0", new Border(...BOX_CHARS.light)), "1.0.0 ── bump ─");
  });

  test("test_returns_blank_string", () => {
    assert.equal(leadString("1.0.0", new Border(...BOX_CHARS.light), true), "               ");
  });
});

describe("TestConnectionStr", () => {
  // Tests of the connection_str function.
  test("test_returns_correct_connection_string", () => {
    const border = new Border(...BOX_CHARS.light);
    assert.equal(connectionStr(border, true, true), border.dividerRight + border.line);
    assert.equal(connectionStr(border, true, false), border.dividerDown + border.line);
    assert.equal(connectionStr(border, false, true), border.cornerBottomLeft + border.line);
    assert.equal(connectionStr(border, false, false), border.line.repeat(2));
  });
});

describe("TestLabeledLine", () => {
  // Tests of the labeled_line function.
  test("test_no_label_fill_when_no_fit_length", () => {
    // Without a fit_length, there will be no filler in the line.
    const border = new Border(...BOX_CHARS.light);
    assert.equal(labeledLine("major", border, null), " major ─ ");
  });

  test("test_pads_label_if_fit_length", () => {
    // Without a fit_length, there will be no filler in the line.
    const border = new Border(...BOX_CHARS.light);
    assert.equal(labeledLine("major", border, 10), " major ────── ");
  });
});

describe("TestVisualize", () => {
  // Tests of the visualize function.
  test("test_outputs_using_default_config", () => {
    // Test that the correct string is returned.
    const tmp = tmpPath();
    const config = getConfiguration(path.join(tmp, "missing.toml"), { current_version: "1.0.0" });
    const output = captureStdout(() => visualize(config, "1.0.0"));
    assert.equal(
      output,
      ["1.0.0 ── bump ─┬─ major ─ 2.0.0", "               ├─ minor ─ 1.1.0", "               ╰─ patch ─ 1.0.1\n"].join(
        "\n",
      ),
    );
  });

  test("test_indicates_invalid_paths", () => {
    // Test that the correct string is returned.
    const tmp = tmpPath();
    const configContent = fs.readFileSync(path.join(fixturesPath, "basic_cfg.toml"), "utf8");
    const configPath = path.join(tmp, ".bumpversion-1.toml");
    fs.writeFileSync(configPath, configContent, "utf8");
    const config = getConfiguration(configPath);
    const output = captureStdout(() => visualize(config, "1.0.0"));
    assert.equal(
      output,
      [
        "1.0.0 ── bump ─┬─ major ─── 2.0.0-dev",
        "               ├─ minor ─── 1.1.0-dev",
        "               ├─ patch ─── 1.0.1-dev",
        "               ╰─ release ─ invalid: The part has already the maximum value among ['dev', 'gamma'] and cannot be bumped.\n",
      ].join("\n"),
    );
  });
});
