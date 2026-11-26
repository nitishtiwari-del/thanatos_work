"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { runCli, tmpPath, FIXTURES_PATH } = require("../helpers");

/** Copy the basic configuration fixture into a temporary project. */
function basicProject(t) {
  const directory = tmpPath(t);
  fs.copyFileSync(path.join(FIXTURES_PATH, "basic_cfg.toml"), path.join(directory, "pyproject.toml"));
  return directory;
}

test("test_show", (t) => {
  const directory = basicProject(t);
  const result = runCli(["show", "current_version"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(result.stdout, "1.0.0\n");
});

test("test_show_and_increment", (t) => {
  const directory = basicProject(t);
  const result = runCli(["show", "--increment", "minor", "current_version", "new_version"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(result.stdout.trim(), "{'current_version': '1.0.0', 'new_version': '1.1.0-dev'}");
});

test("test_show_no_args", (t) => {
  const directory = basicProject(t);
  const expected = fs.readFileSync(path.join(FIXTURES_PATH, "basic_cfg_expected.txt"), "utf-8").trim();
  const result = runCli(["show"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(result.stdout.trim(), expected);
});
