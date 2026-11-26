/* Copyright (C) 2019 Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 * */

import { CalcError } from './error.js';

function parserError(details, position) {
  return new CalcError('Parser', details, null, position);
}

/// Convert the tokens to postfix (reverse polish) notation.
export function toPostfix(tokens) {
  const postfixed = [];
  const opStack = [];
  for (let index = 0; index < tokens.length; index++) {
    const token = tokens[index];
    if (token.kind === 'num') {
      postfixed.push(token);
    } else if (token.kind === 'function') {
      opStack.push(token);
    } else if (token.kind === 'operator') {
      while (opStack.length > 0) {
        const top = opStack[opStack.length - 1];
        if (top.kind === 'lparen' || top.kind === 'comma') {
          break;
        }
        if (top.kind === 'function') {
          postfixed.push(opStack.pop());
          continue;
        }
        if (
          top.precedence > token.precedence ||
          (top.precedence === token.precedence && top.isLeftAssociative)
        ) {
          postfixed.push(opStack.pop());
        } else {
          break;
        }
      }
      opStack.push(token);
    } else if (token.kind === 'lparen') {
      opStack.push(token);
    } else {
      // A closing parenthesis or a comma ends the current argument.
      let pushUntilParen = false;
      while (opStack.length > 0) {
        const popped = opStack.pop();
        if (
          ((opStack.length === 0 || opStack[opStack.length - 1].kind === 'function') &&
            popped.kind === 'comma') ||
          popped.kind === 'lparen'
        ) {
          pushUntilParen = true;
          break;
        }
        postfixed.push(popped);
      }
      if (!pushUntilParen) {
        throw new CalcError('Syntax', 'Mismatched parentheses!', null, token.position);
      }
      if (token.kind === 'comma') {
        if (tokens[index + 1]?.kind === 'comma') {
          throw new CalcError('Syntax', 'Empty argument', null, token.position);
        }
        opStack.push(token);
      }
    }
  }
  while (opStack.length > 0) {
    postfixed.push(opStack.pop());
  }
  return postfixed;
}

/// Evaluate the postfix token stream.
export function evalPostfix(ctx, postfixed, endPosition) {
  const numStack = [];
  for (const token of postfixed) {
    if (token.kind === 'num') {
      numStack.push(token.value);
    } else if (token.kind === 'operator') {
      const n2 = numStack.pop();
      if (n2 !== undefined) {
        const n1 = numStack.pop();
        if (n1 !== undefined) {
          numStack.push(token.operate(n1, n2));
        } else {
          throw parserError('Too many operators, too few operands', token.position);
        }
      } else {
        throw parserError('Too many operators, too few operands', token.position);
      }
    } else {
      const arity = token.arity;
      const args = [];
      for (let i = 0; i < arity; i++) {
        const arg = numStack.pop();
        if (arg !== undefined) {
          args.unshift(arg);
        } else {
          throw parserError(`To few arguments for function, need ${arity}`, token.position);
        }
      }
      numStack.push(token.apply(ctx, args));
    }
  }
  if (numStack.length === 1) {
    return numStack.pop();
  }
  throw parserError('Too many operators, too few operands', endPosition);
}
