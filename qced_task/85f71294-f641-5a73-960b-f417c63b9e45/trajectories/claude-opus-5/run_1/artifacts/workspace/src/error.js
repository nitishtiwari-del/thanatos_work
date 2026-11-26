/* Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 * Refer to LICENCE for more information.
 */

import { displayF64 } from './number.js';

/** Math related errors. */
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

/** Generic calculation errors. */
export class CalcError extends Error {
  constructor(kind, { mathError = null, details = null, position = null, text = null } = {}) {
    super('');
    this.name = 'CalcError';
    this.kind = kind;
    this.mathError = mathError;
    this.details = details;
    this.position = position;
    this.text = text;
    this.message = this.toString();
  }

  static math(mathError) {
    return new CalcError('Math', { mathError });
  }

  static syntax(details, position) {
    return new CalcError('Syntax', { details, position });
  }

  static parser(details, position) {
    return new CalcError('Parser', { details, position });
  }

  static help(text) {
    return new CalcError('Help', { text });
  }

  toString() {
    switch (this.kind) {
      case 'Math':
        return MATH_MESSAGES[this.mathError];
      case 'Syntax':
        return `Syntax Error: ${this.details}`;
      case 'Parser':
        return `Parser Error: ${this.details}`;
      default:
        return this.text;
    }
  }
}
