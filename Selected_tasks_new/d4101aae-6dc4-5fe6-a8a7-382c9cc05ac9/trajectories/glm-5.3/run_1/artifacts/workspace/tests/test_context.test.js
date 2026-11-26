/**
 * Tests for bumpversion.context, ported from `tests/test_context.py`.
 */

const { describe, test } = require("node:test");

const { calverStringToRegex, prefixedEnviron } = require("../lib/bumpversion/context.js");
const { assert } = require("./helpers.js");

/**
 * Mock the environment, like `patch.dict(os.environ, ..., clear=True)`.
 *
 * @param {object} mocked The mocked environment.
 * @param {Function} fn The function to run.
 * @returns {*} The function's result.
 */
function withMockedEnviron(mocked, fn) {
  const original = process.env;
  process.env = mocked;
  try {
    return fn();
  } finally {
    process.env = original;
  }
}

for (const [calverFormat, expectedRegex, id] of [
  ["{YYYY}.{MM}", "(?:[1-9][0-9]{3}).(?:1[0-2]|[1-9])", "year-month"],
  [
    "{YYYY}.{MM}.{DD}",
    "(?:[1-9][0-9]{3}).(?:1[0-2]|[1-9]).(?:3[0-1]|[1-2][0-9]|[1-9])",
    "year-month-day",
  ],
  ["{YYYY}.{WW}", "(?:[1-9][0-9]{3}).(?:5[0-3]|[1-4][0-9]|[0-9])", "year-week"],
  ["", "", "empty"],
  ["version-2.0", "version-2.0", "no-placeholders"],
  ["v{YYYY}-release-{MM}", "v(?:[1-9][0-9]{3})-release-(?:1[0-2]|[1-9])", "mixed-text-and-placeholders"],
  ["{invalid}", "{invalid}", "invalid-placeholder"],
]) {
  test(`test_calver_string_to_regex_replacements[${id}]`, () => {
    // The function should return the expected regex for the given CalVer format string.
    const result = calverStringToRegex(calverFormat);
    assert.equal(result, expectedRegex);
  });
}

describe("TestPrefixedEnviron", () => {
  // Tests for the prefixed_environ function.
  test("test_prefixed_environ_with_mocked_environment", () => {
    // Test that prefixed_environ returns a dictionary with prefixed keys.
    const mockedEnviron = { KEY1: "value1", KEY2: "value2" };
    const expectedResult = { $KEY1: "value1", $KEY2: "value2" };

    const result = withMockedEnviron(mockedEnviron, () => prefixedEnviron());

    assert.deepEqual(result, expectedResult);
  });

  test("test_prefixed_environ_with_empty_environment", () => {
    // Test that prefixed_environ works with an empty environment.
    const result = withMockedEnviron({}, () => prefixedEnviron());

    assert.deepEqual(result, {});
  });

  test("test_prefixed_environ_with_special_characters_in_keys", () => {
    // Test that prefixed_environ handles special characters in keys.
    const mockedEnviron = { KEY_WITH_$: "value1", "ANOTHER-KEY": "value2" };
    const expectedResult = { $KEY_WITH_$: "value1", $ANOTHER_KEY: "value2" };

    const result = withMockedEnviron(mockedEnviron, () => prefixedEnviron());

    assert.deepEqual(result, { $KEY_WITH_$: "value1", "$ANOTHER-KEY": "value2" });
  });
});
