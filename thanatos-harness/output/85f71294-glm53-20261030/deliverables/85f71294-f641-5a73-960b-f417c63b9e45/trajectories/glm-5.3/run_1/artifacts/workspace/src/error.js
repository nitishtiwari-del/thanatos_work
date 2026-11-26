/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { displayF64 } from './num.js';

/** Math related errors. */
export const MathError = {
  DivideByZero: 'DivideByZero',
  OutOfBounds: 'OutOfBounds',
  UnknownBase: 'UnknownBase',
  TooLarge: 'TooLarge',
};

/** Width every entry of the help blocks is right aligned in. */
const BLOCK_WIDTH = 8;
/** Number of help entries printed per line. */
const BLOCK_PER_LINE = 9;

function block(names) {
  let out = '';
  for (let i = 0; i < names.length; i += BLOCK_PER_LINE) {
    let line = '';
    for (const name of names.slice(i, i + BLOCK_PER_LINE)) {
      line += name.padStart(BLOCK_WIDTH);
    }
    out += `${line}\n`;
  }
  return out;
}

/**
 * Text printed for the `help` expression. Every table is sorted in ascending
 * UTF-16 code unit order.
 *
 * @param {{constants: string[], functions: string[], operators: string[]}} tables
 * @returns {string}
 */
export function helpText(tables) {
  return (
    `Constants\n${block(sorted(tables.constants))}` +
    `\nFunctions\n${block(sorted(tables.functions))}` +
    `\nOperators\n${[...tables.operators].sort().join(' ')}\n`
  );
}

/**
 * Sort names in ascending UTF-16 code unit order.
 *
 * @param {string[]} names
 * @returns {string[]}
 */
function sorted(names) {
  return [...names].sort();
}

const MATH_MESSAGES = {
  [MathError.DivideByZero]: 'Math Error: Divide by zero error!',
  [MathError.OutOfBounds]: 'Domain Error: Out of bounds!',
  [MathError.UnknownBase]: 'Base too large! Accepted ranges: 0 - 36',
  [MathError.TooLarge]: `Error: to large to process! Max value: ${displayF64(Number.MAX_VALUE)}`,
};

/** Generic calculation errors. */
export class CalcError extends Error {
  /**
   * @param {'Math'|'Syntax'|'Parser'|'Help'} kind
   * @param {string|null} details detail of a Syntax or Parser error, the error
   * name of a Math error or the help text
   * @param {number|null} position 1 based place in the expression, for Syntax
   * and Parser errors only
   */
  constructor(kind, details = null, position = null) {
    let message;
    if (kind === 'Math') {
      message = MATH_MESSAGES[details];
    } else if (kind === 'Syntax') {
      message = `Syntax Error: ${details}`;
    } else if (kind === 'Parser') {
      message = `Parser Error: ${details}`;
    } else {
      message = details;
    }
    super(message);
    this.name = 'CalcError';
    this.kind = kind;
    this.details = kind === 'Syntax' || kind === 'Parser' ? details : null;
    this.mathError = kind === 'Math' ? details : null;
    this.position = kind === 'Syntax' || kind === 'Parser' ? position : null;
  }

  static math(mathError) {
    return new CalcError('Math', mathError);
  }

  static syntax(details, position) {
    return new CalcError('Syntax', details, position);
  }

  static parser(details, position) {
    return new CalcError('Parser', details, position);
  }

  toString() {
    return this.message;
  }
}
