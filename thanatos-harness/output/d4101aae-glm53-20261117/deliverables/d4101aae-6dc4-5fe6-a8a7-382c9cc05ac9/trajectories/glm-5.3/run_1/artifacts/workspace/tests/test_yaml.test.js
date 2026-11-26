/**
 * Tests for the yaml serialization module, ported from `tests/test_yaml.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const yamlDump = require("../lib/bumpversion/yaml_dump.js");
const { PyDateTime } = require("../lib/py/values.js");

describe("test_yaml", () => {
  test("test_dump_unknown", () => {
    assert.equal(yamlDump.dump(new Set([1, 2])), '"{1, 2}"');
  });

  test("test_format_str", () => {
    assert.equal(yamlDump.formatStr("value"), '"value"');
  });

  test("test_format_int", () => {
    assert.equal(yamlDump.formatInt(10), "10");
  });

  test("test_format_float", () => {
    assert.equal(yamlDump.formatFloat(1.0), "1.0");
    assert.equal(yamlDump.formatFloat(1e300), ".inf");
    assert.equal(yamlDump.formatFloat(-1e300), "-.inf");
    assert.equal(yamlDump.formatFloat(1e17), "1.0e+17");
    assert.equal(yamlDump.formatFloat(NaN), ".nan");
  });

  test("test_format_bool", () => {
    assert.equal(yamlDump.formatBool(true), "true");
    assert.equal(yamlDump.formatBool(false), "false");
  });

  test("test_format_dict", () => {
    const testDict = {
      key: "strval",
      key2: 30,
      key3: new PyDateTime(2023, 6, 19, 13, 45, 30),
      key4: new PyDateTime(2023, 6, 19).asDate(),
      key5: { subkey: "subval" },
      key6: [1, 2, 3],
      key7: null,
      key8: true,
      key9: false,
      key10: 1.43,
      key11: [1, 2, 3],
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
    assert.equal(yamlDump.formatDict(testDict), expected);
  });
});
