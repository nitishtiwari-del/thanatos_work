// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { execPath } from 'node:process';
import { test } from 'node:test';

const PASTEL = new URL('../bin/pastel.js', import.meta.url).pathname;

/**
 * Run pastel with pipes on all of its standard streams.
 *
 * @param {string[]} args
 * @param {{stdin?: string, env?: Record<string, string>}} [options]
 * @returns {{status: number, stdout: string, stderr: string}}
 */
function pastel(args, options = {}) {
  const result = spawnSync(execPath, [PASTEL, ...args], {
    input: options.stdin ?? '',
    encoding: 'utf8',
    env: { LANG: 'C', ...(options.env ?? {}) },
  });
  return {
    status: /** @type {number} */ (result.status),
    stdout: result.stdout,
    stderr: result.stderr,
  };
}

test('color reads colors from arguments', () => {
  assert.deepEqual(pastel(['color', 'red']), {
    status: 0,
    stdout: 'hsl(0,100.0%,50.0%)\n',
    stderr: '',
  });

  assert.equal(
    pastel(['color', 'red', 'blue']).stdout,
    'hsl(0,100.0%,50.0%)\nhsl(240,100.0%,50.0%)\n',
  );

  const failure = pastel(['color', 'no color']);
  assert.equal(failure.status, 1);
  assert.equal(failure.stderr, "[pastel error]: Could not parse color 'no color'\n");
});

test('color reads colors from standard input', () => {
  assert.equal(
    pastel(['color'], { stdin: 'red\nblue\n' }).stdout,
    'hsl(0,100.0%,50.0%)\nhsl(240,100.0%,50.0%)\n',
  );

  assert.equal(pastel(['color'], { stdin: 'no color' }).status, 1);
  assert.equal(pastel(['color'], { stdin: '' }).status, 0);
});

test('format converts colors', () => {
  assert.equal(pastel(['format', 'hex', 'red']).stdout, '#ff0000\n');
  assert.equal(
    pastel(['format', 'rgb', 'red', 'blue']).stdout,
    'rgb(255, 0, 0)\nrgb(0, 0, 255)\n',
  );
});

test('the output of color can be piped into format', () => {
  const first = pastel(['color', 'red', 'teal', 'hotpink']);
  assert.equal(first.status, 0);

  assert.equal(
    pastel(['format', 'name'], { stdin: first.stdout }).stdout,
    'red\nteal\nhotpink\n',
  );
});

test('sort-by orders colors by a property', () => {
  assert.equal(
    pastel(['sort-by', 'luminance', 'gray', 'white', 'black']).stdout,
    'hsl(0,0.0%,0.0%)\nhsl(0,0.0%,50.2%)\nhsl(0,0.0%,100.0%)\n',
  );
});

test('set changes a single property', () => {
  assert.equal(pastel(['set', 'hsl-hue', '120', 'red']).stdout, 'hsl(120,100.0%,50.0%)\n');
  assert.equal(pastel(['set', 'hsl-saturation', '0.1', 'red']).stdout, 'hsl(0,10.0%,50.0%)\n');
  assert.equal(pastel(['set', 'hsl-lightness', '0.5', 'white']).stdout, 'hsl(0,0.0%,50.0%)\n');
});

test('colors are only painted when a color mode is requested', () => {
  assert.equal(pastel(['paint', 'red', 'hello']).stdout, 'hello\n');
  assert.equal(
    pastel(['-m', '24bit', 'paint', 'red', 'hello']).stdout,
    '\x1b[38;2;255;0;0mhello\x1b[0m\n',
  );
  assert.equal(
    pastel(['-m', '8bit', 'paint', '-n', 'red', 'hello']).stdout,
    '\x1b[38;5;196mhello\x1b[0m',
  );
});

test('help is written to standard output', () => {
  const help = pastel(['--help']);
  assert.equal(help.status, 0);
  assert.equal(help.stderr, '');
  assert.match(help.stdout, /^A command-line tool to generate, analyze, convert and manipulate colors\n/);
  assert.match(help.stdout, /\nUsage: pastel \[OPTIONS\] <COMMAND>\n/);
});

test('the version is reported', () => {
  assert.equal(pastel(['--version']).stdout, 'pastel 0.12.0\n');
});

test('calling pastel without arguments prints help and fails', () => {
  const result = pastel([]);
  assert.equal(result.status, 2);
  assert.equal(result.stdout, '');
  assert.match(result.stderr, /^A command-line tool /);
});

test('unknown subcommands are reported with suggestions', () => {
  const result = pastel(['colr']);
  assert.equal(result.status, 2);
  assert.equal(
    result.stderr,
    "error: unrecognized subcommand 'colr'\n" +
      "\n  tip: some similar subcommands exist: 'colorblind', 'colorcheck', 'colour', 'color'\n" +
      '\nUsage: pastel [OPTIONS] <COMMAND>\n' +
      "\nFor more information, try '--help'.\n",
  );
});

test('invalid values list the accepted ones', () => {
  const result = pastel(['list', '-s', 'hu']);
  assert.equal(result.status, 2);
  assert.equal(
    result.stderr,
    "error: invalid value 'hu' for '--sort <sort-order>'\n" +
      '  [possible values: brightness, luminance, hue, chroma, random]\n' +
      "\n  tip: a similar value exists: 'hue'\n" +
      "\nFor more information, try '--help'.\n",
  );
});

test('missing required arguments are listed', () => {
  const result = pastel(['set']);
  assert.equal(result.status, 2);
  assert.equal(
    result.stderr,
    'error: the following required arguments were not provided:\n' +
      '  <property>\n  <value>\n' +
      '\nUsage: pastel set <property> <value> [color]...\n' +
      "\nFor more information, try '--help'.\n",
  );
});

test('help output honours the terminal width', () => {
  const narrow = pastel(['gray', '--help'], { env: { COLUMNS: '40' } });
  assert.equal(narrow.status, 0);
  assert.equal(
    narrow.stdout,
    'Create a gray tone from a given\nlightness value.\n' +
      '\nUsage: pastel gray <lightness>\n' +
      '\nArguments:\n  <lightness>\n' +
      '          Lightness of the created gray\n          tone (number between 0.0 and\n          1.0)\n' +
      '\nOptions:\n  -h, --help\n' +
      "          Print help (see a summary with\n          '-h')\n",
  );
});

test('CLICOLOR_FORCE paints help and errors', () => {
  const result = pastel(['bogus'], { env: { CLICOLOR_FORCE: '1' } });
  assert.equal(
    result.stderr,
    '\x1b[1m\x1b[31merror:\x1b[0m unrecognized subcommand \x27\x1b[33mbogus\x1b[0m\x27\n' +
      '\n\x1b[1m\x1b[4mUsage:\x1b[0m \x1b[1mpastel\x1b[0m [OPTIONS] <COMMAND>\n' +
      "\nFor more information, try '\x1b[1m--help\x1b[0m'.\n",
  );

  assert.equal(
    pastel(['bogus'], { env: { CLICOLOR_FORCE: '1', NO_COLOR: '1' } }).stderr,
    "error: unrecognized subcommand 'bogus'\n" +
      '\nUsage: pastel [OPTIONS] <COMMAND>\n' +
      "\nFor more information, try '--help'.\n",
  );
});

test('gradient refuses to generate fewer than two colors', () => {
  const result = pastel(['gradient', '-n', '1', 'red', 'blue']);
  assert.equal(result.status, 1);
  assert.equal(
    result.stderr,
    '[pastel error]: The specified color count must be larger than one\n',
  );
});

test('numbers that cannot be parsed are reported', () => {
  const result = pastel(['random', '-n', 'abc']);
  assert.equal(result.status, 1);
  assert.equal(result.stderr, "[pastel error]: Could not parse number 'abc'\n");
});

test('mix interpolates in the requested color space', () => {
  assert.equal(pastel(['mix', '-s', 'rgb', 'red', 'blue']).stdout, 'hsl(300,100.0%,25.1%)\n');
  assert.equal(pastel(['mix', '-s', 'hsl', 'red', 'blue']).stdout, 'hsl(300,100.0%,50.0%)\n');
});

test('gradient generates the requested number of colors', () => {
  assert.equal(
    pastel(['gradient', '-n', '3', 'red', 'blue']).stdout,
    'hsl(0,100.0%,50.0%)\nhsl(320,100.0%,39.6%)\nhsl(240,100.0%,50.0%)\n',
  );
});

test('list prints every unique color name', () => {
  const result = pastel(['list']);
  assert.equal(result.status, 0);
  const names = result.stdout.trimEnd().split('\n');
  assert.equal(names[0], 'black');
  assert.equal(new Set(names).size, names.length);
});
