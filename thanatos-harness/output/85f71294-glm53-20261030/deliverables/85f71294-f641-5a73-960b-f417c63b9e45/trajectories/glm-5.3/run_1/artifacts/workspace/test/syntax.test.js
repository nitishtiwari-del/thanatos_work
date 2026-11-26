import test from 'node:test';
import assert from 'node:assert/strict';
import { AngleUnit, CalcError, evalExpr, FunctionContext } from '../src/index.js';

const ctx = new FunctionContext();

/**
 * Evaluate an expression, returning its answer or the error it raised.
 *
 * @param {string} input
 * @param {number|null} prevAns
 * @returns {number|CalcError}
 */
function evaluate(input, prevAns = null) {
  try {
    return evalExpr(ctx, 10, input, prevAns);
  } catch (error) {
    return error;
  }
}

/**
 * The error an expression raises.
 *
 * @param {string} input
 * @param {number|null} prevAns
 * @returns {CalcError}
 */
function error(input, prevAns = null) {
  const result = evaluate(input, prevAns);
  assert.ok(result instanceof CalcError, `expected an error for ${input}`);
  return result;
}

/** @returns {CalcError} the error the `help` expression raises */
function help() {
  const result = evaluate('help');
  assert.ok(result instanceof CalcError);
  return result;
}

test('white space is trimmed with the Unicode White_Space set', () => {
  assert.equal(evaluate('\u0009\u000b1+1'), 2);
  assert.equal(evaluate('1+1\u0085'), 2);
  assert.equal(evaluate('\u00a01+1\u1680'), 2);
  assert.equal(evaluate('\u2000\u2005\u200a1+1\u2028\u2029'), 2);
  assert.equal(evaluate('\u202f1+1\u205f'), 2);
  assert.equal(evaluate('\u30001+1\u3000'), 2);
  assert.equal(evaluate('\r\n\t 1+1 \r\n\t'), 2);
});

test('every ASCII space is removed, other white space is a token', () => {
  assert.equal(evaluate('  1  +  1  '), 2);
  assert.equal(evaluate('1 2'), 12);
  assert.equal(evaluate('\t1+1'), 2);
  assert.equal(evaluate('1\t1') instanceof CalcError, true);
  assert.equal(evaluate('1\u30001') instanceof CalcError, true);
  assert.equal(evaluate('1\u00a0+1') instanceof CalcError, true);
  assert.equal(error('1\t1').details, "Unexpected token: '\t'");
  assert.equal(error('1\u30001').details, "Unexpected token: '\u3000'");
  assert.equal(error('1\u00a0+1').details, "Unexpected token: '\u00a0'");
  assert.equal(evaluate('1+1\u000c'), 2);
  assert.equal(evaluate('1\u0085'), 1);
});

test('help is the help error after trimming and space removal', () => {
  const result = help();
  assert.equal(result.kind, 'Help');
  assert.equal(result.position, null);
  assert.equal(evaluate('  h e l p ').kind, 'Help');
  assert.equal(evaluate('\thelp\t').kind, 'Help');
  assert.equal(evaluate('help+1', 0) instanceof CalcError, true);
  assert.equal(evaluate('helpx', 0) instanceof CalcError, true);
});

test('an empty expression evaluates to zero', () => {
  assert.equal(evaluate(''), 0);
  assert.equal(evaluate('   '), 0);
  assert.equal(evaluate('\t\u000b\u000c\r\n'), 0);
  assert.equal(evaluate('\u00a0\u1680\u3000'), 0);
});

test('numbers and digit runs', () => {
  assert.equal(evaluate('1.5'), 1.5);
  assert.equal(evaluate('.5'), 0.5);
  assert.equal(evaluate('5.'), 5);
  assert.equal(evaluate('1e2'), 5.4365636569);
  assert.equal(evaluate('000012'), 12);
  assert.equal(evaluate('1.2.3') instanceof CalcError, true);
  assert.equal(evaluate('.') instanceof CalcError, true);
  assert.equal(evaluate('..') instanceof CalcError, true);
  assert.equal(evaluate('1..2') instanceof CalcError, true);
});

test('implicit multiplication', () => {
  assert.equal(evaluate('2pi'), 6.2831853072);
  assert.equal(evaluate('e2'), 5.4365636569);
  assert.equal(evaluate('2(3)'), 6);
  assert.equal(evaluate('(2)(3)'), 6);
  assert.equal(evaluate('2sin(30)'), 1);
  assert.equal(evaluate('3_'), 0);
  assert.equal(evaluate('2_'), 0);
  assert.equal(evaluate('(1+1)(2+2)'), 8);
});

test('unary plus and minus', () => {
  assert.equal(evaluate('-5'), -5);
  assert.equal(evaluate('+5'), 5);
  assert.equal(evaluate('--5'), 5);
  assert.equal(evaluate('- 5'), -5);
  assert.equal(evaluate('-pi'), -3.1415926536);
  assert.equal(evaluate('-sin(30)'), -0.5);
  assert.equal(evaluate('2*-3'), -6);
  assert.equal(evaluate('2--3'), 5);
});

test('** means exponentiation', () => {
  assert.equal(evaluate('2 ** 2 ** 3'), 256);
  assert.equal(evaluate('2**3'), 8);
  assert.equal(evaluate('2 * *3'), 8);
  assert.equal(evaluate('(2)**(3)'), 8);
});

test('! is a postfix operator', () => {
  assert.equal(evaluate('5!'), 120);
  assert.equal(evaluate('5 !'), 120);
  assert.equal(evaluate('3!'), 6);
  assert.equal(evaluate('0!'), 1);
  assert.equal(evaluate('1+3!'), 7);
  assert.equal(evaluate('(2+3)!'), 120);
});

test('operator precedence and associativity', () => {
  assert.equal(evaluate('2+3*4'), 14);
  assert.equal(evaluate('(2+3)*4'), 20);
  assert.equal(evaluate('2-3-4'), -5);
  assert.equal(evaluate('2^3^2'), 512);
  assert.equal(evaluate('(2^3)^2'), 64);
  assert.equal(evaluate('8/4/2'), 1);
  assert.equal(evaluate('7%4'), 3);
  assert.equal(evaluate('2+3^2'), 11);
  assert.equal(evaluate('-2^2'), 4);
  assert.equal(evaluate('1+2*3^2'), 19);
});

test('parentheses are balanced automatically', () => {
  assert.equal(evaluate('(1+2'), 3);
  assert.equal(evaluate('sin(30'), 0.5);
  assert.equal(evaluate('(((1+2'), 3);
  assert.equal(evaluate('log(2^16,4'), 8);
});

test('mismatched parentheses', () => {
  assert.equal(error('1)').details, 'Mismatched parentheses!');
  assert.equal(error(')').details, 'Mismatched parentheses!');
  assert.equal(error('())').details, 'Mismatched parentheses!');
  assert.equal(error('log(1+(2^16, 4)').details, 'Mismatched parentheses!');
  assert.equal(error('1+(2^16, 4)').details, 'Mismatched parentheses!');
  assert.equal(error('exp 2,3)').details, 'Mismatched parentheses!');
  assert.equal(error('exp,2,3)').details, 'Mismatched parentheses!');
  assert.equal(error('1)+2)').kind, 'Syntax');
});

test('every syntax error carries its details', () => {
  assert.equal(error('1+1$').details, "Unexpected token: '$'");
  assert.equal(error('12$').details, "Unexpected token: '$'");
  assert.equal(error('~').details, "Unexpected token: '~'");
  assert.equal(error('1~').details, "Unexpected token: '~'");
  assert.equal(error('sinx1').details, "Unexpected character 'sinx1'");
  assert.equal(error('x1').details, "Unexpected character 'x1'");
  assert.equal(error('sin1').details, "Function 'sin' expected parentheses");
  assert.equal(error('sin2').details, "Function 'sin' expected parentheses");
  assert.equal(error('sin_').details, 'No previous answer!');
  assert.equal(error('sinx(1)').details, "Unknown function 'sinx'");
  assert.equal(error('foo(1)').details, "Unknown function 'foo'");
  assert.equal(error('log(2,,3)').details, 'Empty argument');
});

test('the previous answer is required', () => {
  assert.equal(error('_').details, 'No previous answer!');
  assert.equal(error('_+1').details, 'No previous answer!');
  assert.equal(error('_').kind, 'Syntax');
  assert.equal(error('3_').details, 'No previous answer!');
  assert.equal(evaluate('_'), 0);
  assert.equal(evaluate('_', 5), 5);
  assert.equal(evaluate('_+1', 1), 2);
});

test('every parser error carries its details', () => {
  assert.equal(error('1+').details, 'Too many operators, too few operands');
  assert.equal(error('sin').details, 'Too many operators, too few operands');
  assert.equal(error('1 1 1+').details, 'Too many operators, too few operands');
  assert.equal(error('(1+1,2+2)').details, 'Too many operators, too few operands');
  assert.equal(error('nroot(23,3,4)').details, 'Too many operators, too few operands');
  assert.equal(error('nroot(23)').details, 'To few arguments for function, need 2');
  assert.equal(error('nroot(23)').kind, 'Parser');
  assert.equal(error('log()').details, 'To few arguments for function, need 2');
});

test('the syntax errors are Syntax and the parser errors are Parser', () => {
  assert.equal(error('1$').kind, 'Syntax');
  assert.equal(error('1)').kind, 'Syntax');
  assert.equal(error('log(2,,3)').kind, 'Syntax');
  assert.equal(error('1+').kind, 'Parser');
  assert.equal(error('1 1 1+').kind, 'Parser');
  assert.equal(error('sin').kind, 'Parser');
  assert.equal(error('help').kind, 'Help');
});

test('errors report the message eva prints', () => {
  assert.equal(error('1)').message, 'Syntax Error: Mismatched parentheses!');
  assert.equal(error('1+').message, 'Parser Error: Too many operators, too few operands');
  assert.equal(
    error('nroot(23)').message,
    'Parser Error: To few arguments for function, need 2',
  );
  assert.equal(error('_').message, 'Syntax Error: No previous answer!');
  assert.equal(error('log(2,,3)').message, 'Syntax Error: Empty argument');
});

test('an expression with a previous answer and spaces still evaluates', () => {
  assert.equal(evaluate(' _ + 1 ', 4), 5);
  assert.equal(evaluate('\t_\t', 2), 2);
  assert.equal(evaluate('_ * _', 3), 9);
});
