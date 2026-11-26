// The simplest example of how to use confy
import fs from 'node:fs';
import path from 'node:path';

import { getConfigurationFilePath, loadOrElse, store, t } from 'confy';

const confyConfig = t.struct('ConfyConfig', {
  name: t.string(),
  comfy: t.bool(),
  foo: t.i64(),
});

const defaultConfig = () => ({ name: 'Unknown', comfy: true, foo: 42 });

const file = getConfigurationFilePath('confy_simple_app', null);
const cfg = loadOrElse(file, confyConfig, defaultConfig);

console.log('The configuration file path is:', file);
console.log('The configuration is:');
console.log(cfg);
console.log('The wrote toml file content is:');
console.log(fs.readFileSync(file, 'utf8'));

const updated = { ...cfg, name: 'Test' };
store('confy_simple_app', null, updated, confyConfig);

console.log('The updated toml file content is:');
console.log(fs.readFileSync(file, 'utf8'));

fs.rmSync(path.dirname(file), { recursive: true, force: true });
