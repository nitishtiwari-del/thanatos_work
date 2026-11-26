package org.formulajs.js;

/**
 * {@code Date.parse}: V8's date parser, which accepts the ES5 date time string format and, failing that, the legacy
 * format of the first JavaScript engines. Ported from V8's {@code dateparser.h} and {@code dateparser-inl.h} so that
 * the dates the library reads from text are the ones Node.js reads.
 */
final class DateParser {
  private static final int NONE = Integer.MIN_VALUE;
  private static final int MAX_SIGNIFICANT_DIGITS = 9;

  // Token kinds.
  private static final int TAG_INVALID = -1;
  private static final int TAG_UNRECOGNIZED = 0;
  private static final int TAG_NUMBER = 1;
  private static final int TAG_SYMBOL = 2;
  private static final int TAG_KEYWORD = 3;
  private static final int TAG_WHITE_SPACE = 4;
  private static final int TAG_END = 5;

  // Keyword types.
  private static final int KEYWORD_INVALID = 0;
  private static final int MONTH_NAME = 1;
  private static final int TIME_ZONE_NAME = 2;
  private static final int TIME_SEPARATOR = 3;
  private static final int AM_PM = 4;

  /** The keyword table, matched on the first three characters. */
  private static final Object[][] KEYWORDS = {
    {"jan", MONTH_NAME, 1},
    {"feb", MONTH_NAME, 2},
    {"mar", MONTH_NAME, 3},
    {"apr", MONTH_NAME, 4},
    {"may", MONTH_NAME, 5},
    {"jun", MONTH_NAME, 6},
    {"jul", MONTH_NAME, 7},
    {"aug", MONTH_NAME, 8},
    {"sep", MONTH_NAME, 9},
    {"oct", MONTH_NAME, 10},
    {"nov", MONTH_NAME, 11},
    {"dec", MONTH_NAME, 12},
    {"am", AM_PM, 0},
    {"pm", AM_PM, 12},
    {"ut", TIME_ZONE_NAME, 0},
    {"utc", TIME_ZONE_NAME, 0},
    {"z", TIME_ZONE_NAME, 0},
    {"gmt", TIME_ZONE_NAME, 0},
    {"cdt", TIME_ZONE_NAME, -5},
    {"cst", TIME_ZONE_NAME, -6},
    {"edt", TIME_ZONE_NAME, -4},
    {"est", TIME_ZONE_NAME, -5},
    {"mdt", TIME_ZONE_NAME, -6},
    {"mst", TIME_ZONE_NAME, -7},
    {"pdt", TIME_ZONE_NAME, -7},
    {"pst", TIME_ZONE_NAME, -8},
    {"t", TIME_SEPARATOR, 0},
  };

  private DateParser() {}

  /** The time value of a date string, or NaN when it cannot be parsed. */
  static double parse(String text) {
    double[] out = new double[8];
    if (!parseInto(text, out)) {
      return Double.NaN;
    }
    double day = JSDate.makeDay(out[0], out[1], out[2]);
    double time = JSDate.makeTime(out[3], out[4], out[5], out[6]);
    double date = JSDate.makeDate(day, time);
    if (!Double.isNaN(out[7])) {
      date -= out[7] * 1000.0;
    }
    return JSDate.timeClip(date);
  }

  // ---------------------------------------------------------------- tokens

  private record Token(int tag, int value, int length, int keywordType) {
    boolean isInvalid() {
      return tag == TAG_INVALID;
    }

    boolean isEndOfInput() {
      return tag == TAG_END;
    }

    boolean isNumber() {
      return tag == TAG_NUMBER;
    }

    boolean isFixedLengthNumber(int n) {
      return tag == TAG_NUMBER && length == n;
    }

    boolean isSymbol(char c) {
      return tag == TAG_SYMBOL && value == c;
    }

    boolean isKeyword() {
      return tag == TAG_KEYWORD;
    }

    boolean isKeywordType(int type) {
      return tag == TAG_KEYWORD && keywordType == type;
    }

    boolean isKeywordZ() {
      return tag == TAG_KEYWORD && keywordType == TIME_ZONE_NAME && length == 1 && value == 0;
    }

    boolean isWhiteSpace() {
      return tag == TAG_WHITE_SPACE;
    }

    boolean isAsciiSign() {
      return tag == TAG_SYMBOL && (value == '+' || value == '-');
    }

    int asciiSign() {
      return 44 - value;
    }
  }

  private static final Token END = new Token(TAG_END, 0, 0, 0);
  private static final Token INVALID = new Token(TAG_INVALID, 0, 0, 0);

  private static Token number(int value, int length) {
    return new Token(TAG_NUMBER, value, length, 0);
  }

  private static Token symbol(char c) {
    return new Token(TAG_SYMBOL, c, 1, 0);
  }

  private static Token keyword(int type, int value, int length) {
    return new Token(TAG_KEYWORD, value, length, type);
  }

  private static Token whiteSpace(int length) {
    return new Token(TAG_WHITE_SPACE, 0, length, 0);
  }

  private static Token unknown() {
    return new Token(TAG_UNRECOGNIZED, 0, 0, 0);
  }

  // ---------------------------------------------------------------- scanner

  private static final class Scanner {
    private final String input;
    private int index;
    private int ch;
    private Token next;

    Scanner(String input) {
      this.input = input;
      this.index = 0;
      advance();
      this.next = scan();
    }

    private void advance() {
      ch = index < input.length() ? input.charAt(index) : -1;
      index++;
    }

    private int position() {
      return index;
    }

    private boolean isEnd() {
      return ch < 0;
    }

    private boolean isAsciiDigit() {
      return ch >= '0' && ch <= '9';
    }

    private boolean isAsciiAlphaOrAbove() {
      return ch >= 'A';
    }

    private boolean isWhiteSpaceChar() {
      return ch >= 0 && JSNumber.isStrWhiteSpace((char) ch);
    }

    private boolean skip(char c) {
      if (ch != c) {
        return false;
      }
      advance();
      return true;
    }

    private int readUnsignedNumeral() {
      int n = 0;
      int i = 0;
      while (ch == '0') {
        advance();
      }
      while (isAsciiDigit()) {
        if (i < MAX_SIGNIFICANT_DIGITS) {
          n = n * 10 + (ch - '0');
        }
        i++;
        advance();
      }
      return n;
    }

    private String readWord() {
      StringBuilder word = new StringBuilder();
      while (isAsciiAlphaOrAbove() && !isWhiteSpaceChar()) {
        word.append((char) (ch | 0x20));
        advance();
      }
      return word.toString();
    }

    private void skipParentheses() {
      int balance = 1;
      do {
        if (ch == ')') {
          --balance;
        } else if (ch == '(') {
          ++balance;
        }
        advance();
      } while (balance > 0 && !isEnd());
    }

    private Token scan() {
      int prePosition = position();
      if (isEnd()) {
        return END;
      }
      if (isAsciiDigit()) {
        int n = readUnsignedNumeral();
        return number(n, position() - prePosition);
      }
      if (skip(':')) {
        return symbol(':');
      }
      if (skip('-')) {
        return symbol('-');
      }
      if (skip('+')) {
        return symbol('+');
      }
      if (skip('.')) {
        return symbol('.');
      }
      if (skip(')')) {
        return symbol(')');
      }
      if (isAsciiAlphaOrAbove() && !isWhiteSpaceChar()) {
        String word = readWord();
        return lookup(word);
      }
      if (isWhiteSpaceChar()) {
        advance();
        return whiteSpace(position() - prePosition);
      }
      if (skip('(')) {
        skipParentheses();
        return unknown();
      }
      advance();
      return unknown();
    }

    Token next() {
      Token result = next;
      next = scan();
      return result;
    }

    Token peek() {
      return next;
    }

    boolean skipSymbol(char c) {
      if (next.isSymbol(c)) {
        next = scan();
        return true;
      }
      return false;
    }
  }

  /** Looks a word up in the keyword table by its first three characters. */
  private static Token lookup(String word) {
    String prefix = word.length() > 3 ? word.substring(0, 3) : word;
    for (Object[] entry : KEYWORDS) {
      String name = (String) entry[0];
      int type = (Integer) entry[1];
      if (name.equals(prefix) && (word.length() <= 3 || type == MONTH_NAME)) {
        return keyword(type, (Integer) entry[2], word.length());
      }
    }
    return keyword(KEYWORD_INVALID, 0, word.length());
  }

  // ---------------------------------------------------------------- composers

  private static final class DayComposer {
    private final int[] components = new int[3];
    private int index;
    private int namedMonth = NONE;
    private boolean isIsoDate;

    boolean isEmpty() {
      return index == 0;
    }

    boolean add(int n) {
      if (index < 3) {
        components[index++] = n;
        return true;
      }
      return false;
    }

    static boolean isMonth(int x) {
      return x >= 1 && x <= 12;
    }

    static boolean isDay(int x) {
      return x >= 1 && x <= 31;
    }

    boolean write(double[] out) {
      if (index < 1) {
        return false;
      }
      while (index < 3) {
        components[index++] = 1;
      }
      int year = 0;
      int month = NONE;
      int day = NONE;
      if (namedMonth == NONE) {
        if (isIsoDate || (index == 3 && !isDay(components[0]))) {
          year = components[0];
          month = components[1];
          day = components[2];
        } else {
          month = components[0];
          day = components[1];
          if (index == 3) {
            year = components[2];
          }
        }
      } else {
        month = namedMonth;
        if (index == 1) {
          day = components[0];
        } else if (!isDay(components[0])) {
          year = components[0];
          day = components[1];
        } else {
          day = components[0];
          year = components[1];
        }
      }
      if (!isIsoDate) {
        if (year >= 0 && year <= 49) {
          year += 2000;
        } else if (year >= 50 && year <= 99) {
          year += 1900;
        }
      }
      if (!isMonth(month) || !isDay(day)) {
        return false;
      }
      out[0] = year;
      out[1] = month - 1;
      out[2] = day;
      return true;
    }
  }

  private static final class TimeComposer {
    private final int[] components = new int[4];
    private int index;
    private int hourOffset = NONE;

    boolean isEmpty() {
      return index == 0;
    }

    boolean isExpecting(int n) {
      return (index == 1 && isMinute(n)) || (index == 2 && isSecond(n)) || (index == 3 && isMillisecond(n));
    }

    boolean add(int n) {
      if (index < 4) {
        components[index++] = n;
        return true;
      }
      return false;
    }

    boolean addFinal(int n) {
      if (!add(n)) {
        return false;
      }
      while (index < 4) {
        components[index++] = 0;
      }
      return true;
    }

    void setHourOffset(int n) {
      hourOffset = n;
    }

    static boolean isMinute(int x) {
      return x >= 0 && x <= 59;
    }

    static boolean isHour(int x) {
      return x >= 0 && x <= 23;
    }

    static boolean isSecond(int x) {
      return x >= 0 && x <= 59;
    }

    private static boolean isHour12(int x) {
      return x >= 0 && x <= 12;
    }

    private static boolean isMillisecond(int x) {
      return x >= 0 && x <= 999;
    }

    boolean write(double[] out) {
      while (index < 4) {
        components[index++] = 0;
      }
      int hour = components[0];
      int minute = components[1];
      int second = components[2];
      int millisecond = components[3];
      if (hourOffset != NONE) {
        if (!isHour12(hour)) {
          return false;
        }
        hour %= 12;
        hour += hourOffset;
      }
      if (!isHour(hour) || !isMinute(minute) || !isSecond(second) || !isMillisecond(millisecond)) {
        if (hour != 24 || minute != 0 || second != 0 || millisecond != 0) {
          return false;
        }
      }
      out[3] = hour;
      out[4] = minute;
      out[5] = second;
      out[6] = millisecond;
      return true;
    }
  }

  private static final class TimeZoneComposer {
    private int sign = NONE;
    private int hour = NONE;
    private int minute = NONE;

    void set(int offsetInHours) {
      sign = offsetInHours < 0 ? -1 : 1;
      hour = offsetInHours * sign;
      minute = 0;
    }

    void setSign(int value) {
      sign = value < 0 ? -1 : 1;
    }

    void setAbsoluteHour(int value) {
      hour = value;
    }

    void setAbsoluteMinute(int value) {
      minute = value;
    }

    boolean isExpecting(int n) {
      return hour != NONE && minute == NONE && TimeComposer.isMinute(n);
    }

    boolean isUTC() {
      return hour == 0 && minute == 0;
    }

    boolean isEmpty() {
      return hour == NONE;
    }

    boolean write(double[] out) {
      if (sign != NONE) {
        if (hour == NONE) {
          hour = 0;
        }
        if (minute == NONE) {
          minute = 0;
        }
        long totalSeconds = (long) hour * 3600L + (long) minute * 60L;
        if (totalSeconds > 1073741823L) {
          return false;
        }
        out[7] = sign < 0 ? -totalSeconds : totalSeconds;
      } else {
        out[7] = Double.NaN;
      }
      return true;
    }
  }

  // ---------------------------------------------------------------- the parser

  private static boolean parseInto(String text, double[] out) {
    Scanner scanner = new Scanner(text);
    TimeZoneComposer tz = new TimeZoneComposer();
    TimeComposer time = new TimeComposer();
    DayComposer day = new DayComposer();

    Token nextUnhandled = parseEs5DateTime(scanner, day, time, tz);
    if (nextUnhandled.isInvalid()) {
      return false;
    }
    boolean hasReadNumber = !day.isEmpty();
    for (Token token = nextUnhandled; !token.isEndOfInput(); token = scanner.next()) {
      if (token.isNumber()) {
        hasReadNumber = true;
        int n = token.value();
        if (scanner.skipSymbol(':')) {
          if (scanner.skipSymbol(':')) {
            if (!time.isEmpty()) {
              return false;
            }
            time.add(n);
            time.add(0);
          } else {
            if (!time.add(n)) {
              return false;
            }
            if (scanner.peek().isSymbol('.')) {
              scanner.next();
            }
          }
        } else if (scanner.skipSymbol('.') && time.isExpecting(n)) {
          time.add(n);
          if (!scanner.peek().isNumber()) {
            return false;
          }
          int ms = readMilliseconds(scanner.next());
          if (ms < 0) {
            return false;
          }
          time.addFinal(ms);
        } else if (tz.isExpecting(n)) {
          tz.setAbsoluteMinute(n);
        } else if (time.isExpecting(n)) {
          time.addFinal(n);
          Token peek = scanner.peek();
          if (!peek.isEndOfInput() && !peek.isWhiteSpace() && !peek.isKeywordType(AM_PM)) {
            return false;
          }
        } else {
          if (!day.add(n)) {
            return false;
          }
          scanner.skipSymbol('-');
        }
      } else if (token.isKeyword()) {
        int type = token.keywordType();
        int value = token.value();
        if (type == AM_PM && !time.isEmpty()) {
          time.setHourOffset(value);
        } else if (type == MONTH_NAME) {
          day.namedMonth = value;
          scanner.skipSymbol('-');
        } else if (type == TIME_ZONE_NAME) {
          tz.set(value);
        } else {
          // Garbage words are illegal if a number has been read.
          if (hasReadNumber) {
            return false;
          }
        }
      } else if (token.isAsciiSign() && (tz.isUTC() || !time.isEmpty())) {
        tz.setSign(token.asciiSign());
        int n = 0;
        int length = 0;
        if (scanner.peek().isNumber()) {
          Token numberToken = scanner.next();
          length = numberToken.length();
          n = numberToken.value();
        }
        hasReadNumber = true;
        if (scanner.peek().isSymbol(':')) {
          tz.setAbsoluteHour(n);
          tz.setAbsoluteMinute(NONE);
        } else if (length == 2 || length == 1) {
          tz.setAbsoluteHour(n);
          tz.setAbsoluteMinute(0);
        } else if (length == 4 || length == 3) {
          tz.setAbsoluteHour(n / 100);
          tz.setAbsoluteMinute(n % 100);
        } else {
          return false;
        }
      } else if ((token.isAsciiSign() || token.isSymbol(')')) && hasReadNumber) {
        return false;
      }
      // Any other character and white space is ignored.
    }
    return day.write(out) && time.write(out) && tz.write(out);
  }

  /** Parses the ES5 date time string format, answering the token at which it stopped. */
  private static Token parseEs5DateTime(Scanner scanner, DayComposer day, TimeComposer time, TimeZoneComposer tz) {
    if (scanner.peek().isAsciiSign()) {
      Token signToken = scanner.next();
      if (!scanner.peek().isFixedLengthNumber(6)) {
        return signToken;
      }
      int sign = signToken.asciiSign();
      int year = scanner.next().value();
      if (sign < 0 && year == 0) {
        return signToken;
      }
      day.add(sign * year);
    } else if (scanner.peek().isFixedLengthNumber(4)) {
      day.add(scanner.next().value());
    } else {
      return scanner.next();
    }
    if (scanner.skipSymbol('-')) {
      if (!scanner.peek().isFixedLengthNumber(2) || !DayComposer.isMonth(scanner.peek().value())) {
        return scanner.next();
      }
      day.add(scanner.next().value());
      if (scanner.skipSymbol('-')) {
        if (!scanner.peek().isFixedLengthNumber(2) || !DayComposer.isDay(scanner.peek().value())) {
          return scanner.next();
        }
        day.add(scanner.next().value());
      }
    }
    if (!scanner.peek().isKeywordType(TIME_SEPARATOR)) {
      if (!scanner.peek().isEndOfInput()) {
        return scanner.next();
      }
    } else {
      scanner.next();
      if (!scanner.peek().isFixedLengthNumber(2) || scanner.peek().value() > 24) {
        return INVALID;
      }
      boolean hourIs24 = scanner.peek().value() == 24;
      time.add(scanner.next().value());
      if (!scanner.skipSymbol(':')) {
        return INVALID;
      }
      if (!scanner.peek().isFixedLengthNumber(2) || !TimeComposer.isMinute(scanner.peek().value())
          || (hourIs24 && scanner.peek().value() > 0)) {
        return INVALID;
      }
      time.add(scanner.next().value());
      if (scanner.skipSymbol(':')) {
        if (!scanner.peek().isFixedLengthNumber(2) || !TimeComposer.isSecond(scanner.peek().value())
            || (hourIs24 && scanner.peek().value() > 0)) {
          return INVALID;
        }
        time.add(scanner.next().value());
        if (scanner.skipSymbol('.')) {
          if (!scanner.peek().isNumber() || (hourIs24 && scanner.peek().value() > 0)) {
            return INVALID;
          }
          time.addFinal(readMilliseconds(scanner.next()));
        }
      }
      if (scanner.peek().isKeywordZ()) {
        scanner.next();
        tz.set(0);
      } else if (scanner.peek().isSymbol('+') || scanner.peek().isSymbol('-')) {
        tz.setSign(scanner.next().value() == '+' ? 1 : -1);
        if (scanner.peek().isFixedLengthNumber(4)) {
          int hourMinute = scanner.next().value();
          tz.setAbsoluteHour(hourMinute / 100);
          tz.setAbsoluteMinute(hourMinute % 100);
        } else {
          if (!scanner.peek().isFixedLengthNumber(2) || !TimeComposer.isHour(scanner.peek().value())) {
            return INVALID;
          }
          tz.setAbsoluteHour(scanner.next().value());
          if (!scanner.skipSymbol(':')) {
            return INVALID;
          }
          if (!scanner.peek().isFixedLengthNumber(2) || !TimeComposer.isMinute(scanner.peek().value())) {
            return INVALID;
          }
          tz.setAbsoluteMinute(scanner.next().value());
        }
      }
      if (!scanner.peek().isEndOfInput()) {
        return INVALID;
      }
    }
    if (tz.isEmpty() && time.isEmpty()) {
      tz.set(0);
    }
    day.isIsoDate = true;
    return END;
  }

  /** The first three significant digits of a numeral read as milliseconds. */
  private static int readMilliseconds(Token token) {
    int number = token.value();
    int length = token.length();
    if (length < 3) {
      if (length == 1) {
        number *= 100;
      } else if (length == 2) {
        number *= 10;
      }
    } else if (length > 3) {
      int span = Math.min(length, MAX_SIGNIFICANT_DIGITS);
      int factor = 1;
      do {
        factor *= 10;
        span--;
      } while (span > 3);
      number /= factor;
    }
    return number;
  }
}
