"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const show = require("../src/bumpversion/show");
const { getConfiguration } = require("../src/bumpversion/config");
const { tmpPath, inDir, captureOutput, FIXTURES_PATH } = require("./helpers");

const mapping = { key1: "value1", "dict-key": { "dict-key-key1": "value2-1" } };

/** An object for testing attribute and index lookups. */
class SimpleObj {
  /**
   * @param {object} dictAttr A mapping attribute.
   * @param {Array} listAttr A list attribute.
   */
  constructor(dictAttr, listAttr) {
    this.dict_attr = dictAttr;
    this.list_attr = listAttr;
  }

  /** @returns {*} A property that always fails, like the original's `exc`. */
  get exc() {
    throw new Error("not available");
  }
}

const testObj = new SimpleObj(mapping, ["a", "b", "c", "d"]);

test("test_resolve_name", () => {
  assert.strictEqual(show.resolveName(mapping, "key1"), "value1");
  assert.strictEqual(show.resolveName(mapping, "dict-key.dict-key-key1"), "value2-1");
  assert.deepStrictEqual(show.resolveName(testObj, "dict_attr"), mapping);
  assert.strictEqual(show.resolveName(testObj, "list_attr.2"), "c");
});

test("test_resolve_name_default", () => {
  assert.strictEqual(show.resolveName(mapping, "key3", "default"), "default");
});

test("test_resolve_name_property_error", () => {
  assert.strictEqual(show.resolveName(testObj, "exc", "default"), "default");
});

/** Copy the basic configuration fixture into a temporary project. */
function basicProject(t) {
  const directory = tmpPath(t);
  const configPath = path.join(directory, "pyproject.toml");
  fs.copyFileSync(path.join(FIXTURES_PATH, "basic_cfg.toml"), configPath);
  return { directory, configPath };
}

const FOUR_ARGS_DEFAULT_OUTPUT =
  "{'allow_dirty': False,\n 'current_version': '1.0.0',\n 'sign_tags': False,\n 'tag': True}";
const FOUR_ARGS_YAML_OUTPUT = 'allow_dirty: false\ncurrent_version: "1.0.0"\nsign_tags: false\ntag: true';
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

test("test_do_show", async (t) => {
  const cases = [
    { id: "no-arguments-default", args: [], format: "default", expected: "DEFAULT" },
    { id: "no-arguments-yaml", args: [], format: "yaml", expected: "YAML" },
    { id: "no-arguments-json", args: [], format: "json", expected: "JSON" },
    { id: "all-argument-default", args: ["all"], format: "default", expected: "DEFAULT" },
    { id: "all-argument-in-args-default", args: ["all", "current_version"], format: "default", expected: "DEFAULT" },
    { id: "current_version", args: ["current_version"], format: "default", expected: "1.0.0" },
    {
      id: "four_args_default",
      args: ["current_version", "allow_dirty", "sign_tags", "tag"],
      format: "default",
      expected: FOUR_ARGS_DEFAULT_OUTPUT,
    },
    {
      id: "dotted-default",
      args: ["files.1.filename", "current_version", "parts.release.values"],
      format: "default",
      expected: DOTTED_DEFAULT_OUTPUT,
    },
    {
      id: "dotted-yaml",
      args: ["files.1.filename", "current_version", "parts.release.values"],
      format: "yaml",
      expected: DOTTED_YAML_OUTPUT,
    },
    {
      id: "dotted-json",
      args: ["files.1.filename", "current_version", "parts.release.values"],
      format: "json",
      expected: DOTTED_JSON_OUTPUT,
    },
  ];
  const expectations = {
    DEFAULT: fs.readFileSync(path.join(FIXTURES_PATH, "basic_cfg_expected.txt"), "utf-8").trim(),
    YAML: fs.readFileSync(path.join(FIXTURES_PATH, "basic_cfg_expected.yaml"), "utf-8").trim(),
    JSON: fs.readFileSync(path.join(FIXTURES_PATH, "basic_cfg_expected_full.json"), "utf-8").trim(),
  };
  for (const item of cases) {
    await t.test(item.id, (subtest) => {
      const { directory, configPath } = basicProject(subtest);
      const { out } = inDir(directory, () => {
        const config = getConfiguration(configPath);
        return captureOutput(() => show.doShow(item.args, { config, format_: item.format }));
      });
      const expected = expectations[item.expected] ?? item.expected;
      assert.strictEqual(out.trim(), expected);
    });
  }
});

test("test_do_show_increment", (t) => {
  const { directory, configPath } = basicProject(t);
  const { out } = inDir(directory, () => {
    const config = getConfiguration(configPath);
    return captureOutput(() =>
      show.doShow(["current_version", "new_version"], { config, format_: "default", increment: "minor" })
    );
  });
  assert.strictEqual(out.trim(), "{'current_version': '1.0.0', 'new_version': '1.1.0-dev'}");
});

/** The four argument outputs are also available as yaml and json. */
test("test_do_show_formats", (t) => {
  const { directory, configPath } = basicProject(t);
  const { out } = inDir(directory, () => {
    const config = getConfiguration(configPath);
    return captureOutput(() =>
      show.doShow(["current_version", "allow_dirty", "sign_tags", "tag"], { config, format_: "yaml" })
    );
  });
  assert.strictEqual(out.trim(), FOUR_ARGS_YAML_OUTPUT);
});
