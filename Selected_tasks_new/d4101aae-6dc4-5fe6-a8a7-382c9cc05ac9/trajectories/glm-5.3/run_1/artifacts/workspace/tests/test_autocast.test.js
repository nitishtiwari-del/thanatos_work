/**
 * Tests for the autocast module, ported from `tests/test_autocast.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const autocast = require("../lib/bumpversion/autocast.js");

describe("test_autocast", () => {
  for (const [value, expected, id] of [
    ["true", true, "true"],
    ["false", false, "false"],
    ["True", true, "True"],
    ["False", false, "False"],
  ]) {
    test(`test_boolify_valid[${id}]`, () => {
      // Test the boolify function.
      assert.equal(autocast.boolify(value), expected);
    });
  }

  for (const [value, id] of [
    [1, "int"],
    ["string", "str"],
  ]) {
    test(`test_boolify_invalid[${id}]`, () => {
      // Test the boolify function.
      assert.throws(() => autocast.boolify(value), { name: "ValueError" });
    });
  }

  test("test_noneify", () => {
    // noneify should return None if the string is None.
    assert.equal(autocast.noneify("None"), null);
    assert.throws(() => autocast.noneify("0"), { name: "ValueError" });
  });

  const listifyCases = [
    ["1,2,3,4", [1, 2, 3, 4], "int"],
    ["1\n2\n3\n4", [1, 2, 3, 4], "int"],
    ["s,t,r", ["s", "t", "r"], "str"],
    ["s,\nt,\nr\n", ["s,", "t,", "r"], "str_newline"],
    ["1.1,2,3.14", [1.1, 2.0, 3.14], "float"],
    ["True,False,true,false", [true, false, true, false], "bool"],
    ["None,None,None", [null, null, null], "none"],
    ["\nNone\nNone\nNone\n", [null, null, null], "none with extra newlines"],
  ];
  for (const [value, expected, id] of listifyCases) {
    test(`test_listify_valid[${id}]`, () => {
      // Test the listify function. Floats come back wrapped as `PyFloat`,
      // so their numeric values are compared.
      const actual = autocast.listify(value).map((item) => (item && item.value !== undefined ? item.value : item));
      assert.deepEqual(actual, expected);
    });
  }

  test("test_listify_invalid", () => {
    // Every element of the list should be the same type.
    assert.throws(() => autocast.listify("True,1,None"), { name: "TypeError" });

    assert.throws(() => autocast.listify("I am not a list"), { name: "ValueError" });
  });

  const autocastCases = [
    ["true", true, "true"],
    ["false", false, "false"],
    ["True", true, "True"],
    ["False", false, "False"],
    ["1,2,3,4", [1, 2, 3, 4], "int-list"],
    ["s,t,r", ["s", "t", "r"], "str-list"],
    ["s,\nt,\nr\n", ["s,", "t,", "r"], "str-list-newline"],
    ["1", 1, "int"],
    ["1.0", 1.0, "float"],
    [1, 1, "real-int"],
  ];
  for (const [value, expected, id] of autocastCases) {
    test(`test_autocast_value[${id}]`, () => {
      // Test basic functionality of autocast_value. Floats come back wrapped
      // as `PyFloat`, so their numeric values are compared.
      const actual = autocast.autocastValue(value);
      assert.deepEqual(actual && actual.value !== undefined ? actual.value : actual, expected);
    });
  }
});
