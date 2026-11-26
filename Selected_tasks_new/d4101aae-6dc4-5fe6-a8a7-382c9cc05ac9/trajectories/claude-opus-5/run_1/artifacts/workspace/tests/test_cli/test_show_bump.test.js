"use strict";

const test = require("node:test");
const assert = require("node:assert");
const path = require("node:path");
const { runCli, tmpPath, writeFile } = require("../helpers");

/** Create a project with a simple configuration. */
function simpleProject(t) {
  const directory = tmpPath(t);
  writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
  return directory;
}

test("test_show_bump_uses_current_version", (t) => {
  const directory = simpleProject(t);
  const result = runCli(["show-bump"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(
    result.stdout,
    ["1.0.0 ── bump ─┬─ major ─ 2.0.0", "               ├─ minor ─ 1.1.0", "               ╰─ patch ─ 1.0.1\n"].join(
      "\n"
    )
  );
});

test("test_show_bump_uses_passed_version", (t) => {
  const directory = simpleProject(t);
  const result = runCli(["show-bump", "2.5.9"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(
    result.stdout,
    ["2.5.9 ── bump ─┬─ major ─ 3.0.0", "               ├─ minor ─ 2.6.0", "               ╰─ patch ─ 2.5.10\n"].join(
      "\n"
    )
  );
});
