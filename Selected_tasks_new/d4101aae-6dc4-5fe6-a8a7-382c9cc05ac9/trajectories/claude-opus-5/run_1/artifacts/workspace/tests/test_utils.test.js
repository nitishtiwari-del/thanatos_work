"use strict";

const test = require("node:test");
const assert = require("node:assert");
const path = require("node:path");
const utils = require("../src/bumpversion/utils");

test("TestGetNestedValue", async (t) => {
  await t.test("test_returns_value", () => {
    const d = { a: { b: { c: 1n } } };
    assert.strictEqual(utils.getNestedValue(d, "a.b.c"), 1n);
  });

  await t.test("test_invalid_path_raises_keyerror", () => {
    const d = { a: { b: { c: 1n } } };
    assert.throws(() => utils.getNestedValue(d, "a.b.d"), { name: "KeyError" });
  });

  await t.test("test_non_dict_element_raises_valueerror", () => {
    const d = { a: { b: { c: 1n } } };
    assert.throws(() => utils.getNestedValue(d, "a.b.c.d"), { name: "ValueError" });
  });
});

test("TestSetNestedValue", async (t) => {
  await t.test("test_sets_value", () => {
    const d = { a: { b: { c: 1n } } };
    utils.setNestedValue(d, 2n, "a.b.c");
    assert.deepStrictEqual(d, { a: { b: { c: 2n } } });
  });

  await t.test("test_invalid_path_raises_keyerror", () => {
    const d = { a: { b: { c: 1n } } };
    assert.throws(() => utils.setNestedValue(d, 2n, "a.b.d.e"), { name: "KeyError" });
  });

  await t.test("test_non_dict_element_raises_valueerror", () => {
    const d = { a: { b: { c: 1n } } };
    assert.throws(() => utils.setNestedValue(d, 2n, "a.b.c.d"), { name: "ValueError" });
  });
});

test("TestExtractRegexFlags", async (t) => {
  await t.test("test_returns_flags_when_available", () => {
    const flags = ["a", "i", "L", "m", "s", "u", "x"];
    const permutations = [...flags];
    const combine = (size) => {
      const result = [];
      const walk = (start, current) => {
        if (current.length === size) {
          result.push(current.join(""));
          return;
        }
        for (let index = start; index < flags.length; index++) walk(index + 1, [...current, flags[index]]);
      };
      walk(0, []);
      return result;
    };
    for (let size = 2; size <= flags.length; size++) permutations.push(...combine(size));
    for (const permutation of permutations) {
      const regex = `(?${permutation})abc`;
      assert.deepStrictEqual(utils.extractRegexFlags(regex), ["abc", `(?${permutation})`], regex);
    }
  });

  await t.test("test_returns_empty_string_when_no_flags", () => {
    assert.deepStrictEqual(utils.extractRegexFlags("abc"), ["abc", ""]);
  });
});

test("test_is_subpath", () => {
  const parent = path.resolve("/tmp");
  assert.strictEqual(utils.isSubpath(parent, path.join(parent, "child.txt")), true);
  assert.strictEqual(utils.isSubpath(parent, "relative/path.txt"), true);
  assert.strictEqual(utils.isSubpath(parent, "/etc/passwd"), false);
});
