"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { Border, BOX_CHARS, connectionStr, leadString, labeledLine, visualize } = require("../src/bumpversion/visualize");
const { getConfiguration } = require("../src/bumpversion/config");
const { tmpPath, inDir, captureOutput, FIXTURES_PATH } = require("./helpers");

test("TestLeadString", async (t) => {
  await t.test("test_returns_string_with_bump", () => {
    assert.strictEqual(leadString("1.0.0", new Border(BOX_CHARS.light)), "1.0.0 ── bump ─");
  });

  await t.test("test_returns_blank_string", () => {
    assert.strictEqual(leadString("1.0.0", new Border(BOX_CHARS.light), true), "               ");
  });
});

test("TestConnectionStr", async (t) => {
  await t.test("test_returns_correct_connection_string", () => {
    const border = new Border(BOX_CHARS.light);
    assert.strictEqual(connectionStr(border, true, true), border.dividerRight + border.line);
    assert.strictEqual(connectionStr(border, true, false), border.dividerDown + border.line);
    assert.strictEqual(connectionStr(border, false, true), border.cornerBottomLeft + border.line);
    assert.strictEqual(connectionStr(border, false, false), border.line.repeat(2));
  });
});

test("TestLabeledLine", async (t) => {
  await t.test("test_no_label_fill_when_no_fit_length", () => {
    const border = new Border(BOX_CHARS.light);
    assert.strictEqual(labeledLine("major", border, null), " major ─ ");
  });

  await t.test("test_pads_label_if_fit_length", () => {
    const border = new Border(BOX_CHARS.light);
    assert.strictEqual(labeledLine("major", border, 10), " major ────── ");
  });
});

test("TestVisualize", async (t) => {
  await t.test("test_outputs_using_default_config", (subtest) => {
    const directory = tmpPath(subtest);
    const { out } = inDir(directory, () => {
      const config = getConfiguration(path.join(directory, "missing.toml"), { current_version: "1.0.0" });
      return captureOutput(() => visualize(config, "1.0.0"));
    });
    assert.strictEqual(
      out,
      ["1.0.0 ── bump ─┬─ major ─ 2.0.0", "               ├─ minor ─ 1.1.0", "               ╰─ patch ─ 1.0.1\n"].join(
        "\n"
      )
    );
  });

  await t.test("test_indicates_invalid_paths", (subtest) => {
    const directory = tmpPath(subtest);
    const configPath = path.join(directory, ".bumpversion-1.toml");
    fs.copyFileSync(path.join(FIXTURES_PATH, "basic_cfg.toml"), configPath);
    const { out } = inDir(directory, () => {
      const config = getConfiguration(configPath);
      return captureOutput(() => visualize(config, "1.0.0"));
    });
    assert.strictEqual(
      out,
      [
        "1.0.0 ── bump ─┬─ major ─── 2.0.0-dev",
        "               ├─ minor ─── 1.1.0-dev",
        "               ├─ patch ─── 1.0.1-dev",
        "               ╰─ release ─ invalid: The part has already the maximum value among ['dev', 'gamma'] and cannot be bumped.\n",
      ].join("\n")
    );
  });
});
