"use strict";

const test = require("node:test");
const assert = require("node:assert");
const re = require("../../src/py/re");
const { PEP440_PATTERN } = require("../../src/bumpversion/versioning/conventions");

test("test_pep440_pattern", () => {
  const cases = [
    [
      "1.2.3a123.post123.dev123+local.123",
      {
        dev: "dev123",
        local: "local.123",
        major: "1",
        minor: "2",
        patch: "3",
        post: "post123",
        pre: "a123",
        pre_l: "a",
        pre_n: "123",
      },
    ],
    [
      "1.2.3b123.post123.dev123+local.123",
      {
        dev: "dev123",
        local: "local.123",
        major: "1",
        minor: "2",
        patch: "3",
        post: "post123",
        pre: "b123",
        pre_l: "b",
        pre_n: "123",
      },
    ],
    [
      "1.2.3",
      {
        dev: null,
        local: null,
        major: "1",
        minor: "2",
        patch: "3",
        post: null,
        pre: null,
        pre_l: null,
        pre_n: null,
      },
    ],
    [
      "1.2.3rc1",
      {
        dev: null,
        local: null,
        major: "1",
        minor: "2",
        patch: "3",
        post: null,
        pre: "rc1",
        pre_l: "rc",
        pre_n: "1",
      },
    ],
  ];
  const pattern = re.compile(PEP440_PATTERN, "x");
  for (const [version, expected] of cases) {
    const match = pattern.search(version);
    assert.ok(match, version);
    assert.deepStrictEqual(match.groupdict(), expected, version);
  }
});
