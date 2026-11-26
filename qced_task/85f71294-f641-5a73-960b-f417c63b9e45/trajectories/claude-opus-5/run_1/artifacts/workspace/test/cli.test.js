/* The command line: option forms, values, help, version and every error. */

import assert from 'node:assert/strict';
import test from 'node:test';

import { EarlyExit, HELP, UsageError, VERSION, parseArguments } from '../src/cli.js';
import { runEva } from './helpers.js';

const TRY_HELP = "\nFor more information, try '--help'.\n";
const USAGE = 'Usage: eva [OPTIONS] [INPUT]';

function usageError(argv) {
  try {
    parseArguments(argv);
  } catch (error) {
    if (error instanceof UsageError) {
      assert.equal(error.exitCode, 2);
      return error.message;
    }
    throw error;
  }
  throw new Error(`expected ${JSON.stringify(argv)} to fail`);
}

function earlyExit(argv) {
  try {
    parseArguments(argv);
  } catch (error) {
    if (error instanceof EarlyExit) {
      assert.equal(error.exitCode, 0);
      return error.output;
    }
    throw error;
  }
  throw new Error(`expected ${JSON.stringify(argv)} to exit early`);
}

test('the defaults', () => {
  assert.deepEqual(parseArguments([]), {
    angleUnit: 'Degree',
    fix: 10,
    base: 10,
    input: '',
  });
});

test('an expression is the only positional argument', () => {
  assert.equal(parseArguments(['1+1']).input, '1+1');
  assert.equal(parseArguments(['']).input, '');
  assert.equal(parseArguments(['--', '-r']).input, '-r');
  assert.equal(parseArguments(['-f', '2', '1+1']).input, '1+1');
  assert.equal(parseArguments(['1+1', '-f', '2']).fix, 2);
});

test('the number of decimals', () => {
  assert.equal(parseArguments(['-f', '5']).fix, 5);
  assert.equal(parseArguments(['-f5']).fix, 5);
  assert.equal(parseArguments(['-f=5']).fix, 5);
  assert.equal(parseArguments(['--fix', '5']).fix, 5);
  assert.equal(parseArguments(['--fix=5']).fix, 5);
  assert.equal(parseArguments(['-f', '+5']).fix, 5);
  assert.equal(parseArguments(['-f', '1']).fix, 1);
  assert.equal(parseArguments(['-f', '64']).fix, 64);
});

test('the radix', () => {
  assert.equal(parseArguments(['-b', '2']).base, 2);
  assert.equal(parseArguments(['-b16']).base, 16);
  assert.equal(parseArguments(['--base', '36']).base, 36);
  assert.equal(parseArguments(['--base=1']).base, 1);
});

test('the angle unit', () => {
  assert.equal(parseArguments(['-a', 'degree']).angleUnit, 'Degree');
  assert.equal(parseArguments(['-a', 'radian']).angleUnit, 'Radian');
  assert.equal(parseArguments(['-a', 'gradian']).angleUnit, 'Gradian');
  assert.equal(parseArguments(['-aradian']).angleUnit, 'Radian');
  assert.equal(parseArguments(['--angle_unit=gradian']).angleUnit, 'Gradian');
  assert.equal(parseArguments(['--angle_unit', 'radian']).angleUnit, 'Radian');
});

test('help and version go to stdout', () => {
  assert.equal(earlyExit(['-h']), HELP);
  assert.equal(earlyExit(['--help']), HELP);
  assert.equal(earlyExit(['-V']), 'eva 0.3.1\n');
  assert.equal(earlyExit(['--version']), `eva ${VERSION}\n`);
  assert.equal(earlyExit(['1+1', '--help']), HELP);
  assert.equal(earlyExit(['-f', '2', '-V']), 'eva 0.3.1\n');
});

test('the help text', () => {
  assert.equal(
    HELP,
    'Calculator REPL similar to bc(1)\n' +
      '\n' +
      'Usage: eva [OPTIONS] [INPUT]\n' +
      '\n' +
      'Arguments:\n' +
      '  [INPUT]  Optional expression string to run eva in command mode\n' +
      '\n' +
      'Options:\n' +
      '  -f, --fix <FIX>                Number of decimal places in output (1 - 64) ' +
      '[default: 10]\n' +
      '  -b, --base <RADIX>             Radix of calculation output (1 - 36) [default: 10]\n' +
      '  -a, --angle_unit <angle_unit>  Angle unit [default: degree] ' +
      '[possible values: degree, radian, gradian]\n' +
      '  -h, --help                     Print help\n' +
      '  -V, --version                  Print version\n',
  );
});

test('a value outside the range', () => {
  assert.equal(
    usageError(['-f', '0']),
    `error: invalid value '0' for '--fix <FIX>': 0 is not in 1..=64\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-f', '65']),
    `error: invalid value '65' for '--fix <FIX>': 65 is not in 1..=64\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-b', '0']),
    `error: invalid value '0' for '--base <RADIX>': 0 is not in 1..=36\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--base', '37']),
    `error: invalid value '37' for '--base <RADIX>': 37 is not in 1..=36\n${TRY_HELP}`,
  );
});

test('a value that is no integer', () => {
  assert.equal(
    usageError(['-f', 'abc']),
    `error: invalid value 'abc' for '--fix <FIX>': invalid digit found in string\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--fix=-2']),
    `error: invalid value '-2' for '--fix <FIX>': invalid digit found in string\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-f', '-2']),
    "error: unexpected argument '-2' found\n" +
      "\n  tip: to pass '-2' as a value, use '-- -2'\n" +
      `\n${USAGE}\n${TRY_HELP}`,
    'a value that looks like an option is not taken as one',
  );
  assert.equal(
    usageError(['-f', '2.5']),
    `error: invalid value '2.5' for '--fix <FIX>': invalid digit found in string\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--fix=']),
    "error: invalid value '' for '--fix <FIX>': cannot parse integer from empty string\n" +
      TRY_HELP,
  );
  assert.equal(
    usageError(['-b', '99999999999999999999']),
    "error: invalid value '99999999999999999999' for '--base <RADIX>': " +
      `number too large to fit in target type\n${TRY_HELP}`,
  );
});

test('an angle unit that does not match', () => {
  assert.equal(
    usageError(['-a', 'xyz']),
    "error: invalid value 'xyz' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['-a', 'degre']),
    "error: invalid value 'degre' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n' +
      "\n  tip: a similar value exists: 'degree'\n" +
      TRY_HELP,
  );
  assert.equal(
    usageError(['-a', 'Degree']),
    "error: invalid value 'Degree' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n' +
      "\n  tip: a similar value exists: 'degree'\n" +
      TRY_HELP,
  );
});

test('a missing value', () => {
  assert.equal(
    usageError(['-f']),
    `error: a value is required for '--fix <FIX>' but none was supplied\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--fix']),
    `error: a value is required for '--fix <FIX>' but none was supplied\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-f', '-b', '2']),
    `error: a value is required for '--fix <FIX>' but none was supplied\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-b']),
    `error: a value is required for '--base <RADIX>' but none was supplied\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--angle_unit=']),
    "error: a value is required for '--angle_unit <angle_unit>' but none was supplied\n" +
      '  [possible values: degree, radian, gradian]\n' +
      TRY_HELP,
    'an empty value counts as none at all',
  );
  assert.equal(
    usageError(['-a']),
    "error: a value is required for '--angle_unit <angle_unit>' but none was supplied\n" +
      '  [possible values: degree, radian, gradian]\n' +
      TRY_HELP,
  );
});

test('an unknown argument', () => {
  assert.equal(
    usageError(['-r']),
    "error: unexpected argument '-r' found\n" +
      "\n  tip: to pass '-r' as a value, use '-- -r'\n" +
      `\n${USAGE}\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--radian']),
    "error: unexpected argument '--radian' found\n" +
      "\n  tip: to pass '--radian' as a value, use '-- --radian'\n" +
      `\n${USAGE}\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-5']),
    "error: unexpected argument '-5' found\n" +
      "\n  tip: to pass '-5' as a value, use '-- -5'\n" +
      `\n${USAGE}\n${TRY_HELP}`,
  );
});

test('a misspelled long option is suggested', () => {
  assert.equal(
    usageError(['--fixx', '2']),
    "error: unexpected argument '--fixx' found\n" +
      "\n  tip: a similar argument exists: '--fix'\n" +
      '\nUsage: eva --fix <FIX> [INPUT]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['--bse', '2']),
    "error: unexpected argument '--bse' found\n" +
      "\n  tip: a similar argument exists: '--base'\n" +
      '\nUsage: eva --base <RADIX> [INPUT]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['--angle_unitt', 'radian']),
    "error: unexpected argument '--angle_unitt' found\n" +
      "\n  tip: a similar argument exists: '--angle_unit'\n" +
      '\nUsage: eva --angle_unit <angle_unit> [INPUT]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['-f', '2', '--bse', '16']),
    "error: unexpected argument '--bse' found\n" +
      "\n  tip: a similar argument exists: '--base'\n" +
      '\nUsage: eva --fix <FIX> --base <RADIX> [INPUT]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['1+1', '--helo']),
    "error: unexpected argument '--helo' found\n" +
      "\n  tip: a similar argument exists: '--help'\n" +
      '\nUsage: eva --help <INPUT>\n' +
      TRY_HELP,
  );
});

test('an unexpected positional argument', () => {
  assert.equal(
    usageError(['1', '2']),
    `error: unexpected argument '2' found\n\n${USAGE}\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--', '1', '2']),
    `error: unexpected argument '2' found\n\n${USAGE}\n${TRY_HELP}`,
  );
});

test('an option given twice', () => {
  assert.equal(
    usageError(['-f', '5', '-f', '6']),
    `error: the argument '--fix <FIX>' cannot be used multiple times\n\n${USAGE}\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['--base=2', '-b', '8']),
    `error: the argument '--base <RADIX>' cannot be used multiple times\n\n${USAGE}\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-a', 'radian', '--angle_unit', 'degree']),
    "error: the argument '--angle_unit <angle_unit>' cannot be used multiple times\n" +
      `\n${USAGE}\n${TRY_HELP}`,
  );
});

test('a value given to a flag', () => {
  assert.equal(
    usageError(['--help=x']),
    "error: unexpected value 'x' for '--help' found; no more were expected\n" +
      '\nUsage: eva --help [INPUT]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['--version=1']),
    "error: unexpected value '1' for '--version' found; no more were expected\n" +
      '\nUsage: eva --version [INPUT]\n' +
      TRY_HELP,
  );
  assert.equal(
    usageError(['-f', '2', '--help=x']),
    "error: unexpected value 'x' for '--help' found; no more were expected\n" +
      '\nUsage: eva --help [INPUT]\n' +
      TRY_HELP,
  );
});

test('the first error is the one reported', () => {
  assert.equal(
    usageError(['-f', 'abc', '-b', 'xyz']),
    `error: invalid value 'abc' for '--fix <FIX>': invalid digit found in string\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['-b', 'xyz', '-f', 'abc']),
    `error: invalid value 'xyz' for '--base <RADIX>': invalid digit found in string\n${TRY_HELP}`,
  );
  assert.equal(
    usageError(['1', '2', '-f', '0']),
    `error: unexpected argument '2' found\n\n${USAGE}\n${TRY_HELP}`,
  );
});

test('usage errors go to stderr with status two', () => {
  const run = runEva(['-r']);
  assert.equal(run.status, 2);
  assert.equal(run.stdout, '');
  assert.equal(
    run.stderr,
    "error: unexpected argument '-r' found\n" +
      "\n  tip: to pass '-r' as a value, use '-- -r'\n" +
      `\n${USAGE}\n${TRY_HELP}`,
  );
});

test('help and version are printed on stdout with status zero', () => {
  const help = runEva(['--help']);
  assert.equal(help.status, 0);
  assert.equal(help.stderr, '');
  assert.equal(help.stdout, HELP);
  const version = runEva(['-V']);
  assert.equal(version.status, 0);
  assert.equal(version.stderr, '');
  assert.equal(version.stdout, 'eva 0.3.1\n');
});

test('the options change the output of the program', () => {
  assert.equal(runEva(['-f', '2', '1/3']).stdout, '0.33\n');
  assert.equal(runEva(['-b', '16', '255']).stdout, ' ,   ,   , FF.0\n');
  assert.equal(runEva(['-a', 'gradian', 'sin(100)']).stdout, '1.0000000000\n');
  assert.equal(runEva(['-a', 'radian', 'sin(0)']).stdout, '0.0000000000\n');
});
