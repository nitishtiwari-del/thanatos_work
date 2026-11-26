import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

import {
  ConfigStrategy,
  ConfyError,
  changeConfigStrategy,
  getConfigurationFilePath,
  loadOrElse,
  loadPath,
  storePath,
  storePathPerms,
  t,
} from 'confy';

import { exampleConfig, exampleDefault, withConfigPath } from './helpers.js';

function nativeExpectation() {
  const home = os.homedir();
  if (process.platform === 'darwin') {
    return `${home}/Library/Preferences/rs.example-app/example-config.toml`;
  }
  if (process.platform === 'win32') {
    return `${home}\\AppData\\Roaming\\example-app\\config\\example-config.toml`;
  }
  return `${home}/.config/example-app/example-config.toml`;
}

function appExpectation() {
  const home = os.homedir();
  if (process.platform === 'win32') {
    return `${home}\\AppData\\Roaming\\example-app\\config\\example-config.toml`;
  }
  return `${home}/.config/example-app/example-config.toml`;
}

/** `loadPath` loads `ExampleConfig`. */
test('load_path_works', () => {
  withConfigPath((configPath) => {
    const config = loadPath(configPath, exampleConfig);
    assert.deepEqual(config, exampleDefault);
    // The default configuration is written out, not only returned.
    assert.ok(fs.existsSync(configPath));
    assert.deepEqual(loadPath(configPath, exampleConfig), exampleDefault);
  });
});

/** `loadOrElse` loads `ExampleConfig`. */
test('load_or_else_works', () => {
  const theValue = () => ({ name: 'a', count: 5 });

  withConfigPath((configPath) => {
    const config = loadOrElse(configPath, exampleConfig, theValue);
    assert.deepEqual(config, theValue());
  });

  withConfigPath((configPath) => {
    fs.mkdirSync(path.dirname(configPath), { recursive: true });
    fs.writeFileSync(configPath, 'some normal text');

    const config = loadOrElse(configPath, exampleConfig, theValue);
    assert.deepEqual(config, theValue());
    // The fallback is stored, so the next load reads it back.
    assert.deepEqual(loadPath(configPath, exampleConfig), theValue());
  });
});

/** `storePath` stores `ExampleConfig`. */
test('test_store_path', () => {
  withConfigPath((configPath) => {
    const config = { name: 'Test', count: 42 };
    storePath(configPath, config, exampleConfig);
    const loaded = loadPath(configPath, exampleConfig);
    assert.deepEqual(config, loaded);
  });
});

test('test_store_path_native', () => {
  // change the strategy first then the app will always use it
  changeConfigStrategy(ConfigStrategy.Native);

  withConfigPath((configPath) => {
    const config = { name: 'Test', count: 42 };

    const filePath = getConfigurationFilePath('example-app', 'example-config');
    assert.equal(filePath, nativeExpectation());

    // Make sure it is still the same config file
    storePath(configPath, config, exampleConfig);
    const loaded = loadPath(configPath, exampleConfig);
    assert.deepEqual(config, loaded);
  });

  changeConfigStrategy(ConfigStrategy.App);
});

test('test_store_path_change', () => {
  // change the strategy first to native
  changeConfigStrategy(ConfigStrategy.Native);

  withConfigPath((configPath) => {
    const config = { name: 'Test', count: 42 };

    assert.equal(getConfigurationFilePath('example-app', 'example-config'), nativeExpectation());

    // change the strategy back to Application style
    changeConfigStrategy(ConfigStrategy.App);

    assert.equal(getConfigurationFilePath('example-app', 'example-config'), appExpectation());

    // Make sure it is still the same config file
    storePath(configPath, config, exampleConfig);
    const loaded = loadPath(configPath, exampleConfig);
    assert.deepEqual(config, loaded);
  });
});

/** `storePathPerms` stores `ExampleConfig`, with only read permission for owner (UNIX). */
test('test_store_path_perms', { skip: process.platform === 'win32' }, () => {
  withConfigPath((configPath) => {
    const config = { name: 'Secret', count: 16549 };
    storePathPerms(configPath, config, exampleConfig, 0o600);
    const loaded = loadPath(configPath, exampleConfig);
    assert.deepEqual(config, loaded);
    assert.equal(fs.statSync(configPath).mode & 0o777, 0o600);
  });
});

/** `storePathPerms` stores `ExampleConfig`, as read-only. */
test('test_store_path_perms_readonly', () => {
  withConfigPath((configPath) => {
    const config = { name: 'Soon read-only', count: 27115 };
    storePath(configPath, config, exampleConfig);

    const mode = fs.statSync(configPath).mode & 0o777;
    const readonly = mode & ~0o222;

    storePathPerms(configPath, config, exampleConfig, readonly);

    assert.equal(fs.statSync(configPath).mode & 0o222, 0);
    assert.deepEqual(loadPath(configPath, exampleConfig), config);
  });
});

/** `storePath` fails when given a root path. */
test('test_store_path_root_error', () => {
  let error;
  try {
    storePath('/', exampleDefault, exampleConfig);
  } catch (caught) {
    error = caught;
  }
  assert.ok(error instanceof ConfyError, 'storePath should fail');
  assert.equal(error.message, 'Bad configuration directory: "/" is a root or prefix');
  assert.equal(error.kind, 'BadConfigDirectory');
});

/**
 * Verify that if you call storePath() with an object that fails to serialize,
 * the file on disk will not be overwritten or truncated.
 */
test('test_store_path_atomic', () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-atomic-'));
  const configPath = path.join(directory, 'config.toml');
  const message = 'Hello world!';
  try {
    fs.writeFileSync(configPath, message);

    // Call storePath() with a value that cannot be serialized.
    const cannotSerialize = { name: 'Test', count: 'not a number' };
    assert.throws(() => storePath(configPath, cannotSerialize, exampleConfig), ConfyError);

    // Ensure file was not overwritten.
    assert.equal(fs.readFileSync(configPath, 'utf8'), message);
  } finally {
    fs.rmSync(directory, { recursive: true, force: true });
  }
});

/**
 * Verify that `loadPath` can read into structs with differing names as long as
 * they have the same fields.
 */
test('test_change_struct_name', () => {
  withConfigPath((configPath) => {
    const anotherExampleConfig = t.struct('AnotherExampleConfig', {
      name: t.string(),
      count: t.usize(),
    });

    storePath(configPath, exampleDefault, exampleConfig);
    assert.deepEqual(loadPath(configPath, anotherExampleConfig), exampleDefault);
  });
});
