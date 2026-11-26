/**
 * # Eva
 *
 * Evaluate expression.
 *
 * ## Examples
 *
 * ```js
 * import { evalExpr, FunctionContext } from 'eva';
 *
 * const ctx = new FunctionContext();
 * evalExpr(ctx, 10, '1 + 1', null); // => 2
 * ```
 *
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError, MathError } from './error.js';
import { helpText, lexer } from './lex.js';
import { evalPostfix, toPostfix } from './parse.js';
import { formatFixed } from './number.js';
import { isWhiteSpace } from './unicode.js';

export { CalcError, MathError };
export { formatFixed, displayF64 } from './number.js';
export {
  AngleUnit,
  CONSTANTS,
  FUNCTIONS,
  OPERATORS,
  Function,
  FunctionContext,
  Num,
  Operator,
  Relation,
  Token,
  apply,
  helpText,
  operate,
} from './lex.js';

/**
 * Trim the input, drop every ASCII space and remember where each remaining
 * character came from. Positions are 1 based and count code points of the
 * untrimmed input.
 */
function prepare(input) {
  const letters = Array.from(input);
  let start = 0;
  let end = letters.length;
  while (start < end && isWhiteSpace(letters[start])) {
    start += 1;
  }
  while (end > start && isWhiteSpace(letters[end - 1])) {
    end -= 1;
  }
  const chars = [];
  for (let index = start; index < end; index++) {
    if (letters[index] !== ' ') {
      chars.push({ letter: letters[index], position: index + 1 });
    }
  }
  return { chars, endPosition: letters.length + 1 };
}

/** Append the closing parentheses the user left out, as the original does. */
function autobalanceParens(chars, endPosition) {
  let leftParens = 0;
  let rightParens = 0;
  let firstUnmatched = null;
  for (const { letter, position } of chars) {
    if (letter === '(') {
      leftParens += 1;
    } else if (letter === ')') {
      rightParens += 1;
      if (rightParens > leftParens && firstUnmatched === null) {
        firstUnmatched = position;
      }
    }
  }
  if (rightParens > leftParens) {
    throw CalcError.syntax('Mismatched parentheses!', firstUnmatched);
  }
  const balanced = [...chars];
  for (let count = leftParens - rightParens; count > 0; count--) {
    balanced.push({ letter: ')', position: endPosition });
  }
  return balanced;
}

/** Evaluate math expression. Main entry function for eva. */
export function evalExpr(ctx, fix, input, prevAns) {
  const previous = prevAns === undefined ? null : prevAns;
  const { chars, endPosition } = prepare(input);
  if (chars.map(({ letter }) => letter).join('') === 'help') {
    throw CalcError.help(helpText());
  }
  if (chars.length === 0) {
    return 0;
  }
  const balanced = autobalanceParens(chars, endPosition);
  const lexed = lexer(balanced, previous, endPosition);
  const postfixed = toPostfix(lexed);
  const evaled = evalPostfix(ctx, postfixed, endPosition);
  return Number(formatFixed(evaled, fix));
}
