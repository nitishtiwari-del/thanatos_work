/* The unit tests of eva's src/lib.rs, with their inputs and expected values,
 * run against the evaluator the same way they were: the answer is rounded to
 * ten decimal places before it is compared.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { FunctionContext, evalExpr, formatFixed } from '../src/index.js';

const ctx = new FunctionContext();

/// The answer of a line, or the error it ran into, as a value to compare.
function evalLine(input, prevAns) {
  try {
    const answer = evalExpr(ctx, 10, input, prevAns);
    return { ok: Number(formatFixed(answer, 10)) };
  } catch (error) {
    return { err: [error.kind, error.details ?? error.mathError] };
  }
}

function check(input, expected, prevAns) {
  assert.deepEqual(evalLine(input, prevAns ?? null), expected);
}

test('basic_ops', () => {
  check('6*2 + 3 + 12 -3', { ok: 24 }, 0);
});

test('trignometric_fns', () => {
  check('sin(30) + tan(45', { ok: 1.5 }, 0);
});

test('brackets', () => {
  check('(((1 + 2 + 3) ^ 2 ) - 4)', { ok: 32 }, 0);
});

test('exponentiation', () => {
  check('2 ** 2 ** 3', { ok: 256 }, null);
});

test('floating_ops', () => {
  check('1.2816 + 1 + 1.2816/1.2', { ok: 3.3496 }, 0);
});

test('inverse_trignometric_fns', () => {
  check('deg(asin(1) + acos(1))', { ok: 90 }, 0);
});

test('sigmoid_fns', () => {
  check('1 / (1 + e^-7)', { ok: 0.9990889488 }, 0);
});

test('prev_ans', () => {
  check('_ + 9', { ok: 18 }, 9);
});

test('eval_with_zero_prev', () => {
  check('9 + _ ', { ok: 9 }, 0);
});

test('eval_const_multiplication', () => {
  check('e2', { ok: 5.4365636569 }, null);
});

test('eval_round', () => {
  check('round(0.5)+round(2.4)', { ok: 3 }, null);
});

test('eval_exp2', () => {
  check('exp2(8)', { ok: 256 }, null);
});

test('eval_exp', () => {
  check('exp(3)', { ok: 20.0855369232 }, null);
});

test('eval_e_times_n', () => {
  check('e0', { ok: 0 }, null);
});

test('eval_factorial_large', () => {
  check('21!', { ok: 51090942171709440000 }, null);
});

test('eval_nroot', () => {
  check('nroot(27, 3)', { ok: 3 }, null);
});

test('eval_log_n_base', () => {
  check('log(2^16,4)', { ok: 8 }, null);
});

test('eval_log_n_brackets', () => {
  check('log(1+(2^16),4)', { ok: 8.0000110068 }, null);
});

test('eval_mismatched_parens_in_multiarg_fn', () => {
  check('log(1+(2^16, 4)', { err: ['Syntax', 'Mismatched parentheses!'] }, null);
});

test('eval_comma_without_multiarg_fn', () => {
  check('1+(2^16, 4)', { err: ['Syntax', 'Mismatched parentheses!'] }, null);
});

test('eval_unexpected_comma', () => {
  check('(1+1,2+2)', { err: ['Parser', 'Too many operators, too few operands'] }, null);
});

test('eval_nroot_expr_on_both_sides', () => {
  check('nroot(2+2,4+e^2)', { ok: 1.1294396449 }, null);
});

test('eval_comma_left_paren_mixup', () => {
  check('exp 2,3)', { err: ['Syntax', 'Mismatched parentheses!'] }, null);
  check('exp,2,3)', { err: ['Syntax', 'Mismatched parentheses!'] }, null);
});

test('eval_log2', () => {
  check('log2(1024)', { ok: 10 }, null);
});

test('eval_log10', () => {
  check('log10(1000)', { ok: 3 }, null);
});

test('eval_empty_argument', () => {
  check('log(2,,3)', { err: ['Syntax', 'Empty argument'] }, null);
});

test('eval_mismatched_args', () => {
  check('nroot(23,3,4)', { err: ['Parser', 'Too many operators, too few operands'] }, null);
  check('nroot(23)', { err: ['Parser', 'To few arguments for function, need 2'] }, null);
});

test('eval_negative_factorial', () => {
  check('-1!', { err: ['Math', 'OutOfBounds'] }, null);
});

test('doc_example', () => {
  assert.equal(evalExpr(new FunctionContext(), 10, '1 + 1', null), 2);
});
