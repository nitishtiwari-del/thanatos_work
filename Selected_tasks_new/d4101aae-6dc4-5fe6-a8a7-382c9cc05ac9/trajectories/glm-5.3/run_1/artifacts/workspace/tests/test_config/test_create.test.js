/**
 * Test the create function in the config module, ported from
 * `tests/test_config/test_create.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const toml = require("../../lib/toml/index.js");
const createModule = require("../../lib/bumpversion/config/create.js");
const { createConfiguration, getDefaultsFromDest, questionary } = createModule;
const { DEFAULTS } = require("../../lib/bumpversion/config/index.js");
const { assert, insideDir, tmpPath } = require("../helpers.js");

/** The basic configuration, like `BASIC_CONFIG`. */
const BASIC_CONFIG = {
  tool: {
    bumpversion: {
      commit: true,
      tag: true,
      current_version: "1.0.0",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)(\\-(?P<release>[a-z]+))?",
      serialize: ["{major}.{minor}.{patch}-{release}", "{major}.{minor}.{patch}"],
      files: [
        { filename: "setup.py" },
        { filename: "bumpversion/__init__.py" },
        { filename: "CHANGELOG.md", search: "**unreleased**", replace: "**v{new_version}**" },
      ],
      parts: {
        release: {
          optional_value: "gamma",
          values: ["dev", "gamma"],
        },
      },
    },
  },
};

/**
 * The default configuration with the scm_info, pep621_info and parts removed,
 * like the `default_config` fixture.
 *
 * @returns {object} The defaults.
 */
function defaultConfig() {
  const defaults = { ...DEFAULTS };
  delete defaults.scm_info;
  delete defaults.pep621_info;
  delete defaults.parts;
  delete defaults.files;
  return defaults;
}

describe("TestGetDefaultsFromDest", () => {
  // Test the get_defaults_from_dest function.
  test("test_existing_path_returns_existing_config", () => {
    // If the destination exists, the existing config should be returned.
    const tmp = tmpPath();
    fs.writeFileSync(path.join(tmp, "pyproject-1.toml"), toml.dumps(toml.item(BASIC_CONFIG)), "utf8");

    const { config } = insideDir(tmp, () => getDefaultsFromDest("pyproject-1.toml"));

    const expected = defaultConfig();
    Object.assign(expected, BASIC_CONFIG.tool.bumpversion);
    delete expected.files;
    delete expected.parts;

    assert.deepEqual(config, expected);
  });

  test("test_missing_path_returns_default_config", () => {
    // If the destination does not exist, the default config should be returned.
    const tmp = tmpPath();
    const { config } = insideDir(tmp, () => getDefaultsFromDest("pyproject-2.toml"));

    const expected = defaultConfig();
    expected.current_version = "0.1.0";

    assert.deepEqual(config, expected);
  });

  test("test_existing_path_with_no_config_returns_default_config", () => {
    // If the destination exists but has no config, the default config should be returned.
    const tmp = tmpPath();
    fs.writeFileSync(path.join(tmp, "pyproject-3.toml"), toml.dumps(toml.item({ tool: { poetry: {} } })), "utf8");

    const { config } = insideDir(tmp, () => getDefaultsFromDest("pyproject-3.toml"));

    const expected = defaultConfig();
    expected.current_version = "0.1.0";

    assert.deepEqual(config, expected);
  });

  test("test_existing_path_with_project_version_uses_project_version", () => {
    // If the destination exists and has a project version, the project version should be used as current_version.
    const tmp = tmpPath();
    fs.writeFileSync(
      path.join(tmp, "pyproject-4.toml"),
      toml.dumps(toml.item({ tool: { poetry: {} }, project: { version: "1.2.3" } })),
      "utf8",
    );

    const { config } = insideDir(tmp, () => getDefaultsFromDest("pyproject-4.toml"));

    const expected = defaultConfig();
    expected.current_version = "1.2.3";
    assert.deepEqual(config, expected);
  });
});

describe("TestCreateConfiguration", () => {
  // Test the create_configuration function.
  test("test_destination_without_prompt_returns_default_config", () => {
    // If the destination is provided and no prompt is requested, the default config should be returned.
    const tmp = tmpPath();
    const destinationConfig = insideDir(tmp, () => createConfiguration("pyproject.toml", false));

    const expected = defaultConfig();
    expected.current_version = "0.1.0";
    expected.commit_args = "";

    const bumpversion = destinationConfig.get("tool").get("bumpversion");
    assert.equal(toml.toPlain(bumpversion.get("allow_dirty")), expected.allow_dirty);
    assert.equal(toml.toPlain(bumpversion.get("commit")), expected.commit);
    assert.equal(toml.toPlain(bumpversion.get("commit_args")), expected.commit_args);
    assert.equal(toml.toPlain(bumpversion.get("current_version")), expected.current_version);
    assert.equal(toml.toPlain(bumpversion.get("ignore_missing_files")), expected.ignore_missing_files);
    assert.equal(toml.toPlain(bumpversion.get("ignore_missing_version")), expected.ignore_missing_version);
    assert.equal(toml.toPlain(bumpversion.get("message")), expected.message);
    assert.equal(toml.toPlain(bumpversion.get("parse")), expected.parse);
    assert.equal(toml.toPlain(bumpversion.get("regex")), expected.regex);
    assert.equal(toml.toPlain(bumpversion.get("replace")), expected.replace);
    assert.equal(toml.toPlain(bumpversion.get("search")), expected.search);
    assert.deepEqual(toml.toPlain(bumpversion.get("serialize")), [...expected.serialize]);
    assert.equal(toml.toPlain(bumpversion.get("sign_tags")), expected.sign_tags);
    assert.equal(toml.toPlain(bumpversion.get("tag")), expected.tag);
    assert.equal(toml.toPlain(bumpversion.get("tag_message")), expected.tag_message);
    assert.equal(toml.toPlain(bumpversion.get("tag_name")), expected.tag_name);
  });

  test("test_prompt_true_asks_questions_and_updates_result", () => {
    // If prompt is True, the user should be prompted for the configuration.
    const answer = {
      current_version: "1.2.3",
      commit: true,
      allow_dirty: true,
      tag: true,
      commit_args: "--no-verify",
    };
    const originalQuestionary = createModule.questionary;
    let askCount = 0;
    createModule.questionary = {
      text: originalQuestionary.text.bind(originalQuestionary),
      confirm: originalQuestionary.confirm.bind(originalQuestionary),
      form: () => ({
        ask: () => {
          askCount += 1;
          return answer;
        },
      }),
    };
    try {
      const tmp = tmpPath();
      const destinationConfig = insideDir(tmp, () => createConfiguration("pyproject.toml", true));

      const expected = defaultConfig();
      Object.assign(expected, answer);

      const bumpversion = destinationConfig.get("tool").get("bumpversion");
      assert.equal(toml.toPlain(bumpversion.get("allow_dirty")), expected.allow_dirty);
      assert.equal(toml.toPlain(bumpversion.get("commit")), expected.commit);
      assert.equal(toml.toPlain(bumpversion.get("commit_args")), expected.commit_args);
      assert.equal(toml.toPlain(bumpversion.get("current_version")), expected.current_version);
      assert.equal(toml.toPlain(bumpversion.get("ignore_missing_files")), expected.ignore_missing_files);
      assert.equal(toml.toPlain(bumpversion.get("ignore_missing_version")), expected.ignore_missing_version);
      assert.equal(toml.toPlain(bumpversion.get("message")), expected.message);
      assert.equal(toml.toPlain(bumpversion.get("parse")), expected.parse);
      assert.equal(toml.toPlain(bumpversion.get("regex")), expected.regex);
      assert.equal(toml.toPlain(bumpversion.get("replace")), expected.replace);
      assert.equal(toml.toPlain(bumpversion.get("search")), expected.search);
      assert.deepEqual(toml.toPlain(bumpversion.get("serialize")), [...expected.serialize]);
      assert.equal(toml.toPlain(bumpversion.get("sign_tags")), expected.sign_tags);
      assert.equal(toml.toPlain(bumpversion.get("tag")), expected.tag);
      assert.equal(toml.toPlain(bumpversion.get("tag_message")), expected.tag_message);
      assert.equal(toml.toPlain(bumpversion.get("tag_name")), expected.tag_name);
      assert.equal(askCount, 1);
    } finally {
      createModule.questionary = originalQuestionary;
    }
  });

  test("test_prompt_true_empty_current_version_removes_key", () => {
    // If prompt is True and if current_version is empty, that key should be missing in the answer.
    const answer = {
      current_version: "",
      commit: true,
      allow_dirty: true,
      tag: true,
      commit_args: "--no-verify",
    };
    const originalQuestionary = createModule.questionary;
    let askCount = 0;
    createModule.questionary = {
      text: originalQuestionary.text.bind(originalQuestionary),
      confirm: originalQuestionary.confirm.bind(originalQuestionary),
      form: () => ({
        ask: () => {
          askCount += 1;
          return answer;
        },
      }),
    };
    try {
      const tmp = tmpPath();
      const destinationConfig = insideDir(tmp, () => createConfiguration("pyproject.toml", true));

      assert.equal(toml.toPlain(destinationConfig.get("tool").get("bumpversion")).hasOwnProperty("current_version"), false);
      assert.equal(askCount, 1);
    } finally {
      createModule.questionary = originalQuestionary;
    }
  });
});
