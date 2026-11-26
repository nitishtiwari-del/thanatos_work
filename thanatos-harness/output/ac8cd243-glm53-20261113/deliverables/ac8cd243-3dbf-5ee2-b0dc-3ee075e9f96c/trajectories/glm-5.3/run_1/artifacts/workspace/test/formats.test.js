/**
 * The format tests of the four entry points, checking the bytes each format
 * writes and the errors it reports.
 * @module formats-test
 */

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import * as confy from 'confy';
import * as basicToml from 'confy/basic-toml';
import * as yaml from 'confy/yaml';
import * as ron from 'confy/ron';

const { t } = confy;

/**
 * A schema covering every schema kind the package supports.
 */
const kitchenSink = t.struct('KitchenSink', {
  b: t.bool(),
  s: t.string(),
  i8: t.i8(),
  i16: t.i16(),
  i32: t.i32(),
  i64: t.i64(),
  isize: t.isize(),
  u8: t.u8(),
  u16: t.u16(),
  u32: t.u32(),
  u64: t.u64(),
  usize: t.usize(),
  f32: t.f32(),
  f64: t.f64(),
  opt: t.option(t.string()),
  vec: t.vec(t.i32()),
  map: t.map(t.i64()),
  nested: t.struct('Nested', { x: t.i32(), y: t.string() }),
});

/**
 * The value the kitchen sink schema holds.
 */
const kitchenValue = {
  b: true,
  s: 'hello "quoted" \\ world',
  i8: -128,
  i16: -32768,
  i32: -2147483648,
  i64: -9223372036854775808n,
  isize: 9007199254740993n,
  u8: 255,
  u16: 65535,
  u32: 4294967295,
  u64: 18446744073709551615n,
  usize: 4242,
  f32: 0.1,
  f64: 0.30000000000000004,
  opt: null,
  vec: [1, 2, 3],
  map: { a: 1, b: 2 },
  nested: { x: 1, y: 'z' },
};

/**
 * Make a temporary directory for a test.
 * @returns {string} The directory path.
 */
function tempDir() {
  return fs.mkdtempSync(path.join(os.tmpdir(), 'confy-format-'));
}


test("toml writes the crate bytes", () => {
  const target = path.join(tempDir(), "config.toml");
  confy.storePath(target, kitchenValue, kitchenSink);
  assert.equal(fs.readFileSync(target, 'utf8'), "b = true\ns = 'hello \"quoted\" \\ world'\ni8 = -128\ni16 = -32768\ni32 = -2147483648\ni64 = -9223372036854775808\nisize = 9007199254740993\nu8 = 255\nu16 = 65535\nu32 = 4294967295\nu64 = 18446744073709551615\nusize = 4242\nf32 = 0.1\nf64 = 0.30000000000000004\nvec = [\n    1,\n    2,\n    3,\n]\n\n[map]\na = 1\nb = 2\n\n[nested]\nx = 1\ny = \"z\"\n");
  const loaded = confy.loadPath(target, kitchenSink);
  assert.deepEqual(loaded, { ...kitchenValue, f32: Math.fround(kitchenValue.f32) });
  fs.rmSync(path.dirname(target), { recursive: true, force: true });
});

test("basic-toml writes the crate bytes", () => {
  const target = path.join(tempDir(), "config.toml");
  basicToml.storePath(target, kitchenValue, kitchenSink);
  assert.equal(fs.readFileSync(target, 'utf8'), "b = true\ns = \"hello \\\"quoted\\\" \\\\ world\"\ni8 = -128\ni16 = -32768\ni32 = -2147483648\ni64 = -9223372036854775808\nisize = 9007199254740993\nu8 = 255\nu16 = 65535\nu32 = 4294967295\nu64 = 18446744073709551615\nusize = 4242\nf32 = 0.1\nf64 = 0.30000000000000004\nvec = [1, 2, 3]\n\n[map]\na = 1\nb = 2\n\n[nested]\nx = 1\ny = \"z\"\n");
  // basic-toml reads integers as i64, so a value past i64::MAX does not
  // decode; the round trip checks a loadable value instead.
  const loadable = { ...kitchenValue, u64: 4242n };
  basicToml.storePath(target, loadable, kitchenSink);
  const loaded = basicToml.loadPath(target, kitchenSink);
  // The u64 fits a Number, and the f32 field holds the rounded f32.
  assert.deepEqual(loaded, { ...loadable, u64: 4242, f32: Math.fround(loadable.f32) });
  fs.rmSync(path.dirname(target), { recursive: true, force: true });
});

test("yaml writes the crate bytes", () => {
  const target = path.join(tempDir(), "config.yml");
  yaml.storePath(target, kitchenValue, kitchenSink);
  assert.equal(fs.readFileSync(target, 'utf8'), "b: true\ns: hello \"quoted\" \\ world\ni8: -128\ni16: -32768\ni32: -2147483648\ni64: -9223372036854775808\nisize: 9007199254740993\nu8: 255\nu16: 65535\nu32: 4294967295\nu64: 18446744073709551615\nusize: 4242\nf32: 0.1\nf64: 0.30000000000000004\nopt: null\nvec:\n- 1\n- 2\n- 3\nmap:\n  a: 1\n  b: 2\nnested:\n  x: 1\n  y: z\n");
  const loaded = yaml.loadPath(target, kitchenSink);
  assert.deepEqual(loaded, { ...kitchenValue, f32: Math.fround(kitchenValue.f32) });
  fs.rmSync(path.dirname(target), { recursive: true, force: true });
});

test("ron writes the crate bytes", () => {
  const target = path.join(tempDir(), "config.ron");
  ron.storePath(target, kitchenValue, kitchenSink);
  assert.equal(fs.readFileSync(target, 'utf8'), "(\n    b: true,\n    s: \"hello \\\"quoted\\\" \\\\ world\",\n    i8: -128,\n    i16: -32768,\n    i32: -2147483648,\n    i64: -9223372036854775808,\n    isize: 9007199254740993,\n    u8: 255,\n    u16: 65535,\n    u32: 4294967295,\n    u64: 18446744073709551615,\n    usize: 4242,\n    f32: 0.1,\n    f64: 0.30000000000000004,\n    opt: None,\n    vec: [\n        1,\n        2,\n        3,\n    ],\n    map: {\n        \"a\": 1,\n        \"b\": 2,\n    },\n    nested: (\n        x: 1,\n        y: \"z\",\n    ),\n)");
  const loaded = ron.loadPath(target, kitchenSink);
  assert.deepEqual(loaded, { ...kitchenValue, f32: Math.fround(kitchenValue.f32) });
  fs.rmSync(path.dirname(target), { recursive: true, force: true });
});

test('each entry point reports its decode error', () => {
  const cases = [
    {
      format: confy,
      document: '=',
      kind: 'BadTomlData',
      message: 'Bad TOML data',
      source:
        'TOML parse error at line 1, column 1\n' +
        '  |\n' +
        '1 | =\n' +
        '  | ^\n' +
        'unquoted keys cannot be empty, expected letters, numbers, `-`, `_`\n',
    },
    {
      format: basicToml,
      document: '=',
      kind: 'BadTomlData',
      message: 'Bad TOML data',
      source: 'expected a table key, found an equals at line 1 column 1',
    },
    {
      format: basicToml,
      document: 'name = "y"\nname = "y"\n',
      kind: 'BadTomlData',
      message: 'Bad TOML data',
      source: 'duplicate key: `name` at line 2 column 1',
    },
    {
      format: confy,
      document: 'name = "y"\nname = "y"\n',
      kind: 'BadTomlData',
      message: 'Bad TOML data',
      source:
        'TOML parse error at line 2, column 1\n' +
        '  |\n' +
        '2 | name = "y"\n' +
        '  | ^^^^\n' +
        'duplicate key\n',
    },
    {
      format: yaml,
      document: 'a: b: c',
      kind: 'BadYamlData',
      message: 'Bad YAML data',
      source: 'mapping values are not allowed in this context at line 1 column 5',
    },
    {
      format: ron,
      document: 'KitchenSinkSink()',
      kind: 'BadRonData',
      message: 'Bad RON data',
      source: '1:1-1:16: Expected struct `KitchenSink` but found `KitchenSinkSink`',
    },
  ];
  for (const item of cases) {
    const target = path.join(tempDir(), 'config');
    fs.writeFileSync(target, item.document);
    assert.throws(
      () => item.format.loadPath(target, kitchenSink),
      (error) => {
        assert.ok(error instanceof confy.ConfyError);
        assert.equal(error.kind, item.kind);
        assert.equal(error.message, item.message);
        assert.equal(error.source.message, item.source);
        return true;
      },
    );
    fs.rmSync(path.dirname(target), { recursive: true, force: true });
  }
});

test('the entry points share their state and errors', () => {
  assert.equal(confy.ConfyError, basicToml.ConfyError);
  assert.equal(confy.ConfyError, yaml.ConfyError);
  assert.equal(confy.ConfyError, ron.ConfyError);
  assert.equal(confy.t, basicToml.t);
  assert.equal(confy.t, yaml.t);
  assert.equal(confy.t, ron.t);
  assert.equal(confy.ConfigStrategy, ron.ConfigStrategy);
  confy.changeConfigStrategy(confy.ConfigStrategy.Native);
  assert.equal(
    confy.getConfigurationFilePath('app', 'cfg'),
    `${ron.getConfigurationFilePath('app', 'cfg').slice(0, -3)}${confy.EXTENSION}`,
  );
  confy.changeConfigStrategy(confy.ConfigStrategy.App);
  assert.equal(confy.EXTENSION, 'toml');
  assert.equal(basicToml.EXTENSION, 'toml');
  assert.equal(yaml.EXTENSION, 'yml');
  assert.equal(ron.EXTENSION, 'ron');
});

test('a missing schema argument is a TypeError', () => {
  const target = path.join(tempDir(), 'config.toml');
  assert.throws(() => confy.loadPath(target), TypeError);
  assert.throws(() => confy.storePath(target, {}), TypeError);
  assert.throws(() => confy.load('app', null), TypeError);
  assert.throws(() => confy.store('app', null, {}), TypeError);
  assert.throws(() => confy.loadOrElse(target, () => ({})), TypeError);
  fs.rmSync(path.dirname(target), { recursive: true, force: true });
});

test('changeConfigStrategy rejects unknown strategies', () => {
  assert.throws(() => confy.changeConfigStrategy('native'), TypeError);
  assert.throws(() => confy.changeConfigStrategy(''), TypeError);
  assert.throws(() => confy.changeConfigStrategy(null), TypeError);
  assert.throws(() => confy.changeConfigStrategy(42), TypeError);
});
