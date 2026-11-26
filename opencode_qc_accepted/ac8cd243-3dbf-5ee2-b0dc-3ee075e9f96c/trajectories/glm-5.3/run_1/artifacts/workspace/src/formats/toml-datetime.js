/**
 * The TOML datetime parser, a port of the `toml_datetime` crate's
 * `Datetime::from_str`.
 *
 * The document builder reports the parse error verbatim, so a datetime in the
 * file is validated the moment it is read.
 * @module toml-datetime
 */

/** @enum {string} */
const TokenKind = {
  Digits: 'Digits',
  Dash: 'Dash',
  Colon: 'Colon',
  Dot: 'Dot',
  T: 'T',
  Space: 'Space',
  Z: 'Z',
  Plus: 'Plus',
  Unknown: 'Unknown',
};

/**
 * A token of a datetime.
 * @typedef {{kind: string, raw: string}} Token
 */

/**
 * The error of a datetime that does not parse.
 */
class DatetimeParseError extends Error {}

/**
 * Build a datetime parse error.
 * @param {string} [what] - The part of the datetime that failed.
 * @param {string} [expected] - What was expected instead.
 * @returns {DatetimeParseError} The error.
 */
function fail(what, expected) {
  let message = 'invalid datetime';
  if (what !== undefined) {
    message = `invalid ${what}`;
  }
  if (expected !== undefined) {
    message += `, expected ${expected}`;
  }
  return new DatetimeParseError(message);
}

/**
 * Check that a token has a kind.
 * @param {Token} token - The token to check.
 * @param {string} kind - The expected kind.
 * @returns {void}
 * @throws {DatetimeParseError} When the token has another kind.
 */
function expectKind(token, kind) {
  if (token.kind !== kind) {
    throw fail();
  }
}

/**
 * The lexer of a datetime.
 */
class Lexer {
  /**
   * Create a lexer.
   * @param {string} input - The datetime text.
   */
  constructor(input) {
    this.stream = input;
  }

  /**
   * The next token, or null at the end.
   * @returns {Token | null} The token.
   */
  next() {
    if (this.stream.length === 0) {
      return null;
    }
    const first = this.stream[0];
    let kind;
    let end;
    if (first >= '0' && first <= '9') {
      kind = TokenKind.Digits;
      end = this.stream.length;
      for (let i = 0; i < this.stream.length; i++) {
        if (this.stream[i] < '0' || this.stream[i] > '9') {
          end = i;
          break;
        }
      }
    } else if (first === '-') {
      kind = TokenKind.Dash;
      end = 1;
    } else if (first === ':') {
      kind = TokenKind.Colon;
      end = 1;
    } else if (first === 'T' || first === 't') {
      kind = TokenKind.T;
      end = 1;
    } else if (first === ' ') {
      kind = TokenKind.Space;
      end = 1;
    } else if (first === 'Z' || first === 'z') {
      kind = TokenKind.Z;
      end = 1;
    } else if (first === '+') {
      kind = TokenKind.Plus;
      end = 1;
    } else if (first === '.') {
      kind = TokenKind.Dot;
      end = 1;
    } else {
      kind = TokenKind.Unknown;
      end = this.stream.length;
    }
    const raw = this.stream.slice(0, end);
    this.stream = this.stream.slice(end);
    return { kind, raw };
  }

  /**
   * The next token without consuming it.
   * @returns {Token | null} The token.
   */
  peek() {
    const save = this.stream;
    const token = this.next();
    this.stream = save;
    return token;
  }

  /**
   * Restart the lexer at another input.
   * @param {string} input - The datetime text.
   * @returns {void}
   */
  reset(input) {
    this.stream = input;
  }

  /**
   * The rest of the input, if it is not empty.
   * @returns {Token | null} The unknown token.
   */
  unknown() {
    if (this.stream.length === 0) {
      return null;
    }
    const raw = this.stream;
    this.stream = '';
    return { kind: TokenKind.Unknown, raw };
  }
}

/**
 * Parse a datetime the way `toml_datetime` does.
 * @param {string} date - The datetime text.
 * @returns {void}
 * @throws {DatetimeParseError} When the datetime does not parse.
 */
export function parseDatetime(date) {
  const lexer = new Lexer(date);
  const digits = lexer.next();
  if (digits === null) {
    throw fail(undefined, 'year or hour');
  }
  expectKind(digits, TokenKind.Digits);
  let sep = lexer.next();
  if (sep === null) {
    throw fail(undefined, '`-` (YYYY-MM) or `:` (HH:MM)');
  }
  const result = { date: false, time: false, offset: false };
  if (sep.kind === TokenKind.Dash) {
    const year = digits;
    let month = lexer.next();
    if (month === null) {
      throw fail('date', 'month');
    }
    expectKind(month, TokenKind.Digits);
    sep = lexer.next();
    if (sep === null) {
      throw fail('date', '`-` (MM-DD)');
    }
    expectKind(sep, TokenKind.Dash);
    const day = lexer.next();
    if (day === null) {
      throw fail('date', 'day');
    }
    expectKind(day, TokenKind.Digits);

    if (year.raw.length !== 4) {
      throw fail('date', 'a four-digit year (YYYY)');
    }
    if (month.raw.length !== 2) {
      throw fail('date', 'a two-digit month (MM)');
    }
    if (day.raw.length !== 2) {
      throw fail('date', 'a two-digit day (DD)');
    }
    const monthValue = Number.parseInt(month.raw, 10);
    const dayValue = Number.parseInt(day.raw, 10);
    const yearValue = Number.parseInt(year.raw, 10);
    if (monthValue < 1 || monthValue > 12) {
      throw fail('date', 'month between 01 and 12');
    }
    const isLeapYear = yearValue % 4 === 0 && (yearValue % 100 !== 0 || yearValue % 400 === 0);
    let maxDaysInMonth;
    let expectedDay;
    if (monthValue === 2 && isLeapYear) {
      maxDaysInMonth = 29;
      expectedDay = 'day between 01 and 29';
    } else if (monthValue === 2) {
      maxDaysInMonth = 28;
      expectedDay = 'day between 01 and 28';
    } else if (monthValue === 4 || monthValue === 6 || monthValue === 9 || monthValue === 11) {
      maxDaysInMonth = 30;
      expectedDay = 'day between 01 and 30';
    } else {
      maxDaysInMonth = 31;
      expectedDay = 'day between 01 and 31';
    }
    if (dayValue < 1 || dayValue > maxDaysInMonth) {
      throw fail('date', expectedDay);
    }
    result.date = true;
  } else if (sep.kind === TokenKind.Colon) {
    // A local time starts over at the beginning of the text.
    lexer.reset(date);
  }

  // Next parse the "partial-time" if available.
  let partialTime;
  if (result.date) {
    const sepToken = lexer.next();
    if (sepToken === null) {
      partialTime = false;
    } else if (sepToken.kind === TokenKind.T || sepToken.kind === TokenKind.Space) {
      partialTime = true;
    } else {
      throw fail('date-time', '`T` between date and time');
    }
  } else {
    partialTime = true;
  }

  if (partialTime) {
    const hour = lexer.next();
    if (hour === null) {
      throw fail('time', 'hour');
    }
    if (hour.kind !== TokenKind.Digits) {
      throw fail('time', 'hour');
    }
    let sepToken = lexer.next();
    if (sepToken === null) {
      throw fail('time', '`:` (HH:MM)');
    }
    if (sepToken.kind !== TokenKind.Colon) {
      throw fail('time', '`:` (HH:MM)');
    }
    const minute = lexer.next();
    if (minute === null) {
      throw fail('time', 'minute');
    }
    if (minute.kind !== TokenKind.Digits) {
      throw fail('time', 'minute');
    }
    let second = null;
    const peek = lexer.peek();
    if (peek !== null && peek.kind === TokenKind.Colon) {
      sepToken = lexer.next();
      expectKind(sepToken, TokenKind.Colon);
      second = lexer.next();
      if (second === null) {
        throw fail('time', 'second');
      }
      if (second.kind !== TokenKind.Digits) {
        throw fail('time', 'second');
      }
    }
    let nanosecond = null;
    if (second !== null) {
      const peekDot = lexer.peek();
      if (peekDot !== null && peekDot.kind === TokenKind.Dot) {
        sepToken = lexer.next();
        expectKind(sepToken, TokenKind.Dot);
        nanosecond = lexer.next();
        if (nanosecond === null) {
          throw fail('time', 'nanosecond');
        }
        if (nanosecond.kind !== TokenKind.Digits) {
          throw fail('time', 'nanosecond');
        }
      }
    }

    if (hour.raw.length !== 2) {
      throw fail('time', 'a two-digit hour (HH)');
    }
    if (minute.raw.length !== 2) {
      throw fail('time', 'a two-digit minute (MM)');
    }
    if (second !== null && second.raw.length !== 2) {
      throw fail('time', 'a two-digit second (SS)');
    }
    const hourValue = Number.parseInt(hour.raw, 10);
    const minuteValue = Number.parseInt(minute.raw, 10);
    const secondValue = second === null ? 0 : Number.parseInt(second.raw, 10);
    if (hourValue > 23) {
      throw fail('time', 'hour between 00 and 23');
    }
    if (minuteValue > 59) {
      throw fail('time', 'minute between 00 and 59');
    }
    if (secondValue > 60) {
      throw fail('time', 'second between 00 and 60');
    }
    if (nanosecond !== null && nanosecondsOf(nanosecond.raw) > 999999999) {
      throw fail('time', 'nanoseconds overflowed');
    }
    result.time = true;
  }

  // And finally, parse the offset.
  if (result.date && result.time) {
    const token = lexer.next();
    if (token !== null && token.kind === TokenKind.Z) {
      result.offset = true;
    } else if (token !== null && (token.kind === TokenKind.Plus || token.kind === TokenKind.Dash)) {
      const sign = token.kind === TokenKind.Plus ? 1 : -1;
      const hours = lexer.next();
      if (hours === null) {
        throw fail('offset', 'hour');
      }
      if (hours.kind !== TokenKind.Digits) {
        throw fail('offset', 'hour');
      }
      let sepToken = lexer.next();
      if (sepToken === null) {
        throw fail('offset', '`:` (HH:MM)');
      }
      if (sepToken.kind !== TokenKind.Colon) {
        throw fail('offset', '`:` (HH:MM)');
      }
      const minutes = lexer.next();
      if (minutes === null) {
        throw fail('offset', 'minute');
      }
      if (minutes.kind !== TokenKind.Digits) {
        throw fail('offset', 'minute');
      }
      if (hours.raw.length !== 2) {
        throw fail('offset', 'a two-digit hour (HH)');
      }
      if (minutes.raw.length !== 2) {
        throw fail('offset', 'a two-digit minute (MM)');
      }
      const hoursValue = Number.parseInt(hours.raw, 10);
      const minutesValue = Number.parseInt(minutes.raw, 10);
      if (hoursValue > 23) {
        throw fail('offset', 'hours between 00 and 23');
      }
      if (minutesValue > 59) {
        throw fail('offset', 'minutes between 00 and 59');
      }
      const totalMinutes = sign * (hoursValue * 60 + minutesValue);
      if (totalMinutes < -24 * 60 || totalMinutes > 24 * 60) {
        throw fail('offset');
      }
      result.offset = true;
    } else if (token !== null) {
      throw fail('offset', '`Z`, +OFFSET, -OFFSET');
    }
  }

  if (lexer.unknown() !== null) {
    throw fail();
  }
}

/**
 * The nanoseconds of a fraction.
 * @param {string} input - The fraction digits.
 * @returns {number} The nanoseconds.
 */
function nanosecondsOf(input) {
  let nanosecond = 0;
  for (let i = 0; i < input.length; i++) {
    if (i < 9) {
      nanosecond += 10 ** (8 - i) * Number.parseInt(input[i], 10);
    }
  }
  return nanosecond;
}
