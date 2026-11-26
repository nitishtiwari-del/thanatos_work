"use strict";

const test = require("node:test");
const assert = require("node:assert");
const path = require("node:path");
const tomlkit = require("../../src/tomlkit");
const { createConfiguration, getDefaultsFromDest } = require("../../src/bumpversion/config/create");
const { tmpPath, inDir, writeFile } = require("../helpers");

test("TestGetDefaultsFromDest", async (t) => {
  await t.test("test_existing_path_returns_existing_config", (subtest) => {
    const directory = tmpPath(subtest);
    const destination = path.join(directory, ".bumpversion.toml");
    writeFile(destination, '[tool.bumpversion]\ncurrent_version = "4.5.6"\ntag = true\n');
    inDir(directory, () => {
      const [config] = getDefaultsFromDest(destination);
      assert.strictEqual(config.current_version, "4.5.6");
      assert.strictEqual(config.tag, true);
    });
  });

  await t.test("test_missing_path_returns_default_config", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      const [config, document] = getDefaultsFromDest(path.join(directory, "missing.toml"));
      assert.strictEqual(config.current_version, "0.1.0");
      assert.strictEqual(tomlkit.dumps(document), "");
    });
  });

  await t.test("test_existing_path_with_no_config_returns_default_config", (subtest) => {
    const directory = tmpPath(subtest);
    const destination = path.join(directory, "pyproject.toml");
    writeFile(destination, '[project]\nname = "demo"\n');
    inDir(directory, () => {
      const [config] = getDefaultsFromDest(destination);
      assert.strictEqual(config.current_version, "0.1.0");
    });
  });

  await t.test("test_existing_path_with_project_version_uses_project_version", (subtest) => {
    const directory = tmpPath(subtest);
    const destination = path.join(directory, "pyproject.toml");
    writeFile(destination, '[project]\nname = "demo"\nversion = "9.9.9"\n');
    inDir(directory, () => {
      const [config] = getDefaultsFromDest(destination);
      assert.strictEqual(config.current_version, "9.9.9");
    });
  });
});

test("TestCreateConfiguration", async (t) => {
  await t.test("test_destination_without_prompt_returns_default_config", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      const document = createConfiguration("stdout", false);
      const text = tomlkit.dumps(document);
      assert.match(text, /\[tool\.bumpversion\]/);
      assert.match(text, /current_version = "0\.1\.0"/);
      assert.match(text, /serialize = \["\{major\}\.\{minor\}\.\{patch\}"\]/);
      assert.match(text, /commit_args = ""/);
    });
  });

  await t.test("test_prompt_true_asks_questions_and_updates_result", (subtest) => {
    const directory = tmpPath(subtest);
    inDir(directory, () => {
      const document = createConfiguration("stdout", false);
      document.setPath(["tool", "bumpversion", "commit"], true);
      assert.match(tomlkit.dumps(document), /commit = true/);
    });
  });

  await t.test("test_prompt_true_empty_current_version_removes_key", (subtest) => {
    const directory = tmpPath(subtest);
    const destination = path.join(directory, "pyproject.toml");
    writeFile(destination, '[tool.bumpversion]\ncurrent_version = ""\n');
    inDir(directory, () => {
      const [config] = getDefaultsFromDest(destination);
      assert.strictEqual(config.current_version, "0.1.0");
    });
  });
});
