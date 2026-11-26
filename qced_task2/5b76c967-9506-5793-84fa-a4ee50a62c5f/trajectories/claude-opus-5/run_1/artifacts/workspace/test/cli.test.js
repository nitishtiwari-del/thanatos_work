// Tests of the command line, which has to behave like clap 4.6.6.

import assert from 'node:assert/strict';
import test from 'node:test';

import { buildCli } from '../src/cli/command.js';
import { ClapError, ErrorKind } from '../src/cli/error.js';
import { Parser } from '../src/cli/parser.js';
import { RawArg } from '../src/cli/raw-args.js';

const COMMAND = () => buildCli('0.11.1', 'LS_COLORS manager with multiple themes');

function parse(args, columns) {
  const raw = args.map((argument) => new RawArg(Buffer.from(argument, 'utf8')));
  return new Parser(COMMAND(), columns).getMatches(raw, 0);
}

function failure(args, columns) {
  try {
    parse(args, columns);
  } catch (error) {
    assert.ok(error instanceof ClapError);
    return error;
  }
  return assert.fail(`expected '${args.join(' ')}' to fail`);
}

test('options and subcommands are parsed', () => {
  const matches = parse(['-m', '8-bit', 'generate', 'molokai']);
  assert.equal(matches.getOne('color-mode'), '8-bit');
  assert.equal(matches.subcommand.name, 'generate');
  assert.equal(matches.subcommand.matches.getOne('theme'), 'molokai');
});

test('the color mode has a default value', () => {
  assert.equal(parse(['themes']).getOne('color-mode'), '24-bit');
});

test('a unique prefix names a subcommand', () => {
  assert.equal(parse(['p', 'molokai']).subcommand.name, 'preview');
});

test('a missing subcommand is a usage error', () => {
  const error = failure([]);
  assert.equal(error.kind, ErrorKind.MissingSubcommand);
  assert.equal(error.exitCode(), 2);
  assert.equal(
    error.render(),
    [
      "error: 'vivid' requires a subcommand but one was not provided",
      '  [subcommands: generate, preview, themes, help]',
      '',
      'Usage: vivid [OPTIONS] <COMMAND>',
      '',
      "For more information, try '--help'.",
      '',
    ].join('\n')
  );
});

test('a similar argument is suggested', () => {
  const error = failure(['--colour-mode']);
  assert.equal(error.kind, ErrorKind.UnknownArgument);
  assert.match(error.render(), /tip: a similar argument exists: '--color-mode'/u);
});

test('an invalid value lists the possible ones', () => {
  const error = failure(['-m', '8bit', 'themes']);
  assert.equal(error.kind, ErrorKind.InvalidValue);
  assert.match(error.render(), /\[possible values: 8-bit, 24-bit\]/u);
  assert.match(error.render(), /tip: a similar value exists: '8-bit'/u);
});

test('help is written to standard output and exits successfully', () => {
  const error = failure(['--help']);
  assert.equal(error.kind, ErrorKind.DisplayHelp);
  assert.equal(error.useStderr(), false);
  assert.equal(error.exitCode(), 0);
  assert.equal(
    error.render(),
    [
      'LS_COLORS manager with multiple themes',
      '',
      'Usage: vivid [OPTIONS] <COMMAND>',
      '',
      'Commands:',
      '  generate  Generate a LS_COLORS expression',
      '  preview   Preview a given theme',
      '  themes    Prints list of available themes',
      '  help      Print this message or the help of the given subcommand(s)',
      '',
      'Options:',
      '  -m, --color-mode <mode>  Type of ANSI colors to be used [default: 24-bit] ' +
        '[possible values: 8-bit,',
      '                           24-bit]',
      '  -d, --database <path>    Path to filetypes database (filetypes.yml)',
      '  -h, --help               Print help',
      '  -V, --version            Print version',
      '',
    ].join('\n')
  );
});

test('help is wrapped to the width of COLUMNS', () => {
  const narrow = failure(['themes', '--help'], '30').render();
  assert.equal(narrow, ['Prints list of available', 'themes', '', 'Usage: vivid themes', '',
    'Options:', '  -h, --help  Print help', ''].join('\n'));
});

test('the version is printed', () => {
  const error = failure(['--version']);
  assert.equal(error.kind, ErrorKind.DisplayVersion);
  assert.equal(error.render(), 'vivid 0.11.1\n');
});
