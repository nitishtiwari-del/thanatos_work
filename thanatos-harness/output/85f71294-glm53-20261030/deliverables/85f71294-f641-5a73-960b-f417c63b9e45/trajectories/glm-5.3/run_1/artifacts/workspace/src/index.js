/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError, helpText, MathError } from './error.js';
import {
  AngleUnit,
  apply,
  CONSTANTS,
  FUNCTIONS,
  FunctionContext,
  lex,
  OPERATORS,
  operate,
  Operator,
  Function,
  Relation,
  Token,
  TokenKind,
} from './lex.js';
import { evalPostfix, toPostfix } from './parse.js';
import { displayF64, formatFixed } from './num.js';

export { CalcError, MathError };
export { AngleUnit, CONSTANTS, FUNCTIONS, FunctionContext, OPERATORS, operate };
export { Operator, Function, Relation, Token, TokenKind, apply };
export { displayF64, formatFixed };

/** Characters Rust's `str::trim` removes, the Unicode White_Space set. */
const WHITE_SPACE = new Set([
  '\u0009',
  '\u000a',
  '\u000b',
  '\u000c',
  '\u000d',
  '\u0020',
  '\u0085',
  '\u00a0',
  '\u1680',
  '\u2000',
  '\u2001',
  '\u2002',
  '\u2003',
  '\u2004',
  '\u2005',
  '\u2006',
  '\u2007',
  '\u2008',
  '\u2009',
  '\u200a',
  '\u2028',
  '\u2029',
  '\u202f',
  '\u205f',
  '\u3000',
]);

/** The `help` expression, evaluated once the tables are known. */
const HELP = new CalcError(
  'Help',
  helpText({
    constants: [...CONSTANTS.keys()],
    functions: [...FUNCTIONS.keys()],
    operators: [...OPERATORS.keys()],
  }),
);

/**
 * Trim the expression and drop its ASCII spaces, keeping the place of every
 * character in the string the caller handed over.
 *
 * @param {string} input
 * @returns {{items: {ch: string, pos: number}[], endPos: number}}
 */
function prepare(input) {
  const chars = Array.from(input);
  let start = 0;
  let end = chars.length;
  while (start < end && WHITE_SPACE.has(chars[start])) {
    start += 1;
  }
  while (end > start && WHITE_SPACE.has(chars[end - 1])) {
    end -= 1;
  }
  const items = [];
  for (let i = start; i < end; i++) {
    if (chars[i] !== ' ') {
      items.push({ ch: chars[i], pos: i + 1 });
    }
  }
  return { items, endPos: chars.length + 1 };
}

/**
 * Append the parentheses missing at the end of the expression, and reject the
 * expressions that close more than they open.
 *
 * @param {{ch: string, pos: number}[]} items
 * @param {number} endPos
 * @returns {{ch: string, pos: number}[]}
 */
function autobalance(items, endPos) {
  let left = 0;
  let right = 0;
  for (const item of items) {
    if (item.ch === '(') {
      left += 1;
    } else if (item.ch === ')') {
      right += 1;
      if (right > left) {
        throw CalcError.syntax('Mismatched parentheses!', item.pos);
      }
    }
  }
  const balanced = [...items];
  for (let i = 0; i < left - right; i++) {
    balanced.push({ ch: ')', pos: endPos });
  }
  return balanced;
}

/**
 * Evaluate a math expression, the main entry function of eva.
 *
 * @param {FunctionContext} ctx
 * @param {number} fix number of decimal places the result is rounded to
 * @param {string} input
 * @param {number|null} prevAns previous answer, or null when there is none
 * @returns {number}
 */
export function evalExpr(ctx, fix, input, prevAns = null) {
  const { items, endPos } = prepare(input);
  const text = items.map((item) => item.ch).join('');
  if (text === 'help') {
    throw HELP;
  }
  if (items.length === 0) {
    return 0;
  }
  const balanced = autobalance(items, endPos);
  const tokens = lex(balanced, prevAns);
  const postfixed = toPostfix(tokens);
  const evaled = evalPostfix(ctx, postfixed, endPos);
  return Number(formatFixed(evaled, fix));
}
