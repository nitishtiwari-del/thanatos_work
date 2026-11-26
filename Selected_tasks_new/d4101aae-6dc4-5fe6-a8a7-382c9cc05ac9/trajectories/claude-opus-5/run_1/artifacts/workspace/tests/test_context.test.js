"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { calverStringToRegex, prefixedEnviron } = require("../src/bumpversion/context");

test("test_calver_string_to_regex_replacements", () => {
  const cases = [
    ["{YYYY}.{MM}", "(?:[1-9][0-9]{3}).(?:1[0-2]|[1-9])"],
    ["{YYYY}.{MM}.{DD}", "(?:[1-9][0-9]{3}).(?:1[0-2]|[1-9]).(?:3[0-1]|[1-2][0-9]|[1-9])"],
    ["{YYYY}.{WW}", "(?:[1-9][0-9]{3}).(?:5[0-3]|[1-4][0-9]|[0-9])"],
    ["", ""],
    ["version-2.0", "version-2.0"],
    ["v{YYYY}-release-{MM}", "v(?:[1-9][0-9]{3})-release-(?:1[0-2]|[1-9])"],
    ["{invalid}", "{invalid}"],
  ];
  for (const [calverFormat, expected] of cases) {
    assert.strictEqual(calverStringToRegex(calverFormat), expected, calverFormat);
  }
});

test("TestPrefixedEnviron", async (t) => {
  const original = process.env;
  t.after(() => {
    process.env = original;
  });

  await t.test("test_prefixed_environ_with_mocked_environment", () => {
    process.env = { KEY1: "value1", KEY2: "value2" };
    assert.deepStrictEqual(prefixedEnviron(), { $KEY1: "value1", $KEY2: "value2" });
  });

  await t.test("test_prefixed_environ_with_empty_environment", () => {
    process.env = {};
    assert.deepStrictEqual(prefixedEnviron(), {});
  });

  await t.test("test_prefixed_environ_with_special_characters_in_keys", () => {
    process.env = { "KEY_WITH_$": "value1", "ANOTHER-KEY": "value2" };
    assert.deepStrictEqual(prefixedEnviron(), { "$KEY_WITH_$": "value1", "$ANOTHER-KEY": "value2" });
  });
});
