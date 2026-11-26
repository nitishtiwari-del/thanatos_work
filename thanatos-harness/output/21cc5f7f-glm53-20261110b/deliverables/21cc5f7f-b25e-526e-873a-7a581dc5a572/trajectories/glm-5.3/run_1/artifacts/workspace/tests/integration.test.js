// Integration tests of the command, ported from `tests/integration_tests.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import assert from 'node:assert/strict';
import { after, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, symlinkSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const BIN = fileURLToPath(new URL('../bin/pastel.js', import.meta.url));
// The command is run through a symlink named `pastel`, like the real
// installation, so that usage lines name the program `pastel`.
const LINK_DIR = mkdtempSync(join(tmpdir(), 'pastel-test-'));
const LINK = join(LINK_DIR, 'pastel');
symlinkSync(BIN, LINK);
after(() => rmSync(LINK_DIR, { recursive: true, force: true }));

/**
 * Run the command with the given arguments and standard input, like the
 * original's `assert_cmd` runner.
 *
 * @param {string[]} args
 * @param {{ stdin?: string, env?: Record<string, string> }} [options]
 * @returns {{ status: number, stdout: string, stderr: string }}
 */
function pastel(args, options = {}) {
  const env = { ...process.env, ...options.env };
  delete env.PASTEL_COLOR_MODE;
  const result = spawnSync(LINK, args, {
    input: options.stdin ?? '',
    env,
    encoding: 'utf8',
  });
  assert.equal(result.error, undefined);
  return {
    status: result.status ?? -1,
    stdout: result.stdout,
    stderr: result.stderr,
  };
}

test('color reads colors from args', () => {
  let result = pastel(['color', 'red']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'hsl(0,100.0%,50.0%)\n');
  assert.equal(result.stderr, '');

  result = pastel(['color', 'red', 'blue']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'hsl(0,100.0%,50.0%)\nhsl(240,100.0%,50.0%)\n');

  result = pastel(['color', 'no color']);
  assert.notEqual(result.status, 0);
});

test('color reads colors from stdin', () => {
  let result = pastel(['color'], { stdin: 'red\nblue\n' });
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'hsl(0,100.0%,50.0%)\nhsl(240,100.0%,50.0%)\n');

  const resultFail = pastel(['color'], { stdin: 'no color' });
  assert.notEqual(resultFail.status, 0);
});

test('format basic', () => {
  let result = pastel(['format', 'hex', 'red']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, '#ff0000\n');

  result = pastel(['format', 'rgb', 'red', 'blue']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'rgb(255, 0, 0)\nrgb(0, 0, 255)\n');
});

test('pipe into format command', () => {
  const first = pastel(['color', 'red', 'teal', 'hotpink']);
  assert.equal(first.status, 0);

  const second = pastel(['format', 'name'], { stdin: first.stdout });
  assert.equal(second.status, 0);
  assert.equal(second.stdout, 'red\nteal\nhotpink\n');
});

test('sort-by basic', () => {
  const result = pastel(['sort-by', 'luminance', 'gray', 'white', 'black']);
  assert.equal(result.status, 0);
  assert.equal(
    result.stdout,
    'hsl(0,0.0%,0.0%)\nhsl(0,0.0%,50.2%)\nhsl(0,0.0%,100.0%)\n',
  );
});

test('set basic', () => {
  let result = pastel(['set', 'hsl-hue', '120', 'red']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'hsl(120,100.0%,50.0%)\n');

  result = pastel(['set', 'hsl-saturation', '0.1', 'red']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'hsl(0,10.0%,50.0%)\n');

  result = pastel(['set', 'hsl-lightness', '0.5', 'white']);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'hsl(0,0.0%,50.0%)\n');
});

test('end-of-options marker after an option value', () => {
  // The `--` after `--on blue` ends the options; the texts follow. The
  // standard output of a test is a pipe, so the colors need --force-color.
  const result = pastel([
    '--force-color', 'paint', 'red', '--on', 'blue', '--', 'text',
  ]);
  assert.equal(result.status, 0);
  assert.equal(result.stdout, '\x1b[38;2;255;0;0;48;2;0;0;255mtext\x1b[0m\n');

  // Without a value, the missing value is still reported.
  const missing = pastel(['paint', 'red', '--on', '--', 'text']);
  assert.equal(missing.status, 2);
  assert.match(missing.stderr, /a value is required for '--on <bg-color>'/);
});

test('paint with every style flag', () => {
  const result = pastel([
    '--force-color', 'paint', 'red', '--on', 'blue',
    '--bold', '--italic', '--underline', 'styled',
  ]);
  assert.equal(result.status, 0);
  assert.equal(
    result.stdout,
    '\x1b[38;2;255;0;0;48;2;0;0;255;1;3;4mstyled\x1b[0m\n',
  );
});

test('usage lines in errors list the given arguments', () => {
  // Nothing given: the full usage line.
  let result = pastel(['mix', '--zzz']);
  assert.equal(result.status, 2);
  assert.match(result.stderr, /^Usage: pastel mix \[OPTIONS\] <color> \[color\]\.\.\.$/m);

  // Positional arguments that were given appear in angle brackets.
  result = pastel(['mix', 'red', 'blue', '--zzz']);
  assert.match(result.stderr, /^Usage: pastel mix <color> <color>\.\.\.$/m);

  // Options that were given appear first, in command-line order.
  result = pastel(['mix', '-f', '0.5', '-s', 'RGB', 'red', 'blue', '--zzz']);
  assert.match(
    result.stderr,
    /^Usage: pastel mix --fraction <fraction> --colorspace <name> <color> <color>\.\.\.$/m,
  );

  // A positional that was not given keeps its optional form.
  result = pastel(['mix', 'red', '--zzz']);
  assert.match(result.stderr, /^Usage: pastel mix <color> \[color\]\.\.\.$/m);
});

test('an option waiting for its value does not appear in the usage line', () => {
  const result = pastel(['mix', 'red', 'blue', '-f', '--1']);
  assert.equal(result.status, 2);
  assert.match(result.stderr, /^error: unexpected argument '--1' found$/m);
  assert.match(result.stderr, /^Usage: pastel mix <color> <color>\.\.\.$/m);

  // A value given to a flag is refused, and the pending `text` positional is
  // not counted as given either.
  const flag = pastel(['paint', 'red', 'text', '--italic=1']);
  assert.match(
    flag.stderr,
    /^Usage: pastel paint --italic <color> \[text\]\.\.\.$/m,
  );
});

test('the end-of-options marker keeps a value outstanding', () => {
  // The invalid `-s` value is only reported after `red` has been refused,
  // because `list` takes no positional arguments.
  const list = pastel(['list', '-s', ',', '--', 'red']);
  assert.equal(list.status, 2);
  assert.match(list.stderr, /^error: unexpected argument 'red' found$/m);

  const missing = pastel(['mix', '-s', 'zzz', '--', 'red']);
  assert.equal(missing.status, 2);
  assert.match(missing.stderr, /^error: invalid value 'zzz' for '--colorspace <name>'$/m);

  const working = pastel(['mix', '-s', 'RGB', '--', 'red', 'blue']);
  assert.equal(working.status, 0);
  assert.equal(working.stdout, 'hsl(300,100.0%,25.1%)\n');
});

test('invalid UTF-8 on standard input is refused', () => {
  // The bytes 0xff and 0xfe are never valid in UTF-8.
  const result = spawnSync(process.execPath, [BIN, 'color'], {
    input: Buffer.from([0xff, 0xfe, 0x0a]),
    env: { PATH: process.env.PATH, LANG: 'C', TZ: 'UTC' },
    encoding: 'buffer',
  });
  assert.equal(result.status, 1);
  assert.match(result.stderr.toString('utf8'), /contains invalid UTF8/);

  // Valid UTF-8 passes through, and the parser reports the bad color.
  const notColor = spawnSync(process.execPath, [BIN, 'color'], {
    input: Buffer.from([0xe2, 0x82, 0xac, 0x0a]),
    env: { PATH: process.env.PATH, LANG: 'C', TZ: 'UTC' },
    encoding: 'buffer',
  });
  assert.equal(notColor.status, 1);
  assert.match(notColor.stderr.toString('utf8'), /Could not parse color/);
});
