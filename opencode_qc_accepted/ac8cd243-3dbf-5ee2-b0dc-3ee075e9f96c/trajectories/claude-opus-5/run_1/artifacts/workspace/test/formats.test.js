import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import * as toml from 'confy';
import * as basicToml from 'confy/basic-toml';
import * as yaml from 'confy/yaml';
import * as ron from 'confy/ron';

const entryPoints = [
  ['confy', toml, 'toml'],
  ['confy/basic-toml', basicToml, 'toml'],
  ['confy/yaml', yaml, 'yml'],
  ['confy/ron', ron, 'ron'],
];

function withDirectory(testFn) {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-formats-'));
  try {
    testFn(directory);
  } finally {
    fs.rmSync(directory, { recursive: true, force: true });
  }
}

test('every entry point exports the same error, strategy and schema builders', () => {
  for (const [name, entry] of entryPoints) {
    assert.equal(entry.ConfyError, toml.ConfyError, name);
    assert.equal(entry.ConfigStrategy, toml.ConfigStrategy, name);
    assert.equal(entry.t, toml.t, name);
    assert.equal(entry.changeConfigStrategy, toml.changeConfigStrategy, name);
  }
  assert.deepEqual(toml.ConfigStrategy, { App: 'App', Native: 'Native' });
});

test('every entry point uses the extension of its format', () => {
  for (const [name, entry, extension] of entryPoints) {
    assert.equal(entry.EXTENSION, extension, name);
    assert.ok(
      entry.getConfigurationFilePath('example-app', 'example').endsWith(`.${extension}`),
      name,
    );
  }
});

test('every entry point round trips a configuration', () => {
  const { t } = toml;
  const schema = t.struct('Everything', {
    name: t.string(),
    count: t.usize(),
    ratio: t.f64(),
    flags: t.vec(t.bool()),
    labels: t.map(t.string()),
    maybe: t.option(t.i32()),
    inner: t.struct('Inner', { enabled: t.bool() }),
  });
  const value = {
    name: 'a name with "quotes" and \u00e9',
    count: 42,
    ratio: 0.5,
    flags: [true, false],
    labels: { b: 'second', a: 'first' },
    maybe: null,
    inner: { enabled: true },
  };

  withDirectory((directory) => {
    for (const [name, entry] of entryPoints) {
      const file = path.join(directory, `config.${entry.EXTENSION}-${name.replaceAll('/', '-')}`);
      entry.storePath(file, value, schema);
      assert.deepEqual(entry.loadPath(file, schema), value, name);
    }
  });
});

test('the formats write what their Rust crates write', () => {
  const { t } = toml;
  const schema = t.struct('ExampleConfig', { name: t.string(), count: t.usize() });
  const value = { name: 'Test', count: 42 };

  withDirectory((directory) => {
    const expected = new Map([
      ['confy', 'name = "Test"\ncount = 42\n'],
      ['confy/basic-toml', 'name = "Test"\ncount = 42\n'],
      ['confy/yaml', 'name: Test\ncount: 42\n'],
      ['confy/ron', '(\n    name: "Test",\n    count: 42,\n)'],
    ]);
    for (const [name, entry] of entryPoints) {
      const file = path.join(directory, `${name.replaceAll('/', '-')}.config`);
      entry.storePath(file, value, schema);
      assert.equal(fs.readFileSync(file, 'utf8'), expected.get(name), name);
    }
  });
});

test('every entry point reports bad data with the error of its format', () => {
  const { t, ConfyError } = toml;
  const schema = t.struct('ExampleConfig', { name: t.string(), count: t.usize() });
  const kinds = new Map([
    ['confy', 'BadTomlData'],
    ['confy/basic-toml', 'BadTomlData'],
    ['confy/yaml', 'BadYamlData'],
    ['confy/ron', 'BadRonData'],
  ]);

  withDirectory((directory) => {
    for (const [name, entry] of entryPoints) {
      const file = path.join(directory, `${name.replaceAll('/', '-')}.broken`);
      fs.writeFileSync(file, '\u0000 not a configuration \u0000');
      let error;
      try {
        entry.loadPath(file, schema);
      } catch (caught) {
        error = caught;
      }
      assert.ok(error instanceof ConfyError, name);
      assert.equal(error.kind, kinds.get(name), name);
      assert.ok(error.source instanceof Error, name);
    }
  });
});
