"use strict";

const test = require("node:test");
const assert = require("node:assert");
const autocast = require("../src/bumpversion/autocast");

test("test_boolify_valid", () => {
  const cases = [
    ["true", true],
    ["false", false],
    ["True", true],
    ["False", false],
  ];
  for (const [value, expected] of cases) {
    assert.strictEqual(autocast.boolify(value), expected, value);
  }
});

test("test_boolify_invalid", () => {
  for (const value of [1, "string"]) {
    assert.throws(() => autocast.boolify(value), { name: "ValueError" });
  }
});

test("test_noneify", () => {
  assert.strictEqual(autocast.noneify("None"), null);
  assert.throws(() => autocast.noneify("0"), { name: "ValueError" });
});

test("test_listify_valid", () => {
  const cases = [
    ["1,2,3,4", [1n, 2n, 3n, 4n]],
    ["1\n2\n3\n4", [1n, 2n, 3n, 4n]],
    ["s,t,r", ["s", "t", "r"]],
    ["s,\nt,\nr\n", ["s,", "t,", "r"]],
    ["1.1,2,3.14", [1.1, 2.0, 3.14]],
    ["True,False,true,false", [true, false, true, false]],
    ["None,None,None", [null, null, null]],
    ["\nNone\nNone\nNone\n", [null, null, null]],
  ];
  for (const [value, expected] of cases) {
    assert.deepStrictEqual(autocast.listify(value), expected, value);
  }
});

test("test_listify_invalid", () => {
  assert.throws(() => autocast.listify("True,1,None"), { name: "TypeError" });
  assert.throws(() => autocast.listify("I am not a list"), { name: "ValueError" });
});

test("test_autocast_value", () => {
  const cases = [
    ["true", true],
    ["false", false],
    ["True", true],
    ["False", false],
    ["1,2,3,4", [1n, 2n, 3n, 4n]],
    ["s,t,r", ["s", "t", "r"]],
    ["s,\nt,\nr\n", ["s,", "t,", "r"]],
    ["1", 1n],
    ["1.0", 1.0],
    [1n, 1n],
  ];
  for (const [value, expected] of cases) {
    assert.deepStrictEqual(autocast.autocastValue(value), expected, String(value));
  }
});
