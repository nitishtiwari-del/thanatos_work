"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { readIniFile, updateIniConfigFile } = require("../../src/bumpversion/config/files_legacy");
const { getConfiguration } = require("../../src/bumpversion/config");
const { tmpPath, inDir, writeFile, captureOutput, FIXTURES_PATH } = require("../helpers");

test("test_read_ini_file", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.cfg");
  writeFile(
    configPath,
    [
      "[bumpversion]",
      "current_version = 1.0.0",
      "commit = True",
      "tag = False",
      "",
      "[bumpversion:file:setup.py]",
      "search = version = {current_version}",
      "",
      "[bumpversion:glob:docs/*.md]",
      "",
      "[bumpversion:part:release]",
      "optional_value = gamma",
      "values =",
      "  dev",
      "  gamma",
      "",
      "[other]",
      "ignored = true",
      "",
    ].join("\n")
  );
  const config = readIniFile(configPath);
  assert.strictEqual(config.current_version, "1.0.0");
  assert.strictEqual(config.commit, true);
  assert.strictEqual(config.tag, false);
  assert.deepStrictEqual(config.files[0], { filename: "setup.py", search: "version = {current_version}" });
  assert.deepStrictEqual(config.files[1], { glob: "docs/*.md" });
  assert.deepStrictEqual(config.parts.release, { optional_value: "gamma", values: ["dev", "gamma"] });
  assert.ok(!("ignored" in config));
});

test("test_independent_falsy_value_in_config_does_not_bump_independently", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.cfg");
  writeFile(
    configPath,
    ["[bumpversion]", "current_version = 1.0.0", "", "[bumpversion:part:build]", "independent = False", ""].join("\n")
  );
  const config = readIniFile(configPath);
  assert.strictEqual(config.parts.build.independent, false);
});

test("test_correct_interpolation_for_setup_cfg_files", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, "setup.cfg");
  fs.copyFileSync(path.join(FIXTURES_PATH, "interpolation", "setup.cfg"), configPath);
  const config = readIniFile(configPath);
  assert.ok(!String(config.message || "").includes("%(current_version)s"));
});

test("test_update_ini_config_file", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.cfg");
  writeFile(configPath, "[bumpversion]\ncurrent_version = 1.0.0\ntag = False\n");
  captureOutput(() => updateIniConfigFile(configPath, "1.0.0", "1.1.0", false));
  assert.strictEqual(fs.readFileSync(configPath, "utf-8"), "[bumpversion]\ncurrent_version = 1.1.0\ntag = False\n");
});

test("test_file_keyword_with_suffix_is_accepted", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.cfg");
  writeFile(configPath, "[bumpversion]\ncurrent_version = 1.0.0\n\n[bumpversion:file(special):VERSION]\n");
  const config = readIniFile(configPath);
  assert.deepStrictEqual(config.files[0], { filename: "VERSION" });
});

test("test_utf8_message_from_config_file", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.cfg");
  writeFile(configPath, "[bumpversion]\ncurrent_version = 1.0.0\nmessage = Bump → {new_version}\n");
  const config = readIniFile(configPath);
  assert.strictEqual(config.message, "Bump → {new_version}");
});

test("test_current_version_is_always_a_string", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.cfg");
  writeFile(configPath, "[bumpversion]\ncurrent_version = 2024\n");
  const config = readIniFile(configPath);
  assert.strictEqual(config.current_version, "2024");
  inDir(directory, () => {
    const { value } = captureOutput(() => getConfiguration(configPath));
    assert.strictEqual(value.current_version, "2024");
  });
});
