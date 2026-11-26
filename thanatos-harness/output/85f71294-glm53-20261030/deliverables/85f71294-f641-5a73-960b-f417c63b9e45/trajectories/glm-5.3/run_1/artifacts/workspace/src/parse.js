/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError } from './error.js';
import { apply, operate, TokenKind } from './lex.js';

/**
 * Turn the token stream into postfix notation.
 *
 * @param {import('./lex.js').Token[]} tokens
 * @returns {import('./lex.js').Token[]}
 */
export function toPostfix(tokens) {
  const postfixed = [];
  const opStack = [];
  for (let i = 0; i < tokens.length; i++) {
    const token = tokens[i];
    if (token.kind === TokenKind.Num) {
      postfixed.push(token);
      continue;
    }
    if (token.kind === TokenKind.Function) {
      opStack.push(token);
      continue;
    }
    if (token.kind === TokenKind.Operator) {
      const currentOp = token.value;
      while (opStack.length > 0) {
        const top = opStack.at(-1);
        if (top.kind === TokenKind.LParen || top.kind === TokenKind.Comma) {
          break;
        }
        if (top.kind === TokenKind.Operator) {
          const topPrecedence = top.value.precedence;
          const currentPrecedence = currentOp.precedence;
          if (
            topPrecedence > currentPrecedence ||
            (topPrecedence === currentPrecedence && top.value.isLeftAssociative)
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
      continue;
    }
    if (token.kind === TokenKind.LParen) {
      opStack.push(token);
      continue;
    }
    let pushUntilParen = false;
    while (opStack.length > 0) {
      const popped = opStack.pop();
      const top = opStack.at(-1);
      const separator =
        popped.kind === TokenKind.Comma &&
        (top === undefined || top.kind === TokenKind.Function);
      if (separator || popped.kind === TokenKind.LParen) {
        pushUntilParen = true;
        break;
      }
      postfixed.push(popped);
    }
    if (!pushUntilParen) {
      throw CalcError.syntax('Mismatched parentheses!', token.pos);
    }
    if (token.kind === TokenKind.Comma) {
      if (tokens[i + 1]?.kind === TokenKind.Comma) {
        throw CalcError.syntax('Empty argument', token.pos);
      }
      opStack.push(token);
    }
  }
  while (opStack.length > 0) {
    postfixed.push(opStack.pop());
  }
  return postfixed;
}

/**
 * Evaluate the postfix token stream.
 *
 * @param {import('./lex.js').FunctionContext} ctx
 * @param {import('./lex.js').Token[]} postfixed
 * @param {number} endPos place one past the last character of the expression
 * @returns {number}
 */
export function evalPostfix(ctx, postfixed, endPos) {
  const numStack = [];
  const args = [];
  for (const token of postfixed) {
    if (token.kind === TokenKind.Num) {
      numStack.push(token.value);
      continue;
    }
    if (token.kind === TokenKind.Operator) {
      const right = numStack.pop();
      if (right === undefined) {
        throw tooFewOperands(token.pos);
      }
      const left = numStack.pop();
      if (left === undefined) {
        throw tooFewOperands(token.pos);
      }
      numStack.push(operate(token.value, left, right));
      continue;
    }
    if (token.kind === TokenKind.Function) {
      const fn = token.value;
      args.length = 0;
      for (let i = 0; i < fn.arity; i++) {
        const arg = numStack.pop();
        if (arg === undefined) {
          throw CalcError.parser(
            `To few arguments for function, need ${fn.arity}`,
            token.pos,
          );
        }
        args.unshift(arg);
      }
      numStack.push(apply(fn, ctx, args));
      continue;
    }
    throw strayToken(token);
  }
  if (numStack.length === 1) {
    return numStack.pop();
  }
  throw tooFewOperands(endPos);
}

/** A separator that survived into the postfix stream, which cannot happen. */
function strayToken(token) {
  return CalcError.parser('Too many operators, too few operands', token.pos);
}

function tooFewOperands(pos) {
  return CalcError.parser('Too many operators, too few operands', pos);
}
