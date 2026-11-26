/* Copyright (C) 2019 Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 * */

import { CONSTANTS, FUNCTIONS, OPERATORS } from './lex.js';
import { displayF64 } from './number.js';

/// Math related errors.
export const MathError = Object.freeze({
  DivideByZero: 'DivideByZero',
  OutOfBounds: 'OutOfBounds',
  UnknownBase: 'UnknownBase',
  TooLarge: 'TooLarge',
});

const MATH_MESSAGES = {
  [MathError.DivideByZero]: 'Math Error: Divide by zero error!',
  [MathError.OutOfBounds]: 'Domain Error: Out of bounds!',
  [MathError.UnknownBase]: 'Base too large! Accepted ranges: 0 - 36',
  [MathError.TooLarge]: `Error: to large to process! Max value: ${displayF64(Number.MAX_VALUE)}`,
};

/// Generic calculation errors.
export class CalcError extends Error {
  constructor(kind, details = null, mathError = null, position = null) {
    const message =
      kind === 'Math'
        ? MATH_MESSAGES[mathError]
        : kind === 'Help'
          ? helpText()
          : `${kind === 'Syntax' ? 'Syntax' : 'Parser'} Error: ${details}`;
    super(message);
    this.kind = kind;
    this.details = details;
    this.mathError = mathError;
    this.position = position;
  }

  toString() {
    return this.message;
  }
}

/// The `help` message: constants, functions and operators, each sorted by name.
export function helpText() {
  return `Constants\n${blocks(sortedNames(CONSTANTS))}\nFunctions\n${blocks(
    sortedNames(FUNCTIONS),
  )}\nOperators\n${sortedNames(OPERATORS).join(' ')}\n`;
}

function sortedNames(table) {
  return [...table.keys()].sort((a, b) => (a < b ? -1 : a > b ? 1 : 0));
}

/// Right align every name in 8 characters, 9 names per line, each line ending
/// in a newline.
const ITEMS_PER_LINE = 9;

function blocks(names) {
  let text = '';
  for (let i = 0; i < names.length; i += ITEMS_PER_LINE) {
    for (const name of names.slice(i, i + ITEMS_PER_LINE)) {
      text += name.padStart(8);
    }
    text += '\n';
  }
  return text;
}
