"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { getConfiguration } = require("../../src/bumpversion/config");
const { tmpPath, inDir, gitInit, writeFile, captureOutput } = require("../helpers");

test("test_uses_pep621_version_when_missing_current_version", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, "pyproject.toml");
  writeFile(configPath, '[project]\nname = "demo"\nversion = "5.4.3"\n\n[tool.bumpversion]\ntag = false\n');
  inDir(directory, () => {
    assert.strictEqual(getConfiguration(configPath).current_version, "5.4.3");
  });
});

test("test_uses_tag_when_missing_current_version", (t) => {
  const directory = tmpPath(t);
  writeFile(path.join(directory, "VERSION"), "1.0.0\n");
  writeFile(path.join(directory, ".bumpversion.toml"), "[tool.bumpversion]\ntag = false\n");
  gitInit(directory);
  execFileSync("git", ["tag", "v7.8.9"], { cwd: directory });
  inDir(directory, () => {
    assert.strictEqual(getConfiguration(path.join(directory, ".bumpversion.toml")).current_version, "7.8.9");
  });
});

test("test_warns_only_when_version_is_behind_tag", (t) => {
  const directory = tmpPath(t);
  writeFile(path.join(directory, "VERSION"), "1.0.0\n");
  writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "0.9.0"\n');
  gitInit(directory);
  execFileSync("git", ["tag", "v1.0.0"], { cwd: directory });
  const behind = inDir(directory, () =>
    captureOutput(() => getConfiguration(path.join(directory, ".bumpversion.toml")))
  );
  assert.match(behind.err, /does not match last tagged version/);

  fs.writeFileSync(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.1.0"\n');
  const ahead = inDir(directory, () =>
    captureOutput(() => getConfiguration(path.join(directory, ".bumpversion.toml")))
  );
  assert.strictEqual(ahead.err, "");
});
