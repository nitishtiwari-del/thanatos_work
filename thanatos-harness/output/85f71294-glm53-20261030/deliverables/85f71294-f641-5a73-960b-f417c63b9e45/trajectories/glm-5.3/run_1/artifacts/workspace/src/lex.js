/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError, MathError } from './error.js';
import { parseF64 } from './num.js';

/** Angle units trigonometric functions take their argument in. */
export const AngleUnit = {
  Degree: 'Degree',
  Radian: 'Radian',
  Gradian: 'Gradian',
};

/** Angle unit and other state the functions of the tables work with. */
export class FunctionContext {
  /**
   * @param {string} angleUnit one of the members of `AngleUnit`
   */
  constructor(angleUnit = AngleUnit.Degree) {
    this.angleUnit = angleUnit;
  }
}

/** Binary operator of the operator table. */
export class Operator {
  /**
   * @param {string} token operator character
   * @param {(x: number, y: number) => number} operation
   * @param {number} precedence
   * @param {boolean} isLeftAssociative
   */
  constructor(token, operation, precedence, isLeftAssociative) {
    this.token = token;
    this.operation = operation;
    this.precedence = precedence;
    this.isLeftAssociative = isLeftAssociative;
  }

  /**
   * Apply the operator, mapping the failures of the original to math errors.
   *
   * @param {number} x
   * @param {number} y
   * @returns {number}
   */
  operate(x, y) {
    if (this.token === '/' && y === 0) {
      throw CalcError.math(MathError.DivideByZero);
    }
    if (this.token === '!') {
      if (x < 0 || fract(x) !== 0) {
        throw CalcError.math(MathError.OutOfBounds);
      }
      if (x === 0) {
        return 1;
      }
    }
    const result = this.operation(x, y);
    if (!Number.isFinite(result)) {
      throw CalcError.math(MathError.TooLarge);
    }
    return result;
  }
}

/** Relation of a function with one or two arguments. */
export const Relation = {
  /**
   * @param {(ctx: FunctionContext, x: number) => number} fn
   */
  N1(fn) {
    return { kind: 'N1', fn };
  },
  /**
   * @param {(ctx: FunctionContext, x: number, y: number) => number} fn
   */
  N2(fn) {
    return { kind: 'N2', fn };
  },
};

/** Function of the function table. */
export class Function {
  /**
   * @param {string} token function name
   * @param {{kind: string, fn: Function}} relation
   */
  constructor(token, relation) {
    this.token = token;
    this.relation = relation;
    this.arity = relation.kind === 'N1' ? 1 : 2;
  }

  /**
   * Apply the function, mapping a non finite result to a math error.
   *
   * @param {FunctionContext} ctx
   * @param {number[]} args
   * @returns {number}
   */
  apply(ctx, args) {
    const result =
      this.relation.kind === 'N1'
        ? this.relation.fn(ctx, args[0])
        : this.relation.fn(ctx, args[0], args[1]);
    if (!Number.isFinite(result)) {
      throw CalcError.math(MathError.OutOfBounds);
    }
    return result;
  }
}

/** Kind of a `Token`, mirroring the variants of the original's `Token`. */
export const TokenKind = {
  Operator: 'Operator',
  Num: 'Num',
  Function: 'Function',
  LParen: 'LParen',
  RParen: 'RParen',
  Comma: 'Comma',
};

/** One item of the token stream the expression is read as. */
export class Token {
  /**
   * @param {string} kind one of the members of `TokenKind`
   * @param {number|Operator|Function|null} value
   * @param {number|null} pos place in the expression the token came from
   */
  constructor(kind, value = null, pos = null) {
    this.kind = kind;
    this.value = value;
    this.pos = pos;
  }

  static num(value, pos) {
    return new Token(TokenKind.Num, value, pos);
  }

  static operator(operator, pos) {
    return new Token(TokenKind.Operator, operator, pos);
  }

  static func(fn, pos) {
    return new Token(TokenKind.Function, fn, pos);
  }
}

/** Factorials of this value and above do not fit into a double. */
const FACTORIAL_LIMIT = 171;
/** Multiplier turning gradians into radians. */
const GRADIAN = Math.PI / 200;
/** Multiplier turning degrees into radians. */
const DEGREE = Math.PI / 180;
/** Multiplier turning radians into degrees. */
const RADIAN = 180 / Math.PI;

/**
 * Convert an angle to radians, according to the angle unit of the context.
 *
 * @param {FunctionContext} ctx
 * @param {number} x
 * @returns {number}
 */
function rad(ctx, x) {
  if (ctx.angleUnit === AngleUnit.Radian) {
    return x;
  }
  return x * (ctx.angleUnit === AngleUnit.Gradian ? GRADIAN : DEGREE);
}

/**
 * Factorial of a non negative integer value, saturating like the original.
 *
 * @param {number} n
 * @returns {number}
 */
function factorial(n) {
  const last = roundHalfAwayFromZero(n);
  if (last >= FACTORIAL_LIMIT) {
    return Infinity;
  }
  let answer = 1;
  for (let i = 2; i <= last; i++) {
    answer *= i;
  }
  return answer;
}

/** @returns {number} `x` rounded half away from zero, like Rust's `f64::round` */
function roundHalfAwayFromZero(x) {
  return x < 0 ? -Math.round(-x) : Math.round(x);
}

/** @returns {number} the fractional part of `x`, like Rust's `f64::fract` */
function fract(x) {
  return x - Math.trunc(x);
}

/** @returns {Map<string, Token>} the constant table */
function constantTable() {
  return new Map([
    ['e', Token.num(Math.E)],
    ['pi', Token.num(Math.PI)],
  ]);
}

/** @returns {Map<string, Function>} the function table */
function functionTable() {
  const add = (map, name, relation) => map.set(name, new Function(name, relation));
  const map = new Map();
  add(map, 'sin', Relation.N1((ctx, x) => Math.sin(rad(ctx, x))));
  add(map, 'cos', Relation.N1((ctx, x) => Math.cos(rad(ctx, x))));
  add(map, 'tan', Relation.N1((ctx, x) => Math.tan(rad(ctx, x))));
  add(map, 'csc', Relation.N1((ctx, x) => 1 / Math.sin(rad(ctx, x))));
  add(map, 'sec', Relation.N1((ctx, x) => 1 / Math.cos(rad(ctx, x))));
  add(map, 'cot', Relation.N1((ctx, x) => 1 / Math.tan(rad(ctx, x))));
  add(map, 'sinh', Relation.N1((_ctx, x) => Math.sinh(x)));
  add(map, 'cosh', Relation.N1((_ctx, x) => Math.cosh(x)));
  add(map, 'tanh', Relation.N1((_ctx, x) => Math.tanh(x)));
  add(map, 'ln', Relation.N1((_ctx, x) => Math.log(x)));
  add(map, 'log2', Relation.N1((_ctx, x) => Math.log2(x)));
  add(map, 'log10', Relation.N1((_ctx, x) => Math.log10(x)));
  add(map, 'sqrt', Relation.N1((_ctx, x) => Math.sqrt(x)));
  add(map, 'ceil', Relation.N1((_ctx, x) => Math.ceil(x)));
  add(map, 'floor', Relation.N1((_ctx, x) => Math.floor(x)));
  add(map, 'rad', Relation.N1((_ctx, x) => x * DEGREE));
  add(map, 'deg', Relation.N1((_ctx, x) => x * RADIAN));
  add(map, 'abs', Relation.N1((_ctx, x) => Math.abs(x)));
  add(map, 'asin', Relation.N1((_ctx, x) => Math.asin(x)));
  add(map, 'acos', Relation.N1((_ctx, x) => Math.acos(x)));
  add(map, 'atan', Relation.N1((_ctx, x) => Math.atan(x)));
  add(map, 'acsc', Relation.N1((_ctx, x) => Math.asin(1 / x)));
  add(map, 'asec', Relation.N1((_ctx, x) => Math.acos(1 / x)));
  add(map, 'acot', Relation.N1((_ctx, x) => Math.atan(1 / x)));
  add(map, 'exp', Relation.N1((_ctx, x) => Math.exp(x)));
  add(map, 'exp2', Relation.N1((_ctx, x) => pow2(x)));
  add(map, 'round', Relation.N1((_ctx, x) => roundHalfAwayFromZero(x)));
  add(map, 'log', Relation.N2((_ctx, x, y) => Math.log(x) / Math.log(y)));
  add(map, 'nroot', Relation.N2((_ctx, x, y) => powf(x, 1 / y)));
  return map;
}

/** @returns {Map<string, Operator>} the operator table */
function operatorTable() {
  const add = (map, token, operation, precedence, isLeftAssociative) =>
    map.set(token, new Operator(token, operation, precedence, isLeftAssociative));
  const map = new Map();
  add(map, '+', (x, y) => x + y, 2, true);
  add(map, '-', (x, y) => x - y, 2, true);
  add(map, '*', (x, y) => x * y, 3, true);
  add(map, '/', (x, y) => x / y, 3, true);
  add(map, '%', (x, y) => x % y, 3, true);
  add(map, '^', (x, y) => powf(x, y), 4, false);
  add(map, '!', (x, _y) => factorial(x), 4, true);
  return map;
}

/** Two to the power of `x`, saturating for extreme values. */
function pow2(x) {
  return powf(2, x);
}

/**
 * `x` to the power of `y`, with the special cases IEEE `pow` defines, which
 * JavaScript's own exponentiation does not follow.
 *
 * @param {number} x
 * @param {number} y
 * @returns {number}
 */
export function powf(x, y) {
  if (y === 0) {
    return 1;
  }
  if (x === 1) {
    return 1;
  }
  if (Number.isNaN(x) || Number.isNaN(y)) {
    return Number.NaN;
  }
  if (x === -1 && !Number.isFinite(y)) {
    return 1;
  }
  if (x === 0) {
    const negativeZero = Object.is(x, -0);
    const odd = isOddInteger(y);
    if (y < 0) {
      return odd && negativeZero ? -Infinity : Infinity;
    }
    return odd && negativeZero ? -0 : 0;
  }
  if (!Number.isFinite(y)) {
    if (y > 0) {
      return Math.abs(x) === 1 ? Number.NaN : Math.abs(x) > 1 ? Infinity : 0;
    }
    return Math.abs(x) === 1 ? Number.NaN : Math.abs(x) > 1 ? 0 : Infinity;
  }
  if (!Number.isFinite(x)) {
    if (x < 0) {
      if (isOddInteger(y)) {
        return y > 0 ? -Infinity : -0;
      }
      return y > 0 ? Infinity : 0;
    }
    return y > 0 ? Infinity : 0;
  }
  if (x < 0 && !Number.isInteger(y)) {
    return Number.NaN;
  }
  return Math.pow(x, y);
}

/** @returns {boolean} whether `x` is an odd integer */
function isOddInteger(x) {
  return Number.isInteger(x) && x % 2 !== 0;
}

export const CONSTANTS = constantTable();
export const FUNCTIONS = functionTable();
export const OPERATORS = operatorTable();

/**
 * `Operator::operate` of an operator token.
 *
 * @param {Operator} op
 * @param {number} x
 * @param {number} y
 * @returns {number}
 */
export function operate(op, x, y) {
  return op.operate(x, y);
}

/**
 * `Function::apply` of a function token.
 *
 * @param {Function} fn
 * @param {FunctionContext} ctx
 * @param {number[]} args
 * @returns {number}
 */
export function apply(fn, ctx, args) {
  return fn.apply(ctx, args);
}

/**
 * Turn an expression into the tokens the evaluator works on.
 *
 * @param {{ch: string, pos: number}[]} items characters with their place in
 * the expression
 * @param {number|null} prevAns previous answer, if there is one
 * @returns {Token[]}
 */
export function lex(items, prevAns) {
  const result = [];
  let numVec = '';
  let charVec = '';
  let lastCharIsOp = true;
  const drain = (pos) => {
    const parseNum = parseF64(numVec);
    if (parseNum !== null) {
      result.push(Token.num(parseNum, pos));
      numVec = '';
      return;
    }
    const token = CONSTANTS.get(charVec);
    if (token !== undefined) {
      result.push(Token.num(token.value, pos));
      charVec = '';
    }
  };
  const times = (pos) => Token.operator(OPERATORS.get('*'), pos);

  for (let i = 0; i < items.length; i++) {
    const { ch: letter, pos } = items[i];
    if (isDigitOrDot(letter)) {
      if (charVec !== '') {
        if (FUNCTIONS.has(charVec)) {
          charVec += letter;
          if (!FUNCTIONS.has(charVec) && !startsWithFunction(charVec)) {
            throw CalcError.syntax(
              `Function '${dropLast(charVec)}' expected parentheses`,
              pos,
            );
          }
        } else if (CONSTANTS.has(charVec)) {
          result.push(Token.num(CONSTANTS.get(charVec).value, pos));
          result.push(times(pos));
          charVec = '';
          numVec += letter;
          lastCharIsOp = false;
        } else {
          charVec += letter;
          if (!FUNCTIONS.has(charVec)) {
            throw CalcError.syntax(`Unexpected character '${charVec}'`, pos);
          }
        }
      } else {
        numVec += letter;
        lastCharIsOp = false;
      }
      continue;
    }
    if (isLetter(letter)) {
      const parseNum = parseF64(numVec);
      if (parseNum !== null) {
        result.push(Token.num(parseNum, pos));
        result.push(times(pos));
        numVec = '';
      }
      charVec += letter;
      lastCharIsOp = false;
      continue;
    }
    switch (letter) {
      case '_': {
        if (prevAns === null) {
          throw CalcError.syntax('No previous answer!', pos);
        }
        if (charVec !== '') {
          if (FUNCTIONS.has(charVec)) {
            throw CalcError.syntax(`Function '${charVec}' expected parentheses`, pos);
          }
          throw CalcError.syntax(`Unexpected character '${charVec}'`, pos);
        }
        const parseNum = parseF64(numVec);
        if (parseNum !== null) {
          result.push(Token.num(parseNum, pos));
          result.push(times(pos));
          numVec = '';
        }
        lastCharIsOp = false;
        result.push(Token.num(prevAns, pos));
        break;
      }
      case '+':
      case '-': {
        const parseNum = parseF64(numVec);
        if (!lastCharIsOp) {
          if (parseNum !== null) {
            result.push(Token.num(parseNum, pos));
            numVec = '';
            lastCharIsOp = true;
          } else {
            const constant = CONSTANTS.get(charVec);
            if (constant !== undefined) {
              result.push(Token.num(constant.value, pos));
              charVec = '';
              lastCharIsOp = true;
            }
          }
          result.push(Token.operator(OPERATORS.get(letter), pos));
        } else {
          result.push(new Token(TokenKind.LParen, null, pos));
          result.push(Token.num(parseF64(`${letter}1`), pos));
          result.push(new Token(TokenKind.RParen, null, pos));
          result.push(
            Token.operator(new Operator('*', (x, y) => x * y, 10, true), pos),
          );
        }
        break;
      }
      case '/':
      case '*':
      case '%':
      case '^':
      case '!': {
        drain(pos);
        let op = letter;
        if (letter === '*' && items[i + 1]?.ch === '*') {
          i += 1;
          op = '^';
        }
        result.push(Token.operator(OPERATORS.get(op), pos));
        lastCharIsOp = true;
        if (op === '!') {
          result.push(Token.num(1, pos));
          lastCharIsOp = false;
        }
        break;
      }
      case '(': {
        if (charVec !== '') {
          const fn = FUNCTIONS.get(charVec);
          if (fn === undefined) {
            throw CalcError.syntax(`Unknown function '${charVec}'`, pos);
          }
          result.push(Token.func(fn, pos));
          charVec = '';
        } else {
          const parseNum = parseF64(numVec);
          if (parseNum !== null) {
            result.push(Token.num(parseNum, pos));
            result.push(times(pos));
            numVec = '';
          }
        }
        if (result.at(-1)?.kind === TokenKind.RParen) {
          result.push(times(pos));
        }
        result.push(new Token(TokenKind.LParen, null, pos));
        lastCharIsOp = true;
        break;
      }
      case ',': {
        drain(pos);
        result.push(new Token(TokenKind.Comma, null, pos));
        break;
      }
      case ')': {
        drain(pos);
        result.push(new Token(TokenKind.RParen, null, pos));
        lastCharIsOp = false;
        break;
      }
      case ' ':
        break;
      default:
        throw CalcError.syntax(`Unexpected token: '${letter}'`, pos);
    }
  }
  drain(items.at(-1)?.pos ?? null);
  return result;
}

/** @returns {boolean} whether `ch` is a digit or a decimal point */
function isDigitOrDot(ch) {
  return (ch >= '0' && ch <= '9') || ch === '.';
}

/** @returns {boolean} whether `ch` is an ASCII letter */
function isLetter(ch) {
  return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z');
}

/** @returns {boolean} whether any function name starts with `name` */
function startsWithFunction(name) {
  for (const key of FUNCTIONS.keys()) {
    if (key.startsWith(name)) {
      return true;
    }
  }
  return false;
}

/** @returns {string} `text` without its last character */
function dropLast(text) {
  return text.slice(0, -1);
}
