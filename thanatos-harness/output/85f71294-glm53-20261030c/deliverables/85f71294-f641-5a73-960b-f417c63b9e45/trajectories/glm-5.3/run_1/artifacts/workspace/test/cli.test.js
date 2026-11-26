/* The command line of eva, as clap 4.5.39 parses it for the command eva's
 * src/main.rs builds: the argument parser's defaults and help text, and the
 * errors, usage lines and suggestions it prints.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import {
  HELP,
  VERSION,
  parseArguments,
  UsageError,
  EarlyExit,
} from '../src/cli.js';
import { AngleUnit } from '../src/index.js';

const HELP_TEXT = [
  'Calculator REPL similar to bc(1)',
  '',
  'Usage: eva [OPTIONS] [INPUT]',
  '',
  'Arguments:',
  '  [INPUT]  Optional expression string to run eva in command mode',
  '',
  'Options:',
  '  -f, --fix <FIX>                Number of decimal places in output (1 - 64) [default: 10]',
  '  -b, --base <RADIX>             Radix of calculation output (1 - 36) [default: 10]',
  '  -a, --angle_unit <angle_unit>  Angle unit [default: degree] [possible values: degree, radian, gradian]',
  '  -h, --help                     Print help',
  '  -V, --version                  Print version',
  '',
].join('\n');

test('verify_app', () => {
  assert.deepEqual(parseArguments([]), {
    angleUnit: AngleUnit.Degree,
    fix: 10,
    base: 10,
    input: '',
  });
  assert.equal(HELP, HELP_TEXT);
  assert.equal(VERSION, '0.3.1');
});

/// The usage error a list of arguments is refused with.
function usageError(argv) {
  try {
    parseArguments(argv);
  } catch (error) {
    assert.ok(error instanceof UsageError);
    assert.equal(error.exitCode, 2);
    return error.message;
  }
  assert.fail(`expected ${JSON.stringify(argv)} to be refused`);
}

function assertEarlyExit(argv, output) {
  try {
    parseArguments(argv);
  } catch (error) {
    assert.ok(error instanceof EarlyExit);
    assert.equal(error.exitCode, 0);
    assert.equal(error.output, output);
    return;
  }
  assert.fail(`expected ${JSON.stringify(argv)} to print help or the version`);
}

test('help and version', () => {
  assertEarlyExit(['-h'], HELP_TEXT);
  assertEarlyExit(['--help'], HELP_TEXT);
  assertEarlyExit(['-V'], 'eva 0.3.1\n');
  assertEarlyExit(['--version'], 'eva 0.3.1\n');
  // A flag takes no value, so the rest of the cluster is ignored.
  assertEarlyExit(['-h5'], HELP_TEXT);
  assertEarlyExit(['-V5'], 'eva 0.3.1\n');
});

test('options and the positional input', () => {
  assert.deepEqual(parseArguments(['1+1']), {
    angleUnit: AngleUnit.Degree,
    fix: 10,
    base: 10,
    input: '1+1',
  });
  assert.deepEqual(parseArguments(['-f', '5', '-b', '2', '-a', 'radian', '1']), {
    angleUnit: AngleUnit.Radian,
    fix: 5,
    base: 2,
    input: '1',
  });
  // An attached value, with or without an equals sign.
  assert.deepEqual(parseArguments(['-f5']).fix, 5);
  assert.deepEqual(parseArguments(['-f=5']).fix, 5);
  assert.deepEqual(parseArguments(['--fix=5']).fix, 5);
  assert.deepEqual(parseArguments(['--fix', '5']).fix, 5);
  assert.deepEqual(parseArguments(['-aradian']).angleUnit, AngleUnit.Radian);
  assert.deepEqual(parseArguments(['--angle_unit=gradian']).angleUnit, AngleUnit.Gradian);
  // Everything after `--` is a value.
  assert.deepEqual(parseArguments(['--', '--fix']).input, '--fix');
  assert.deepEqual(parseArguments(['--', '-']).input, '-');
  // A single dash is a value.
  assert.deepEqual(parseArguments(['-']).input, '-');
});

test('invalid values for options', () => {
  assert.equal(
    usageError(['-f', 'abc']),
    "error: invalid value 'abc' for '--fix <FIX>': invalid digit found in string\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--fix=']),
    "error: invalid value '' for '--fix <FIX>': cannot parse integer from empty string\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-f', '18446744073709551616']),
    "error: invalid value '18446744073709551616' for '--fix <FIX>': number too large to fit in " +
      "target type\n\nFor more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-f', '0']),
    "error: invalid value '0' for '--fix <FIX>': 0 is not in 1..=64\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-f', '65']),
    "error: invalid value '65' for '--fix <FIX>': 65 is not in 1..=64\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-b', '37']),
    "error: invalid value '37' for '--base <RADIX>': 37 is not in 1..=36\n\n" +
      "For more information, try '--help'.\n",
  );
  // A leading plus is what Rust's integer parser accepts.
  assert.deepEqual(parseArguments(['-f', '+5']).fix, 5);
  // `-5` looks like a flag, so the option before it is left without a value.
  assert.equal(
    usageError(['-f', '-5']),
    "error: a value is required for '--fix <FIX>' but none was supplied\n\n" +
      "For more information, try '--help'.\n",
  );
});

test('invalid angle units', () => {
  assert.equal(
    usageError(['-a', 'degreee']),
    "error: invalid value 'degreee' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n\n' +
      "  tip: a similar value exists: 'degree'\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-a', 'radians']),
    "error: invalid value 'radians' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n\n' +
      "  tip: a similar value exists: 'radian'\n\n" +
      "For more information, try '--help'.\n",
  );
  // An angle unit has to match exactly, but clap still suggests a similar one.
  assert.equal(
    usageError(['-a', 'Degree']),
    "error: invalid value 'Degree' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n\n' +
      "  tip: a similar value exists: 'degree'\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-a', 'xyz']),
    "error: invalid value 'xyz' for '--angle_unit <angle_unit>'\n" +
      '  [possible values: degree, radian, gradian]\n\n' +
      "For more information, try '--help'.\n",
  );
});

test('missing values', () => {
  assert.equal(
    usageError(['--fix']),
    "error: a value is required for '--fix <FIX>' but none was supplied\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-f']),
    "error: a value is required for '--fix <FIX>' but none was supplied\n\n" +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-a']),
    "error: a value is required for '--angle_unit <angle_unit>' but none was supplied\n" +
      '  [possible values: degree, radian, gradian]\n\n' +
      "For more information, try '--help'.\n",
  );
  // An option eats the argument that follows it, whatever it looks like.
  assert.equal(
    usageError(['-f', '-h']),
    "error: a value is required for '--fix <FIX>' but none was supplied\n\n" +
      "For more information, try '--help'.\n",
  );
});

test('unknown arguments', () => {
  assert.equal(
    usageError(['-r']),
    "error: unexpected argument '-r' found\n\n" +
      "  tip: to pass '-r' as a value, use '-- -r'\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--radian']),
    "error: unexpected argument '--radian' found\n\n" +
      "  tip: to pass '--radian' as a value, use '-- --radian'\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--fx', '5']),
    "error: unexpected argument '--fx' found\n\n" +
      "  tip: a similar argument exists: '--fix'\n\n" +
      'Usage: eva --fix <FIX> [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--bas']),
    "error: unexpected argument '--bas' found\n\n" +
      "  tip: a similar argument exists: '--base'\n\n" +
      'Usage: eva --base <RADIX> [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
});

test('too many positional arguments', () => {
  assert.equal(
    usageError(['1', '2']),
    "error: unexpected argument '2' found\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--', '1', '2']),
    "error: unexpected argument '2' found\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
});

test('options used more than once', () => {
  assert.equal(
    usageError(['-f', '5', '-f', '6']),
    "error: the argument '--fix <FIX>' cannot be used multiple times\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--base', '2', '--base', '3']),
    "error: the argument '--base <RADIX>' cannot be used multiple times\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['-a', 'degree', '--angle_unit', 'radian']),
    "error: the argument '--angle_unit <angle_unit>' cannot be used multiple times\n\n" +
      'Usage: eva [OPTIONS] [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
});

test('values given to flags', () => {
  assert.equal(
    usageError(['--help=x']),
    "error: unexpected value 'x' for '--help' found; no more were expected\n\n" +
      'Usage: eva --help [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  assert.equal(
    usageError(['--version=1']),
    "error: unexpected value '1' for '--version' found; no more were expected\n\n" +
      'Usage: eva --version [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
  // The options already given appear in the usage line.
  assert.equal(
    usageError(['-f', '5', '--help=x']),
    "error: unexpected value 'x' for '--help' found; no more were expected\n\n" +
      'Usage: eva --fix <FIX> --help [INPUT]\n\n' +
      "For more information, try '--help'.\n",
  );
});

test('the order errors are reported in', () => {
  // The first wrong argument is the one reported.
  assert.match(usageError(['-b', '40', '-f', '0']), /invalid value '40' for '--base <RADIX>'/);
  assert.match(usageError(['-f', '0', '-b', '40']), /invalid value '0' for '--fix <FIX>'/);
  // An option with a value takes the next argument, even a wrong one.
  assert.match(usageError(['-f', 'abc', '1']), /invalid value 'abc' for '--fix <FIX>'/);
  // Help is not shown when the option before it has no value.
  assert.match(usageError(['-f', '-h']), /a value is required for '--fix <FIX>'/);
});
