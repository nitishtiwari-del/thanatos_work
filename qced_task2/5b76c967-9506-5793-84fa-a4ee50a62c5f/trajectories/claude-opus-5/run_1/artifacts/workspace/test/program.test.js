// Tests of the program as a whole, with a database and a theme of its own.

import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('..', import.meta.url));
const PROGRAM = path.join(ROOT, 'bin', 'vivid.js');

const DATABASE = ['core:', '  - $di', '  - .md', '  - README.md', 'other:', '  - .a', ''].join('\n');
const THEME = [
  'colors:',
  "  green: '00ff00'",
  'core:',
  '  font-style: bold',
  '  foreground: green',
  'other:',
  "  background: 'ansi:red'",
  '',
].join('\n');

/** Runs the program in a directory that holds the database and the theme. */
function runVivid(args) {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'vivid-program-'));
  fs.writeFileSync(path.join(home, 'filetypes.yml'), DATABASE);
  fs.writeFileSync(path.join(home, 'theme.yml'), THEME);
  const env = { ...process.env, HOME: home, XDG_CONFIG_HOME: home };
  delete env.VIVID_DATABASE;
  delete env.VIVID_THEME;

  try {
    const database = path.join(home, 'filetypes.yml');
    const result = spawnSync(process.execPath, [PROGRAM, '-d', database, ...args], {
      encoding: 'utf8',
      cwd: home,
      env,
    });
    return result;
  } finally {
    fs.rmSync(home, { recursive: true, force: true });
  }
}

test('generate sorts its keys by length and then by bytes', () => {
  const result = runVivid(['generate', 'theme.yml']);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, 'di=1;38;2;0;255;0:*.a=0;41:*.md=1;38;2;0;255;0:*README.md=1;38;2;0;255;0\n');
});

test('generate converts colors for terminals with 8-bit colors', () => {
  const result = runVivid(['-m', '8-bit', 'generate', 'theme.yml']);
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /^di=1;38;5;46:/u);
});

test('preview lists the categories in order and the entries as they are in the database', () => {
  const result = runVivid(['preview', 'theme.yml']);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(
    result.stdout,
    [
      'core: \u001b[1;38;2;0;255;0mdi\u001b[0m',
      'core: \u001b[1;38;2;0;255;0m*.md\u001b[0m',
      'core: \u001b[1;38;2;0;255;0m*README.md\u001b[0m',
      'other: \u001b[0;41m*.a\u001b[0m',
      '',
    ].join('\n')
  );
});

test('a theme without a style for a category fails', () => {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'vivid-program-'));
  try {
    fs.writeFileSync(path.join(home, 'db.yml'), 'missing:\n  - .a\n');
    fs.writeFileSync(path.join(home, 'theme.yml'), 'colors: {}\n');
    const result = spawnSync(
      process.execPath,
      [PROGRAM, '-d', path.join(home, 'db.yml'), 'generate', path.join(home, 'theme.yml')],
      { encoding: 'utf8', env: { ...process.env, HOME: home, XDG_CONFIG_HOME: home } }
    );
    assert.equal(result.status, 1);
    assert.equal(result.stdout, '');
    assert.equal(result.stderr, "Error: Could not find style for category 'missing'\n");
  } finally {
    fs.rmSync(home, { recursive: true, force: true });
  }
});
