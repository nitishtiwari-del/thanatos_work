/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

/**
 * The formatting of a {@code java.util.Formatter} that {@code String.format} runs in the locale the root locale
 * gives: the parse of a format string, the checks of every specifier, the printing of every conversion and the
 * errors the formatter raises for a specifier or a value it cannot take.
 */

import { JavaError } from './exceptions.js';
import { Byte, Short, Integer, Long, Float, Double, BigInteger, BigDecimal, shortestDigits }
  from './numbers.js';
import { JChar, javaClassName } from './objects.js';
import { calendarFields } from './dates.js';

/*
 * The errors of {@code java.util} the formatter raises. Every one carries the binary name of its Java class and
 * the message its Java constructor builds.
 */

/** The error the formatter raises for a conversion character it does not know. */
export class UnknownFormatConversionException extends JavaError {
  constructor(s) {
    super('java.util.UnknownFormatConversionException', `Conversion = '${s}'`);
  }
}

/** The error the formatter raises for a flag character it does not know. */
export class UnknownFormatFlagsException extends JavaError {
  constructor(f) {
    super('java.util.UnknownFormatFlagsException', `Flags = '${f}'`);
  }
}

/** The error the formatter raises for a flag it sees twice. */
export class DuplicateFormatFlagsException extends JavaError {
  constructor(f) {
    super('java.util.DuplicateFormatFlagsException', `Flags = '${f}'`);
  }
}

/** The error the formatter raises for flags a conversion cannot take together. */
export class IllegalFormatFlagsException extends JavaError {
  constructor(f) {
    super('java.util.IllegalFormatFlagsException', `Flags = '${f}'`);
  }
}

/** The error the formatter raises for a width it cannot take. */
export class IllegalFormatWidthException extends JavaError {
  constructor(w) {
    super('java.util.IllegalFormatWidthException', String(w));
  }
}

/** The error the formatter raises for a precision a conversion cannot take. */
export class IllegalFormatPrecisionException extends JavaError {
  constructor(p) {
    super('java.util.IllegalFormatPrecisionException', String(p));
  }
}

/** The error the formatter raises when a specifier that pads its text needs a width. */
export class MissingFormatWidthException extends JavaError {
  constructor(s) {
    super('java.util.MissingFormatWidthException', s);
  }
}

/** The error the formatter raises when an argument a specifier names is not there. */
export class MissingFormatArgumentException extends JavaError {
  constructor(s) {
    super('java.util.MissingFormatArgumentException', `Format specifier '${s}'`);
  }
}

/** The error the formatter raises for an argument index it cannot take. */
export class IllegalFormatArgumentIndexException extends JavaError {
  constructor(index) {
    super('java.util.IllegalFormatArgumentIndexException', `Illegal format argument index = ${index}`);
  }
}

/** The error the formatter raises for a flag a conversion cannot take. */
export class FormatFlagsConversionMismatchException extends JavaError {
  constructor(f, c) {
    super('java.util.FormatFlagsConversionMismatchException', `Conversion = ${c}, Flags = ${f}`);
  }
}

/** The error the formatter raises for a value a conversion cannot print. */
export class IllegalFormatConversionException extends JavaError {
  constructor(c, className) {
    super('java.util.IllegalFormatConversionException', `${c} != ${className}`);
  }
}

/** The error the formatter raises for a code point a character conversion cannot print. */
export class IllegalFormatCodePointException extends JavaError {
  constructor(codePoint) {
    super('java.util.IllegalFormatCodePointException', `Code point = 0x${toHex(codePoint)}`);
  }
}

/*
 * The flags, as the bits the formatter keeps them.
 */

const LEFT_JUSTIFY = 1;
const UPPERCASE = 2;
const ALTERNATE = 4;
const PLUS = 8;
const LEADING_SPACE = 16;
const ZERO_PAD = 32;
const GROUP = 64;
const PARENTHESES = 128;
const PREVIOUS_FLAG = 256;

/** The index of the argument a specifier without an index takes, in the order the format string gives them. */
const ORDINARY = 0;
/** The index of the argument the previous specifier took. */
const PREVIOUS = -1;
/** The index of a conversion that takes no argument. */
const NONE = -2;

/** The characters the formatter reads as flags, with the bit each one sets. */
const FLAG_BITS = new Map([['-', LEFT_JUSTIFY], ['+', PLUS], [' ', LEADING_SPACE], ['0', ZERO_PAD],
  [',', GROUP], ['(', PARENTHESES], ['#', ALTERNATE], ['<', PREVIOUS_FLAG]]);

/** The characters of the flags, in the order the formatter writes them in a message. */
const FLAG_CHARACTERS = [['-', LEFT_JUSTIFY], ['^', UPPERCASE], ['#', ALTERNATE], ['+', PLUS],
  [' ', LEADING_SPACE], ['0', ZERO_PAD], [',', GROUP], ['(', PARENTHESES], ['<', PREVIOUS_FLAG]];

/** The conversions the formatter prints, by the character that names them. */
const VALID_CONVERSIONS = new Set(['%', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'n', 'o', 's', 'x',
  'A', 'B', 'C', 'E', 'G', 'H', 'S', 'X']);

/** The conversions of a date and time, by the character that names them. */
const DATE_CONVERSIONS = new Set(['H', 'I', 'k', 'l', 'M', 'S', 'L', 'N', 'p', 'z', 'Z', 's', 'Q',
  'B', 'b', 'h', 'A', 'a', 'C', 'Y', 'y', 'j', 'm', 'e', 'd', 'R', 'T', 'r', 'D', 'F', 'c']);

/** Whether the bits hold every bit of the set. */
function contains(flags, bits) {
  return (flags & bits) === bits;
}

/** The characters of the flags the bits hold, as the formatter writes them in a message. */
function flagsToString(flags) {
  let s = '';
  for (const [c, bit] of FLAG_CHARACTERS) {
    if (contains(flags, bit)) {
      s += c;
    }
  }
  return s;
}

/** Whether a character is a digit, as the formatter reads one. */
function isDigit(c) {
  return c >= '0' && c <= '9';
}

/** Whether a character can name a conversion, as the parser accepts one before it reads the specifier. */
function isConversion(c) {
  return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c === '%';
}

/**
 * One specifier of a format string, as the formatter parses, checks and prints it.
 */
class Specifier {
  /** The bits of the flags. */
  #flags = 0;
  /** The index of the argument, the one-based index the specifier names, or one of the constants above. */
  #index = ORDINARY;
  /** The width, or -1 when the specifier gives none. */
  #width = -1;
  /** The precision, or -1 when the specifier gives none. */
  #precision = -1;
  /** The character of the conversion, lower case. */
  #c;
  /** Whether the conversion is one of a date and time. */
  #dt = false;
  /** The number of characters the specifier takes after its percent sign. */
  #length = 1;

  /**
   * Constructs the specifier a conversion character alone names, as the parser does for a specifier without an
   * index, flags, width and precision.
   *
   * @param {char} c the conversion character
   */
  constructor(c) {
    if (c >= 'A' && c <= 'Z') {
      this.#flags = UPPERCASE;
      c = lower(c);
    }
    this.#c = c;
    if (isText(c)) {
      this.#index = NONE;
    }
  }

  /**
   * Reads the specifier the parser has measured the parts of, and checks it.
   *
   * @param {string} s the format string
   * @param {number} start the index of the first character after the percent sign
   * @param {number} argSize the length of the argument index, with its dollar sign
   * @param {number} flagSize the length of the flags
   * @param {number} widthSize the length of the width
   * @param {number} precisionSize the length of the precision, with its point
   * @param {char} t the character of a date and time conversion, or 0 when the conversion is none
   * @param {char} c the conversion character
   * @returns {Specifier} the specifier
   */
  static read(s, start, argSize, flagSize, widthSize, precisionSize, t, c) {
    const specifier = new Specifier('s');
    specifier.#c = 's';
    specifier.#index = ORDINARY;
    specifier.#dt = false;
    // the characters the specifier takes after its percent sign
    specifier.#length = argSize + flagSize + widthSize + precisionSize + (t === 0 ? 1 : 2);
    let i = start;
    if (argSize > 0) {
      specifier.#index = readIndex(s.substring(start, start + argSize - 1));
      i = start + argSize;
    }
    if (flagSize > 0) {
      specifier.#flags = readFlags(s.substring(i, i + flagSize));
      i += flagSize;
      if (contains(specifier.#flags, PREVIOUS_FLAG)) {
        specifier.#index = PREVIOUS;
      }
    }
    if (widthSize > 0) {
      specifier.#width = readWidth(s.substring(i, i + widthSize));
      i += widthSize;
    }
    if (precisionSize > 0) {
      specifier.#precision = readPrecision(s.substring(i + 1, i + precisionSize));
      i += precisionSize;
    }
    if (t !== 0) {
      specifier.#dt = true;
      if (t === 'T') {
        specifier.#flags |= UPPERCASE;
      }
    }
    specifier.#conversion(c);
    specifier.#check();
    return specifier;
  }

  /** The number of characters the specifier takes after its percent sign. */
  get length() {
    return this.#length;
  }

  /**
   * Names the conversion the specifier prints, and records the flag the character of the conversion gives.
   */
  #conversion(c) {
    this.#c = c;
    if (this.#dt) {
      return;
    }
    if (!VALID_CONVERSIONS.has(c)) {
      throw new UnknownFormatConversionException(c);
    }
    if (c >= 'A' && c <= 'Z') {
      this.#flags |= UPPERCASE;
      this.#c = lower(c);
    }
    if (isText(this.#c)) {
      this.#index = NONE;
    }
  }

  /**
   * Checks the specifier, as the formatter does once it has parsed it.
   */
  #check() {
    if (this.#dt) {
      this.#checkDateTime();
    } else if (this.#isGeneral()) {
      this.#checkGeneral();
    } else if (this.#c === 'c') {
      this.#checkCharacter();
    } else if (this.#isInteger()) {
      this.#checkInteger();
    } else if (this.#isFloat()) {
      this.#checkFloat();
    } else if (isText(this.#c)) {
      this.#checkText();
    } else {
      throw new UnknownFormatConversionException(this.#c);
    }
  }

  /** Whether the conversion is one of a string, a boolean and a hash code. */
  #isGeneral() {
    return this.#c === 'b' || this.#c === 'h' || this.#c === 's';
  }

  /** Whether the conversion is one of an integer. */
  #isInteger() {
    return this.#c === 'd' || this.#c === 'o' || this.#c === 'x';
  }

  /** Whether the conversion is one of a floating point number. */
  #isFloat() {
    return this.#c === 'a' || this.#c === 'e' || this.#c === 'f' || this.#c === 'g';
  }

  /**
   * Rejects the flags a conversion cannot take, with the conversion of this specifier.
   */
  #checkBadFlags(bad) {
    if ((this.#flags & bad) !== 0) {
      throw new FormatFlagsConversionMismatchException(flagsToString(this.#flags & bad), this.#c);
    }
  }

  /**
   * Requires the width a specifier that pads its text needs.
   */
  #checkPad() {
    if (this.#width === -1 && contains(this.#flags, LEFT_JUSTIFY)) {
      throw new MissingFormatWidthException(this.toString());
    }
  }

  /**
   * Checks a conversion of a string, a boolean or a hash code.
   */
  #checkGeneral() {
    if ((this.#c === 'b' || this.#c === 'h') && contains(this.#flags, ALTERNATE)) {
      throw new FormatFlagsConversionMismatchException(flagsToString(ALTERNATE), this.#c);
    }
    this.#checkPad();
    this.#checkBadFlags(PLUS | LEADING_SPACE | ZERO_PAD | GROUP | PARENTHESES);
  }

  /**
   * Checks a conversion of a date and time.
   */
  #checkDateTime() {
    if (this.#precision !== -1) {
      throw new IllegalFormatPrecisionException(this.#precision);
    }
    if (!DATE_CONVERSIONS.has(this.#c)) {
      throw new UnknownFormatConversionException(`t${this.#c}`);
    }
    this.#checkBadFlags(ALTERNATE | PLUS | LEADING_SPACE | ZERO_PAD | GROUP | PARENTHESES);
    this.#checkPad();
  }

  /**
   * Checks a conversion of a character.
   */
  #checkCharacter() {
    if (this.#precision !== -1) {
      throw new IllegalFormatPrecisionException(this.#precision);
    }
    this.#checkBadFlags(ALTERNATE | PLUS | LEADING_SPACE | ZERO_PAD | GROUP | PARENTHESES);
    this.#checkPad();
  }

  /**
   * Checks the width, the precision and the flags a numeric conversion needs.
   */
  #checkNumeric() {
    if (this.#width !== -1 && this.#width < 0) {
      throw new IllegalFormatWidthException(this.#width);
    }
    if (this.#precision !== -1 && this.#precision < 0) {
      throw new IllegalFormatPrecisionException(this.#precision);
    }
    if (this.#width === -1 && (this.#flags & (LEFT_JUSTIFY | ZERO_PAD)) !== 0) {
      throw new MissingFormatWidthException(this.toString());
    }
    if (contains(this.#flags, PLUS | LEADING_SPACE) || contains(this.#flags, LEFT_JUSTIFY | ZERO_PAD)) {
      throw new IllegalFormatFlagsException(flagsToString(this.#flags));
    }
  }

  /**
   * Checks a conversion of an integer.
   */
  #checkInteger() {
    this.#checkNumeric();
    if (this.#precision !== -1) {
      throw new IllegalFormatPrecisionException(this.#precision);
    }
    this.#checkBadFlags(this.#c === 'd' ? ALTERNATE : GROUP);
  }

  /**
   * Checks a conversion of a floating point number.
   */
  #checkFloat() {
    this.#checkNumeric();
    if (this.#c === 'a') {
      this.#checkBadFlags(GROUP | PARENTHESES);
    } else if (this.#c === 'e') {
      this.#checkBadFlags(GROUP);
    } else if (this.#c === 'g') {
      this.#checkBadFlags(ALTERNATE);
    }
  }

  /**
   * Checks a conversion of the text the specifier itself names.
   */
  #checkText() {
    if (this.#precision !== -1) {
      throw new IllegalFormatPrecisionException(this.#precision);
    }
    if (this.#c === '%') {
      if (this.#flags !== 0 && this.#flags !== LEFT_JUSTIFY) {
        throw new IllegalFormatFlagsException(flagsToString(this.#flags));
      }
      this.#checkPad();
    } else {
      if (this.#width !== -1) {
        throw new IllegalFormatWidthException(this.#width);
      }
      if (this.#flags !== 0) {
        throw new IllegalFormatFlagsException(flagsToString(this.#flags));
      }
    }
  }

  /** The index of the argument the specifier names. */
  get index() {
    return this.#index;
  }

  /**
   * The specifier as the formatter writes it in a message.
   */
  toString() {
    let s = '%' + flagsToString(this.#flags & ~UPPERCASE);
    if (this.#index > 0) {
      s += `${this.#index}$`;
    }
    if (this.#width !== -1) {
      s += this.#width;
    }
    if (this.#precision !== -1) {
      s += `.${this.#precision}`;
    }
    if (this.#dt) {
      s += contains(this.#flags, UPPERCASE) ? 'T' : 't';
      return s + (contains(this.#flags, UPPERCASE) ? this.#c : this.#c);
    }
    return s + (contains(this.#flags, UPPERCASE) ? upper(this.#c) : this.#c);
  }

  /**
   * Prints the argument of the specifier.
   *
   * @param {*} arg the argument, which may be {@code null}
   * @returns {string} the text of the conversion
   */
  print(arg) {
    if (this.#dt) {
      return this.#printDateTime(arg);
    }
    switch (this.#c) {
      case 'd': case 'o': case 'x':
        return this.#printInteger(arg);
      case 'e': case 'f': case 'g': case 'a':
        return this.#printFloat(arg);
      case 'c':
        return this.#printCharacter(arg);
      case 'b':
        return this.#printText(arg === null ? 'false'
          : typeof arg === 'boolean' ? String(arg) : 'true');
      case 's':
        if (contains(this.#flags, ALTERNATE)) {
          throw new FormatFlagsConversionMismatchException(flagsToString(ALTERNATE), 's');
        }
        return this.#printText(arg === null ? 'null' : String(arg));
      case 'h':
        return this.#printText(arg === null ? 'null' : toHex(hashCodeOf(arg)));
      case 'n':
        return this.#justify('\n');
      case '%':
        return this.#justify('%');
      default:
        throw new UnknownFormatConversionException(this.#c);
    }
  }

  /**
   * Prints the text with the precision, the case and the padding the specifier gives.
   */
  #printText(text) {
    if (this.#precision !== -1 && this.#precision < text.length) {
      text = text.substring(0, this.#precision);
    }
    if (contains(this.#flags, UPPERCASE)) {
      text = text.toUpperCase();
    }
    return this.#justify(text);
  }

  /**
   * Prints the text with the padding the width and the flags give.
   */
  #justify(text) {
    if (this.#width === -1 || text.length >= this.#width) {
      return text;
    }
    const padding = ' '.repeat(this.#width - text.length);
    return contains(this.#flags, LEFT_JUSTIFY) ? text + padding : padding + text;
  }

  /**
   * Prints a character.
   */
  #printCharacter(arg) {
    if (arg === null) {
      return this.#printText('null');
    }
    if (arg instanceof JChar) {
      return this.#printText(arg.toString());
    }
    if (arg instanceof Byte || arg instanceof Short || arg instanceof Integer) {
      const codePoint = arg.value | 0;
      if (codePoint < 0 || codePoint > 0x10ffff) {
        throw new IllegalFormatCodePointException(codePoint);
      }
      return this.#printText(String.fromCodePoint(codePoint));
    }
    throw new IllegalFormatConversionException(this.#c, javaClassName(arg));
  }

  /**
   * Prints an integer.
   */
  #printInteger(arg) {
    if (arg === null) {
      return this.#printText('null');
    }
    const c = this.#c;
    if (arg instanceof BigInteger) {
      const negative = arg.value < 0n;
      const magnitude = negative ? -arg.value : arg.value;
      let sb = '';
      sb = this.#leadingSign(sb, negative);
      if (c === 'd') {
        sb = this.#magnitude(sb, magnitude.toString(), this.#adjustWidth(negative));
      } else if (c === 'o') {
        const digits = magnitude.toString(8);
        const length = digits.length + (contains(this.#flags, ALTERNATE) ? 1 : 0);
        if (contains(this.#flags, ALTERNATE)) {
          sb += '0';
        }
        if (contains(this.#flags, ZERO_PAD)) {
          sb += '0'.repeat(Math.max(0, this.#width - length));
        }
        sb += digits;
      } else {
        const digits = magnitude.toString(16);
        const length = digits.length + (contains(this.#flags, ALTERNATE) ? 2 : 0);
        if (contains(this.#flags, ALTERNATE)) {
          sb += contains(this.#flags, UPPERCASE) ? '0X' : '0x';
        }
        if (contains(this.#flags, ZERO_PAD)) {
          sb += '0'.repeat(Math.max(0, this.#width - length));
        }
        sb += contains(this.#flags, UPPERCASE) ? digits.toUpperCase() : digits;
      }
      sb = this.#trailingSign(sb, negative);
      return this.#justify(sb);
    }
    let value;
    let bits;
    if (arg instanceof Byte) {
      value = arg.value | 0;
      bits = 8;
    } else if (arg instanceof Short) {
      value = arg.value | 0;
      bits = 16;
    } else if (arg instanceof Integer) {
      value = arg.value | 0;
      bits = 32;
    } else if (arg instanceof Long) {
      value = arg.value;
      bits = 64;
    } else {
      throw new IllegalFormatConversionException(c, javaClassName(arg));
    }
    if (c === 'd') {
      const negative = value < 0;
      const magnitude = (typeof value === 'bigint' ? (negative ? -value : value) : Math.abs(value)).toString();
      let sb = '';
      sb = this.#leadingSign(sb, negative);
      sb = this.#magnitude(sb, magnitude, this.#adjustWidth(negative));
      sb = this.#trailingSign(sb, negative);
      return this.#justify(sb);
    }
    this.#checkBadFlags(PLUS | LEADING_SPACE | PARENTHESES);
    const unsigned = BigInt.asUintN(bits, BigInt(value));
    let sb = '';
    const digits = unsigned.toString(c === 'o' ? 8 : 16);
    const length = digits.length + (contains(this.#flags, ALTERNATE) ? (c === 'o' ? 1 : 2) : 0);
    if (contains(this.#flags, ALTERNATE)) {
      sb += c === 'o' ? '0' : contains(this.#flags, UPPERCASE) ? '0X' : '0x';
    }
    if (contains(this.#flags, ZERO_PAD)) {
      sb += '0'.repeat(Math.max(0, this.#width - length));
    }
    sb += c === 'x' && contains(this.#flags, UPPERCASE) ? digits.toUpperCase() : digits;
    return this.#justify(sb);
  }

  /**
   * Prints a floating point number.
   */
  #printFloat(arg) {
    if (arg === null) {
      return this.#printText('null');
    }
    let number;
    let decimal = null;
    if (arg instanceof Float || arg instanceof Double) {
      number = arg.value;
    } else if (arg instanceof BigDecimal) {
      decimal = arg;
      number = null;
    } else {
      throw new IllegalFormatConversionException(this.#c, javaClassName(arg));
    }
    if (number !== null && Number.isNaN(number)) {
      return this.#printText(contains(this.#flags, UPPERCASE) ? 'NAN' : 'NaN');
    }
    const negative = number !== null ? Object.is(number, -0) || number < 0 : decimal.value < 0n;
    let sb = '';
    sb = this.#leadingSign(sb, negative);
    if (number !== null && !Number.isFinite(number)) {
      sb += contains(this.#flags, UPPERCASE) ? 'INFINITY' : 'Infinity';
      sb = this.#trailingSign(sb, negative);
      return this.#justify(sb);
    }
    if (decimal !== null) {
      if (this.#c === 'a') {
        throw new IllegalFormatConversionException('a', 'java.math.BigDecimal');
      }
      const magnitude = decimal.value < 0n ? new BigDecimal(-decimal.value, decimal.scale) : decimal;
      sb = this.#printDecimal(sb, magnitude, negative, this.#c, this.#precision,
        this.#c === 'g' || this.#c === 'G');
    } else {
      sb = this.#printDouble(sb, Math.abs(number), negative);
    }
    sb = this.#trailingSign(sb, negative);
    return this.#justify(sb);
  }

  /**
   * Prints a floating point number of the runtime.
   */
  #printDouble(sb, value, negative) {
    let precision = this.#precision;
    const c = this.#c;
    if (c === 'e') {
      precision = precision === -1 ? 6 : precision;
      const rounded = roundDigits(value, precision + 1);
      let mantissa = rounded.digits.charAt(0);
      if (precision !== 0) {
        mantissa += `.${rounded.digits.substring(1)}`;
      }
      mantissa = addZeros(mantissa, precision);
      if (contains(this.#flags, ALTERNATE) && precision === 0) {
        mantissa += '.';
      }
      const exponent = exponentChars(rounded.exponent - 1);
      const width = this.#width === -1 ? this.#width : this.#adjustWidth(negative) - exponent.length - 1;
      sb = this.#magnitude(sb, mantissa, width);
      sb += contains(this.#flags, UPPERCASE) ? 'E' : 'e';
      sb += exponent;
      return sb;
    }
    if (c === 'f') {
      precision = precision === -1 ? 6 : precision;
      const rounded = roundDigits(value, shortestDigits(value, v => v).exponent + precision);
      let mantissa = plainChars(rounded.digits, rounded.exponent);
      mantissa = addZeros(mantissa, precision);
      if (contains(this.#flags, ALTERNATE) && precision === 0) {
        mantissa += '.';
      }
      return this.#magnitude(sb, mantissa, this.#adjustWidth(negative));
    }
    if (c === 'g') {
      precision = precision === -1 ? 6 : precision === 0 ? 1 : precision;
      const zero = value === 0;
      const rounded = zero ? { digits: '0', exponent: 1 } : roundDigits(value, precision);
      const exponentRounded = rounded.exponent - 1;
      let mantissa;
      let exponent = null;
      let newPrecision;
      if (zero) {
        mantissa = '0';
        newPrecision = precision - 1;
      } else if (exponentRounded < -4 || exponentRounded >= precision) {
        exponent = exponentChars(exponentRounded);
        mantissa = rounded.digits.charAt(0);
        if (precision - 1 !== 0) {
          mantissa += `.${rounded.digits.substring(1)}`;
        }
        newPrecision = precision - 1;
      } else {
        mantissa = plainChars(rounded.digits, rounded.exponent);
        newPrecision = precision - (exponentRounded + 1);
      }
      mantissa = addZeros(mantissa, newPrecision);
      if (contains(this.#flags, ALTERNATE) && newPrecision === 0) {
        mantissa += '.';
      }
      const width = this.#width === -1 ? this.#width
        : exponent === null ? this.#adjustWidth(negative)
          : this.#adjustWidth(negative) - exponent.length - 1;
      sb = this.#magnitude(sb, mantissa, width);
      if (exponent !== null) {
        sb += contains(this.#flags, UPPERCASE) ? 'E' : 'e';
        sb += exponent;
      }
      return sb;
    }
    // the hexadecimal conversion
    precision = precision === -1 ? 0 : precision === 0 ? 1 : precision;
    const hex = hexDouble(value, precision);
    const upper = contains(this.#flags, UPPERCASE);
    let hexDigits = upper ? '0X' : '0x';
    if (contains(this.#flags, ZERO_PAD)) {
      const sign = contains(this.#flags, LEADING_SPACE) || contains(this.#flags, PLUS) || negative;
      hexDigits += '0'.repeat(Math.max(0, this.#width - hex.length - (sign ? 3 : 2)));
    }
    const p = hex.indexOf('p');
    hexDigits += upper ? hex.substring(0, p).toUpperCase() : hex.substring(0, p);
    if (precision !== 0) {
      hexDigits = addZeros(hexDigits, precision);
    }
    sb += hexDigits;
    sb += upper ? 'P' : 'p';
    sb += hex.substring(p + 1);
    return sb;
  }

  /**
   * Prints a decimal of any size, for the conversion and the precision the caller names. The general conversion
   * rounds to its precision and then prints the form the size of the value chooses, with the precision that form
   * needs.
   */
  /**
   * Prints a decimal of any size, for the conversion and the precision the caller names. The general conversion
   * rounds to its precision and then prints the form the size of the value chooses, with the precision that form
   * needs.
   */
  #printDecimal(sb, value, negative, c, precision, general) {
    const alternate = contains(this.#flags, ALTERNATE);
    if (general) {
      // the general conversion rounds to its precision, then prints the plain form while the value is no smaller
      // than a hundredth and no larger than that many digits take, and the scientific form outside that
      const count = precision === -1 ? 6 : precision === 0 ? 1 : precision;
      const rounded = roundToSignificant(value, count);
      const digits = coefficientOf(rounded).length;
      // a decimal equals zero only when its scale is zero too, as BigDecimal.equals sees it
      if (rounded.value === 0n && rounded.scale === 0
        || compareToPower(rounded, -4) >= 0 && compareToPower(rounded, count) < 0) {
        const leading = -rounded.scale + digits - 1;
        return this.#printDecimal(sb, rounded, negative, 'f', count - leading - 1, false);
      }
      return this.#printDecimal(sb, rounded, negative, 'e', count - 1, false);
    }
    if (c === 'e') {
      const count = precision === -1 ? 6 : precision;
      const scale = value.scale;
      const known = precisionOf(value);
      // the digits the value already names are kept, and the rest of the precision comes as zeros; a value with
      // more digits is rounded to the precision and one leading digit
      let target;
      let zeros;
      if (count > known - 1) {
        target = known;
        zeros = count - known + 1;
      } else {
        target = count + 1;
        zeros = 0;
      }
      const rounded = roundToSignificant(value, target);
      const layout = decimalLayout(coefficientOf(rounded), rounded.scale, true);
      let mantissa = layout.mantissa;
      if ((known === 1 || !layout.dot) && (zeros > 0 || alternate)) {
        mantissa += '.';
      }
      mantissa += '0'.repeat(zeros);
      const exponent = exponentChars(layout.exponent);
      const width = this.#width === -1 ? this.#width : this.#adjustWidth(negative) - exponent.length - 1;
      sb = this.#magnitude(sb, mantissa, width);
      sb += contains(this.#flags, UPPERCASE) ? 'E' : 'e';
      sb += exponent;
      return sb;
    }
    // the plain conversion rounds away the fraction beyond the precision, then adds the zeros the precision wants
    const count = precision === -1 ? 6 : precision;
    let rounded = value;
    if (rounded.scale > count) {
      if (precisionOf(rounded) <= rounded.scale) {
        rounded = roundToScale(rounded, count);
      } else {
        rounded = roundToSignificant(rounded, precisionOf(rounded) - rounded.scale + count);
      }
    }
    const layout = decimalLayout(coefficientOf(rounded), rounded.scale, false);
    const zeros = layout.scale < count ? count - layout.scale : 0;
    let mantissa = layout.mantissa;
    if (layout.scale === 0 && (alternate || zeros > 0)) {
      mantissa += '.';
    }
    mantissa += '0'.repeat(zeros);
    return this.#magnitude(sb, mantissa, this.#adjustWidth(negative));
  }

  /**
   * Prints a date and time.
   */
  #printDateTime(arg) {
    if (arg === null) {
      return this.#printText('null');
    }
    if (!(arg instanceof Long)) {
      throw new IllegalFormatConversionException(this.#c, javaClassName(arg));
    }
    const fields = calendarFields(arg.value);
    const text = dateTimeText(this.#c, fields);
    if (text === null) {
      throw new UnknownFormatConversionException(`t${this.#c}`);
    }
    return this.#printText(text);
  }

  /**
   * The width the closing parenthesis of a negative value needs taken from it.
   */
  #adjustWidth(negative) {
    return this.#width === -1 || !negative || !contains(this.#flags, PARENTHESES)
      ? this.#width : this.#width - 1;
  }

  /**
   * Writes the sign that goes before a negative or non negative value.
   */
  #leadingSign(sb, negative) {
    if (!negative) {
      if (contains(this.#flags, PLUS)) {
        return `${sb}+`;
      }
      if (contains(this.#flags, LEADING_SPACE)) {
        return `${sb} `;
      }
      return sb;
    }
    return contains(this.#flags, PARENTHESES) ? `${sb}(` : `${sb}-`;
  }

  /**
   * Writes the parenthesis that closes a negative value.
   */
  #trailingSign(sb, negative) {
    return negative && contains(this.#flags, PARENTHESES) ? `${sb})` : sb;
  }

  /**
   * Writes the digits of a number with the grouping and the zero padding the flags give, into the text the sign
   * has already begun.
   */
  #magnitude(sb, digits, width) {
    const start = sb.length;
    const len = digits.length;
    let dot = len;
    for (let i = 0; i < len; i++) {
      if (digits.charAt(i) === '.') {
        dot = i;
        break;
      }
    }
    let grouping = contains(this.#flags, GROUP);
    let out = sb;
    for (let i = 0; i < len; i++) {
      if (i === dot) {
        out += '.';
        grouping = false;
        continue;
      }
      out += digits.charAt(i);
      if (grouping && i !== dot - 1 && (dot - i) % 3 === 1) {
        out += ',';
      }
    }
    if (width !== -1 && width > out.length && contains(this.#flags, ZERO_PAD)) {
      out = out.substring(0, start) + '0'.repeat(width - out.length) + out.substring(start);
    }
    return out;
  }
}

/** Whether a character names one of the conversions that take no argument. */
function isText(c) {
  return c === 'n' || c === '%';
}

/** The lower case of a character. */
function lower(c) {
  return String.fromCharCode(c.charCodeAt(0) + 32);
}

/** The upper case of a character. */
function upper(c) {
  return String.fromCharCode(c.charCodeAt(0) - 32);
}

/** The value the formatter reports for a number its integer cannot hold. */
const INT_MIN = -2147483648;

/**
 * Reads the digits of a number the formatter keeps in an {@code int}.
 *
 * @param {string} digits the digits
 * @returns {number} the value, or the minimum an {@code int} holds when the digits name none
 */
function readInt(digits) {
  const value = parseInt(digits);
  return Number.isSafeInteger(value) && value >= INT_MIN && value <= 2147483647 ? value : INT_MIN;
}

/**
 * Reads the argument index a specifier names, from the digits before its dollar sign.
 *
 * @param {string} digits the digits of the index
 * @returns {number} the one based index
 * @throws {IllegalFormatArgumentIndexException} for an index the formatter cannot take
 */
function readIndex(digits) {
  const index = readInt(digits);
  if (index <= 0) {
    throw new IllegalFormatArgumentIndexException(index);
  }
  return index;
}

/**
 * Reads the width a specifier names.
 *
 * @param {string} digits the digits of the width
 * @returns {number} the width
 * @throws {IllegalFormatWidthException} for a width the formatter cannot take
 */
function readWidth(digits) {
  const width = readInt(digits);
  if (width < 0) {
    throw new IllegalFormatWidthException(width);
  }
  return width;
}

/**
 * Reads the precision a specifier names.
 *
 * @param {string} digits the digits of the precision
 * @returns {number} the precision
 * @throws {IllegalFormatPrecisionException} for a precision the formatter cannot take
 */
function readPrecision(digits) {
  const precision = readInt(digits);
  if (precision < 0) {
    throw new IllegalFormatPrecisionException(precision);
  }
  return precision;
}

/**
 * Reads the flags a specifier names, in the order the format string gives them.
 *
 * @param {string} text the characters of the flags
 * @returns {number} the bits of the flags
 * @throws {UnknownFormatFlagsException} for a character that is not a flag
 * @throws {DuplicateFormatFlagsException} for a flag that appears twice
 */
function readFlags(text) {
  let flags = 0;
  for (const c of text) {
    const bit = FLAG_BITS.get(c);
    if (bit === undefined) {
      throw new UnknownFormatFlagsException(c);
    }
    if (contains(flags, bit)) {
      throw new DuplicateFormatFlagsException(c);
    }
    flags |= bit;
  }
  return flags;
}

/*
 * The printing of a floating point number of the runtime, on the digits its shortest representation gives.
 */

/**
 * Answers the digits a value rounds to, with the decimal exponent of its first digit.
 *
 * @param {number} value the absolute value
 * @param {number} significant the number of digits to keep, which may be zero or negative for a value that
 *        rounds to zero
 * @returns {{digits: string, exponent: number}} the digits and the exponent, where the value rounded is
 *         {@code 0.digits * 10 ^ exponent}
 */
function roundDigits(value, significant) {
  const shortest = shortestDigits(value, v => v);
  const digits = shortest.digits;
  const exponent = shortest.exponent;
  if (significant < 0) {
    return { digits: '0', exponent: 1 };
  }
  if (significant === 0) {
    return digits.charAt(0) >= '5' ? { digits: '1', exponent: exponent + 1 } : { digits: '0', exponent: 1 };
  }
  if (significant >= digits.length) {
    return { digits: digits.padEnd(significant, '0'), exponent };
  }
  const head = digits.substring(0, significant);
  if (digits.charAt(significant) < '5') {
    return { digits: head, exponent };
  }
  const rounded = increment(head);
  if (rounded.length > head.length) {
    return { digits: `1${'0'.repeat(significant - 1)}`, exponent: exponent + 1 };
  }
  return { digits: rounded, exponent };
}

/**
 * Adds one to a string of digits.
 */
function increment(digits) {
  let result = '';
  let carry = 1;
  for (let i = digits.length - 1; i >= 0; i--) {
    const sum = digits.charCodeAt(i) - 48 + carry;
    result = String.fromCharCode(48 + sum % 10) + result;
    carry = sum >= 10 ? 1 : 0;
  }
  return carry === 1 ? `1${result}` : result;
}

/**
 * Answers the digits of a value with the point the plain form puts between them.
 *
 * @param {string} digits the digits of the value
 * @param {number} exponent the decimal exponent of the first digit, where the value is
 *        {@code 0.digits * 10 ^ exponent}
 * @returns {string} the digits with the point, or without one when the value has no fraction
 */
function plainChars(digits, exponent) {
  if (exponent >= digits.length) {
    return digits + '0'.repeat(exponent - digits.length);
  }
  if (exponent > 0) {
    return `${digits.substring(0, exponent)}.${digits.substring(exponent)}`;
  }
  return `0.${'0'.repeat(-exponent)}${digits}`;
}

/**
 * Answers the digits of a value with the fraction a precision asks for, adding the point when there is none.
 *
 * @param {string} digits the digits with the point they already have
 * @param {number} precision the number of digits after the point
 * @returns {string} the digits with the fraction of the precision
 */
function addZeros(digits, precision) {
  const len = digits.length;
  let dot = -1;
  for (let i = 0; i < len; i++) {
    if (digits.charAt(i) === '.') {
      dot = i;
      break;
    }
  }
  const noDot = dot === -1;
  const fraction = noDot ? 0 : len - dot - 1;
  if (fraction === precision) {
    return digits;
  }
  return `${noDot ? `${digits}.` : digits}${'0'.repeat(Math.max(0, precision - fraction))}`;
}

/**
 * Answers the characters of the exponent of a scientific form, with the sign and at least two digits.
 *
 * @param {number} exponent the exponent of the first digit
 * @returns {string} the characters that follow the character of the conversion
 */
function exponentChars(exponent) {
  const magnitude = Math.abs(exponent);
  return `${exponent < 0 ? '-' : '+'}${String(magnitude).padStart(2, '0')}`;
}

/**
 * Answers the hexadecimal form of a floating point number, without the {@code 0x} the specifier writes.
 *
 * @param {number} value the absolute value
 * @param {number} precision the number of digits after the point
 * @returns {string} the digits, the point and the binary exponent
 */
function hexDouble(value, precision) {
  if (!Number.isFinite(value) || value === 0 || precision === 0 || precision >= 13) {
    return doubleToHexString(value).substring(2);
  }
  const subnormal = Math.log2(value) === -1023 || exponentOfDouble(value) === -1023;
  let scaled = value;
  if (subnormal) {
    scaled = value * 2 ** 54;
  }
  const significandBits = 1 + 4 * precision;
  const shift = 53 - significandBits;
  let bits = doubleToBits(scaled);
  const sign = bits & 0x8000000000000000n;
  const masked = bits & 0x7fffffffffffffffn;
  let top = masked >> BigInt(shift);
  const bottom = bits & ((1n << BigInt(shift)) - 1n);
  const even = (top & 1n) === 0n;
  const roundBit = (bottom & (1n << BigInt(shift - 1))) !== 0n;
  const sticky = shift > 1 && (bottom & ((1n << BigInt(shift - 1)) - 1n)) !== 0n;
  if (roundBit && (sticky || !even)) {
    top += 1n;
  }
  bits = sign | (top << BigInt(shift));
  const rounded = bitsToDouble(bits);
  if (!Number.isFinite(rounded)) {
    return '1.0p1024';
  }
  const s = doubleToHexString(rounded).substring(2);
  if (!subnormal) {
    return s;
  }
  const p = s.indexOf('p');
  return `${s.substring(0, p)}p${Number(s.substring(p + 1)) - 54}`;
}

/** The unbiased exponent of a double, as {@code Math.getExponent} gives it. */
function exponentOfDouble(value) {
  const biased = Number((doubleToBits(value) & 0x7ff0000000000000n) >> 52n);
  return biased === 0 ? -1023 : biased - 1023;
}

/** The bits of a double. */
function doubleToBits(value) {
  const buffer = new ArrayBuffer(8);
  new DataView(buffer).setFloat64(0, value);
  return new DataView(buffer).getBigUint64(0);
}

/** The double of the bits. */
function bitsToDouble(bits) {
  const buffer = new ArrayBuffer(8);
  new DataView(buffer).setBigUint64(0, bits);
  return new DataView(buffer).getFloat64(0);
}

/**
 * Answers the hexadecimal form of a floating point number, as {@code Double.toHexString} writes it.
 *
 * @param {number} value the value
 * @returns {string} the form with the {@code 0x} prefix
 */
function doubleToHexString(value) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (!Number.isFinite(value)) {
    return value < 0 ? '-Infinity' : 'Infinity';
  }
  const sign = value < 0 || Object.is(value, -0) ? '-' : '';
  const magnitude = Math.abs(value);
  if (magnitude === 0) {
    return `${sign}0x0.0p0`;
  }
  const bits = doubleToBits(magnitude);
  const biased = Number((bits & 0x7ff0000000000000n) >> 52n);
  const fraction = bits & 0x000fffffffffffffn;
  let digits = fraction.toString(16).padStart(13, '0');
  while (digits.length > 1 && digits.endsWith('0')) {
    digits = digits.substring(0, digits.length - 1);
  }
  if (biased === 0) {
    return `${sign}0x0.${digits}p-1022`;
  }
  return `${sign}0x1.${digits}p${biased - 1023}`;
}

/**
 * Answers the hexadecimal form of an {@code int}, as {@code Integer.toHexString} writes it.
 *
 * @param {number} value the value
 * @returns {string} the digits, without a sign
 */
function toHex(value) {
  return BigInt.asUintN(32, BigInt(value)).toString(16);
}

/**
 * Answers the hash code of a value, as the class of the value computes it.
 *
 * @param {*} value the value
 * @returns {number} the hash code
 */
function hashCodeOf(value) {
  if (typeof value === 'string') {
    let hash = 0;
    for (let i = 0; i < value.length; i++) {
      hash = Math.imul(31, hash) + value.charCodeAt(i) | 0;
    }
    return hash;
  }
  if (typeof value === 'boolean') {
    return value ? 1231 : 1237;
  }
  return value.hashCode();
}

/*
 * The printing of a decimal of any size.
 */

/**
 * Rounds a decimal to a number of significant digits, the way {@code BigDecimal.round} rounds half up.
 *
 * @param {BigDecimal} value the value
 * @param {number} precision the number of significant digits
 * @returns {BigDecimal} the rounded value
 */
/**
 * Rounds a decimal to a number of significant digits, the way a {@code MathContext} rounds half up.
 *
 * @param {BigDecimal} value the value
 * @param {number} precision the number of significant digits to keep
 * @returns {BigDecimal} the rounded value
 */
function roundToSignificant(value, precision) {
  const negative = value.value < 0n;
  const magnitude = negative ? -value.value : value.value;
  if (magnitude === 0n) {
    return value;
  }
  const digits = magnitude.toString().length;
  if (digits <= precision) {
    return value;
  }
  const drop = digits - precision;
  const divisor = 10n ** BigInt(drop);
  let rounded = magnitude / divisor;
  if (magnitude % divisor * 2n >= divisor) {
    rounded += 1n;
  }
  // a rounding that carries into a new digit, as 99.5 does, needs one scale less
  const scale = value.scale - drop + (rounded.toString().length > precision ? 1 : 0);
  return new BigDecimal(negative ? -rounded : rounded, scale);
}

/*
 * The layout of a decimal, on the digits Java's Formatter lays it out from.
 */

/**
 * Answers the mantissa, the point, the scale and the exponent of a decimal in one of the two forms Java's
 * {@code Formatter} lays a decimal out in.
 *
 * @param {string} digits the digits of the coefficient, without a sign
 * @param {number} scale the scale the coefficient counts
 * @param {boolean} scientific whether the scientific form is wanted
 * @returns {{mantissa: string, dot: boolean, scale: number, exponent: number}} the layout
 */
function decimalLayout(digits, scale, scientific) {
  const length = digits.length;
  const mantissa = [];
  let dot = false;
  let plainScale = scale;
  let exponent = 0;
  if (scale === 0) {
    if (length > 1) {
      mantissa.push(digits.charAt(0));
      if (scientific) {
        mantissa.push('.', digits.substring(1));
        dot = true;
        exponent = length - 1;
      } else {
        mantissa.push(digits.substring(1));
      }
    } else {
      mantissa.push(digits);
    }
    return { mantissa: mantissa.join(''), dot, scale: plainScale, exponent };
  }
  if (!scientific) {
    if (scale >= length) {
      mantissa.push(`0.${'0'.repeat(scale - length)}`, digits);
      dot = true;
    } else if (scale > 0) {
      mantissa.push(digits.substring(0, length - scale), '.', digits.substring(length - scale));
      dot = true;
    } else {
      mantissa.push(digits);
      if (digits !== '0') {
        mantissa.push('0'.repeat(-scale));
      }
      plainScale = 0;
    }
    return { mantissa: mantissa.join(''), dot, scale: plainScale, exponent };
  }
  mantissa.push(digits.charAt(0));
  if (length > 1) {
    mantissa.push('.', digits.substring(1));
    dot = true;
  }
  return { mantissa: mantissa.join(''), dot, scale: plainScale, exponent: -scale + length - 1 };
}

/**
 * Answers the digits of a decimal's coefficient, without the sign.
 *
 * @param {BigDecimal} value the decimal
 * @returns {string} the digits
 */
function coefficientOf(value) {
  return (value.value < 0n ? -value.value : value.value).toString();
}

/**
 * Answers the number of digits a decimal's coefficient has, one for zero, as {@code BigDecimal.precision} does.
 *
 * @param {BigDecimal} value the decimal
 * @returns {number} the number of digits
 */
function precisionOf(value) {
  return Math.max(coefficientOf(value).length, 1);
}

/**
 * Compares a decimal with the power of ten a scale names.
 *
 * @param {BigDecimal} value the decimal
 * @param {number} scale the scale of the power of ten to compare with
 * @returns {number} a negative number, zero or a positive number as the value is less, equal or greater
 */
function compareToPower(value, scale) {
  // the value is unscaled * 10 ^ -valueScale, so comparing with 10 ^ scale clears the powers of ten between them
  const power = scale + value.scale;
  const left = power >= 0 ? value.value : value.value * 10n ** BigInt(-power);
  const right = power >= 0 ? 10n ** BigInt(power) : 1n;
  return left < right ? -1 : left > right ? 1 : 0;
}

/**
 * Rounds a decimal to a scale, the way {@code BigDecimal.setScale} rounds half up.
 *
 * @param {BigDecimal} value the value
 * @param {number} scale the scale to round to
 * @returns {BigDecimal} the rounded value
 */
function roundToScale(value, scale) {
  if (value.scale === scale) {
    return value;
  }
  if (value.scale < scale) {
    return new BigDecimal(value.value * 10n ** BigInt(scale - value.scale), scale);
  }
  const divisor = 10n ** BigInt(value.scale - scale);
  const negative = value.value < 0n;
  const magnitude = negative ? -value.value : value.value;
  let rounded = magnitude / divisor;
  if (magnitude % divisor * 2n >= divisor) {
    rounded += 1n;
  }
  return new BigDecimal(negative ? -rounded : rounded, scale);
}

/*
 * The printing of a date and time.
 */

/** The short names of the months, in the order the year numbers them. */
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** The long names of the months, in the order the year numbers them. */
const LONG_MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September',
  'October', 'November', 'December'];

/** The short names of the days of the week, in the order the week numbers them from Sunday. */
const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

/** The long names of the days of the week, in the order the week numbers them from Sunday. */
const LONG_WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

/**
 * Answers the text the conversion of a date and time writes for the fields of a value, or {@code null} when the
 * conversion names none.
 *
 * @param {string} c the conversion character, in the case the format string gives it
 * @param {Object} fields the fields of the value, as {@link calendarFields} answers them
 * @returns {string} the text, or {@code null}
 */
export function dateTimeText(c, fields) {
  const hour12 = fields.hour % 12 === 0 ? 12 : fields.hour % 12;
  const two = value => String(value).padStart(2, '0');
  switch (c) {
    case 'H': return two(fields.hour);
    case 'I': return two(hour12);
    case 'k': return String(fields.hour);
    case 'l': return String(hour12);
    case 'M': return two(fields.minute);
    case 'S': return two(fields.second);
    case 'L': return String(fields.millisecond).padStart(3, '0');
    case 'N': return `${String(fields.millisecond).padStart(3, '0')}000000`;
    case 'p': return fields.hour < 12 ? 'am' : 'pm';
    case 'Z': return 'UTC';
    case 's': return String(fields.millis / 1000n);
    case 'Q': return String(fields.millis);
    case 'B': return LONG_MONTHS[fields.month];
    case 'A': return LONG_WEEKDAYS[fields.dayOfWeek];
    case 'a': return WEEKDAYS[fields.dayOfWeek];
    case 'b': case 'h': return MONTHS[fields.month];
    case 'C': return two(Math.trunc(fields.year / 100));
    case 'Y': return String(fields.year).padStart(4, '0');
    case 'y': return two(fields.year % 100);
    case 'j': return String(fields.dayOfYear).padStart(3, '0');
    case 'm': return two(fields.month + 1);
    case 'd': return two(fields.day);
    case 'e': return String(fields.day);
    case 'R': return `${two(fields.hour)}:${two(fields.minute)}`;
    case 'T': return `${two(fields.hour)}:${two(fields.minute)}:${two(fields.second)}`;
    case 'r': return `${two(hour12)}:${two(fields.minute)}:${two(fields.second)} `
      + `${fields.hour < 12 ? 'AM' : 'PM'}`;
    case 'D': return `${two(fields.month + 1)}/${two(fields.day)}/${two(fields.year % 100)}`;
    case 'F': return `${String(fields.year).padStart(4, '0')}-${two(fields.month + 1)}-${two(fields.day)}`;
    case 'c': return `${WEEKDAYS[fields.dayOfWeek]} ${MONTHS[fields.month]} ${two(fields.day)} `
      + `${two(fields.hour)}:${two(fields.minute)}:${two(fields.second)} UTC `
      + `${String(fields.year).padStart(4, '0')}`;
    default: return null;
  }
}

/*
 * The driver of a format string.
 */

/** Whether a character is one the formatter takes as a flag. */
function isFlag(c) {
  return FLAG_BITS.has(c);
}

/** Whether a character is one the parser of a format string takes as a conversion. */
function isAnyConversion(c) {
  return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c === '%';
}

/**
 * Reads the specifier the format string begins at the index of its percent sign, or answers that it names none.
 *
 * @param {string} s the format string
 * @param {number} percent the index of the percent sign
 * @returns {Specifier} the specifier, or {@code null} when the characters after the percent sign name none
 */
export function readSpecifier(s, percent) {
  const max = s.length;
  const start = percent + 1;
  const first = s.charAt(start);
  let c = first;
  let off = start;
  let argSize = 0;
  // the digits of an argument index, taken when a dollar sign follows them
  let i = off;
  while (i < max && isDigit(s.charAt(i))) {
    i++;
  }
  if (i !== off && s.charAt(i) === '$') {
    i++;
    if (i < max) {
      c = s.charAt(i);
    }
    argSize = i - off;
    off = i;
  } else {
    c = first;
  }
  // the flags
  i = off;
  while (i < max) {
    c = s.charAt(i);
    if (!isFlag(c)) {
      break;
    }
    i++;
  }
  const flagSize = i - off;
  off = i;
  // the digits of a width
  i = off;
  while (i < max) {
    c = s.charAt(i);
    if (!isDigit(c)) {
      break;
    }
    i++;
  }
  const widthSize = i - off;
  off = i;
  // the digits of a precision, after the point
  let precisionSize = 0;
  if (c === '.') {
    i = off + 1;
    off = i;
    while (i < max) {
      c = s.charAt(i);
      if (!isDigit(c)) {
        break;
      }
      i++;
    }
    if (i === off) {
      return null;
    }
    precisionSize = i - off + 1;
    off = i;
  }
  // the conversion, with the character of a date and time before it
  let dateChar = 0;
  let conversionSize = 0;
  if (c === 't' || c === 'T') {
    if (off + 1 < max && isAnyConversion(s.charAt(off + 1))) {
      dateChar = c;
      c = s.charAt(off + 1);
      conversionSize = 2;
      off += 2;
    }
  } else if (isAnyConversion(c)) {
    conversionSize = 1;
    off += 1;
  }
  if (argSize + flagSize + widthSize + precisionSize + (dateChar === 0 ? 0 : 1) + conversionSize === 0) {
    return null;
  }
  return Specifier.read(s, start, argSize, flagSize, widthSize, precisionSize, dateChar, c);
}

/**
 * Formats a format string with arguments, the way Java's {@code String.format} does.
 *
 * @param {string} formatString the format string
 * @param {Array} args the arguments
 * @returns {string} the formatted text
 */
export function format(formatString, args) {
  // the whole format string is parsed before any of it is written, so an error it holds is reported wherever
  // it comes, before an argument another specifier wants is missed
  const pieces = [];
  let i = 0;
  const max = formatString.length;
  while (i < max) {
    const percent = formatString.indexOf('%', i);
    if (percent < 0) {
      pieces.push(formatString.substring(i));
      break;
    }
    pieces.push(formatString.substring(i, percent));
    if (percent === max - 1) {
      throw new UnknownFormatConversionException('%');
    }
    const specifier = readSpecifier(formatString, percent);
    if (specifier === null) {
      throw new UnknownFormatConversionException(formatString.charAt(percent + 1));
    }
    pieces.push(specifier);
    i = percent + 1 + specifier.length;
  }
  // the arguments are taken in the order the ordinary specifiers appear, the one a specifier names, and the one
  // the last specifier took when it asks for it
  const out = [];
  let last = -1;
  let ordinary = 0;
  for (const piece of pieces) {
    if (typeof piece === 'string') {
      out.push(piece);
      continue;
    }
    if (piece.index === NONE) {
      out.push(piece.print(null));
      continue;
    }
    let index;
    if (piece.index === PREVIOUS) {
      if (last < 0) {
        throw new MissingFormatArgumentException(piece.toString());
      }
      index = last;
    } else if (piece.index === ORDINARY) {
      index = ordinary;
      if (index >= args.length) {
        throw new MissingFormatArgumentException(piece.toString());
      }
      ordinary++;
    } else {
      index = piece.index - 1;
      if (index >= args.length) {
        throw new MissingFormatArgumentException(piece.toString());
      }
    }
    last = index;
    out.push(piece.print(args[index]));
  }
  return out.join('');
}
