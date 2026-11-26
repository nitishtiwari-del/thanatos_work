/**
 * The tests of the confy package, ported from the Rust crate's `mod tests`
 * and its documentation examples.
 * @module confy-test
 */

import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import * as confy from 'confy';

const { t, ConfigStrategy, changeConfigStrategy } = confy;

/**
 * The schema of the example configuration of the crate's tests, standing in
 * for its `ExampleConfig`.
 */
const exampleConfig = t.struct('ExampleConfig', {
  name: t.string(),
  count: t.usize(),
});

/**
 * The schema of the example configuration with another struct name, standing
 * in for the crate's `AnotherExampleConfig`.
 */
const anotherExampleConfig = t.struct('AnotherExampleConfig', {
  name: t.string(),
  count: t.usize(),
});

/**
 * The default value of the example configuration.
 * @returns {Object} The default configuration value.
 */
function exampleDefault() {
  return { name: '', count: 0 };
}

/**
 * Run a test body with a temporary configuration path as its fixture, like
 * the crate's `with_config_path`.
 * @param {(configPath: string) => void} body - The test body.
 * @returns {void}
 */
function withConfigPath(body) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-test-'));
  const configPath = path.join(dir, 'example-app', `example-config.${confy.EXTENSION}`);
  try {
    body(configPath);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

/**
 * Give the tests a home directory of their own, like the test run does.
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

test('load_path_works', () => {
  withConfigPath((configPath) => {
    const config = confy.loadPath(configPath, exampleConfig);
    assert.deepEqual(config, exampleDefault());
    // The default configuration was stored, so a second load reads the file.
    const reread = confy.loadPath(configPath, exampleConfig);
    assert.deepEqual(reread, exampleDefault());
    assert.equal(fs.readFileSync(configPath, 'utf8'), 'name = ""\ncount = 0\n');
  });
});

test('load_or_else_works', () => {
  withConfigPath((configPath) => {
    const theValue = () => ({ name: 'a', count: 5 });

    const config = confy.loadOrElse(configPath, exampleConfig, theValue);
    assert.deepEqual(config, theValue());
    assert.equal(fs.readFileSync(configPath, 'utf8'), 'name = "a"\ncount = 5\n');
  });

  withConfigPath((configPath) => {
    fs.mkdirSync(path.dirname(configPath), { recursive: true });
    fs.writeFileSync(configPath, 'some normal text');

    const theValue = () => ({ name: 'a', count: 5 });

    const config = confy.loadOrElse(configPath, exampleConfig, theValue);
    assert.deepEqual(config, theValue());
    assert.equal(fs.readFileSync(configPath, 'utf8'), 'name = "a"\ncount = 5\n');
  });
});

test('test_store_path', () => {
  withConfigPath((configPath) => {
    const config = { name: 'Test', count: 42 };
    confy.storePath(configPath, config, exampleConfig);
    const loaded = confy.loadPath(configPath, exampleConfig);
    assert.deepEqual(loaded, config);
  });
});

test('test_store_path_native', () => {
  // Change the strategy first, then the entry point always uses it.
  changeConfigStrategy(ConfigStrategy.Native);
  try {
    withConfigPath((configPath) => {
      const config = { name: 'Test', count: 42 };

      const home = process.env.HOME;
      const filePath = confy.getConfigurationFilePath('example-app', 'example-config');
      assert.equal(
        filePath,
        path.join(home, '.config', 'example-app', `example-config.${confy.EXTENSION}`),
      );

      // Make sure it is still the same config file.
      confy.storePath(configPath, config, exampleConfig);
      const loaded = confy.loadPath(configPath, exampleConfig);
      assert.deepEqual(loaded, config);
    });
  } finally {
    changeConfigStrategy(ConfigStrategy.App);
  }
});

test('test_store_path_change', () => {
  // Change the strategy first to native.
  changeConfigStrategy(ConfigStrategy.Native);
  try {
    withConfigPath((configPath) => {
    const config = { name: 'Test', count: 42 };

    const home = process.env.HOME;
    const nativePath = confy.getConfigurationFilePath('example-app', 'example-config');
    assert.equal(
      nativePath,
      path.join(home, '.config', 'example-app', `example-config.${confy.EXTENSION}`),
    );

      // Change the strategy back to application style.
      changeConfigStrategy(ConfigStrategy.App);

      const appPath = confy.getConfigurationFilePath('example-app', 'example-config');
      assert.equal(
        appPath,
        path.join(home, '.config', 'example-app', `example-config.${confy.EXTENSION}`),
      );

      // Make sure it is still the same config file.
      confy.storePath(configPath, config, exampleConfig);
      const loaded = confy.loadPath(configPath, exampleConfig);
      assert.deepEqual(loaded, config);
    });
  } finally {
    changeConfigStrategy(ConfigStrategy.App);
  }
});

test('test_store_path_perms', () => {
  withConfigPath((configPath) => {
    const config = { name: 'Secret', count: 16549 };
    confy.storePathPerms(configPath, config, exampleConfig, 0o600);
    const loaded = confy.loadPath(configPath, exampleConfig);
    assert.deepEqual(loaded, config);
    const mode = fs.statSync(configPath).mode & 0o777;
    assert.equal(mode, 0o600);
  });
});

test('test_store_path_perms_readonly', () => {
  withConfigPath((configPath) => {
    const config = { name: 'Soon read-only', count: 27115 };
    confy.storePath(configPath, config, exampleConfig);

    const metadata = fs.statSync(configPath);
    const readonly = metadata.mode & ~process.umask() & ~0o222;
    confy.storePathPerms(configPath, config, exampleConfig, readonly);

    const permissions = fs.statSync(configPath).mode & 0o777;
    assert.equal(permissions & 0o222, 0, 'the file should be read-only');
    assert.equal(permissions & 0o444, 0o444, 'the file should stay readable');
    assert.equal(fs.readFileSync(configPath, 'utf8'), 'name = "Soon read-only"\ncount = 27115\n');
  });
});

test('test_store_path_root_error', () => {
  assert.throws(
    () => confy.storePath('/', exampleDefault(), exampleConfig),
    (error) => {
      assert.ok(error instanceof confy.ConfyError);
      assert.equal(error.kind, 'BadConfigDirectory');
      assert.equal(error.message, 'Bad configuration directory: "/" is a root or prefix');
      assert.equal(error.source, null);
      return true;
    },
  );
});

test('test_store_path_atomic', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-atomic-'));
  const target = path.join(dir, 'config');
  const message = 'Hello world!';

  // Write to the file.
  fs.writeFileSync(target, message);

  // Call storePath to overwrite the file with a value that fails to encode.
  assert.throws(
    () => confy.storePath(target, { name: 'no', count: 'not a number' }, exampleConfig),
    (error) => {
      assert.ok(error instanceof confy.ConfyError);
      assert.equal(error.kind, 'SerializeTomlError');
      return true;
    },
  );

  // Ensure the file was not overwritten.
  assert.equal(fs.readFileSync(target, 'utf8'), message);
  fs.rmSync(dir, { recursive: true, force: true });
});

test('test_change_struct_name', () => {
  withConfigPath((configPath) => {
    confy.storePath(configPath, exampleDefault(), exampleConfig);
    const loaded = confy.loadPath(configPath, anotherExampleConfig);
    assert.deepEqual(loaded, exampleDefault());
  });
});

test('doc_crate_example', () => {
  const fixture = homeFixture();
  try {
    const myConfig = t.struct('MyConfig', {
      version: t.u8(),
      api_key: t.string(),
    });
    const cfg = confy.load('my-app-name', null, myConfig);
    assert.deepEqual(cfg, { version: 0, api_key: '' });
    fs.rmSync(path.join(fixture.home, '.config'), { recursive: true, force: true });
  } finally {
    fixture.restore();
  }
});

test('doc_change_config_strategy', () => {
  const fixture = homeFixture();
  try {
    const myConfig = t.struct('MyConfig', {});
    // Use the native file paths to store the config.
    confy.changeConfigStrategy(confy.ConfigStrategy.Native);
    const cfg = confy.load('my-app-name', null, myConfig);
    assert.deepEqual(cfg, {});
    confy.changeConfigStrategy(confy.ConfigStrategy.App);
    assert.deepEqual(confy.load('my-app-name', null, myConfig), {});
    fs.rmSync(path.join(fixture.home, '.config'), { recursive: true, force: true });
  } finally {
    fixture.restore();
  }
});

test('doc_load', () => {
  const fixture = homeFixture();
  try {
    const myConfig = t.struct('MyConfig', {});
    const cfg = confy.load('my-app-name', null, myConfig);
    assert.deepEqual(cfg, {});
    fs.rmSync(path.join(fixture.home, '.config'), { recursive: true, force: true });
  } finally {
    fixture.restore();
  }
});

test('doc_store', () => {
  const fixture = homeFixture();
  try {
    const myConf = t.struct('MyConf', {});
    const myCfg = {};
    confy.store('my-app-name', null, myCfg, myConf);
    const filePath = confy.getConfigurationFilePath('my-app-name', null);
    assert.equal(fs.readFileSync(filePath, 'utf8'), '');
    fs.rmSync(path.join(fixture.home, '.config'), { recursive: true, force: true });
  } finally {
    fixture.restore();
  }
});
