/* Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 */

import { CalcError } from './error.js';
import { apply, operate } from './lex.js';

/** Shunting yard: turn the infix token list into postfix order. */
export function toPostfix(tokens) {
  const postfixed = [];
  const opStack = [];
  for (let index = 0; index < tokens.length; index++) {
    const token = tokens[index];
    switch (token.kind) {
      case 'Num':
        postfixed.push(token);
        break;
      case 'Function':
        opStack.push(token);
        break;
      case 'Operator': {
        while (opStack.length > 0) {
          const top = opStack[opStack.length - 1];
          if (top.kind === 'LParen' || top.kind === 'Comma') {
            break;
          }
          if (top.kind === 'Operator') {
            const topPrecedence = top.precedence;
            const currentPrecedence = token.precedence;
            if (
              topPrecedence > currentPrecedence ||
              (topPrecedence === currentPrecedence && top.isLeftAssociative)
            ) {
              postfixed.push(opStack.pop());
            } else {
              break;
            }
          } else {
            postfixed.push(opStack.pop());
          }
        }
        opStack.push(token);
        break;
      }
      case 'LParen':
        opStack.push(token);
        break;
      case 'RParen':
      case 'Comma': {
        let pushUntilParen = false;
        while (opStack.length > 0) {
          const popped = opStack.pop();
          const below = opStack[opStack.length - 1];
          if (
            ((below === undefined || below.kind === 'Function') && popped.kind === 'Comma') ||
            popped.kind === 'LParen'
          ) {
            pushUntilParen = true;
            break;
          }
          postfixed.push(popped);
        }
        if (!pushUntilParen) {
          throw CalcError.syntax('Mismatched parentheses!', token.position);
        }
        if (token.kind === 'Comma') {
          const next = tokens[index + 1];
          if (next !== undefined && next.kind === 'Comma') {
            throw CalcError.syntax('Empty argument', token.position);
          }
          opStack.push(token);
        }
        break;
      }
      default:
        throw new Error(`unexpected token kind ${token.kind}`);
    }
  }
  while (opStack.length > 0) {
    postfixed.push(opStack.pop());
  }
  return postfixed;
}

/** Evaluate a postfix token list. */
export function evalPostfix(ctx, postfixed, endPosition) {
  const numStack = [];
  for (const token of postfixed) {
    switch (token.kind) {
      case 'Num':
        numStack.push(token.value);
        break;
      case 'Operator': {
        if (numStack.length < 2) {
          throw CalcError.parser('Too many operators, too few operands', token.position);
        }
        const right = numStack.pop();
        const left = numStack.pop();
        numStack.push(operate(token, left, right));
        break;
      }
      case 'Function': {
        const { arity } = token;
        if (numStack.length < arity) {
          throw CalcError.parser(`To few arguments for function, need ${arity}`, token.position);
        }
        const args = numStack.splice(numStack.length - arity, arity);
        numStack.push(apply(token, ctx, args));
        break;
      }
      default:
        throw new Error(`unexpected token kind ${token.kind}`);
    }
  }
  if (numStack.length !== 1) {
    throw CalcError.parser('Too many operators, too few operands', endPosition);
  }
  return numStack[0];
}
