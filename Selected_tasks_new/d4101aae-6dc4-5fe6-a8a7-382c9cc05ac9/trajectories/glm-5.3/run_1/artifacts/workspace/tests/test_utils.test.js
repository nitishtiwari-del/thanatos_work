/**
 * Tests for the utils module, ported from `tests/test_utils.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const utils = require("../lib/bumpversion/utils.js");

const DRIVE_PREFIX = "";

describe("TestGetNestedValue", () => {
  // Test the get_nested_value function.
  test("test_returns_value", () => {
    // It should return the value of the nested key.
    const d = { a: { b: { c: 1 } } };
    const path = "a.b.c";
    const expectedValue = 1;
    const actualValue = utils.getNestedValue(d, path);
    assert.equal(actualValue, expectedValue);
  });

  test("test_invalid_path_raises_keyerror", () => {
    // It should raise a KeyError if the path is invalid.
    const d = { a: { b: { c: 1 } } };
    const path = "a.b.d";
    assert.throws(() => utils.getNestedValue(d, path), utils.PyKeyError);
  });

  test("test_non_dict_element_raises_valueerror", () => {
    // It should raise a ValueError if an element in the path is not a dict.
    const d = { a: { b: { c: 1 } } };
    const path = "a.b.c.d";
    assert.throws(() => utils.getNestedValue(d, path), utils.PyValueError);
  });
});

describe("TestSetNestedValue", () => {
  // Test the set_nested_value function.
  test("test_sets_value", () => {
    // It should set the value of the nested key.
    const d = { a: { b: { c: 1 } } };
    const path = "a.b.c";
    const value = 2;
    const expectedD = { a: { b: { c: 2 } } };
    utils.setNestedValue(d, value, path);
    assert.deepEqual(d, expectedD);
  });

  test("test_invalid_path_raises_keyerror", () => {
    // It should raise a KeyError if the path is invalid.
    const d = { a: { b: { c: 1 } } };
    const path = "a.b.d.e";
    const value = 2;
    assert.throws(() => utils.setNestedValue(d, value, path), utils.PyKeyError);
  });

  test("test_non_dict_element_raises_valueerror", () => {
    // It should raise a ValueError if an element in the path is not a dict.
    const d = { a: { b: { c: 1 } } };
    const path = "a.b.c.d";
    const value = 2;
    assert.throws(() => utils.setNestedValue(d, value, path), utils.PyValueError);
  });
});

/**
 * Build the flag permutations, like `pytest_generate_tests`.
 *
 * @returns {string[]} The permutations.
 */
function flagPermutations() {
  const flags = ["a", "i", "L", "m", "s", "u", "x"];
  const permutes = [...flags];
  for (let size = 2; size <= flags.length; size += 1) {
    const combos = (offset, prefix) => {
      if (prefix.length === size) {
        permutes.push(prefix.join(""));
        return;
      }
      for (let i = offset; i < flags.length; i += 1) {
        combos(i + 1, [...prefix, flags[i]]);
      }
    };
    combos(0, []);
  }
  return permutes;
}

describe("TestExtractRegexFlags", () => {
  // The flag permutations are subtests, like pytest's parametrize.
  for (const flagPermutation of flagPermutations()) {
    test(`test_returns_flags_when_available[${flagPermutation}]`, () => {
      // It should return the flags when available.
      const regex = `(?${flagPermutation})abc`;
      const expected = ["abc", `(?${flagPermutation})`];
      const actualFlags = utils.extractRegexFlags(regex);
      assert.deepEqual(actualFlags, expected);
    });
  }

  test("test_returns_empty_string_when_no_flags", () => {
    // It should return an empty string when no flags are present.
    const regex = "abc";
    const expected = ["abc", ""];
    const actualFlags = utils.extractRegexFlags(regex);
    assert.deepEqual(actualFlags, expected);
  });
});

describe("test_is_subpath", () => {
  const cases = [
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent/subpath`], true],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent/subpath`], true],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent/subpath`], true],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/other/subpath`], false],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/other/subpath`], false],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/other/subpath`], false],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent`], true],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent`], true],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent`], true],
    [[`${DRIVE_PREFIX}/parent`, "relative/path"], true],
    [[`${DRIVE_PREFIX}/parent`, "relative/path"], true],
    [[`${DRIVE_PREFIX}/parent`, "relative/path"], true],
    // Security edge cases: path traversal attempts
    [[`${DRIVE_PREFIX}/repo`, `${DRIVE_PREFIX}/repo-evil`], false],
    [[`${DRIVE_PREFIX}/repo`, `${DRIVE_PREFIX}/repo2`], false],
    [[`${DRIVE_PREFIX}/parent`, `${DRIVE_PREFIX}/parent/../other`], false],
  ];
  for (const [[parent, path], expected] of cases) {
    test(`test_is_subpath[${parent}, ${path}, ${expected}]`, () => {
      // Test the is_subpath function.
      const result = utils.isSubpath(parent, path);
      assert.equal(result, expected);
    });
  }
});
