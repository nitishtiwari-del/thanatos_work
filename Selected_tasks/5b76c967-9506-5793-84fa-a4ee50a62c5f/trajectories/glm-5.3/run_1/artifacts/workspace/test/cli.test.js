// Ported from the tests in src/main.rs and tests/main.rs.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { execFileSync } from 'node:child_process';

import { buildCommand } from '../src/main.js';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

test('verify_cli', () => {
  buildCommand().debugAssert();
});

test('can_call_vivid_generate_for_all_themes', () => {
  const themesDir = fs.readdirSync(path.join(root, 'themes'), { withFileTypes: true });
  for (const theme of themesDir) {
    if (!theme.isFile()) {
      continue;
    }
    // `file_stem().to_string_lossy().replace(".yml", "")`
    const themeName = theme.name.replace(/\.yml$/, '').replace(/\.yml$/, '');

    // `vivid generate <theme>` succeeds with the bundled database.
    const stdout = execFileSync(
      process.execPath,
      [path.join(root, 'bin', 'vivid.js'), 'generate', themeName],
      { encoding: 'utf8' },
    );
    assert.ok(stdout.length > 0);
  }
});
