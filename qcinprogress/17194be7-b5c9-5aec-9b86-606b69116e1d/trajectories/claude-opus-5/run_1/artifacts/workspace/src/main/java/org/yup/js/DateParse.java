/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

/**
 * {@code Date.parse}: the ES5 date-time format, and the legacy format the JavaScript engine accepts
 * beside it. The local time zone is UTC, so no offset is applied for a time without one.
 */
final class DateParse {
  private DateParse() {}

  private static final int NONE = Integer.MIN_VALUE;
  private static final int MAX_SIGNIFICANT_DIGITS = 9;

  // Token kinds.
  private static final int EOS = 0;
  private static final int NUMBER = 1;
  private static final int SYMBOL = 2;
  private static final int KEYWORD = 3;
  private static final int WHITESPACE = 4;
  private static final int UNKNOWN = 5;
  private static final int INVALID = 6;

  // Keyword types.
  private static final int KEYWORD_INVALID = 0;
  private static final int MONTH_NAME = 1;
  private static final int AM_PM = 2;
  private static final int TIME_ZONE_NAME = 3;
  private static final int TIME_SEPARATOR = 4;

  private static final Object[][] KEYWORDS = {
    {"jan", MONTH_NAME, 1}, {"feb", MONTH_NAME, 2}, {"mar", MONTH_NAME, 3},
    {"apr", MONTH_NAME, 4}, {"may", MONTH_NAME, 5}, {"jun", MONTH_NAME, 6},
    {"jul", MONTH_NAME, 7}, {"aug", MONTH_NAME, 8}, {"sep", MONTH_NAME, 9},
    {"oct", MONTH_NAME, 10}, {"nov", MONTH_NAME, 11}, {"dec", MONTH_NAME, 12},
    {"am\0", AM_PM, 0}, {"pm\0", AM_PM, 12},
    {"ut\0", TIME_ZONE_NAME, 0}, {"utc", TIME_ZONE_NAME, 0}, {"z\0\0", TIME_ZONE_NAME, 0},
    {"gmt", TIME_ZONE_NAME, 0}, {"cdt", TIME_ZONE_NAME, -5}, {"cst", TIME_ZONE_NAME, -6},
    {"edt", TIME_ZONE_NAME, -4}, {"est", TIME_ZONE_NAME, -5}, {"mdt", TIME_ZONE_NAME, -6},
    {"mst", TIME_ZONE_NAME, -7}, {"pdt", TIME_ZONE_NAME, -7}, {"pst", TIME_ZONE_NAME, -8},
    {"t\0\0", TIME_SEPARATOR, 0},
  };

  private static final class Token {
    int kind;
    int number;
    int length;
    char symbol;
    int keywordType;
    int keywordValue;

    boolean isNumber() {
      return kind == NUMBER;
    }

    boolean isFixedLengthNumber(int digits) {
      return kind == NUMBER && length == digits;
    }

    boolean isSymbol(char c) {
      return kind == SYMBOL && symbol == c;
    }

    boolean isAsciiSign() {
      return kind == SYMBOL && (symbol == '+' || symbol == '-');
    }

    int asciiSign() {
      return symbol == '-' ? -1 : 1;
    }

    boolean isKeywordType(int type) {
      return kind == KEYWORD && keywordType == type;
    }

    /** The one-letter {@code Z} time zone. */
    boolean isKeywordZ() {
      return kind == KEYWORD && keywordType == TIME_ZONE_NAME && length == 1 && keywordValue == 0;
    }
  }

  /** Reads characters and composes the tokens of a date string. */
  private static final class Scanner {
    private final String input;
    private int position;
    private Token next;

    Scanner(String input) {
      this.input = input;
      this.next = scan();
    }

    Token peek() {
      return next;
    }

    Token next() {
      Token current = next;
      next = scan();
      return current;
    }

    boolean skipSymbol(char symbol) {
      if (next.isSymbol(symbol)) {
        next();
        return true;
      }
      return false;
    }

    private boolean isEnd() {
      return position >= input.length();
    }

    private char current() {
      return input.charAt(position);
    }

    private Token scan() {
      Token token = new Token();
      if (isEnd()) {
        token.kind = EOS;
        return token;
      }
      int start = position;
      char c = current();
      if (c >= '0' && c <= '9') {
        token.kind = NUMBER;
        token.number = readUnsignedNumeral();
        token.length = position - start;
        return token;
      }
      if (c == ':' || c == '-' || c == '+' || c == '.' || c == ')') {
        position++;
        token.kind = SYMBOL;
        token.symbol = c;
        return token;
      }
      if (c >= 'A' && !isWhitespace(c)) {
        StringBuilder prefix = new StringBuilder();
        int length = 0;
        while (!isEnd() && current() >= 'A' && !isWhitespace(current())) {
          if (length < 3) prefix.append((char) (current() | 0x20));
          length++;
          position++;
        }
        while (prefix.length() < 3) prefix.append('\0');
        token.kind = KEYWORD;
        token.length = length;
        lookup(prefix.toString(), length, token);
        return token;
      }
      if (isWhitespace(c)) {
        while (!isEnd() && isWhitespace(current())) position++;
        token.kind = WHITESPACE;
        token.length = position - start;
        return token;
      }
      if (c == '(') {
        int balance = 0;
        do {
          if (current() == ')') {
            balance--;
          } else if (current() == '(') {
            balance++;
          }
          position++;
        } while (balance > 0 && !isEnd());
        token.kind = UNKNOWN;
        return token;
      }
      position++;
      token.kind = UNKNOWN;
      return token;
    }

    private int readUnsignedNumeral() {
      int value = 0;
      int digits = 0;
      while (!isEnd() && current() == '0') position++;
      while (!isEnd() && digits < MAX_SIGNIFICANT_DIGITS && isDigit(current())) {
        value = value * 10 + (current() - '0');
        digits++;
        position++;
      }
      while (!isEnd() && isDigit(current())) position++;
      return value;
    }
  }

  private static void lookup(String prefix, int length, Token token) {
    for (Object[] entry : KEYWORDS) {
      String keyword = (String) entry[0];
      int type = (Integer) entry[1];
      if (!keyword.equals(prefix)) continue;
      if (length <= 3 || type == MONTH_NAME) {
        token.keywordType = type;
        token.keywordValue = (Integer) entry[2];
        return;
      }
    }
    token.keywordType = KEYWORD_INVALID;
    token.keywordValue = 0;
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static boolean isWhitespace(char c) {
    return JSNumber.isWhitespace(c);
  }

  private static boolean between(int value, int low, int high) {
    return value >= low && value <= high;
  }

  private static boolean isMonth(int value) {
    return between(value, 1, 12);
  }

  private static boolean isDay(int value) {
    return between(value, 1, 31);
  }

  /** Collects the numbers that make up a date. */
  private static final class DayComposer {
    final int[] components = new int[3];
    int index;
    int namedMonth = NONE;
    boolean isoDate;

    boolean isEmpty() {
      return index == 0;
    }

    boolean add(int value) {
      if (index >= components.length) return false;
      components[index++] = value;
      return true;
    }

    /** Writes year, month (zero based) and day, or returns null when they do not make a date. */
    int[] write() {
      if (index < 1) return null;
      while (index < components.length) components[index++] = 1;

      int year = 0;
      int month;
      int day;
      if (namedMonth == NONE) {
        if (isoDate || !isDay(components[0])) {
          year = components[0];
          month = components[1];
          day = components[2];
        } else {
          month = components[0];
          day = components[1];
          year = components[2];
        }
      } else {
        month = namedMonth;
        if (!isDay(components[0])) {
          year = components[0];
          day = components[1];
        } else {
          day = components[0];
          year = components[1];
        }
      }
      if (!isoDate) {
        if (between(year, 0, 49)) {
          year += 2000;
        } else if (between(year, 50, 99)) {
          year += 1900;
        }
      }
      if (Math.abs(year) > Integer.MAX_VALUE || !isMonth(month) || !isDay(day)) return null;
      return new int[] {year, month - 1, day};
    }
  }

  /** Collects hour, minute, second and millisecond. */
  private static final class TimeComposer {
    final int[] components = new int[4];
    int index;
    int hourOffset = NONE;

    boolean isEmpty() {
      return index == 0;
    }

    boolean isExpecting(int value) {
      return (index == 1 && between(value, 0, 59)) || (index == 2 && between(value, 0, 59))
          || (index == 3 && between(value, 0, 999));
    }

    boolean add(int value) {
      if (index >= components.length) return false;
      components[index++] = value;
      return true;
    }

    boolean addFinal(int value) {
      if (!add(value)) return false;
      while (index < components.length) components[index++] = 0;
      return true;
    }

    int[] write() {
      while (index < components.length) components[index++] = 0;
      int hour = components[0];
      int minute = components[1];
      int second = components[2];
      int millisecond = components[3];
      if (hourOffset != NONE) {
        if (!between(hour, 0, 12)) return null;
        hour = hour % 12 + hourOffset;
      }
      boolean inRange = between(hour, 0, 23) && between(minute, 0, 59) && between(second, 0, 59)
          && between(millisecond, 0, 999);
      if (!inRange && (hour != 24 || minute != 0 || second != 0 || millisecond != 0)) return null;
      return new int[] {hour, minute, second, millisecond};
    }
  }

  /** Collects the sign, hour and minute of a time zone offset. */
  private static final class TimeZoneComposer {
    int sign = NONE;
    int hour = NONE;
    int minute = NONE;

    void set(int offsetInHours) {
      sign = offsetInHours < 0 ? -1 : 1;
      hour = offsetInHours * sign;
      minute = 0;
    }

    boolean isEmpty() {
      return hour == NONE;
    }

    boolean isUTC() {
      return hour == 0 && minute == 0;
    }

    boolean isExpecting(int value) {
      return hour != NONE && minute == NONE && between(value, 0, 59);
    }

    /** The offset in seconds, or null for a local time. */
    Integer write() {
      if (sign == NONE) return null;
      int h = hour == NONE ? 0 : hour;
      int m = minute == NONE ? 0 : minute;
      long seconds = (long) h * 3600 + (long) m * 60;
      if (seconds > Integer.MAX_VALUE) return null;
      return (int) (sign < 0 ? -seconds : seconds);
    }
  }

  /** Milliseconds from a fraction token: its three most significant digits. */
  private static int readMilliseconds(Token token) {
    int number = token.number;
    int length = token.length;
    if (length < 3) {
      if (length == 1) return number * 100;
      if (length == 2) return number * 10;
      return number;
    }
    if (length > 3) {
      if (length > MAX_SIGNIFICANT_DIGITS) length = MAX_SIGNIFICANT_DIGITS;
      int factor = 1;
      do {
        factor *= 10;
        length--;
      } while (length > 3);
      return number / factor;
    }
    return number;
  }

  static double parse(String text) {
    Scanner scanner = new Scanner(text);
    DayComposer day = new DayComposer();
    TimeComposer time = new TimeComposer();
    TimeZoneComposer zone = new TimeZoneComposer();

    Token unhandled = parseEs5DateTime(scanner, day, time, zone);
    if (unhandled.kind == INVALID) return Double.NaN;

    boolean hasReadNumber = !day.isEmpty();
    for (Token token = unhandled; token.kind != EOS; token = scanner.next()) {
      if (token.isNumber()) {
        hasReadNumber = true;
        int n = token.number;
        if (scanner.skipSymbol(':')) {
          if (scanner.skipSymbol(':')) {
            if (!time.isEmpty()) return Double.NaN;
            time.add(n);
            time.add(0);
          } else {
            if (!time.add(n)) return Double.NaN;
            if (scanner.peek().isSymbol('.')) scanner.next();
          }
        } else if (scanner.skipSymbol('.') && time.isExpecting(n)) {
          time.add(n);
          if (!scanner.peek().isNumber()) return Double.NaN;
          int milliseconds = readMilliseconds(scanner.next());
          if (milliseconds < 0) return Double.NaN;
          time.addFinal(milliseconds);
        } else if (zone.isExpecting(n)) {
          zone.minute = n;
        } else if (time.isExpecting(n)) {
          time.addFinal(n);
          Token peek = scanner.peek();
          if (peek.kind != EOS && peek.kind != WHITESPACE && !peek.isKeywordZ()
              && !peek.isAsciiSign()) {
            return Double.NaN;
          }
        } else {
          if (!day.add(n)) return Double.NaN;
          scanner.skipSymbol('-');
        }
      } else if (token.kind == KEYWORD) {
        int type = token.keywordType;
        int value = token.keywordValue;
        if (type == AM_PM && !time.isEmpty()) {
          time.hourOffset = value;
        } else if (type == MONTH_NAME) {
          day.namedMonth = value;
          scanner.skipSymbol('-');
        } else if (type == TIME_ZONE_NAME && hasReadNumber) {
          zone.set(value);
        } else {
          if (hasReadNumber) return Double.NaN;
          if (scanner.peek().isNumber()) return Double.NaN;
        }
      } else if (token.isAsciiSign() && (zone.isUTC() || !time.isEmpty())) {
        zone.sign = token.asciiSign() < 0 ? -1 : 1;
        int n = 0;
        int length = 0;
        if (scanner.peek().isNumber()) {
          Token number = scanner.next();
          length = number.length;
          n = number.number;
        }
        hasReadNumber = true;
        if (scanner.peek().isSymbol(':')) {
          zone.hour = n;
          zone.minute = NONE;
        } else if (length == 2 || length == 1) {
          zone.hour = n;
          zone.minute = 0;
        } else if (length == 4 || length == 3) {
          zone.hour = n / 100;
          zone.minute = n % 100;
        } else {
          return Double.NaN;
        }
      } else if ((token.isAsciiSign() || token.isSymbol(')')) && hasReadNumber) {
        return Double.NaN;
      }
    }

    int[] dayParts = day.write();
    if (dayParts == null) return Double.NaN;
    int[] timeParts = time.write();
    if (timeParts == null) return Double.NaN;
    Integer offsetSeconds = zone.write();

    double days = JSDate.makeDay(dayParts[0], dayParts[1], dayParts[2]);
    double timeOfDay = timeParts[0] * 3600000.0 + timeParts[1] * 60000.0 + timeParts[2] * 1000.0
        + timeParts[3];
    double value = days * 86400000.0 + timeOfDay;
    if (offsetSeconds != null) value -= offsetSeconds * 1000.0;
    return JSDate.timeClip(value);
  }

  /** The ES5 part; returns the first token the legacy parser has to look at. */
  private static Token parseEs5DateTime(Scanner scanner, DayComposer day, TimeComposer time,
      TimeZoneComposer zone) {
    int year;
    if (scanner.peek().isAsciiSign()) {
      Token sign = scanner.next();
      if (!scanner.peek().isFixedLengthNumber(6)) return sign;
      int signum = sign.asciiSign();
      year = scanner.next().number;
      if (signum < 0 && year == 0) return sign;
      year *= signum;
    } else if (scanner.peek().isFixedLengthNumber(4)) {
      year = scanner.next().number;
    } else {
      return scanner.next();
    }
    day.add(year);

    if (scanner.skipSymbol('-')) {
      if (!scanner.peek().isFixedLengthNumber(2) || !isMonth(scanner.peek().number)) {
        return scanner.next();
      }
      day.add(scanner.next().number);
      if (scanner.skipSymbol('-')) {
        if (!scanner.peek().isFixedLengthNumber(2) || !isDay(scanner.peek().number)) {
          return scanner.next();
        }
        day.add(scanner.next().number);
      }
    }

    if (!scanner.peek().isKeywordType(TIME_SEPARATOR)) {
      if (scanner.peek().kind != EOS) return scanner.next();
    } else {
      scanner.next();
      if (!scanner.peek().isFixedLengthNumber(2) || !between(scanner.peek().number, 0, 24)) {
        return invalid();
      }
      int hour = scanner.next().number;
      if (!scanner.skipSymbol(':')) return invalid();
      if (!scanner.peek().isFixedLengthNumber(2) || !between(scanner.peek().number, 0, 59)) {
        return invalid();
      }
      int minute = scanner.next().number;
      int second = 0;
      int millisecond = 0;
      if (scanner.skipSymbol(':')) {
        if (!scanner.peek().isFixedLengthNumber(2) || !between(scanner.peek().number, 0, 59)) {
          return invalid();
        }
        second = scanner.next().number;
        if (scanner.skipSymbol('.')) {
          if (!scanner.peek().isNumber()) return invalid();
          millisecond = readMilliseconds(scanner.next());
        }
      }
      if (scanner.peek().isKeywordType(TIME_ZONE_NAME)) {
        scanner.next();
        zone.set(0);
      } else if (scanner.peek().isAsciiSign()) {
        zone.sign = scanner.next().asciiSign();
        if (!scanner.peek().isNumber()) return invalid();
        Token number = scanner.next();
        if (number.length == 2) {
          if (!scanner.skipSymbol(':')) return invalid();
          if (!scanner.peek().isFixedLengthNumber(2)) return invalid();
          zone.hour = number.number;
          zone.minute = scanner.next().number;
        } else if (number.length == 4) {
          zone.hour = number.number / 100;
          zone.minute = number.number % 100;
        } else {
          return invalid();
        }
      }
      if (scanner.peek().kind != EOS) return invalid();
      time.add(hour);
      time.add(minute);
      time.add(second);
      time.add(millisecond);
    }

    if (zone.isEmpty() && time.isEmpty()) zone.set(0);
    day.isoDate = true;
    Token end = new Token();
    end.kind = EOS;
    return end;
  }

  private static Token invalid() {
    Token token = new Token();
    token.kind = INVALID;
    return token;
  }
}
