"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { VERSION } = require("../../src/bumpversion/version");
const { runCli, tmpPath } = require("../helpers");

test("test_version_displays_library_version", (t) => {
  const directory = tmpPath(t);
  const result = runCli(["--version"], { cwd: directory });
  assert.strictEqual(result.status, 0);
  assert.strictEqual(result.stdout, `bump-my-version, version ${VERSION}\n`);
});
