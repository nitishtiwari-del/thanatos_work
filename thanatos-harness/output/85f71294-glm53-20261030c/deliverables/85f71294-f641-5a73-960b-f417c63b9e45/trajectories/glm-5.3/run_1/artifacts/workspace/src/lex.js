/* Copyright (C) 2019 Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 * */

import { CalcError, MathError } from './error.js';
import { rustFract, rustRound, parseF64 } from './number.js';

export const AngleUnit = Object.freeze({
  Degree: 'Degree',
  Radian: 'Radian',
  Gradian: 'Gradian',
});

/// The unit angles are given in, and the functions that use it.
export class FunctionContext {
  constructor(angleUnit = AngleUnit.Degree) {
    this.angleUnit = angleUnit;
  }
}

export class Operator {
  constructor(token, operation, precedence, isLeftAssociative) {
    this.kind = 'operator';
    this.token = token;
    this.operation = operation;
    this.precedence = precedence;
    this.isLeftAssociative = isLeftAssociative;
  }

  operate(x, y) {
    if (this.token === '/' && y === 0) {
      throw new CalcError('Math', null, MathError.DivideByZero);
    }
    if (this.token === '!' && (x < 0 || rustFract(x) !== 0)) {
      throw new CalcError('Math', null, MathError.OutOfBounds);
    }
    if (this.token === '!' && x === 0) {
      // Must return 1 manually as 0..=n where n is 0.0 doesn't work AFAIK.
      return 1;
    }
    const result = this.operation(x, y);
    if (!Number.isFinite(result)) {
      throw new CalcError('Math', null, MathError.TooLarge);
    }
    return result;
  }
}

export const Relation = {
  N1(fn) {
    return { kind: 'N1', fn };
  },
  N2(fn) {
    return { kind: 'N2', fn };
  },
};

export class Function {
  constructor(token, relation) {
    this.kind = 'function';
    this.token = token;
    this.relation = relation;
  }

  get arity() {
    return this.relation.kind === 'N1' ? 1 : 2;
  }

  apply(ctx, args) {
    const result =
      this.relation.kind === 'N1'
        ? this.relation.fn(ctx, args[0])
        : this.relation.fn(ctx, args[0], args[1]);
    if (!Number.isFinite(result)) {
      throw new CalcError('Math', null, MathError.OutOfBounds);
    }
    return result;
  }
}

/// A lexical token: an operator, a number, a function, a parenthesis or a
/// comma. Each one also knows where in the input it came from.
export class Token {
  constructor(kind, position) {
    this.kind = kind;
    this.position = position;
  }
}

export class OperatorToken extends Operator {
  constructor(token, operation, precedence, isLeftAssociative, position) {
    super(token, operation, precedence, isLeftAssociative);
    this.position = position;
  }
}

export class Num extends Token {
  constructor(value, position) {
    super('num', position);
    this.value = value;
  }
}

export class FunctionToken extends Function {
  constructor(token, relation, position) {
    super(token, relation);
    this.position = position;
  }
}

export class LParen extends Token {
  constructor(position) {
    super('lparen', position);
  }
}

export class RParen extends Token {
  constructor(position) {
    super('rparen', position);
  }
}

export class Comma extends Token {
  constructor(position) {
    super('comma', position);
  }
}

const num = (value, position) => new Num(value, position);
const operator = (letter, position) => {
  const op = OPERATORS.get(letter);
  return new OperatorToken(op.token, op.operation, op.precedence, op.isLeftAssociative, position);
};
const leftParen = (position) => new LParen(position);
const rightParen = (position) => new RParen(position);
const comma = (position) => new Comma(position);
const constant = (name, position) => new Num(CONSTANTS.get(name).value, position);
const func = (name, position) => {
  const fn = FUNCTIONS.get(name);
  return new FunctionToken(fn.token, fn.relation, position);
};

export const CONSTANTS = new Map([
  ['e', num(Math.E)],
  ['pi', num(Math.PI)],
]);

/// Rust's `f64::powf`, which follows the C library's `pow` and so returns 1 for
/// `1 ** NaN` and `(-1) ** inf`.
function pow(x, y) {
  if (x === 1) {
    return 1;
  }
  if (x === -1 && (y === Infinity || y === -Infinity)) {
    return 1;
  }
  return Math.pow(x, y);
}

function factorial(n) {
  const limit = rustRound(n);
  if (limit >= 171) {
    return Infinity;
  }
  let answer = 1;
  for (let u = 1; u <= limit; u++) {
    answer *= u;
  }
  if (answer === 0) {
    return Infinity;
  }
  return answer;
}

/// Convert to radian if the angle unit asks for it.
function rad(ctx, x) {
  if (ctx.angleUnit === AngleUnit.Radian) {
    return x;
  }
  if (ctx.angleUnit === AngleUnit.Gradian) {
    return x * (Math.PI / 200);
  }
  return x * (Math.PI / 180);
}

function addFn(map, token, relation) {
  map.set(token, new FunctionToken(token, relation));
}

export const FUNCTIONS = new Map();
addFn(FUNCTIONS, 'sin', Relation.N1((ctx, x) => Math.sin(rad(ctx, x))));
addFn(FUNCTIONS, 'cos', Relation.N1((ctx, x) => Math.cos(rad(ctx, x))));
addFn(FUNCTIONS, 'tan', Relation.N1((ctx, x) => Math.tan(rad(ctx, x))));
addFn(FUNCTIONS, 'csc', Relation.N1((ctx, x) => 1 / Math.sin(rad(ctx, x))));
addFn(FUNCTIONS, 'sec', Relation.N1((ctx, x) => 1 / Math.cos(rad(ctx, x))));
addFn(FUNCTIONS, 'cot', Relation.N1((ctx, x) => 1 / Math.tan(rad(ctx, x))));
addFn(FUNCTIONS, 'sinh', Relation.N1((_ctx, x) => Math.sinh(x)));
addFn(FUNCTIONS, 'cosh', Relation.N1((_ctx, x) => Math.cosh(x)));
addFn(FUNCTIONS, 'tanh', Relation.N1((_ctx, x) => Math.tanh(x)));
addFn(FUNCTIONS, 'ln', Relation.N1((_ctx, x) => Math.log(x)));
addFn(FUNCTIONS, 'log2', Relation.N1((_ctx, x) => Math.log2(x)));
addFn(FUNCTIONS, 'log10', Relation.N1((_ctx, x) => Math.log10(x)));
addFn(FUNCTIONS, 'sqrt', Relation.N1((_ctx, x) => Math.sqrt(x)));
addFn(FUNCTIONS, 'ceil', Relation.N1((_ctx, x) => Math.ceil(x)));
addFn(FUNCTIONS, 'floor', Relation.N1((_ctx, x) => Math.floor(x)));
addFn(FUNCTIONS, 'rad', Relation.N1((_ctx, x) => x * (Math.PI / 180)));
addFn(FUNCTIONS, 'deg', Relation.N1((_ctx, x) => x * (180 / Math.PI)));
addFn(FUNCTIONS, 'abs', Relation.N1((_ctx, x) => Math.abs(x)));
addFn(FUNCTIONS, 'asin', Relation.N1((_ctx, x) => Math.asin(x)));
addFn(FUNCTIONS, 'acos', Relation.N1((_ctx, x) => Math.acos(x)));
addFn(FUNCTIONS, 'atan', Relation.N1((_ctx, x) => Math.atan(x)));
addFn(FUNCTIONS, 'acsc', Relation.N1((_ctx, x) => Math.asin(1 / x)));
addFn(FUNCTIONS, 'asec', Relation.N1((_ctx, x) => Math.acos(1 / x)));
addFn(FUNCTIONS, 'acot', Relation.N1((_ctx, x) => Math.atan(1 / x)));
addFn(FUNCTIONS, 'exp', Relation.N1((_ctx, x) => Math.exp(x)));
addFn(FUNCTIONS, 'exp2', Relation.N1((_ctx, x) => pow(2, x)));
addFn(FUNCTIONS, 'round', Relation.N1((_ctx, x) => rustRound(x)));
addFn(FUNCTIONS, 'log', Relation.N2((_ctx, x, y) => Math.log(x) / Math.log(y)));
addFn(FUNCTIONS, 'nroot', Relation.N2((_ctx, x, y) => pow(x, 1 / y)));

function addOp(map, token, operation, precedence, isLeftAssociative) {
  map.set(token, new OperatorToken(token, operation, precedence, isLeftAssociative));
}

export const OPERATORS = new Map();
addOp(OPERATORS, '+', (x, y) => x + y, 2, true);
addOp(OPERATORS, '-', (x, y) => x - y, 2, true);
addOp(OPERATORS, '*', (x, y) => x * y, 3, true);
addOp(OPERATORS, '/', (x, y) => x / y, 3, true);
addOp(OPERATORS, '%', (x, y) => x % y, 3, true);
addOp(OPERATORS, '^', (x, y) => pow(x, y), 4, false);
addOp(OPERATORS, '!', (x, _y) => factorial(x), 4, true);

export function operate(op, x, y) {
  return (typeof op === 'string' ? OPERATORS.get(op) : op).operate(x, y);
}

export function apply(fn, ctx, args) {
  return (typeof fn === 'string' ? FUNCTIONS.get(fn) : fn).apply(ctx, args);
}

function syntaxError(details, position) {
  return new CalcError('Syntax', details, null, position);
}

/// Turn an expression into tokens. `positions[i]` is the 1-based place of
/// `input[i]` in the string the caller was given, used for error positions.
export function lexer(input, positions, prevAns) {
  const state = { numVec: '', charVec: '' };
  const result = [];
  let lastCharIsOp = true;

  const chars = [...input];
  for (let index = 0; index < chars.length; index++) {
    const pos = positions[index];
    let letter = chars[index];
    if ((letter >= '0' && letter <= '9') || letter === '.') {
      if (state.charVec !== '') {
        if (FUNCTIONS.has(state.charVec)) {
          state.charVec += letter;
          if (!FUNCTIONS.has(state.charVec) && !startsWithFunction(state.charVec)) {
            throw syntaxError(
              `Function '${state.charVec.slice(0, -1)}' expected parentheses`,
              pos,
            );
          }
        } else if (CONSTANTS.has(state.charVec)) {
          result.push(constant(state.charVec, pos));
          result.push(operator('*', pos));
          state.charVec = '';
          state.numVec += letter;
          lastCharIsOp = false;
        } else {
          state.charVec += letter;
          if (!FUNCTIONS.has(state.charVec)) {
            throw syntaxError(`Unexpected character '${state.charVec}'`, pos);
          }
        }
      } else {
        state.numVec += letter;
        lastCharIsOp = false;
      }
    } else if (letter === '_') {
      if (prevAns === null || prevAns === undefined) {
        throw syntaxError('No previous answer!', pos);
      }
      if (state.charVec !== '') {
        if (FUNCTIONS.has(state.charVec)) {
          throw syntaxError(`Function '${state.charVec}' expected parentheses`, pos);
        }
        throw syntaxError(`Unexpected character '${state.charVec}'`, pos);
      }
      const parsed = parseF64(state.numVec);
      if (parsed !== null) {
        result.push(num(parsed, pos));
        result.push(operator('*', pos));
        state.numVec = '';
      }
      lastCharIsOp = false;
      result.push(num(prevAns, pos));
    } else if ((letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z')) {
      const parsed = parseF64(state.numVec);
      if (parsed !== null) {
        result.push(num(parsed, pos));
        result.push(operator('*', pos));
        state.numVec = '';
      }
      state.charVec += letter;
      lastCharIsOp = false;
    } else if (letter === '+' || letter === '-') {
      const parsed = parseF64(state.numVec);
      if (!lastCharIsOp) {
        if (parsed !== null) {
          result.push(num(parsed, pos));
          state.numVec = '';
          lastCharIsOp = true;
        } else if (CONSTANTS.has(state.charVec)) {
          result.push(constant(state.charVec, pos));
          state.charVec = '';
          lastCharIsOp = true;
        }
        result.push(operator(letter, pos));
      } else {
        result.push(leftParen(pos));
        result.push(num(Number(`${letter}1`), pos));
        result.push(rightParen(pos));
        result.push(new OperatorToken('*', (x, y) => x * y, 10, true, pos));
      }
    } else if ('/*%^!'.includes(letter)) {
      drainStack(state, result, pos);
      if (letter === '*' && chars[index + 1] === '*') {
        // Accept `**` operator as meaning `^` (exponentation).
        index++;
        letter = '^';
      }
      result.push(operator(letter, pos));
      lastCharIsOp = true;
      if (letter === '!') {
        result.push(num(1, pos));
        lastCharIsOp = false;
      }
    } else if (letter === '(') {
      if (state.charVec !== '') {
        if (FUNCTIONS.has(state.charVec)) {
          result.push(func(state.charVec, pos));
        } else {
          throw syntaxError(`Unknown function '${state.charVec}'`, pos);
        }
        state.charVec = '';
      } else {
        const parsed = parseF64(state.numVec);
        if (parsed !== null) {
          result.push(num(parsed, pos));
          result.push(operator('*', pos));
          state.numVec = '';
        }
      }
      if (result[result.length - 1] instanceof RParen) {
        result.push(operator('*', pos));
      }
      result.push(leftParen(pos));
      lastCharIsOp = true;
    } else if (letter === ',') {
      drainStack(state, result, pos);
      result.push(comma(pos));
    } else if (letter === ')') {
      drainStack(state, result, pos);
      result.push(rightParen(pos));
      lastCharIsOp = false;
    } else {
      throw syntaxError(`Unexpected token: '${letter}'`, pos);
    }
  }
  drainStack(state, result, positions[positions.length - 1]);
  return result;
}

function startsWithFunction(text) {
  for (const name of FUNCTIONS.keys()) {
    if (name.startsWith(text)) {
      return true;
    }
  }
  return false;
}

/// Push the number that has been read, or the constant its name has spelled.
function drainStack(state, result, pos) {
  const parsed = parseF64(state.numVec);
  if (parsed !== null) {
    result.push(num(parsed, pos));
    state.numVec = '';
  } else if (CONSTANTS.has(state.charVec)) {
    result.push(constant(state.charVec, pos));
    state.charVec = '';
  }
}
