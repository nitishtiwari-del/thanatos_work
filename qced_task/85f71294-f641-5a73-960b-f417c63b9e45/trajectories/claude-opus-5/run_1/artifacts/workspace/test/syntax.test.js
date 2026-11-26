/* Trimming, tokens, implicit multiplication, precedence, parentheses and the
 * kind and details of every syntax and parser error. */

import assert from 'node:assert/strict';
import test from 'node:test';

import { evaluate, failure } from './helpers.js';

const WHITE_SPACE = [
  '\u0009', '\u000a', '\u000b', '\u000c', '\u000d', '\u0020', '\u0085', '\u00a0',
  '\u1680', '\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006',
  '\u2007', '\u2008', '\u2009', '\u200a', '\u2028', '\u2029', '\u202f', '\u205f',
  '\u3000',
];

function syntaxError(input, prevAns = null) {
  const error = failure(input, prevAns);
  assert.equal(error.kind, 'Syntax', `${JSON.stringify(input)} should be a syntax error`);
  return error;
}

function parserError(input, prevAns = null) {
  const error = failure(input, prevAns);
  assert.equal(error.kind, 'Parser', `${JSON.stringify(input)} should be a parser error`);
  return error;
}

test('every white space character is trimmed off both ends', () => {
  for (const space of WHITE_SPACE) {
    assert.equal(evaluate(`${space}${space}1+1${space}`, 0), 2, `trimming ${escape(space)}`);
  }
});

test('only ASCII spaces are removed inside the expression', () => {
  assert.equal(evaluate('1 + 1', 0), 2);
  assert.equal(evaluate('1 2', 0), 12);
  assert.equal(evaluate('s i n ( 3 0 )', 0), 0.5);
  for (const space of WHITE_SPACE.filter((letter) => letter !== ' ')) {
    const error = syntaxError(`1${space}2`, 0);
    assert.equal(error.details, `Unexpected token: '${space}'`);
  }
});

test('help is the help error, after trimming and space removal', () => {
  for (const input of ['help', ' help ', '\thelp\n', 'h e l p']) {
    const error = failure(input, 0);
    assert.equal(error.kind, 'Help', `${JSON.stringify(input)} should be the help error`);
    assert.equal(error.details, null);
  }
  assert.equal(syntaxError('help2', 0).details, "Unexpected character 'help2'");
  assert.equal(
    parserError('HELP', 0).details,
    'Too many operators, too few operands',
    'help is case sensitive',
  );
});

test('an empty expression is zero', () => {
  assert.equal(evaluate('', 0), 0);
  assert.equal(evaluate('   ', 0), 0);
  assert.equal(evaluate('\t\n', 0), 0);
});

test('numbers and digit runs', () => {
  assert.equal(evaluate('42', 0), 42);
  assert.equal(evaluate('.5', 0), 0.5);
  assert.equal(evaluate('1.', 0), 1);
  assert.equal(evaluate('0.25', 0), 0.25);
  for (const input of ['1.2.3', '.', '1..2', '..']) {
    assert.equal(parserError(input, 0).details, 'Too many operators, too few operands');
  }
});

test('constants and their implicit multiplication', () => {
  assert.equal(evaluate('pi', 0), 3.1415926536);
  assert.equal(evaluate('e', 0), 2.7182818285);
  assert.equal(evaluate('2pi', 0), 6.2831853072);
  assert.equal(evaluate('e2', 0), 5.4365636569);
  assert.equal(evaluate('e0', 0), 0);
  assert.equal(evaluate('1e3', 0), 8.1548454854);
});

test('implicit multiplication of parentheses, functions and the previous answer', () => {
  assert.equal(evaluate('2(3)', 0), 6);
  assert.equal(evaluate('(2)(3)', 0), 6);
  assert.equal(evaluate('2sin(30)', 0), 1);
  assert.equal(evaluate('3_', 2), 6);
  assert.equal(evaluate('12sin(45(2))', 0), 12);
});

test('unary plus and minus', () => {
  assert.equal(evaluate('-3', 0), -3);
  assert.equal(evaluate('+3', 0), 3);
  assert.equal(evaluate('2*-3', 0), -6);
  assert.equal(evaluate('2--3', 0), 5);
  assert.equal(evaluate('--3', 0), 3);
  assert.equal(evaluate('2^-3', 0), 0.125);
  assert.equal(evaluate('-2^2', 0), 4, 'the unary minus binds tighter than any operator');
  assert.equal(evaluate('-pi', 0), -3.1415926536);
});

test('the double star is exponentiation', () => {
  assert.equal(evaluate('2**3', 0), 8);
  assert.equal(evaluate('2 ** 2 ** 3', 0), 256);
  assert.equal(evaluate('2** 3', 0), 8);
  assert.equal(evaluate('4**0.5', 0), 2);
});

test('the factorial is a postfix operator', () => {
  assert.equal(evaluate('5!', 0), 120);
  assert.equal(evaluate('0!', 0), 1);
  assert.equal(evaluate('3!+1', 0), 7);
  assert.equal(evaluate('2*3!', 0), 12);
  assert.equal(evaluate('2^3!', 0), 64);
});

test('operator precedence and associativity', () => {
  assert.equal(evaluate('1+2*3', 0), 7);
  assert.equal(evaluate('2*3+1', 0), 7);
  assert.equal(evaluate('1-2-3', 0), -4);
  assert.equal(evaluate('8/4/2', 0), 1);
  assert.equal(evaluate('2*3^2', 0), 18);
  assert.equal(evaluate('2^3^2', 0), 512);
  assert.equal(evaluate('10%4', 0), 2);
  assert.equal(evaluate('10%4*2', 0), 4);
  assert.equal(evaluate('1+2*3^2', 0), 19);
});

test('parentheses are balanced and mismatches reported', () => {
  assert.equal(evaluate('(1+2', 0), 3);
  assert.equal(evaluate('sin(30) + tan(45', 0), 1.5);
  assert.equal(evaluate('ceil(sqrt(3^2 + 5^2', 0), 6);
  for (const input of ['1)+2)', '(1+2))', ')(', '1,2', ')']) {
    assert.equal(syntaxError(input, 0).details, 'Mismatched parentheses!');
  }
});

test('the details of every syntax error', () => {
  assert.equal(syntaxError('12$', 0).details, "Unexpected token: '$'");
  assert.equal(syntaxError('1+#', 0).details, "Unexpected token: '#'");
  assert.equal(syntaxError('foo(1)', 0).details, "Unknown function 'foo'");
  assert.equal(syntaxError('e(2)', 0).details, "Unknown function 'e'");
  assert.equal(syntaxError('sin2', 0).details, "Function 'sin' expected parentheses");
  assert.equal(syntaxError('log10100', 0).details, "Function 'log10' expected parentheses");
  assert.equal(syntaxError('sin_', 1).details, "Function 'sin' expected parentheses");
  assert.equal(syntaxError('x1', 0).details, "Unexpected character 'x1'");
  assert.equal(syntaxError('x_', 1).details, "Unexpected character 'x'");
  assert.equal(syntaxError('_', null).details, 'No previous answer!');
  assert.equal(syntaxError('log(2,,3)', 0).details, 'Empty argument');
  assert.equal(syntaxError('log(1+(2^16, 4)', 0).details, 'Mismatched parentheses!');
});

test('the details of every parser error', () => {
  assert.equal(parserError('2+', 0).details, 'Too many operators, too few operands');
  assert.equal(parserError('*2', 0).details, 'Too many operators, too few operands');
  assert.equal(parserError('abc', 0).details, 'Too many operators, too few operands');
  assert.equal(parserError('(1+1,2+2)', 0).details, 'Too many operators, too few operands');
  assert.equal(parserError('nroot(23,3,4)', 0).details, 'Too many operators, too few operands');
  assert.equal(parserError('nroot(23)', 0).details, 'To few arguments for function, need 2');
  assert.equal(parserError('log(2)', 0).details, 'To few arguments for function, need 2');
  assert.equal(parserError('sin()', 0).details, 'To few arguments for function, need 1');
});

test('error messages carry the kind as a prefix', () => {
  assert.equal(String(syntaxError('12$', 0)), "Syntax Error: Unexpected token: '$'");
  assert.equal(
    String(parserError('2+', 0)),
    'Parser Error: Too many operators, too few operands',
  );
});

test('prefixes of function names are accepted while reading', () => {
  assert.equal(evaluate('log2(1024)', 0), 10);
  assert.equal(evaluate('log10(1000)', 0), 3);
  assert.equal(evaluate('exp2(8)', 0), 256);
  assert.equal(evaluate('sinh(0)', 0), 0);
});
