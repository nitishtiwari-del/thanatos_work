/**
 * The tests that pin the behaviour the package must keep, one for each
 * behaviour the project brief calls out.
 * @module faults-test
 */

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import * as confy from 'confy';

const { t, ConfigStrategy, changeConfigStrategy } = confy;

/**
 * A schema with a single integer field.
 */
const intConfig = t.struct('IntConfig', { value: t.i64() });

/**
 * Make a temporary directory for a test.
 * @returns {string} The directory path.
 */
function tempDir() {
  return fs.mkdtempSync(path.join(os.tmpdir(), 'confy-fault-'));
}

/**
 * Give the tests a home directory of their own.
 * @returns {{home: string, restore: () => void}} The home fixture.
 */
function homeFixture() {
  const previousHome = process.env.HOME;
  const previousXdg = process.env.XDG_CONFIG_HOME;
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-home-'));
  process.env.HOME = home;
  delete process.env.XDG_CONFIG_HOME;
  return {
    home,
    restore() {
      if (previousHome === undefined) {
        delete process.env.HOME;
      } else {
        process.env.HOME = previousHome;
      }
      if (previousXdg === undefined) {
        delete process.env.XDG_CONFIG_HOME;
      } else {
        process.env.XDG_CONFIG_HOME = previousXdg;
      }
      fs.rmSync(home, { recursive: true, force: true });
    },
  };
}

test('root and prefix paths are rejected with the crate message', () => {
  for (const badPath of ['', '/', '//', '/.', '/./', '///./']) {
    assert.throws(
      () => confy.storePath(badPath, { a: 1 }, t.struct('S', { a: t.i32() })),
      (error) => {
        assert.equal(error.kind, 'BadConfigDirectory');
        assert.equal(
          error.message,
          `Bad configuration directory: ${JSON.stringify(badPath)} is a root or prefix`,
        );
        assert.equal(error.source, null);
        return true;
      },
    );
  }
});

test('storePath leaves the file untouched when encoding fails', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  fs.writeFileSync(target, 'original content');
  assert.throws(
    () => confy.storePath(target, { value: 'not an integer' }, intConfig),
    (error) => {
      assert.equal(error.kind, 'SerializeTomlError');
      return true;
    },
  );
  assert.equal(fs.readFileSync(target, 'utf8'), 'original content');
  assert.equal(fs.readdirSync(dir).length, 1, 'no new file was created');
  fs.rmSync(dir, { recursive: true, force: true });
});

test('storePathPerms applies the given mode', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  fs.writeFileSync(target, 'x');
  fs.chmodSync(target, 0o644);
  confy.storePathPerms(target, { value: 1 }, intConfig, 0o600);
  assert.equal(fs.statSync(target).mode & 0o777, 0o600);
  confy.storePathPerms(target, { value: 2 }, intConfig, 0o444);
  assert.equal(fs.statSync(target).mode & 0o777, 0o444);
  assert.equal(fs.readFileSync(target, 'utf8'), 'value = 2\n');
  fs.rmSync(dir, { recursive: true, force: true });
});

test('the native strategy uses the XDG config directory on Linux', () => {
  const fixture = homeFixture();
  try {
    changeConfigStrategy(ConfigStrategy.Native);
    const native = confy.getConfigurationFilePath('my-app', 'cfg');
    assert.equal(native, path.join(fixture.home, '.config', 'my-app', 'cfg.toml'));

    // An absolute XDG_CONFIG_HOME is honoured by the native strategy.
    const xdg = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-xdg-'));
    process.env.XDG_CONFIG_HOME = xdg;
    const moved = confy.getConfigurationFilePath('my-app', 'cfg');
    assert.equal(moved, path.join(xdg, 'my-app', 'cfg.toml'));
    process.env.XDG_CONFIG_HOME = 'not/absolute';
    assert.equal(
      confy.getConfigurationFilePath('my-app', 'cfg'),
      path.join(fixture.home, '.config', 'my-app', 'cfg.toml'),
    );
    process.env.XDG_CONFIG_HOME = '';
    assert.equal(
      confy.getConfigurationFilePath('my-app', 'cfg'),
      path.join(fixture.home, '.config', 'my-app', 'cfg.toml'),
    );
    fs.rmSync(xdg, { recursive: true, force: true });
  } finally {
    changeConfigStrategy(ConfigStrategy.App);
    fixture.restore();
  }
});

test('loadOrElse stores the fallback when the file does not decode', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  fs.writeFileSync(target, 'not a toml document at all');
  let calls = 0;
  const result = confy.loadOrElse(target, intConfig, () => {
    calls += 1;
    return { value: 7 };
  });
  assert.equal(calls, 1, 'the fallback runs exactly once');
  assert.deepEqual(result, { value: 7 });
  assert.equal(fs.readFileSync(target, 'utf8'), 'value = 7\n');
  fs.rmSync(dir, { recursive: true, force: true });
});

test('loadPath writes the default value for a missing file', () => {
  const dir = tempDir();
  const target = path.join(dir, 'nested', 'config.toml');
  const value = confy.loadPath(target, intConfig);
  assert.deepEqual(value, { value: 0 });
  assert.equal(fs.readFileSync(target, 'utf8'), 'value = 0\n');
  fs.rmSync(dir, { recursive: true, force: true });
});

test('decoded integers outside the safe range are BigInt', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  const schema = t.struct('Big', {
    large: t.i64(),
    small: t.i64(),
    huge: t.u64(),
  });
  confy.storePath(target, { large: -9223372036854775808n, small: 1, huge: 18446744073709551615n }, schema);
  const loaded = confy.loadPath(target, schema);
  assert.equal(typeof loaded.large, 'bigint');
  assert.equal(typeof loaded.small, 'number');
  assert.equal(typeof loaded.huge, 'bigint');
  assert.equal(loaded.large, -9223372036854775808n);
  assert.equal(loaded.huge, 18446744073709551615n);
  fs.rmSync(dir, { recursive: true, force: true });
});

test('f32 values are rounded to the nearest representable f32', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  const schema = t.struct('Floats', { value: t.f32() });
  const written = 0.1 + 0.2;
  confy.storePath(target, { value: written }, schema);
  const loaded = confy.loadPath(target, schema);
  assert.notEqual(loaded.value, written, 'the f64 sum is not representable');
  assert.equal(loaded.value, Math.fround(0.1 + 0.2));
  // The stored text is the shortest form of the f32, not of the f64 sum.
  assert.equal(fs.readFileSync(target, 'utf8'), 'value = 0.3\n');
  fs.rmSync(dir, { recursive: true, force: true });
});

test('a file that is not valid UTF-8 fails to read', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  fs.writeFileSync(target, Buffer.from([0x76, 0x61, 0x6c, 0x75, 0x65, 0x20, 0x3d, 0x20, 0xff, 0xfe]));
  assert.throws(
    () => confy.loadPath(target, intConfig),
    (error) => {
      assert.equal(error.kind, 'ReadConfigurationFileError');
      assert.equal(error.message, 'Failed to read configuration file');
      assert.equal(error.source.message, 'stream did not contain valid UTF-8');
      return true;
    },
  );
  fs.rmSync(dir, { recursive: true, force: true });
});

test('file system failures carry the Rust io error text', () => {
  const dir = tempDir();
  const target = path.join(dir);
  assert.throws(
    () => confy.storePath(target, { value: 1 }, intConfig),
    (error) => {
      assert.equal(error.kind, 'OpenConfigurationFileError');
      assert.equal(error.message, 'Failed to open configuration file');
      assert.equal(error.source.message, 'Is a directory (os error 21)');
      return true;
    },
  );
  assert.throws(
    () => confy.loadPath(target, intConfig),
    (error) => {
      assert.equal(error.kind, 'ReadConfigurationFileError');
      assert.equal(error.source.message, 'Is a directory (os error 21)');
      return true;
    },
  );
  fs.rmSync(dir, { recursive: true, force: true });
});

test('loadOrElse does not run the fallback when opening fails otherwise', () => {
  const long = path.join(tempDir(), 'x'.repeat(5000));
  let calls = 0;
  assert.throws(
    () => confy.loadOrElse(long, intConfig, () => {
      calls += 1;
      return { value: 1 };
    }),
    (error) => {
      assert.equal(error.kind, 'GeneralLoadError');
      return true;
    },
  );
  assert.equal(calls, 0, 'the fallback must not run');
});

test('a failing write reports the write error', () => {
  assert.throws(
    () => confy.storePath('/dev/full', { value: 1 }, intConfig),
    (error) => {
      assert.equal(error.kind, 'WriteConfigurationFileError');
      assert.equal(error.message, 'Failed to write configuration file');
      assert.equal(error.source.message, 'No space left on device (os error 28)');
      return true;
    },
  );
});

test('map keys are written in UTF-8 byte order', () => {
  const dir = tempDir();
  const target = path.join(dir, 'config.toml');
  const schema = t.struct('Maps', { table: t.map(t.i32()) });
  const unsorted = { b: 2, a: 1 };
  confy.storePath(target, { table: unsorted }, schema);
  assert.equal(
    fs.readFileSync(target, 'utf8'),
    '[table]\na = 1\nb = 2\n',
    'the keys are written in sorted order, not insertion order',
  );

  const astral = { [String.fromCodePoint(0x1f600)]: 1, [String.fromCodePoint(0xe000)]: 2 };
  confy.storePath(target, { table: astral }, schema);
  assert.equal(
    fs.readFileSync(target, 'utf8'),
    '[table]\n"\u{e000}" = 2\n"\u{1f600}" = 1\n',
    'the key with the smaller UTF-8 bytes comes first',
  );
  const loaded = confy.loadPath(target, schema);
  assert.deepEqual(Object.keys(loaded.table), [
    String.fromCodePoint(0xe000),
    String.fromCodePoint(0x1f600),
  ]);
  fs.rmSync(dir, { recursive: true, force: true });
});
