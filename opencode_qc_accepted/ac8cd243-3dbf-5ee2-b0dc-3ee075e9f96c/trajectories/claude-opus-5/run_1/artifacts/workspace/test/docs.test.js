import assert from 'node:assert/strict';
import path from 'node:path';
import test from 'node:test';

import {
  ConfigStrategy,
  changeConfigStrategy,
  getConfigurationFilePath,
  load,
  store,
  t,
} from 'confy';

import { removeDirectory } from './helpers.js';

function cleanUp(appName) {
  removeDirectory(path.dirname(getConfigurationFilePath(appName, null)));
}

/** The example of the package documentation. */
test('doc_crate_example', () => {
  const myConfig = t.struct('MyConfig', { version: t.u8(), api_key: t.string() });
  try {
    const cfg = load('my-app-name', null, myConfig);
    assert.deepEqual(cfg, { version: 0, api_key: '' });
  } finally {
    cleanUp('my-app-name');
  }
});

/** The example of `changeConfigStrategy`. */
test('doc_change_config_strategy', () => {
  const myConfig = t.struct('MyConfig', {});
  try {
    // use the native file paths to store the config
    changeConfigStrategy(ConfigStrategy.Native);

    const cfg = load('my-app-name', null, myConfig);
    assert.deepEqual(cfg, {});
  } finally {
    cleanUp('my-app-name');
    changeConfigStrategy(ConfigStrategy.App);
  }
});

/** The example of `load`. */
test('doc_load', () => {
  const myConfig = t.struct('MyConfig', {});
  try {
    const cfg = load('my-app-name', null, myConfig);
    assert.deepEqual(cfg, {});
  } finally {
    cleanUp('my-app-name');
  }
});

/** The example of `store`. */
test('doc_store', () => {
  const myConf = t.struct('MyConf', {});
  try {
    const myCfg = {};
    store('my-app-name', null, myCfg, myConf);
    assert.deepEqual(load('my-app-name', null, myConf), {});
  } finally {
    cleanUp('my-app-name');
  }
});
