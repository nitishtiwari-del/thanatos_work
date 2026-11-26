// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Date.parse as the runtime computes it with TZ=UTC: the strict ISO 8601 date of the
// specification, and the runtime's own fallback for the shapes that form does not cover.
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * The runtime's date string parsing, as far as the library and the command reach it. The strict
 * ISO 8601 form comes first: a four digit year (or a signed six digit one), two digit fields, a
 * time separated by "T" or a space and a numeric or "Z" time zone, and nothing after it. Every
 * other shape goes to the fallback: weekday and month names, month/day/year numbers, named time
 * zones, a parenthesised comment at the end, and the same calendar arithmetic.
 */
public final class JsDateParse {
  private JsDateParse() {}

  private static final int NONE = Integer.MIN_VALUE;
  private static final double MAX_TIME = 8.64e15;
  private static final double MS_PER_DAY = 8.64e7;
  private static final String[] MONTHS = {
    "jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"
  };
  private static final String[] WEEKDAYS = {"sun", "mon", "tue", "wed", "thu", "fri", "sat"};

  /** A token of a date string: a number, a keyword, a separator, or the end. */
  private static final class Token {
    static final int END = 0;
    static final int NUMBER = 1;
    static final int MONTH = 2;
    static final int WEEKDAY = 3;
    static final int TZ = 4;
    static final int UNKNOWN = 5;
    static final int SEP = 6;

    int kind = END;
    long number;
    int digits;
    boolean signed;
    int month;
    int tzMinutes;
    boolean zoneIsZ;
    boolean overflow;
    boolean afterSpace;
    boolean attached;
    char sep;

    boolean isNumber() {
      return kind == NUMBER;
    }

    boolean isSep(char c) {
      return kind == SEP && sep == c;
    }
  }

  private static boolean isLetter(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z');
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  /**
   * The time a local date names: `new Date(year, month, day, hour, minute, second, ms)`. The
   * command runs with TZ=UTC, so local time and UTC time are the same calendar. Both the
   * constructor and Date.UTC carry a two-digit year over to the century it shares with 1900.
   */
  public static double make(double year, double month, double day, double hour, double minute,
      double second, double ms) {
    return new Parser(java.util.Collections.emptyList()).assemble(
        centuryYear(year), (int) month, (int) day, (int) hour, (int) minute, (int) second, (int) ms,
        false, 0);
  }

  /** The time a zoned date names: `Date.UTC(year, month, day, hour, minute, second, ms)`. */
  public static double makeUtc(long year, long month, long day, long hour, long minute, long second,
      double ms) {
    return new Parser(java.util.Collections.emptyList()).assemble(
        centuryYear(year), (int) month, (int) day, (int) hour, (int) minute, (int) second, (int) ms,
        false, 0);
  }

  /** The year the runtime makes of a two-digit year, which it shares with 1900. */
  private static int centuryYear(double year) {
    return year >= 0 && year <= 99 ? (int) (year + 1900) : (int) year;
  }

  /** The runtime's own Date constructor: a number is the time, a string is parsed. */
  public static double construct(Object value) {
    if (value instanceof Double number) return number;
    return parse((String) value);
  }

  public static double parse(String s) {
    List<Token> tokens = tokenize(s);
    if (tokens.isEmpty()) return Double.NaN;
    return new Parser(tokens).parse();
  }

  private static List<Token> tokenize(String s) {
    List<Token> tokens = new ArrayList<>();
    int i = 0;
    int length = s.length();
    boolean space = false;
    while (i < length) {
      char c = s.charAt(i);
      if (JsString.isWhiteSpace(c) || c == '\n' || c == '\r' || c == '\u2028' || c == '\u2029') {
        i++;
        space = true;
        continue;
      }
      if (isDigit(c)) {
        int start = i;
        while (i < length && isDigit(s.charAt(i))) i++;
        Token token = new Token();
        token.afterSpace = space;
        space = false;
        token.kind = Token.NUMBER;
        token.digits = i - start;
        // The runtime keeps at most nine digits of a number; more leave it unusable.
        token.number = token.digits > 9 ? -1 : Long.parseLong(s.substring(start, i));
        token.overflow = token.digits > 9;
        tokens.add(token);
        continue;
      }
      if (isLetter(c)) {
        int start = i;
        while (i < length && isLetter(s.charAt(i))) i++;
        String word = s.substring(start, i).toLowerCase(Locale.ROOT);
        boolean attached = i < length && (isLetter(s.charAt(i)) || isDigit(s.charAt(i)));
        boolean afterSpaceFlag = space;
        space = false;
        if (word.equals("t")) {
          // The date-time separator of the ISO form.
          Token token = new Token();
          token.kind = Token.SEP;
          token.sep = 'T';
          token.afterSpace = afterSpaceFlag;
          token.attached = attached;
          tokens.add(token);
          continue;
        }
        // The first three letters of the run, or fewer, name the word; the rest of the run
        // follows the word without naming anything.
        String key = word.substring(0, Math.min(3, word.length()));
        int month = 0;
        boolean weekday = false;
        int zone = NONE;
        if (key.length() == 3) {
          month = monthOf(key);
          if (month == 0) {
            weekday = startsWithOneOf(key, WEEKDAYS);
            if (!weekday) zone = namedZone(key);
          }
        } else {
          zone = namedZone(key);
        }
        Token token = new Token();
        token.afterSpace = afterSpaceFlag;
        token.attached = attached;
        if (month > 0) {
          token.kind = Token.MONTH;
          token.month = month;
        } else if (weekday) {
          token.kind = Token.WEEKDAY;
        } else if (zone != NONE) {
          token.kind = Token.TZ;
          token.tzMinutes = zone;
          token.zoneIsZ = key.equals("z");
        } else {
          token.kind = Token.UNKNOWN;
        }
        tokens.add(token);
        continue;
      }
      if ((c == '+' || c == '-') && i == 0 && i + 7 <= length) {
        boolean allDigits = true;
        for (int k = 1; k <= 6; k++) {
          if (!isDigit(s.charAt(i + k))) {
            allDigits = false;
            break;
          }
        }
        if (allDigits && (i + 7 == length || !isDigit(s.charAt(i + 7)))) {
          // An extended year: a sign and six digits.
          Token token = new Token();
          token.kind = Token.NUMBER;
          token.signed = true;
          token.digits = 6;
          token.number = Long.parseLong(s.substring(i + 1, i + 7)) * (c == '-' ? -1 : 1);
          tokens.add(token);
          i += 7;
          continue;
        }
      }
      Token token = new Token();
      token.kind = Token.SEP;
      token.sep = c;
      token.afterSpace = space;
      tokens.add(token);
      i++;
      space = false;
    }
    tokens.add(new Token());
    return tokens;
  }

  /** The month whose name the word starts with, or 0. */
  private static int monthOf(String word) {
    for (int i = 0; i < MONTHS.length; i++) {
      if (word.startsWith(MONTHS[i])) return i + 1;
    }
    return 0;
  }

  private static boolean startsWithOneOf(String word, String[] names) {
    for (String name : names) {
      if (word.startsWith(name)) return true;
    }
    return false;
  }

  /** The offset in minutes of a named zone, or {@link #NONE} when the word names none. */
  private static int namedZone(String word) {
    switch (word) {
      case "gmt":
      case "utc":
      case "ut":
      case "z":
        return 0;
      case "est":
        return -5 * 60;
      case "edt":
        return -4 * 60;
      case "cst":
        return -6 * 60;
      case "cdt":
        return -5 * 60;
      case "mst":
        return -7 * 60;
      case "mdt":
        return -6 * 60;
      case "pst":
        return -8 * 60;
      case "pdt":
        return -7 * 60;
      default:
        return NONE;
    }
  }

  /** The separator characters the runtime's own date reader skips as punctuation. */
  private static boolean isJunkSeparator(Token token) {
    return token.kind == Token.SEP && JUNK_SEPARATORS.indexOf(token.sep) >= 0;
  }

  private static final String JUNK_SEPARATORS = "!\"#$%&'*,./:;<>?@";

  private static final class Parser {
    private final List<Token> tokens;
    private int index;

    Parser(List<Token> tokens) {
      this.tokens = tokens;
    }

    private Token peek() {
      return tokens.get(index);
    }

    private Token peek(int ahead) {
      int at = index + ahead;
      return tokens.get(at < tokens.size() ? at : tokens.size() - 1);
    }

    private Token next() {
      return tokens.get(index++);
    }

    private boolean atEnd() {
      return peek().kind == Token.END;
    }

    private double parse() {
      Double iso = parseIso();
      if (iso != null) return iso;
      return parseFallback();
    }

    // -----------------------------------------------------------------------------------------------------------------
    // The strict ISO form

    /** The value of the strict form, or null when the string is not one. */
    private Double parseIso() {
      int start = index;
      Token first = peek();
      if (first.kind != Token.NUMBER) return null;
      int year;
      if (first.signed) {
        year = (int) first.number;
        next();
      } else if (first.digits == 4) {
        year = (int) first.number;
        next();
      } else {
        return null;
      }
      int month = 1;
      int day = 1;
      if (peek().isSep('-')) {
        next();
        if (!peek().isNumber() || peek().digits != 2) {
          index = start;
          return null;
        }
        month = (int) next().number;
        if (peek().isSep('-')) {
          next();
          if (!peek().isNumber() || peek().digits != 2) {
            index = start;
            return null;
          }
          day = (int) next().number;
        }
      }
      boolean haveTime = false;
      int hour = 0;
      int minute = 0;
      int second = 0;
      int ms = 0;
      boolean zoned = false;
      int zoneMinutes = 0;
      if (peek().isSep('T')) {
        next();
        haveTime = true;
        if (!peek().isNumber() || peek().overflow || peek().digits != 2) {
          index = start;
          return null;
        }
        hour = (int) next().number;
        if (!peek().isSep(':')) {
          index = start;
          return null;
        }
        next();
        if (!peek().isNumber() || peek().overflow || peek().digits != 2) {
          index = start;
          return null;
        }
        minute = (int) next().number;
        if (peek().isSep(':')) {
          next();
          if (!peek().isNumber() || peek().overflow || peek().digits != 2) {
            index = start;
            return null;
          }
          second = (int) next().number;
          if (peek().isSep('.')) {
            next();
            if (!peek().isNumber() || peek().overflow) {
              index = start;
              return null;
            }
            Token fraction = next();
            ms = fractionMs(fraction.number, fraction.digits);
          }
        }
        int zone = isoZone();
        if (zone == Integer.MIN_VALUE - 1) {
          index = start;
          return null;
        }
        if (zone != NONE) {
          zoned = true;
          zoneMinutes = zone;
        }
      }
      if (!atEnd()) {
        index = start;
        return null;
      }
      if (month < 1 || month > 12 || day < 1 || day > 31) return Double.NaN;
      if (hour > 24 || minute > 59 || second > 59) return Double.NaN;
      if (hour == 24 && (minute != 0 || second != 0 || ms != 0)) return Double.NaN;
      return assemble(year, month - 1, day, hour, minute, second, ms, zoned, zoneMinutes);
    }

    /** A numeric ISO time zone in minutes, {@link #NONE} for none or "Z", or a marker when invalid. */
    private int isoZone() {
      Token token = peek();
      if (token.kind == Token.END) return NONE;
      if (token.kind == Token.TZ && token.zoneIsZ) {
        next();
        return 0;
      }
      if (!token.isSep('+') && !token.isSep('-')) return Integer.MIN_VALUE - 1;
      next();
      if (!peek().isNumber() || peek().overflow || peek().digits > 4) return Integer.MIN_VALUE - 1;
      Token value = next();
      int hours;
      int minutes;
      boolean colon = peek().isSep(':');
      if (value.digits == 4) {
        hours = (int) (value.number / 100);
        minutes = (int) (value.number % 100);
      } else if (value.digits == 2) {
        hours = (int) value.number;
        if (colon) {
          next();
          if (!peek().isNumber() || peek().digits != 2) return Integer.MIN_VALUE - 1;
          minutes = (int) next().number;
        } else {
          return Integer.MIN_VALUE - 1;
        }
      } else {
        return Integer.MIN_VALUE - 1;
      }
      return (token.sep == '-' ? -1 : 1) * (hours * 60 + minutes);
    }

    // -----------------------------------------------------------------------------------------------------------------
    // The fallback shapes

    /**
     * The fallback shapes: one pass over the tokens, filling the month, the numbers of the date,
     * the time and the time zone as they appear, and the same calendar arithmetic at the end. A
     * time whose seconds are out of range ends after its minutes, so the seconds number is then a
     * part of the date instead; that is what makes those seconds "lenient" for a month-name date
     * and an error for a numeric one, which has no room for a fourth number.
     */
    private double parseFallback() {
      int month = NONE;
      boolean monthName = false;
      List<Token> numbers = new ArrayList<>();
      int hour = 0;
      int minute = 0;
      int second = 0;
      int ms = 0;
      boolean haveTime = false;
      boolean openSeconds = false;
      boolean timeEndedOnNumber = false;
      int zone = NONE;
      boolean seenDatePart = false;

      while (!atEnd()) {
        Token token = peek();
        if (openSeconds
            && token.kind == Token.NUMBER
            && !peek(1).isSep(':')
            && !token.overflow
            && token.number <= 59) {
          // The seconds of the time were out of range, so the next number takes their place.
          second = (int) next().number;
          openSeconds = false;
          continue;
        }
        if (token.kind == Token.MONTH) {
          monthName = true;
          month = token.month;
          seenDatePart = true;
          next();
          continue;
        }
        if (token.kind == Token.NUMBER) {
          if (peek(1).isSep(':') && !peek(1).afterSpace && token.digits <= 3) {
            if (haveTime) return Double.NaN;
            int[] time = readTime();
            if (time == null) return Double.NaN;
            hour = time[0];
            minute = time[1];
            second = time[2];
            ms = time[3];
            openSeconds = time[4] == 1;
            timeEndedOnNumber = !readTimeEndedOnFraction();
            haveTime = true;
            continue;
          }
          if (numbers.size() >= 3) return Double.NaN;
          if (token.overflow) return Double.NaN;
          numbers.add(next());
          seenDatePart = true;
          continue;
        }
        if (token.kind == Token.TZ) {
          if (numbers.isEmpty() && !haveTime) {
            // A named zone before the date and the time names nothing: it is junk.
            if (token.attached) return Double.NaN;
            next();
            continue;
          }
          if (timeEndedOnNumber && token.attached && !token.zoneIsZ) {
            // Only "z" may touch the minutes or the seconds of a time.
            return Double.NaN;
          }
          next();
          zone = token.tzMinutes;
          if (token.tzMinutes == 0 && (peek().isSep('+') || peek().isSep('-'))) {
            // Only the words for zero name a zone whose own offset may follow.
            int attached = offset();
            if (attached == Integer.MIN_VALUE - 1) return Double.NaN;
            if (attached != NONE) zone = attached;
          }
          continue;
        }
        if (token.kind == Token.WEEKDAY || token.kind == Token.UNKNOWN) {
          // Words that name nothing are junk before the date and an error after it, and a
          // word with something alphanumerical stuck to it is no word at all.
          if (token.attached) return Double.NaN;
          if (seenDatePart || haveTime || zone != NONE) return Double.NaN;
          next();
          continue;
        }
        if (token.isSep('(')) {
          next();
          int depth = 1;
          while (!atEnd() && depth > 0) {
            Token inner = next();
            if (inner.isSep('(')) depth++;
            if (inner.isSep(')')) depth--;
          }
          continue;
        }
        if (token.isSep('T')) {
          // The ISO separator means nothing here; before the date it is only a stray word.
          if (token.attached) return Double.NaN;
          if (seenDatePart || haveTime || !numbers.isEmpty()) return Double.NaN;
          next();
          continue;
        }
        if (token.isSep('-') || token.isSep('+')) {
          // Right after a number or a month name a dash separates the parts of the date, and a
          // plus an error. Before the first part the sign is punctuation, and after a time an offset.
          boolean afterPart =
              index > 0
                  && (tokens.get(index - 1).kind == Token.NUMBER
                      || tokens.get(index - 1).kind == Token.MONTH);
          if (afterPart && !token.afterSpace) {
            if (token.isSep('+')) return Double.NaN;
            next();
            continue;
          }
          if (haveTime) {
            int attached = offset();
            if (attached == Integer.MIN_VALUE - 1) return Double.NaN;
            zone = attached == NONE ? 0 : attached;
            continue;
          }
          if (!numbers.isEmpty()) return Double.NaN;
          next();
          continue;
        }
        if (isJunkSeparator(token)) {
          next();
          continue;
        }
        // Any other character the runtime's own date reader does not know stops it.
        return Double.NaN;
      }

      int year = NONE;
      int day = NONE;
      if (monthName) {
        for (Token number : numbers) {
          int value = (int) number.number;
          boolean yearLike = number.signed || value == 0 || value > 31;
          if (day == NONE && year == NONE) {
            if (yearLike) year = adjustYear(value);
            else day = value;
          } else if (day == NONE) {
            day = value;
          } else if (year == NONE) {
            year = adjustYear(value);
          }
        }
        if (numbers.isEmpty()) return Double.NaN;
        if (day == NONE) day = 1;
        month = month - 1;
      } else if (!numbers.isEmpty()) {
        Token first = numbers.get(0);
        int value = (int) first.number;
        boolean yearFirst = first.signed || value == 0 || value > 31;
        int slot = 0;
        for (Token number : numbers) {
          int part = (int) number.number;
          if (yearFirst) {
            if (slot == 0) year = adjustYear(part);
            else if (slot == 1) month = part;
            else if (slot == 2) day = part;
          } else {
            if (slot == 0) month = part;
            else if (slot == 1) day = part;
            else year = adjustYear(part);
          }
          slot++;
        }
        if (month == NONE) month = 1;
        if (day == NONE) day = 1;
        month = month - 1;
      } else {
        return Double.NaN;
      }
      if (year == NONE) year = 2001;
      if (month < 0 || month > 11) return Double.NaN;
      if (day < 1 || day > 31) return Double.NaN;
      if (hour > 24 || minute > 59 || second > 59) return Double.NaN;
      if (hour == 24 && (minute != 0 || second != 0 || ms != 0)) return Double.NaN;
      boolean zoned = zone != NONE;
      return assemble(year, month, day, hour, minute, second, ms, zoned, zoned ? zone : 0);
    }

    /**
     * A time whose hour token is the current one: {hour, minute, second, ms, open seconds}. The
     * seconds, and the fraction after them, are read only while they are in range; out of range
     * seconds leave the slot open, and the next number in the stream then takes their place.
     */
    private boolean endedOnFraction;

    /** Whether the last time read ended on its fraction rather than on a whole field. */
    private boolean readTimeEndedOnFraction() {
      return endedOnFraction;
    }

    private int[] readTime() {
      Token hourToken = next();
      if (hourToken.overflow) return null;
      next(); // ':'
      if (!peek().isNumber() || peek().overflow || peek().digits > 2) return null;
      int minute = (int) next().number;
      int second = 0;
      int ms = 0;
      boolean open = false;
      endedOnFraction = false;
      if (peek().isSep(':') && !peek().afterSpace) {
        // Only in-range seconds belong to the time; out of range ones leave the slot open.
        if (!peek(1).isNumber() || peek(1).overflow || peek(1).number > 59) {
          return new int[] {(int) hourToken.number, minute, 0, 0, 1};
        }
        next();
        second = (int) next().number;
        // A fraction of the seconds follows them, written with a dot or with the same colon as
        // the rest of the time; a number the colon cannot belong to is a number of the date.
        Token fraction = null;
        if (peek().isSep('.') && !peek().afterSpace && peek(1).isNumber()) {
          next();
          fraction = next();
        } else if (peek().isSep(':') && !peek().afterSpace && peek(1).isNumber()
            && !peek(1).overflow && peek(1).digits <= 3) {
          next();
          fraction = next();
        }
        if (fraction != null) {
          ms = fractionMs(fraction.number, fraction.digits);
          endedOnFraction = true;
        }
      }
      return new int[] {(int) hourToken.number, minute, second, ms, open ? 1 : 0};
    }

    /** A numeric time zone offset in minutes, or {@link #NONE} when the sign has no number. */
    private int offset() {
      Token sign = next();
      if (!peek().isNumber() || peek().overflow || peek().digits > 4) return Integer.MIN_VALUE - 1;
      Token value = next();
      int hourValue;
      int minutes;
      if (value.digits == 4) {
        hourValue = (int) (value.number / 100);
        minutes = (int) (value.number % 100);
      } else {
        hourValue = (int) value.number;
        minutes = 0;
        if (peek().isSep(':')) {
          next();
          if (!peek().isNumber() || peek().number < 0 || peek().digits > 2) return Integer.MIN_VALUE - 1;
          minutes = (int) next().number;
        }
      }
      return (sign.sep == '-' ? -1 : 1) * (hourValue * 60 + minutes);
    }

    /** The milliseconds of a fraction, keeping the first three digits. */
    private static int fractionMs(long digits, int length) {
      if (length >= 3) {
        long scale = 1;
        for (int i = 0; i < length - 3; i++) scale *= 10;
        return (int) (digits / scale);
      }
      int value = (int) digits;
      if (length == 1) return value * 100;
      if (length == 2) return value * 10;
      return value;
    }

    /** A year below a hundred sits in the century the runtime picks for it. */
    private static int adjustYear(int value) {
      if (value >= 0 && value < 50) return 2000 + value;
      if (value >= 50 && value < 100) return 1900 + value;
      return value;
    }

    // -----------------------------------------------------------------------------------------------------------------
    // The calendar

    private double assemble(int year, int month, int day, int hour, int minute, int second, int ms,
        boolean zoned, int zoneMinutes) {
      long y = year;
      y += Math.floorDiv(month, 12);
      long m = Math.floorMod(month, 12);
      long days = daysFromYear(y) + daysBeforeMonth(m, isLeap(y)) + day - 1;
      double time = hour * 3600000.0 + minute * 60000.0 + second * 1000.0 + ms;
      double value = days * MS_PER_DAY + time;
      if (zoned) value -= zoneMinutes * 60000.0;
      if (Double.isNaN(value) || Math.abs(value) > MAX_TIME) return Double.NaN;
      return value;
    }

    private static long daysFromYear(long year) {
      return 365 * (year - 1970) + Math.floorDiv(year - 1969, 4)
          - Math.floorDiv(year - 1901, 100) + Math.floorDiv(year - 1601, 400);
    }

    private static final long[] DAYS_BEFORE_MONTH = {
      0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334
    };

    private static long daysBeforeMonth(long month, boolean leap) {
      long days = DAYS_BEFORE_MONTH[(int) month];
      if (leap && month >= 2) days += 1;
      return days;
    }

    private static boolean isLeap(long year) {
      return (year % 4 == 0 && year % 100 != 0) || year % 400 == 0;
    }
  }
}
