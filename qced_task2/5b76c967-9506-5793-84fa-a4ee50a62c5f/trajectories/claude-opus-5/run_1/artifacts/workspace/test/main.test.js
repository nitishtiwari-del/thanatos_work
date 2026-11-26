// The tests of `tests/main.rs` and of `src/main.rs` of the original.

import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

import { packageMetadata } from '../src/assets.js';
import { buildCli, debugAssertCommand } from '../src/cli/command.js';

const ROOT = fileURLToPath(new URL('..', import.meta.url));
const PROGRAM = path.join(ROOT, 'bin', 'vivid.js');

/** Runs the program with an empty configuration, so that it uses what it bundles. */
function runVivid(args) {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'vivid-test-'));
  const env = { ...process.env, HOME: home, XDG_CONFIG_HOME: home };
  delete env.VIVID_DATABASE;
  delete env.VIVID_THEME;

  try {
    return spawnSync(process.execPath, [PROGRAM, ...args], { encoding: 'utf8', env });
  } finally {
    fs.rmSync(home, { recursive: true, force: true });
  }
}

test('can_call_vivid_generate_for_all_themes', () => {
  const themes = fs.readdirSync(path.join(ROOT, 'themes'));
  assert.ok(themes.length > 0);

  for (const theme of themes) {
    const themeName = path.parse(theme).name;
    const result = runVivid(['generate', themeName]);
    assert.equal(result.status, 0, `vivid generate ${themeName}: ${result.stderr}`);
  }
});

test('verify_cli', () => {
  const metadata = packageMetadata();
  debugAssertCommand(buildCli(metadata.version, metadata.description));
});
