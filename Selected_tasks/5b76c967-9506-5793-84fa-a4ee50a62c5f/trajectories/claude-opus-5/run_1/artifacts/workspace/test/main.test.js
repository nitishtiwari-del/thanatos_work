// Ported from tests/main.rs.

import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const PROGRAM = path.join(ROOT, 'bin', 'vivid.js');

// A home directory without a configuration of its own, so that the bundled database and the
// bundled themes are the ones under test.
function cleanEnvironment() {
  const environment = { ...process.env };
  for (const name of ['XDG_CONFIG_HOME', 'VIVID_DATABASE', 'VIVID_THEME', 'COLUMNS']) {
    delete environment[name];
  }
  environment.HOME = fs.mkdtempSync(path.join(os.tmpdir(), 'vivid-test-'));
  return environment;
}

test('can_call_vivid_generate_for_all_themes', () => {
  const environment = cleanEnvironment();
  try {
    const themes = fs.readdirSync(path.join(ROOT, 'themes'));
    assert.ok(themes.length > 0, 'there are bundled themes');

    for (const theme of themes) {
      const themeName = path.basename(theme, path.extname(theme)).replace('.yml', '');
      const result = spawnSync(process.execPath, [PROGRAM, 'generate', themeName], {
        env: environment,
        encoding: 'utf8',
      });
      assert.equal(result.status, 0, `vivid generate ${themeName}: ${result.stderr}`);
    }
  } finally {
    fs.rmSync(environment.HOME, { recursive: true, force: true });
  }
});
