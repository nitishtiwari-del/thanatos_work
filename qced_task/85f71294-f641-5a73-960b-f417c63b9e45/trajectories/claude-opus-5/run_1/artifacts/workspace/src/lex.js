/* Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 */

import { CalcError, MathError } from './error.js';
import { parseNumber, roundHalfAwayFromZero } from './number.js';

/** Angle unit used by the trigonometric functions. */
export const AngleUnit = Object.freeze({
  Degree: 'Degree',
  Radian: 'Radian',
  Gradian: 'Gradian',
});

/** Evaluation context shared by all functions. */
export class FunctionContext {
  constructor(angleUnit = AngleUnit.Degree) {
    this.angleUnit = angleUnit;
  }
}

/** A lexed token. `position` is the 1 based place in the input it was read at. */
export class Token {
  constructor(kind, position = null) {
    this.kind = kind;
    this.position = position;
  }

  at(position) {
    return new Token(this.kind, position);
  }
}

/** A number literal, a constant or a value inserted by the lexer. */
export class Num extends Token {
  constructor(value, position = null) {
    super('Num', position);
    this.value = value;
  }

  at(position) {
    return new Num(this.value, position);
  }
}

/** Apply a binary operator, mapping overflow and friends onto math errors. */
export function operate(op, x, y) {
  if (op.token === '/' && y === 0) {
    throw CalcError.math(MathError.DivideByZero);
  }
  if (op.token === '!' && (x < 0 || x % 1 !== 0)) {
    throw CalcError.math(MathError.OutOfBounds);
  }
  if (op.token === '!' && x === 0) {
    return 1;
  }
  const result = op.operation(x, y);
  if (!Number.isFinite(result)) {
    throw CalcError.math(MathError.TooLarge);
  }
  return result;
}

/** An operator token. */
export class Operator extends Token {
  constructor(token, operation, precedence, isLeftAssociative, position = null) {
    super('Operator', position);
    this.token = token;
    this.operation = operation;
    this.precedence = precedence;
    this.isLeftAssociative = isLeftAssociative;
  }

  at(position) {
    return new Operator(
      this.token,
      this.operation,
      this.precedence,
      this.isLeftAssociative,
      position,
    );
  }

  operate(x, y) {
    return operate(this, x, y);
  }
}

/** The relation implementing a function, either unary or binary. */
export const Relation = Object.freeze({
  N1: (fn) => ({ kind: 'N1', fn }),
  N2: (fn) => ({ kind: 'N2', fn }),
});

/** Apply a function to its arguments; non finite results are out of bounds. */
export function apply(func, ctx, args) {
  const result =
    func.relation.kind === 'N1'
      ? func.relation.fn(ctx, args[0])
      : func.relation.fn(ctx, args[0], args[1]);
  if (!Number.isFinite(result)) {
    throw CalcError.math(MathError.OutOfBounds);
  }
  return result;
}

/** A function token. */
export class Function extends Token {
  constructor(token, relation, position = null) {
    super('Function', position);
    this.token = token;
    this.relation = relation;
  }

  get arity() {
    return this.relation.kind === 'N1' ? 1 : 2;
  }

  at(position) {
    return new Function(this.token, this.relation, position);
  }

  apply(ctx, args) {
    return apply(this, ctx, args);
  }
}

const RADIANS_PER_DEGREE = Math.PI / 180;
const RADIANS_PER_GRADIAN = Math.PI / 200;

/** Convert an angle given in the configured unit to radians. */
function rad(ctx, x) {
  switch (ctx.angleUnit) {
    case AngleUnit.Radian:
      return x;
    case AngleUnit.Gradian:
      return x * RADIANS_PER_GRADIAN;
    default:
      return x * RADIANS_PER_DEGREE;
  }
}

/**
 * IEEE 754 `pow`, which Rust's `f64::powf` follows: a base of magnitude one
 * raised to an infinite or not a number exponent is one, where `Math.pow`
 * reports not a number.
 */
function pow(x, y) {
  if (x === 1 || (Math.abs(x) === 1 && !Number.isFinite(y) && !Number.isNaN(y))) {
    return 1;
  }
  return Math.pow(x, y);
}

function factorial(n) {
  const upper = Math.max(roundHalfAwayFromZero(n), 0);
  if (upper >= 171) {
    return Infinity;
  }
  let answer = 1;
  for (let i = 1; i <= upper; i++) {
    answer *= i;
  }
  return answer;
}

export const CONSTANTS = new Map([
  ['e', new Num(Math.E)],
  ['pi', new Num(Math.PI)],
]);

const { N1, N2 } = Relation;

export const FUNCTIONS = new Map(
  [
    ['sin', N1((ctx, x) => Math.sin(rad(ctx, x)))],
    ['cos', N1((ctx, x) => Math.cos(rad(ctx, x)))],
    ['tan', N1((ctx, x) => Math.tan(rad(ctx, x)))],
    ['csc', N1((ctx, x) => 1 / Math.sin(rad(ctx, x)))],
    ['sec', N1((ctx, x) => 1 / Math.cos(rad(ctx, x)))],
    ['cot', N1((ctx, x) => 1 / Math.tan(rad(ctx, x)))],
    ['sinh', N1((_ctx, x) => Math.sinh(x))],
    ['cosh', N1((_ctx, x) => Math.cosh(x))],
    ['tanh', N1((_ctx, x) => Math.tanh(x))],
    ['ln', N1((_ctx, x) => Math.log(x))],
    ['log2', N1((_ctx, x) => Math.log2(x))],
    ['log10', N1((_ctx, x) => Math.log10(x))],
    ['sqrt', N1((_ctx, x) => Math.sqrt(x))],
    ['ceil', N1((_ctx, x) => Math.ceil(x))],
    ['floor', N1((_ctx, x) => Math.floor(x))],
    ['rad', N1((_ctx, x) => x * RADIANS_PER_DEGREE)],
    ['deg', N1((_ctx, x) => x * (180 / Math.PI))],
    ['abs', N1((_ctx, x) => Math.abs(x))],
    ['asin', N1((_ctx, x) => Math.asin(x))],
    ['acos', N1((_ctx, x) => Math.acos(x))],
    ['atan', N1((_ctx, x) => Math.atan(x))],
    ['acsc', N1((_ctx, x) => Math.asin(1 / x))],
    ['asec', N1((_ctx, x) => Math.acos(1 / x))],
    ['acot', N1((_ctx, x) => Math.atan(1 / x))],
    ['exp', N1((_ctx, x) => Math.exp(x))],
    ['exp2', N1((_ctx, x) => Math.pow(2, x))],
    ['round', N1((_ctx, x) => roundHalfAwayFromZero(x))],
    ['log', N2((_ctx, x, y) => Math.log(x) / Math.log(y))],
    ['nroot', N2((_ctx, x, y) => pow(x, 1 / y))],
  ].map(([name, relation]) => [name, new Function(name, relation)]),
);

export const OPERATORS = new Map(
  [
    ['+', [(x, y) => x + y, 2, true]],
    ['-', [(x, y) => x - y, 2, true]],
    ['*', [(x, y) => x * y, 3, true]],
    ['/', [(x, y) => x / y, 3, true]],
    ['%', [(x, y) => x % y, 3, true]],
    ['^', [(x, y) => pow(x, y), 4, false]],
    ['!', [(x) => factorial(x), 4, true]],
  ].map(([token, [operation, precedence, isLeftAssociative]]) => [
    token,
    new Operator(token, operation, precedence, isLeftAssociative),
  ]),
);

/** The text of the `help` pseudo expression. */
export function helpText() {
  const ops = [...OPERATORS.keys()].sort();
  return (
    `Constants\n${blocks([...CONSTANTS.keys()].sort())}` +
    `\nFunctions\n${blocks([...FUNCTIONS.keys()].sort())}` +
    `\nOperators\n${ops.join(' ')}\n`
  );
}

const ITEMS_PER_LINE = 9;

/** Lay names out in chunks of 8 columns, `ITEMS_PER_LINE` to a line. */
function blocks(names) {
  let text = '';
  for (let i = 0; i < names.length; i += ITEMS_PER_LINE) {
    text += names
      .slice(i, i + ITEMS_PER_LINE)
      .map((name) => name.padStart(8))
      .join('');
    text += '\n';
  }
  return text;
}

function isDigitOrDot(letter) {
  return (letter >= '0' && letter <= '9') || letter === '.';
}

function isAsciiLetter(letter) {
  return (letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z');
}

/** Flush a pending number or constant name into the token list. */
function drainStack(state, result, position) {
  const value = parseNumber(state.numVec);
  if (value !== null) {
    result.push(new Num(value, position));
    state.numVec = '';
  } else if (CONSTANTS.has(state.charVec)) {
    result.push(CONSTANTS.get(state.charVec).at(position));
    state.charVec = '';
  }
}

/**
 * Turn the balanced input into a token list.
 *
 * `chars` holds one `{ letter, position }` entry per character of the
 * expression, `prevAns` the previous answer or `null` and `endPosition` the
 * place just past the input.
 */
export function lexer(chars, prevAns, endPosition) {
  const state = { numVec: '', charVec: '' };
  const result = [];
  let lastCharIsOp = true;

  for (let index = 0; index < chars.length; index++) {
    let { letter } = chars[index];
    const { position } = chars[index];
    if (isDigitOrDot(letter)) {
      if (state.charVec !== '') {
        if (FUNCTIONS.has(state.charVec)) {
          state.charVec += letter;
          if (
            !FUNCTIONS.has(state.charVec) &&
            ![...FUNCTIONS.keys()].some((key) => key.startsWith(state.charVec))
          ) {
            throw CalcError.syntax(
              `Function '${state.charVec.slice(0, -1)}' expected parentheses`,
              position,
            );
          }
        } else if (CONSTANTS.has(state.charVec)) {
          result.push(CONSTANTS.get(state.charVec).at(position));
          result.push(OPERATORS.get('*').at(position));
          state.charVec = '';
          state.numVec += letter;
          lastCharIsOp = false;
        } else {
          state.charVec += letter;
          if (!FUNCTIONS.has(state.charVec)) {
            throw CalcError.syntax(`Unexpected character '${state.charVec}'`, position);
          }
        }
      } else {
        state.numVec += letter;
        lastCharIsOp = false;
      }
    } else if (letter === '_') {
      if (prevAns === null) {
        throw CalcError.syntax('No previous answer!', position);
      }
      if (state.charVec !== '') {
        if (FUNCTIONS.has(state.charVec)) {
          throw CalcError.syntax(
            `Function '${state.charVec}' expected parentheses`,
            position,
          );
        }
        throw CalcError.syntax(`Unexpected character '${state.charVec}'`, position);
      }
      const value = parseNumber(state.numVec);
      if (value !== null) {
        result.push(new Num(value, position));
        result.push(OPERATORS.get('*').at(position));
        state.numVec = '';
      }
      lastCharIsOp = false;
      result.push(new Num(prevAns, position));
    } else if (isAsciiLetter(letter)) {
      const value = parseNumber(state.numVec);
      if (value !== null) {
        result.push(new Num(value, position));
        result.push(OPERATORS.get('*').at(position));
        state.numVec = '';
      }
      state.charVec += letter;
      lastCharIsOp = false;
    } else if (letter === '+' || letter === '-') {
      const opToken = OPERATORS.get(letter).at(position);
      if (!lastCharIsOp) {
        const value = parseNumber(state.numVec);
        if (value !== null) {
          result.push(new Num(value, position));
          state.numVec = '';
          lastCharIsOp = true;
        } else if (CONSTANTS.has(state.charVec)) {
          result.push(CONSTANTS.get(state.charVec).at(position));
          state.charVec = '';
          lastCharIsOp = true;
        }
        result.push(opToken);
      } else {
        result.push(new Token('LParen', position));
        result.push(new Num(Number(`${letter}1`), position));
        result.push(new Token('RParen', position));
        result.push(new Operator('*', (x, y) => x * y, 10, true, position));
      }
    } else if (letter === '/' || letter === '*' || letter === '%' || letter === '^' || letter === '!') {
      drainStack(state, result, position);
      if (letter === '*' && index + 1 < chars.length && chars[index + 1].letter === '*') {
        // Accept `**` operator as meaning `^` (exponentation).
        index += 1;
        letter = '^';
      }
      result.push(OPERATORS.get(letter).at(position));
      lastCharIsOp = true;
      if (letter === '!') {
        result.push(new Num(1, position));
        lastCharIsOp = false;
      }
    } else if (letter === '(') {
      if (state.charVec !== '') {
        if (FUNCTIONS.has(state.charVec)) {
          result.push(FUNCTIONS.get(state.charVec).at(position));
        } else {
          throw CalcError.syntax(`Unknown function '${state.charVec}'`, position);
        }
        state.charVec = '';
      } else {
        const value = parseNumber(state.numVec);
        if (value !== null) {
          result.push(new Num(value, position));
          result.push(OPERATORS.get('*').at(position));
          state.numVec = '';
        }
      }
      if (result.length > 0 && result[result.length - 1].kind === 'RParen') {
        result.push(OPERATORS.get('*').at(position));
      }
      result.push(new Token('LParen', position));
      lastCharIsOp = true;
    } else if (letter === ',') {
      drainStack(state, result, position);
      result.push(new Token('Comma', position));
    } else if (letter === ')') {
      drainStack(state, result, position);
      result.push(new Token('RParen', position));
      lastCharIsOp = false;
    } else {
      throw CalcError.syntax(`Unexpected token: '${letter}'`, position);
    }
  }
  drainStack(state, result, endPosition);
  return result;
}
