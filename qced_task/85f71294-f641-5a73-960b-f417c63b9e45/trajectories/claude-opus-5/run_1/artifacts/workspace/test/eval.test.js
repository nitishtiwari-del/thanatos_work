/* The unit tests of the original crate, under their Rust names. */

import assert from 'node:assert/strict';
import test from 'node:test';

import { FunctionContext, MathError, evalExpr } from '../src/index.js';
import { HELP, VERSION, parseArguments } from '../src/cli.js';
import { evaluate, failure } from './helpers.js';

test('basic_ops', () => {
  assert.equal(evaluate('6*2 + 3 + 12 -3', 0), 24);
});

test('trignometric_fns', () => {
  assert.equal(evaluate('sin(30) + tan(45', 0), 1.5);
});

test('brackets', () => {
  assert.equal(evaluate('(((1 + 2 + 3) ^ 2 ) - 4)', 0), 32);
});

test('exponentiation', () => {
  // 2^(2^3), not (2^2)^3
  assert.equal(evaluate('2 ** 2 ** 3', null), 256);
});

test('floating_ops', () => {
  assert.equal(evaluate('1.2816 + 1 + 1.2816/1.2', 0), 3.3496);
});

test('inverse_trignometric_fns', () => {
  assert.equal(evaluate('deg(asin(1) + acos(1))', 0), 90);
});

test('sigmoid_fns', () => {
  assert.equal(evaluate('1 / (1 + e^-7)', 0), 0.9990889488);
});

test('prev_ans', () => {
  assert.equal(evaluate('_ + 9', 9), 18);
});

test('eval_with_zero_prev', () => {
  assert.equal(evaluate('9 + _ ', 0), 9);
});

test('eval_const_multiplication', () => {
  assert.equal(evaluate('e2', null), 5.4365636569);
});

test('eval_round', () => {
  assert.equal(evaluate('round(0.5)+round(2.4)', null), 3);
});

test('eval_exp2', () => {
  assert.equal(evaluate('exp2(8)', null), 256);
});

test('eval_exp', () => {
  assert.equal(evaluate('exp(3)', null), 20.0855369232);
});

test('eval_e_times_n', () => {
  assert.equal(evaluate('e0', null), 0);
});

test('eval_factorial_large', () => {
  assert.equal(evaluate('21!', null), 51_090_942_171_709_440_000);
});

test('eval_nroot', () => {
  assert.equal(evaluate('nroot(27, 3)', null), 3);
});

test('eval_log_n_base', () => {
  assert.equal(evaluate('log(2^16,4)', null), 8);
});

test('eval_log_n_brackets', () => {
  assert.equal(evaluate('log(1+(2^16),4)', null), 8.0000110068);
});

test('eval_mismatched_parens_in_multiarg_fn', () => {
  const error = failure('log(1+(2^16, 4)', null);
  assert.equal(error.kind, 'Syntax');
  assert.equal(error.details, 'Mismatched parentheses!');
});

test('eval_comma_without_multiarg_fn', () => {
  const error = failure('1+(2^16, 4)', null);
  assert.equal(error.kind, 'Syntax');
  assert.equal(error.details, 'Mismatched parentheses!');
});

test('eval_unexpected_comma', () => {
  const error = failure('(1+1,2+2)', null);
  assert.equal(error.kind, 'Parser');
  assert.equal(error.details, 'Too many operators, too few operands');
});

test('eval_nroot_expr_on_both_sides', () => {
  assert.equal(evaluate('nroot(2+2,4+e^2)', null), 1.1294396449);
});

test('eval_comma_left_paren_mixup', () => {
  const first = failure('exp 2,3)', null);
  assert.equal(first.kind, 'Syntax');
  assert.equal(first.details, 'Mismatched parentheses!');
  const second = failure('exp,2,3)', null);
  assert.equal(second.kind, 'Syntax');
  assert.equal(second.details, 'Mismatched parentheses!');
});

test('eval_log2', () => {
  assert.equal(evaluate('log2(1024)', null), 10);
});

test('eval_log10', () => {
  assert.equal(evaluate('log10(1000)', null), 3);
});

test('eval_empty_argument', () => {
  const error = failure('log(2,,3)', null);
  assert.equal(error.kind, 'Syntax');
  assert.equal(error.details, 'Empty argument');
});

test('eval_mismatched_args', () => {
  const first = failure('nroot(23,3,4)', null);
  assert.equal(first.kind, 'Parser');
  assert.equal(first.details, 'Too many operators, too few operands');
  const second = failure('nroot(23)', null);
  assert.equal(second.kind, 'Parser');
  assert.equal(second.details, 'To few arguments for function, need 2');
});

test('eval_negative_factorial', () => {
  const error = failure('-1!', null);
  assert.equal(error.kind, 'Math');
  assert.equal(error.mathError, MathError.OutOfBounds);
});

test('verify_app', () => {
  const configuration = parseArguments([]);
  assert.deepEqual(configuration, {
    angleUnit: 'Degree',
    fix: 10,
    base: 10,
    input: '',
  });
  assert.equal(VERSION, '0.3.1');
  assert.equal(
    HELP,
    [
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
      '  -a, --angle_unit <angle_unit>  Angle unit [default: degree] ' +
        '[possible values: degree, radian, gradian]',
      '  -h, --help                     Print help',
      '  -V, --version                  Print version',
      '',
    ].join('\n'),
  );
});

test('doc_example', () => {
  const ctx = new FunctionContext();
  assert.equal(evalExpr(ctx, 10, '1 + 1', null), 2);
});
