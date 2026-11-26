/**
 * The most simplest example of how to use confy.
 * @module simple-example
 */

import fs from 'node:fs';
import path from 'node:path';
import { load, store, getConfigurationFilePath, t } from 'confy';

/**
 * The schema of the example configuration, with the crate example's fields.
 */
const confyConfig = t.struct('ConfyConfig', {
  name: t.string(),
  comfy: t.bool(),
  foo: t.i64(),
});

/**
 * The default configuration, as the crate example's `Default` implementation.
 * @returns {{name: string, comfy: boolean, foo: number}} The default value.
 */
function defaultConfig() {
  return { name: 'Unknown', comfy: true, foo: 42 };
}

const file = getConfigurationFilePath('confy_simple_app', null);
if (!fs.existsSync(file)) {
  // A configuration that does not exist yet starts from the defaults.
  store('confy_simple_app', null, defaultConfig(), confyConfig);
}
const cfg = load('confy_simple_app', null, confyConfig);
console.log(`The configuration file path is: ${file}`);
console.log('The configuration is:');
console.log(cfg);
console.log('The wrote toml file content is:');
console.log(fs.readFileSync(file, 'utf8'));
store('confy_simple_app', null, { ...cfg, name: 'Test' }, confyConfig);
console.log('The updated toml file content is:');
console.log(fs.readFileSync(file, 'utf8'));
fs.rmSync(path.dirname(file), { recursive: true });
