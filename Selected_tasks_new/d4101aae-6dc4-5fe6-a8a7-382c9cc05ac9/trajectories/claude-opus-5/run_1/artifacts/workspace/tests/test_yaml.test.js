"use strict";

const test = require("node:test");
const assert = require("node:assert");
const yamlDump = require("../src/bumpversion/yaml_dump");
const { PyDate, PyDateTime } = require("../src/py/datetime");
const { PyTuple } = require("../src/py/values");

/** A value yaml_dump has no dumper for, like Python's `set`. */
class UnknownValue {
  /** @returns {string} Python's `str()` of the value. */
  __str__() {
    return "{1, 2}";
  }
}

test("test_dump_unknown", () => {
  assert.strictEqual(yamlDump.dump(new UnknownValue()), '"{1, 2}"');
});

test("test_format_str", () => {
  assert.strictEqual(yamlDump.formatStr("value"), '"value"');
});

test("test_format_int", () => {
  assert.strictEqual(yamlDump.formatInt(10n), "10");
});

test("test_format_float", () => {
  assert.strictEqual(yamlDump.formatFloat(1.0), "1.0");
  assert.strictEqual(yamlDump.formatFloat(1e300), ".inf");
  assert.strictEqual(yamlDump.formatFloat(-1e300), "-.inf");
  assert.strictEqual(yamlDump.formatFloat(1e17), "1.0e+17");
  assert.strictEqual(yamlDump.formatFloat(NaN), ".nan");
});

test("test_format_bool", () => {
  assert.strictEqual(yamlDump.formatBool(true), "true");
  assert.strictEqual(yamlDump.formatBool(false), "false");
});

test("test_format_dict", () => {
  const testDict = {
    key: "strval",
    key2: 30n,
    key3: new PyDateTime(new Date(2023, 5, 19, 13, 45, 30), false),
    key4: new PyDate(2023, 6, 19),
    key5: { subkey: "subval" },
    key6: [1n, 2n, 3n],
    key7: null,
    key8: true,
    key9: false,
    key10: 1.43,
    key11: new PyTuple([1n, 2n, 3n]),
  };
  const expected =
    'key: "strval"\n' +
    "key10: 1.43\n" +
    "key11:\n" +
    "  - 1\n" +
    "  - 2\n" +
    "  - 3\n" +
    "key2: 30\n" +
    "key3: 2023-06-19 13:45:30\n" +
    "key4: 2023-06-19\n" +
    "key5:\n" +
    '  subkey: "subval"\n' +
    "key6:\n" +
    "  - 1\n" +
    "  - 2\n" +
    "  - 3\n" +
    "key7: null\n" +
    "key8: true\n" +
    "key9: false\n";
  assert.strictEqual(yamlDump.formatDict(testDict), expected);
});

test("test_format_list", () => {
  assert.strictEqual(yamlDump.formatSequence(["item"]), '- "item"\n');
  assert.strictEqual(yamlDump.formatSequence(["item", ["item2"]]), '- "item"\n-\n  - "item2"\n');
  assert.strictEqual(yamlDump.formatSequence(new PyTuple(["item"])), '- "item"\n');
  assert.strictEqual(
    yamlDump.formatSequence(new PyTuple(["item", new PyTuple(["item2"])])),
    '- "item"\n-\n  - "item2"\n'
  );
});

test("test_dump_none_val", () => {
  assert.strictEqual(yamlDump.formatNone(null), "null");
});

test("test_dump_date_val", () => {
  assert.strictEqual(yamlDump.formatDate(new PyDate(2023, 6, 19)), "2023-06-19");
});

test("test_dump_datetime_val", () => {
  const value = new PyDateTime(new Date(2023, 5, 19, 13, 45, 30), false);
  assert.strictEqual(yamlDump.formatDatetime(value), "2023-06-19 13:45:30");
});
