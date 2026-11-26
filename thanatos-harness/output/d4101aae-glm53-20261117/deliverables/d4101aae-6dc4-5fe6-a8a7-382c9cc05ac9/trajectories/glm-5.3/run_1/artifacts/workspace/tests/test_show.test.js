/**
 * Tests for the show module, ported from `tests/test_show.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const show = require("../lib/bumpversion/show.js");
const config = require("../lib/bumpversion/config/index.js");
const { captureStdout, fixturesPath, insideDir, tmpPath } = require("./helpers.js");

const mapping = { key1: "value1", "dict-key": { "dict-key-key1": "value2-1" } };

/** An object for testing, like the `SimpleObj` dataclass. */
const testObj = {
  dict_attr: mapping,
  list_attr: ["a", "b", "c", "d"],
  get exc() {
    throw new Error("not available");
  },
};

describe("test_show", () => {
  for (const [name, data, expected, id] of [
    ["key1", mapping, "value1", "simple mapping"],
    ["dict-key.dict-key-key1", mapping, "value2-1", "nested mapping"],
    ["dict_attr", testObj, mapping, "attribute lookup"],
    ["list_attr.2", testObj, "c", "list lookup"],
  ]) {
    test(`test_resolve_name[${id}]`, () => {
      // Test the resolve_name method gets the correct values.
      const { assert } = require("./helpers.js");
      assert.deepEqual(show.resolveName(data, name), expected);
    });
  }

  test("test_resolve_name_default", () => {
    // Test a default value.
    const { assert } = require("./helpers.js");
    assert.equal(show.resolveName(mapping, "key3", "default"), "default");
  });

  test("test_resolve_name_property_error", () => {
    // An error in a property returns default.
    const { assert } = require("./helpers.js");
    assert.equal(show.resolveName(testObj, "exc", "default"), "default");
  });

  const DEFAULT_OUTPUT = require("./helpers.js").readFixture("basic_cfg_expected.txt").trim();
  const YAML_OUTPUT = require("./helpers.js").readFixture("basic_cfg_expected.yaml").trim();
  const JSON_OUTPUT = require("./helpers.js").readFixture("basic_cfg_expected_full.json").trim();

  const FOUR_ARGS_DEFAULT_OUTPUT =
    "{'allow_dirty': False,\n 'current_version': '1.0.0',\n 'sign_tags': False,\n 'tag': True}";
  const FOUR_ARGS_YAML_OUTPUT = 'allow_dirty: false\ncurrent_version: "1.0.0"\nsign_tags: false\ntag: true';
  const FOUR_ARGS_JSON_OUTPUT =
    '{"allow_dirty": false, "current_version": "1.0.0", "sign_tags": false, "tag": true}';

  const DOTTED_DEFAULT_OUTPUT =
    "{'current_version': '1.0.0',\n 'files.1.filename': 'bumpversion/__init__.py',\n" +
    " 'parts.release.values': ['dev', 'gamma']}";
  const DOTTED_YAML_OUTPUT =
    'current_version: "1.0.0"\n' +
    'files.1.filename: "bumpversion/__init__.py"\n' +
    "parts.release.values:\n" +
    '  - "dev"\n' +
    '  - "gamma"';
  const DOTTED_JSON_OUTPUT =
    '{\n  "current_version": "1.0.0",' +
    '\n  "files.1.filename": "bumpversion/__init__.py",\n  "parts.release.values": [\n    "dev",\n    "gamma"\n  ]\n}';

  for (const [reqArgs, format_, expected, id] of [
    [[], null, DEFAULT_OUTPUT, "no-arguments-default"],
    [[], "yaml", YAML_OUTPUT, "no-arguments-yaml"],
    [[], "json", JSON_OUTPUT, "no-arguments-json"],
    [["all"], null, DEFAULT_OUTPUT, "all-argument-default"],
    [["all", "current_version"], null, DEFAULT_OUTPUT, "all-argument-in-args-default"],
    [["current_version"], "default", "1.0.0", "current_version"],
    [["current_version", "allow_dirty", "sign_tags", "tag"], "default", FOUR_ARGS_DEFAULT_OUTPUT, "four_args_default"],
    [
      ["files.1.filename", "current_version", "parts.release.values"],
      "default",
      DOTTED_DEFAULT_OUTPUT,
      "dotted-default",
    ],
    [["files.1.filename", "current_version", "parts.release.values"], "yaml", DOTTED_YAML_OUTPUT, "dotted-yaml"],
    [["files.1.filename", "current_version", "parts.release.values"], "json", DOTTED_JSON_OUTPUT, "dotted-json"],
  ]) {
    test(`test_do_show[${id}]`, () => {
      // Test the show method.
      const { assert } = require("./helpers.js");
      const tmp = tmpPath();
      fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));
      const output = insideDir(tmp, () => {
        // `fixtures_path.joinpath(config_path)` with an absolute path yields the
        // path itself.
        const conf = config.getConfiguration(path.join(tmp, "pyproject.toml"));
        return captureStdout(() => show.doShow(reqArgs, { config: conf, format_: format_ }));
      });
      assert.equal(output.trim(), expected);
    });
  }

  test("test_do_show_increment", () => {
    // Test the show method with increment.
    const { assert } = require("./helpers.js");
    const tmp = tmpPath();
    fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), path.join(tmp, "pyproject.toml"));
    const output = insideDir(tmp, () => {
      // `fixtures_path.joinpath(config_path)` with an absolute path yields the
      // path itself.
      const conf = config.getConfiguration(path.join(tmp, "pyproject.toml"));
      return captureStdout(() =>
        show.doShow(["current_version", "new_version"], { config: conf, format_: "default", increment: "minor" }),
      );
    });
    assert.equal(output.trim(), "{'current_version': '1.0.0', 'new_version': '1.1.0-dev'}");
  });
});
