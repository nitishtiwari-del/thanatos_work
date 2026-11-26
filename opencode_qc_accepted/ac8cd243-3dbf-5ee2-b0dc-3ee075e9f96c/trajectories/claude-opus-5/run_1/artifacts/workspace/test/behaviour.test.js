import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import {
  ConfigStrategy,
  ConfyError,
  EXTENSION,
  changeConfigStrategy,
  getConfigurationFilePath,
  load,
  loadOrElse,
  loadPath,
  store,
  storePath,
  storePathPerms,
  storePerms,
  t,
} from 'confy';

import { exampleConfig, exampleDefault, withConfigPath } from './helpers.js';

function temporaryDirectory(prefix) {
  return fs.mkdtempSync(path.join(os.tmpdir(), prefix));
}

function withTemporaryDirectory(testFn) {
  const directory = temporaryDirectory('confy-behaviour-');
  try {
    testFn(directory);
  } finally {
    fs.rmSync(directory, { recursive: true, force: true });
  }
}

function caught(action) {
  try {
    action();
  } catch (error) {
    return error;
  }
  return undefined;
}

test('the default extension is toml', () => {
  assert.equal(EXTENSION, 'toml');
});

test('storePath rejects a path without a parent', () => {
  const error = caught(() => storePath('', exampleDefault, exampleConfig));
  assert.ok(error instanceof ConfyError);
  assert.equal(error.kind, 'BadConfigDirectory');
  assert.equal(error.message, 'Bad configuration directory: "" is a root or prefix');
  assert.equal(error.source, undefined);
});

test('loadPath writes the default configuration of a missing file', () => {
  withConfigPath((configPath) => {
    const config = loadPath(configPath, exampleConfig);
    assert.deepEqual(config, exampleDefault);
    assert.equal(fs.readFileSync(configPath, 'utf8'), 'name = ""\ncount = 0\n');
  });
});

test('an integer outside the safe range comes back as a BigInt', () => {
  withConfigPath((configPath) => {
    const schema = t.struct('Big', { big: t.u64() });
    storePath(configPath, { big: 9223372036854775807n }, schema);
    assert.equal(fs.readFileSync(configPath, 'utf8'), 'big = 9223372036854775807\n');
    const loaded = loadPath(configPath, schema);
    assert.equal(typeof loaded.big, 'bigint');
    assert.equal(loaded.big, 9223372036854775807n);
  });
});

test('a small integer comes back as a Number', () => {
  withConfigPath((configPath) => {
    const schema = t.struct('Small', { small: t.i32() });
    storePath(configPath, { small: -7 }, schema);
    const loaded = loadPath(configPath, schema);
    assert.equal(typeof loaded.small, 'number');
    assert.equal(loaded.small, -7);
  });
});

test('a f32 value is rounded to the nearest f32', () => {
  withConfigPath((configPath) => {
    const schema = t.struct('Floats', { single: t.f32(), double: t.f64() });
    storePath(configPath, { single: 0.1, double: 0.1 }, schema);
    const loaded = loadPath(configPath, schema);
    assert.equal(loaded.single, Math.fround(0.1));
    assert.notEqual(loaded.single, 0.1);
    assert.equal(loaded.double, 0.1);
  });
});

test('map keys are written in UTF-8 byte order', () => {
  withConfigPath((configPath) => {
    const schema = t.struct('Maps', { entries: t.map(t.i32()) });
    storePath(configPath, { entries: { b: 2, a: 1 } }, schema);
    const content = fs.readFileSync(configPath, 'utf8');
    assert.ok(content.indexOf('a = 1') < content.indexOf('b = 2'), content);
  });
});

test('map keys beyond the basic plane keep their UTF-8 order', () => {
  withConfigPath((configPath) => {
    const schema = t.struct('Maps', { entries: t.map(t.i32()) });
    storePath(configPath, { entries: { '\u{1F600}': 1, '\u{E000}': 2 } }, schema);
    const content = fs.readFileSync(configPath, 'utf8');
    assert.ok(content.indexOf('\u{E000}') < content.indexOf('\u{1F600}'), content);
    assert.deepEqual(loadPath(configPath, schema), {
      entries: { '\u{E000}': 2, '\u{1F600}': 1 },
    });
  });
});

test('a file that is not valid UTF-8 cannot be read', () => {
  withTemporaryDirectory((directory) => {
    const configPath = path.join(directory, 'config.toml');
    fs.writeFileSync(configPath, Buffer.from([0x6e, 0x61, 0x6d, 0x65, 0x20, 0x3d, 0x20, 0xff]));
    const error = caught(() => loadPath(configPath, exampleConfig));
    assert.ok(error instanceof ConfyError);
    assert.equal(error.kind, 'ReadConfigurationFileError');
    assert.equal(error.message, 'Failed to read configuration file');
    assert.equal(error.source.message, 'stream did not contain valid UTF-8');
  });
});

test('reading a directory reports the Rust io error text', () => {
  withTemporaryDirectory((directory) => {
    const error = caught(() => loadPath(directory, exampleConfig));
    assert.ok(error instanceof ConfyError);
    assert.equal(error.kind, 'ReadConfigurationFileError');
    assert.ok(error.source instanceof Error);
    assert.equal(error.source.message, 'Is a directory (os error 21)');
  });
});

test('storing into a directory reports an open failure', () => {
  withTemporaryDirectory((directory) => {
    const error = caught(() => storePath(directory, exampleDefault, exampleConfig));
    assert.ok(error instanceof ConfyError);
    assert.equal(error.kind, 'OpenConfigurationFileError');
    assert.equal(error.message, 'Failed to open configuration file');
    assert.equal(error.source.message, 'Is a directory (os error 21)');
  });
});

test('a failing write is reported as a write failure', { skip: !fs.existsSync('/dev/full') }, () => {
  const error = caught(() => storePath('/dev/full', exampleDefault, exampleConfig));
  assert.ok(error instanceof ConfyError);
  assert.equal(error.kind, 'WriteConfigurationFileError');
  assert.equal(error.message, 'Failed to write configuration file');
  assert.equal(error.source.message, 'No space left on device (os error 28)');
});

test('a bad TOML document is reported with the error of the TOML parser', () => {
  withTemporaryDirectory((directory) => {
    const configPath = path.join(directory, 'config.toml');
    fs.writeFileSync(configPath, 'name = "x"\nname = "y"\n');
    const error = caught(() => loadPath(configPath, exampleConfig));
    assert.ok(error instanceof ConfyError);
    assert.equal(error.kind, 'BadTomlData');
    assert.equal(error.message, 'Bad TOML data');
    assert.equal(
      error.source.message,
      'TOML parse error at line 2, column 1\n  |\n2 | name = "y"\n  | ^^^^\nduplicate key\n',
    );
  });
});

test('loadOrElse does not call op when the file cannot be opened', () => {
  withTemporaryDirectory((directory) => {
    const filePath = path.join(directory, 'a-file');
    fs.writeFileSync(filePath, 'not a directory');
    const configPath = path.join(filePath, 'config.toml');
    let called = false;
    const error = caught(() =>
      loadOrElse(configPath, exampleConfig, () => {
        called = true;
        return exampleDefault;
      }),
    );
    assert.ok(error instanceof ConfyError);
    assert.equal(error.kind, 'GeneralLoadError');
    assert.equal(error.message, 'Failed to load configuration file');
    assert.equal(error.source.message, 'Not a directory (os error 20)');
    assert.equal(called, false);
  });
});

test('loadOrElse calls op when the content cannot be decoded', () => {
  withTemporaryDirectory((directory) => {
    const configPath = path.join(directory, 'config.toml');
    fs.writeFileSync(configPath, 'this is not toml');
    let called = 0;
    const value = loadOrElse(configPath, exampleConfig, () => {
      called += 1;
      return { name: 'fallback', count: 1 };
    });
    assert.equal(called, 1);
    assert.deepEqual(value, { name: 'fallback', count: 1 });
    assert.deepEqual(loadPath(configPath, exampleConfig), { name: 'fallback', count: 1 });
  });
});

test('storePathPerms applies the mode before writing', () => {
  withConfigPath((configPath) => {
    storePathPerms(configPath, { name: 'Secret', count: 1 }, exampleConfig, 0o444);
    assert.equal(fs.statSync(configPath).mode & 0o777, 0o444);
    assert.deepEqual(loadPath(configPath, exampleConfig), { name: 'Secret', count: 1 });
  });
});

test('the Native strategy follows an absolute XDG_CONFIG_HOME on Linux', { skip: process.platform !== 'linux' }, () => {
  withTemporaryDirectory((directory) => {
    const previous = process.env.XDG_CONFIG_HOME;
    changeConfigStrategy(ConfigStrategy.Native);
    try {
      process.env.XDG_CONFIG_HOME = directory;
      assert.equal(
        getConfigurationFilePath('example-app', 'example-config'),
        path.join(directory, 'example-app', 'example-config.toml'),
      );
    } finally {
      if (previous === undefined) {
        delete process.env.XDG_CONFIG_HOME;
      } else {
        process.env.XDG_CONFIG_HOME = previous;
      }
      changeConfigStrategy(ConfigStrategy.App);
    }
  });
});

test('store and storePerms write the file of an application', () => {
  const file = getConfigurationFilePath('confy-behaviour-app', 'config');
  try {
    store('confy-behaviour-app', 'config', { name: 'stored', count: 3 }, exampleConfig);
    assert.deepEqual(load('confy-behaviour-app', 'config', exampleConfig), {
      name: 'stored',
      count: 3,
    });
    storePerms('confy-behaviour-app', 'config', { name: 'secret', count: 4 }, exampleConfig, 0o600);
    assert.equal(fs.statSync(file).mode & 0o777, 0o600);
    assert.deepEqual(load('confy-behaviour-app', 'config', exampleConfig), {
      name: 'secret',
      count: 4,
    });
  } finally {
    fs.rmSync(path.dirname(file), { recursive: true, force: true });
  }
});

test('the App strategy places the file under .config on Linux', { skip: process.platform !== 'linux' }, () => {
  assert.equal(
    getConfigurationFilePath('Example App', null),
    `${os.homedir()}/.config/example-app/default-config.toml`,
  );
});

test('changeConfigStrategy rejects anything else', () => {
  assert.throws(() => changeConfigStrategy('native'), TypeError);
  assert.throws(() => changeConfigStrategy(undefined), TypeError);
});

test('a missing schema is a TypeError', () => {
  assert.throws(() => t.option(), TypeError);
  assert.throws(() => t.vec(), TypeError);
  assert.throws(() => t.map(), TypeError);
  withConfigPath((configPath) => {
    assert.throws(() => loadPath(configPath), TypeError);
    assert.throws(() => storePath(configPath, exampleDefault), TypeError);
  });
});

test('optional fields and nested values round trip', () => {
  withConfigPath((configPath) => {
    const schema = t.struct('Nested', {
      maybe: t.option(t.string()),
      items: t.vec(t.i64()),
      inner: t.struct('Inner', { flag: t.bool() }),
    });
    const value = { maybe: null, items: [1, 2, 3], inner: { flag: true } };
    storePath(configPath, value, schema);
    assert.deepEqual(loadPath(configPath, schema), value);

    const present = { maybe: 'here', items: [], inner: { flag: false } };
    storePath(configPath, present, schema);
    assert.deepEqual(loadPath(configPath, schema), present);
  });
});
