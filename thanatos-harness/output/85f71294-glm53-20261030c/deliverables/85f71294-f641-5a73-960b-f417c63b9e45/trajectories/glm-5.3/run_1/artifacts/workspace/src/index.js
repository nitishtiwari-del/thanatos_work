/* eva - an easy to use calculator REPL similar to bc(1)
 * Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError, MathError } from './error.js';
import { displayF64, formatFixed } from './number.js';
import { lexer } from './lex.js';
import { evalPostfix, toPostfix } from './parse.js';

export { CalcError, MathError };
export { displayF64, formatFixed };
export {
  AngleUnit,
  FunctionContext,
  Function,
  FunctionToken,
  Operator,
  OperatorToken,
  Token,
  Relation,
  Comma,
  LParen,
  Num,
  RParen,
  apply,
  operate,
  CONSTANTS,
  FUNCTIONS,
  OPERATORS,
} from './lex.js';

/// The characters Rust's `str::trim` removes.
const WHITESPACE = /[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;

/// Trim like Rust's `str::trim`, then remove every ASCII space, keeping the
/// place each surviving character had in the original input.
function trimAndStrip(input) {
  const chars = [...input];
  let start = 0;
  let end = chars.length;
  while (start < end && WHITESPACE.test(chars[start])) {
    start++;
  }
  while (end > start && WHITESPACE.test(chars[end - 1])) {
    end--;
  }
  const kept = [];
  const positions = [];
  for (let index = start; index < end; index++) {
    if (chars[index] === ' ') {
      continue;
    }
    kept.push(chars[index]);
    positions.push(index + 1);
  }
  return { text: kept.join(''), positions };
}

/// Append the closing parentheses the input is missing, and complain about the
/// ones it has too many of.
function autobalance(text, positions, endPosition) {
  const chars = [...text];
  let leftParens = 0;
  let rightParens = 0;
  for (let index = 0; index < chars.length; index++) {
    if (chars[index] === '(') {
      leftParens++;
    } else if (chars[index] === ')') {
      rightParens++;
      if (rightParens > leftParens) {
        throw new CalcError('Syntax', 'Mismatched parentheses!', null, positions[index]);
      }
    }
  }
  const balanced = chars;
  for (let i = 0; i < leftParens - rightParens; i++) {
    balanced.push(')');
    positions.push(endPosition);
  }
  return { text: balanced.join(''), positions };
}

/// Evaluate math expression. Main entry function for eva.
export function evalExpr(ctx, fix, input, prevAns) {
  const { text, positions } = trimAndStrip(input);
  if (text === 'help') {
    throw new CalcError('Help');
  }
  if (text === '') {
    return 0;
  }
  // One place past the last character of the input as given.
  const endPosition = [...input].length + 1;
  const balanced = autobalance(text, positions, endPosition);
  const lexed = lexer(balanced.text, balanced.positions, prevAns);
  const postfixed = toPostfix(lexed);
  const evaled = evalPostfix(ctx, postfixed, endPosition);
  return Number(formatFixed(evaled, fix));
}
