package org.formulajs.js;

/**
 * A JavaScript {@code Date}: a UTC millisecond count from the epoch, with the semantics of
 * {@code new Date(...)} and V8's {@code Date.parse}.
 */
public final class JsDate {
  /** The time value: a double, NaN for an invalid date. */
  public double time;

  public JsDate(double time) {
    // new Date(value): TimeClip, so a value out of range is an invalid date
    this.time = timeClip(time);
  }

  /** A copy of the date, as the library's {@code new Date(date)} copies are. */
  public JsDate copy() {
    return new JsDate(time);
  }

  /** The local getters, which the command's TZ=UTC makes the UTC ones. */
  public double getFullYear() {
    return utcYear(time);
  }

  /** getMonth. */
  public double getMonth() {
    return utcMonth(time);
  }

  /** getDate. */
  public double getDate() {
    return utcDate(time);
  }

  /** getDay. */
  public double getDay() {
    return weekDayFromTime(time);
  }

  /** getHours. */
  public double getHours() {
    return hourFromTime(time);
  }

  /** getMinutes. */
  public double getMinutes() {
    return minFromTime(time);
  }

  /** getSeconds. */
  public double getSeconds() {
    return secFromTime(time);
  }

  /** setFullYear. */
  public void setFullYear(double year) {
    time = timeClip(
        makeDate(
            makeDay(year, monthFromTime(time), dateFromTime(time)),
            timeWithinDay(time)));
  }

  /** setMonth. */
  public void setMonth(double month) {
    time = timeClip(
        makeDate(
            makeDay(yearFromTime(time), month, dateFromTime(time)),
            timeWithinDay(time)));
  }

  /** setDate. */
  public void setDate(double day) {
    time = timeClip(
        makeDate(
            makeDay(yearFromTime(time), monthFromTime(time), day),
            timeWithinDay(time)));
  }

  /** setHours, of all four fields. */
  public void setHours(double hours, double minutes, double seconds, double ms) {
    time = timeClip(makeDate(dayFromTime(time), makeTime(hours, minutes, seconds, ms)));
  }

  /** setTime. */
  public void setTime(double value) {
    time = timeClip(value);
  }

  /** The time of day, in milliseconds, that the local setters keep. */
  private static double timeWithinDay(double t) {
    return t - Math.floor(t / MS_PER_DAY) * MS_PER_DAY;
  }

  /** The day since the epoch, that setHours keeps. */
  private static double dayFromTime(double t) {
    return Math.floor(t / MS_PER_DAY);
  }

  private static final double MS_PER_DAY = 86400000.0;
  private static final double MAX_TIME = 8.64e15;

  /** new Date(year, month, ...): the local-time constructor, in UTC. */
  public static JsDate create(double year, double month, double day, double hours, double minutes,
      double seconds, double ms) {
    // A year from 0 to 99 (by ToIntegerOrInfinity) is moved into the 1900s, as the constructor does
    double y = year;
    if (!Double.isNaN(year)) {
      double yi = Js.toIntegerOrInfinity(year);
      if (yi >= 0 && yi <= 99) {
        y = yi + 1900;
      }
    }
    return new JsDate(makeDate(makeDay(y, month, day), makeTime(hours, minutes, seconds, ms)));
  }

  /** The Date's toISOString(), or null when the date is invalid. */
  public String toJson() {
    if (Double.isNaN(time)) {
      return null;
    }
    long t = (long) time;
    int year = yearFromTime(t);
    int month = monthFromTime(t);
    int day = dateFromTime(t);
    // The time is not NaN here, so the parts are whole numbers.
    int hours = (int) hourFromTime(t);
    int minutes = (int) minFromTime(t);
    int seconds = (int) secFromTime(t);
    int ms = (int) msFromTime(t);
    StringBuilder out = new StringBuilder(24);
    if (year >= 0 && year <= 9999) {
      appendZero(out, year, 4);
    } else {
      out.append(year < 0 ? '-' : '+');
      appendZero(out, Math.abs(year), 6);
    }
    out.append('-');
    appendZero(out, month + 1, 2).append('-');
    appendZero(out, day, 2).append('T');
    appendZero(out, hours, 2).append(':');
    appendZero(out, minutes, 2).append(':');
    appendZero(out, seconds, 2).append('.');
    appendZero(out, ms, 3).append('Z');
    return out.toString();
  }

  private static StringBuilder appendZero(StringBuilder out, int value, int width) {
    String s = Integer.toString(value);
    for (int i = s.length(); i < width; i++) {
      out.append('0');
    }
    return out.append(s);
  }

  /** Date.prototype.toString, as V8 writes it in the UTC locale. */
  public String toStringValue() {
    if (Double.isNaN(time)) {
      return "Invalid Date";
    }
    long t = (long) time;
    String[] days = {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"};
    String[] months = {"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct",
        "Nov", "Dec"};
    StringBuilder out = new StringBuilder();
    int day = dateFromTime(t);
    out.append(days[(int) weekDayFromTime(t)]).append(' ')
        .append(months[monthFromTime(t)]).append(' ');
    appendZero(out, day, 2).append(' ');
    int year = yearFromTime(t);
    if (year < 0) {
      out.append(Integer.toString(year));
    } else if (year < 10) {
      out.append("000").append(year);
    } else if (year < 100) {
      out.append("00").append(year);
    } else if (year < 1000) {
      out.append('0').append(year);
    } else {
      out.append(year);
    }
    out.append(' ');
    appendZero(out, (int) hourFromTime(t), 2).append(':');
    appendZero(out, (int) minFromTime(t), 2).append(':');
    appendZero(out, (int) secFromTime(t), 2).append(' ');
    return out.append("GMT+0000 (Coordinated Universal Time)").toString();
  }

  /** new Date(value) for a primitive value. */
  public static JsDate fromValue(Object value) {
    if (value instanceof JsDate) {
      return new JsDate(((JsDate) value).time);
    }
    if (value instanceof String) {
      return new JsDate(parse((String) value));
    }
    return new JsDate(Js.toNumber(value));
  }

  // -----------------------------------------------------------------------------------------
  // The ECMAScript date primitives
  // -----------------------------------------------------------------------------------------

  /** TimeClip. */
  public static double timeClip(double t) {
    if (Double.isNaN(t) || Math.abs(t) > MAX_TIME) {
      return Double.NaN;
    }
    return Js.round(t);
  }

  /** MakeDay(year, month, date): the day number of the date, as a truncating computation. */
  public static double makeDay(double year, double month, double date) {
    if (Double.isNaN(year) || Double.isNaN(month) || Double.isNaN(date)
        || Double.isInfinite(year) || Double.isInfinite(month) || Double.isInfinite(date)) {
      return Double.NaN;
    }
    double y = Js.toIntegerOrInfinity(year);
    double m = Js.toIntegerOrInfinity(month);
    double d = Js.toIntegerOrInfinity(date);
    double ym = y + Math.floor(m / 12.0);
    double mn = m - 12.0 * Math.floor(m / 12.0);
    // The day number of the first day of the month, then date - 1 days on
    double t = dayFromYear(ym) + monthStartDay(ym, mn);
    return t + (d - 1);
  }

  /** The days of the year before the month, with the leap day after January. */
  private static double monthStartDay(double y, double m) {
    double[] days = {0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334};
    double sum = days[(int) m];
    if (m > 1 && inLeapYear(y)) {
      sum++;
    }
    return sum;
  }

  private static boolean inLeapYear(double y) {
    long ly = (long) y;
    return ly % 4 == 0 && (ly % 100 != 0 || ly % 400 == 0);
  }

  /** The day number of January 1st of the year. */
  private static double dayFromYear(double y) {
    return 365 * (y - 1970) + Math.floor((y - 1969) / 4.0) - Math.floor((y - 1901) / 100.0)
        + Math.floor((y - 1601) / 400.0);
  }

  /** MakeTime(hour, min, sec, ms): each part truncated, as the specification computes it. */
  public static double makeTime(double hour, double min, double sec, double ms) {
    if (Double.isNaN(hour) || Double.isNaN(min) || Double.isNaN(sec) || Double.isNaN(ms)
        || Double.isInfinite(hour) || Double.isInfinite(min) || Double.isInfinite(sec)
        || Double.isInfinite(ms)) {
      return Double.NaN;
    }
    return Js.toIntegerOrInfinity(hour) * 3600000 + Js.toIntegerOrInfinity(min) * 60000
        + Js.toIntegerOrInfinity(sec) * 1000 + Js.toIntegerOrInfinity(ms);
  }

  /** MakeDate(day, time): the milliseconds of the day number, without TimeClip. */
  public static double makeDate(double day, double time) {
    return day * MS_PER_DAY + time;
  }

  // -----------------------------------------------------------------------------------------
  // The parts of a time value
  // -----------------------------------------------------------------------------------------

  /** getUTCFullYear: NaN for an invalid date. */
  public static double utcYear(double t) {
    return Double.isNaN(t) ? Double.NaN : yearFromTime(t);
  }

  /** getUTCMonth: NaN for an invalid date. */
  public static double utcMonth(double t) {
    return Double.isNaN(t) ? Double.NaN : monthFromTime(t);
  }

  /** getUTCDate: NaN for an invalid date. */
  public static double utcDate(double t) {
    return Double.isNaN(t) ? Double.NaN : dateFromTime(t);
  }

  /** YearFromTime. */
  public static int yearFromTime(double t) {
    if (Double.isNaN(t)) {
      return 0;
    }
    double y = Math.floor(t / MS_PER_DAY / 365.2425) + 1970;
    while (dayFromYear(y) * MS_PER_DAY > t) {
      y--;
    }
    while (dayFromYear(y + 1) * MS_PER_DAY <= t) {
      y++;
    }
    return (int) y;
  }

  private static double dayWithinYear(double t) {
    return Math.floor(t / MS_PER_DAY) - dayFromYear(yearFromTime(t));
  }

  /** MonthFromTime: 0-based. */
  public static int monthFromTime(double t) {
    double d = dayWithinYear(t);
    boolean leap = inLeapYear(yearFromTime(t));
    double[] ends = leap
        ? new double[] {31, 60, 91, 121, 152, 182, 213, 244, 274, 305, 335, 366}
        : new double[] {31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334, 365};
    for (int m = 11; m >= 0; m--) {
      if (d >= ends[m]) {
        return m + 1;
      }
    }
    return 0;
  }

  /** DateFromTime: the day of the month, 1-based. */
  public static int dateFromTime(double t) {
    int month = monthFromTime(t);
    double d = dayWithinYear(t);
    double[] starts = inLeapYear(yearFromTime(t))
        ? new double[] {0, 31, 60, 91, 121, 152, 182, 213, 244, 274, 305, 335}
        : new double[] {0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334};
    return (int) (d - starts[month]) + 1;
  }

  /**
   * The time of day of t, always in [0, 86400000): V8 computes the parts of a date from it, so
   * they are never negative zeros.
   */
  private static double timeWithinDayNonNegative(double t) {
    return t - Math.floor(t / MS_PER_DAY) * MS_PER_DAY;
  }

  /** HourFromTime: NaN for an invalid date, as V8's getters return it. */
  public static double hourFromTime(double t) {
    if (Double.isNaN(t)) {
      return Double.NaN;
    }
    return Math.floor(timeWithinDayNonNegative(t) / 3600000);
  }

  /** MinFromTime: NaN for an invalid date. */
  public static double minFromTime(double t) {
    if (Double.isNaN(t)) {
      return Double.NaN;
    }
    return Math.floor(timeWithinDayNonNegative(t) / 60000) % 60;
  }

  /** SecFromTime: NaN for an invalid date. */
  public static double secFromTime(double t) {
    if (Double.isNaN(t)) {
      return Double.NaN;
    }
    return Math.floor(timeWithinDayNonNegative(t) / 1000) % 60;
  }

  /** msFromTime: NaN for an invalid date. */
  public static double msFromTime(double t) {
    if (Double.isNaN(t)) {
      return Double.NaN;
    }
    return timeWithinDayNonNegative(t) % 1000;
  }

  /** WeekDay: NaN for an invalid date, as the getters return it. */
  public static double weekDayFromTime(double t) {
    if (Double.isNaN(t)) {
      return Double.NaN;
    }
    double day = Math.floor(t / MS_PER_DAY) + 4;
    return ((day % 7) + 7) % 7;
  }

  // -----------------------------------------------------------------------------------------
  // V8's Date.parse
  // -----------------------------------------------------------------------------------------

  /** Date.parse, with V8's ISO 8601 and legacy date parsers. */
  public static double parse(String s) {
    return new Parser(s).parse();
  }

  /**
   * V8's date parser: a strict ISO 8601 form first, then the legacy parser for everything else,
   * with the field assignment, keyword, separator and time zone rules the reference implements.
   */
  private static final class Parser {
    private final String s;
    private final int len;
    private int pos;

    // The date numbers of the legacy parse, assigned when the month is known.
    private final double[] numbers = new double[4];
    private int numberCount;
    private double day = Double.NaN;
    private double year = Double.NaN;
    private int month = -1;
    private int numberCountAtName = -1;
    private boolean numberSeen;

    // The time fields.
    private boolean timeSeen;
    private double hour;
    private double minute;
    private double second;
    private double milli;
    private int amPm;

    // The time fields as the parser reads them: the slot the next field fills (the minute, the
    // second, the millisecond and one more field, which becomes a date number), and whether the
    // value before it was out of range or missing and left the slot to be filled by a later
    // number. The kind of the last field tells a missing one whether it ends the time.
    private int slot;
    private boolean skipped;
    private boolean emptied;
    private int fieldKind;
    /** Whether the last time field read became a date number rather than a stored value. */
    private boolean lastFieldWasNumber;

    private static final int FIELD_HOUR = 0;
    private static final int FIELD_STORED = 1;
    private static final int FIELD_FRACTION = 2;
    private static final int FIELD_EMPTY = 3;

    // The time zone: the offset in minutes east of UTC, applied when set.
    private boolean zoneSet;
    private double zoneOffset;

    // The token before the position, which some separators depend on.
    private int prevKind = NONE;
    private int prevEnd = -1;
    /** Where the number before a dot that follows it ended, for the ISO date test of a sign. */
    private int prevNumberEnd = -1;

    private boolean isoMatched;

    private static final int NONE = 0;
    private static final int NUMBER = 1;
    private static final int MONTH_NAME = 2;
    private static final int FIELD = 3;
    private static final int OTHER = 4;
    /** A dot that directly followed a number: the number's state, but a colon is no error. */
    private static final int NUMBER_DOT = 5;

    Parser(String s) {
      this.s = s;
      this.len = s.length();
    }

    double parse() {
      double iso = tryIso();
      if (isoMatched) {
        return iso;
      }
      return legacy();
    }

    /**
     * The ISO 8601 form, which must take the whole string: [+-]YYYYYY[-MM[-DD]] followed by
     * ['T']HH:mm[:ss[.f...]] and a zone of 'Z' or an offset in hours and minutes. A space between
     * the date and the time is not part of it: those strings go to the legacy parser, where the
     * two digit year rule applies to the year.
     */
    private double tryIso() {
      int p = 0;
      boolean negative = false;
      boolean signed = false;
      if (p < len && (s.charAt(p) == '+' || s.charAt(p) == '-')) {
        negative = s.charAt(p) == '-';
        signed = true;
        p++;
      }
      int yearDigits = countDigits(p);
      if (signed ? yearDigits != 6 : yearDigits != 4) {
        return Double.NaN;
      }
      double y = negative ? -number(p, yearDigits) : number(p, yearDigits);
      p += yearDigits;
      double m = 0;
      double d = 1;
      if (p < len && s.charAt(p) == '-') {
        p++;
        if (countDigits(p) != 2) {
          return Double.NaN;
        }
        m = number(p, 2) - 1;
        if (m < 0 || m > 11) {
          return Double.NaN;
        }
        p += 2;
        if (p < len && s.charAt(p) == '-') {
          p++;
          if (countDigits(p) != 2) {
            return Double.NaN;
          }
          d = number(p, 2);
          if (d < 1 || d > 31) {
            return Double.NaN;
          }
          p += 2;
        }
      }
      double h = 0;
      double mi = 0;
      double sec = 0;
      double ms = 0;
      boolean hasTime = false;
      if (p < len && (s.charAt(p) == 'T' || s.charAt(p) == 't')) {
        p++;
        if (countDigits(p) != 2) {
          return Double.NaN;
        }
        h = number(p, 2);
        p += 2;
        if (p >= len || s.charAt(p) != ':') {
          return Double.NaN;
        }
        p++;
        if (countDigits(p) != 2) {
          return Double.NaN;
        }
        mi = number(p, 2);
        if (mi > 59) {
          return Double.NaN;
        }
        p += 2;
        hasTime = true;
        if (p < len && s.charAt(p) == ':') {
          p++;
          if (countDigits(p) != 2) {
            return Double.NaN;
          }
          sec = number(p, 2);
          if (sec > 59) {
            return Double.NaN;
          }
          p += 2;
          if (p < len && s.charAt(p) == '.') {
            p++;
            int fractionDigits = countDigits(p);
            if (fractionDigits == 0) {
              return Double.NaN;
            }
            ms = fractionValue(p, fractionDigits);
            p += fractionDigits;
          }
        }
        // An hour of 24 is only valid when the rest of the time is zero.
        if (h == 24 && (mi != 0 || sec != 0 || ms != 0)) {
          return Double.NaN;
        }
        if (h > 24) {
          return Double.NaN;
        }
      }
      double offset = 0;
      boolean utc = false;
      if (p < len) {
        char c = s.charAt(p);
        if (c == 'Z' || c == 'z') {
          utc = true;
          p++;
        } else if (c == '+' || c == '-') {
          boolean zoneNegative = c == '-';
          p++;
          if (p + 2 > len || countDigits(p) < 2) {
            return Double.NaN;
          }
          double offsetHours = number(p, 2);
          p += 2;
          if (p < len && s.charAt(p) == ':') {
            p++;
          }
          if (countDigits(p) != 2) {
            return Double.NaN;
          }
          double offsetMinutes = number(p, 2);
          p += 2;
          if (offsetHours > 23 || offsetMinutes > 59) {
            return Double.NaN;
          }
          offset = offsetHours * 60 + offsetMinutes;
          if (zoneNegative) {
            offset = -offset;
          }
          utc = true;
        }
      }
      if (p != len) {
        return Double.NaN;
      }
      if (!hasTime && utc) {
        // A zone without a time is not part of the ISO syntax.
        return Double.NaN;
      }
      isoMatched = true;
      double t = makeDate(makeDay(y, m, d), makeTime(h, mi, sec, ms));
      if (utc) {
        t -= offset * 60000;
      }
      return timeClip(t);
    }

    private int countDigits(int at) {
      int i = at;
      while (i < len && s.charAt(i) >= '0' && s.charAt(i) <= '9') {
        i++;
      }
      return i - at;
    }

    private double number(int at, int count) {
      double value = 0;
      for (int i = 0; i < count; i++) {
        value = value * 10 + (s.charAt(at + i) - '0');
      }
      return value;
    }

    /** The milliseconds of a fraction, truncated after three digits. */
    private double fractionValue(int at, int digits) {
      double value = 0;
      for (int i = 0; i < 3; i++) {
        value *= 10;
        if (i < digits) {
          value += s.charAt(at + i) - '0';
        }
      }
      return value;
    }

    /** The value of the digits as a decimal fraction of one, however many digits they are. */
    private double decimalFraction(int at, int digits) {
      return number(at, digits) / Math.pow(10, digits);
    }


    // -------------------------------------------------------------------------------------------
    // The legacy parser
    // -------------------------------------------------------------------------------------------

    /**
     * The legacy parser: numbers become the year, the month and the day, a number followed by a
     * colon starts a time whose fields are read after it, keywords name the month, the meridiem and
     * the time zone, and everything else separates them.
     */
    private double legacy() {
      while (pos < len) {
        char c = s.charAt(pos);
        if (isSpace(c)) {
          pos++;
          continue;
        }
        if (c == '+' || c == '-') {
          if (!signIsSeparator(c)) {
            // The sign starts a time zone offset, which needs a time.
            if (!timeSeen || !readZoneOffset()) {
              return Double.NaN;
            }
            // A colon right after an offset is an error, like one after a time field.
            prevKind = FIELD;
            prevEnd = pos;
            continue;
          }
          pos++;
          prevKind = OTHER;
          prevEnd = pos;
          continue;
        }
        if (c == '(') {
          skipParentheses();
          prevKind = OTHER;
          prevEnd = -1;
          continue;
        }
        if (c == ')') {
          // A right parenthesis separates only before the first date or time component.
          if (numberSeen || timeSeen) {
            return Double.NaN;
          }
          pos++;
          continue;
        }
        if (c == ':') {
          // A colon that continues no time separates fields.
          if (pos == prevEnd && (prevKind == NUMBER || prevKind == FIELD)) {
            return Double.NaN;
          }
          pos++;
          prevKind = OTHER;
          prevEnd = pos;
          continue;
        }
        if (isSeparator(c)) {
          pos++;
          if (c == '.' && prevKind == NUMBER && pos == prevEnd + 1) {
            // A dot directly after a number keeps its state for the sign that may follow it.
            prevNumberEnd = prevEnd;
            prevKind = NUMBER_DOT;
            prevEnd = pos;
            continue;
          }
          prevKind = OTHER;
          prevEnd = pos;
          continue;
        }
        if (c >= '0' && c <= '9') {
          if (!readNumber()) {
            return Double.NaN;
          }
          continue;
        }
        if (!readWord()) {
          return Double.NaN;
        }
      }
      return assemble();
    }

    /**
     * Whether a plus or a minus at this position separates fields rather than starting a time zone
     * offset: a minus before the first date or time component, right after a month name, right
     * after a number that ends no ISO date (also through a dot that directly follows it), or right
     * after a time field that a value out of range left empty. A plus separates only before the
     * first date or time component.
     */
    private boolean signIsSeparator(char c) {
      if (!numberSeen && !timeSeen) {
        return true;
      }
      if (pos != prevEnd || c != '-') {
        return false;
      }
      if (prevKind == MONTH_NAME) {
        return true;
      }
      if (prevKind == NUMBER) {
        return !isoDateEndingAt(pos);
      }
      if (prevKind == NUMBER_DOT) {
        return !isoDateEndingAt(prevNumberEnd);
      }
      return prevKind == FIELD && skipped;
    }

    /** Reads a number: the hour of a time, the value of a time field that is empty, or a date number. */
    private boolean readNumber() {
      int start = pos;
      int digits = countDigits(start);
      double value = number(start, digits);
      int after = start + digits;
      char next = after < len ? s.charAt(after) : 0;
      boolean dateField = isoDateField(start, digits, value);
      if (next == ':' && digits <= 3 && !dateField && (skipped || emptied || !timeSeen)) {
        // The hour of a time, or a number that fills the field a value out of range left empty and
        // goes on reading the time.
        pos = after;
        if (!readTime(value)) {
          return false;
        }
        prevKind = lastFieldWasNumber ? NUMBER : FIELD;
        prevEnd = pos;
        return true;
      }
      boolean colon = next == ':';
      if (colon && !dateField) {
        // A colon after a number separates fields only when the number is the year of an ISO date
        // at the start of the string.
        if (digits < 4 || !isoYearAtStart(start, digits)) {
          return false;
        }
      }
      // A minus before six digits at the start of the string is the sign of the year.
      if (digits == 6 && start == 1 && s.charAt(0) == '-') {
        value = -value;
      }
      pos = colon ? after + 1 : after;
      if ((skipped || emptied) && slot <= 2) {
        // The number fills the field a value out of range left empty, and the time goes on. A
        // value that fits no field becomes a date number and leaves the field to a later one.
        int slotBefore = slot;
        if (!fillSlot(value)) {
          return false;
        }
        if (slot == slotBefore) {
          skipped = true;
          prevKind = NUMBER;
          prevEnd = pos;
          return true;
        }
        if (!fieldEnds() || !readFields()) {
          return false;
        }
        prevKind = lastFieldWasNumber ? NUMBER : FIELD;
        prevEnd = pos;
        return true;
      }
      if (!addNumber(value)) {
        return false;
      }
      prevKind = colon ? OTHER : NUMBER;
      prevEnd = pos;
      return true;
    }

    /**
     * Reads the time whose hour is the value, or the value that fills the field a previous value
     * left empty, and then the fields that follow.
     */
    private boolean readTime(double value) {
      if (!timeSeen) {
        if (value > 24) {
          return false;
        }
        hour = value;
        timeSeen = true;
        slot = 0;
        skipped = false;
        emptied = false;
        fieldKind = FIELD_HOUR;
      } else if (!fillSlot(value) || !fieldEnds()) {
        return false;
      }
      return readFields();
    }

    /**
     * Fills the field at the cursor with the value. A value out of range for the field becomes a
     * date number, and the field stays to be filled by a later number.
     */
    private boolean fillSlot(double value) {
      if (value <= slotMax(slot)) {
        storeSlot(slot, value);
        slot++;
        skipped = false;
        emptied = false;
        fieldKind = FIELD_STORED;
        return true;
      }
      return addNumber(value);
    }

    /** The largest value the time field at the cursor takes. */
    private static double slotMax(int slot) {
      return slot == 2 ? 999 : 59;
    }

    private void storeSlot(int slot, double value) {
      if (slot == 0) {
        minute = value;
      } else if (slot == 1) {
        second = value;
      } else {
        milli = value;
      }
    }

    /**
     * Reads the time fields after the hour: the minutes, the seconds and the milliseconds, each
     * introduced by a colon, the milliseconds also by a dot as a fraction of the second. A value
     * out of range for its field is not stored but becomes a date number, and the field is filled
     * by the next number. One field more than the milliseconds is read and becomes a date number.
     */
    private boolean readFields() {
      while (pos < len) {
        char sep = s.charAt(pos);
        boolean colon = sep == ':';
        if (!colon && sep != '.') {
          break;
        }
        // After a value that became a date number a colon is fatal; a dot reads the field.
        if (colon && skipped) {
          return false;
        }
        // A dot is the fraction of the second in the millisecond field, a fraction of the
        // milliseconds after a colon read them, a plain field in a field that a value out of range
        // or a missing one left empty, and fatal in the others.
        boolean fraction = !colon && slot == 2 && !skipped && !emptied;
        boolean msFraction =
            !colon && slot == 3 && fieldKind == FIELD_STORED && !skipped && !emptied;
        if (!colon && !fraction && !msFraction && slot < 2 && !skipped && !emptied) {
          return false;
        }
        // One field more than the milliseconds is read.
        if (slot >= 4) {
          return false;
        }
        pos++;
        int fieldStart = pos;
        while (pos < len && isSpace(s.charAt(pos))) {
          pos++;
        }
        boolean spaces = pos > fieldStart;
        int start = pos;
        int digits = countDigits(pos);
        pos += digits;
        if (digits == 0) {
          if (fraction || msFraction) {
            return false;
          }
          // A field without a number: right after one that was read it ends the time and leaves
          // the field to a later number, otherwise it leaves it to the next one. Without anything
          // at all after the separator the minutes are read and the seconds come next.
          if (!spaces && fieldKind == FIELD_STORED) {
            pos = fieldStart;
            emptied = true;
            return true;
          }
          if (slot == 0 && !spaces && fieldKind == FIELD_HOUR) {
            slot = 1;
          }
          emptied = true;
          fieldKind = FIELD_EMPTY;
          continue;
        }
        double value;
        if (fraction) {
          value = fractionValue(start, digits);
        } else if (msFraction) {
          value = Math.floor(milli + decimalFraction(start, digits));
        } else {
          value = number(start, digits);
        }
        boolean stored = false;
        lastFieldWasNumber = false;
        if (msFraction) {
          milli = value;
          stored = true;
          skipped = false;
          emptied = false;
        } else if (slot <= 2) {
          if (value <= slotMax(slot)) {
            storeSlot(slot, value);
            slot++;
            stored = true;
            skipped = false;
            emptied = false;
          } else if (!addNumber(value)) {
            return false;
          } else {
            // The value became a date number and the field stays to be filled.
            skipped = true;
          }
        } else {
          // A field after the milliseconds is a date number.
          if (!addNumber(value)) {
            return false;
          }
          lastFieldWasNumber = true;
          slot = 4;
        }
        if (stored && !fraction && !msFraction && !fieldEnds()) {
          return false;
        }
        fieldKind = (fraction || msFraction) ? FIELD_FRACTION : FIELD_STORED;
      }
      return true;
    }

    /** A colon separated field must be followed by a separator, a zone or the end of the string. */
    private boolean fieldEnds() {
      if (pos >= len) {
        return true;
      }
      char after = s.charAt(pos);
      return isSpace(after) || after == ':' || after == '.' || after == '-' || after == '+'
          || after == 'Z' || after == 'z';
    }

    /**
     * Reads a word: a month name, a time zone, a meridiem, or an unknown word, which is allowed
     * only before the first date or time component and only when no number follows it directly.
     */
    private boolean readWord() {
      int start = pos;
      while (pos < len && isWordChar(s.charAt(pos))) {
        pos++;
      }
      int lettersEnd = pos;
      boolean hasDigits = pos < len && s.charAt(pos) >= '0' && s.charAt(pos) <= '9';
      String word = s.substring(start, lettersEnd).toLowerCase();
      int namedMonth = monthIndex(word);
      if (namedMonth >= 0) {
        if (!assignForMonthName()) {
          return false;
        }
        numberCountAtName = numberCount;
        month = namedMonth;
        prevKind = MONTH_NAME;
        prevEnd = lettersEnd;
        return true;
      }
      // A time zone or a meridiem is only one after a date or a time has been read.
      boolean keyword = numberSeen || timeSeen;
      int zone = zoneIndexOf(word);
      if (zone >= 0 && keyword) {
        zoneSet = true;
        zoneOffset = ZONE_OFFSETS[zone];
        // Only the obsolete zone names read an offset that replaces them.
        if (zone <= 3 && !readZoneOffsetAfterKeyword()) {
          return false;
        }
        prevKind = OTHER;
        prevEnd = pos;
        return true;
      }
      if ((word.equals("am") || word.equals("pm")) && keyword) {
        if (!timeSeen) {
          return false;
        }
        amPm = word.equals("pm") ? 2 : 1;
        prevKind = OTHER;
        prevEnd = pos;
        return true;
      }
      if (hasDigits || numberSeen || timeSeen) {
        return false;
      }
      prevKind = OTHER;
      prevEnd = pos;
      return true;
    }

    /** The characters the legacy parser skips between the fields it reads. */
    private static boolean isSeparator(char c) {
      return c == ',' || c == '/' || c == '.' || c == '!' || c == '"' || c == '#' || c == '$'
          || c == '%' || c == '&' || c == '\'' || c == '*' || c == ';' || c == '<' || c == '='
          || c == '>' || c == '?' || c == '@';
    }

    /** The characters that make up a word, which are neither fields nor separators. */
    private static boolean isWordChar(char c) {
      return !isSpace(c) && !isSeparator(c) && c != '(' && c != ')' && c != '+' && c != '-'
          && c != ':' && !(c >= '0' && c <= '9');
    }

    private static boolean isSpace(char c) {
      return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == 11;
    }

    /** Parentheses are skipped, and need not be closed at the end of the string. */
    private void skipParentheses() {
      int depth = 0;
      while (pos < len) {
        char c = s.charAt(pos);
        pos++;
        if (c == '(') {
          depth++;
        } else if (c == ')') {
          depth--;
          if (depth == 0) {
            return;
          }
        }
      }
    }

    /**
     * Whether the number at the given position with the given digits is a field of a dash
     * separated ISO date at the start of the string, which is not the hour of a time: a month of at
     * most twelve or a day of at most thirty-one after a four digit year.
     */
    private boolean isoDateField(int start, int digits, double value) {
      if (digits != 2 || value < 1 || start == 0 || s.charAt(start - 1) != '-') {
        return false;
      }
      int max = isoDateFieldMax(start - 1);
      return max >= value;
    }

    /**
     * Whether the number at the given position with the given digits is the year of an ISO date at
     * the start of the string: four digits, or six after a sign.
     */
    private boolean isoYearAtStart(int start, int digits) {
      if (digits == 4 && start == 0) {
        return true;
      }
      return digits == 6 && start == 1 && (s.charAt(0) == '+' || s.charAt(0) == '-');
    }

    /**
     * Whether the string starts with a complete dash separated ISO date, of a four digit year, a
     * two digit month and a two digit day, that ends just before the given position. A sign after
     * such a date is a time zone offset rather than a separator.
     */
    private boolean isoDateEndingAt(int end) {
      int monthStart = isoMonthStart();
      if (monthStart < 0 || countDigits(monthStart) != 2) {
        return false;
      }
      int dayStart = monthStart + 3;
      return end == dayStart + 2 && countDigits(dayStart) == 2;
    }

    /**
     * The largest value a two digit number after the given dash may have as a field of an ISO date
     * at the start of the string: twelve for the month after the year, thirty-one for the day after
     * a two digit month of at most twelve, or -1 when the dash continues no such date.
     */
    private int isoDateFieldMax(int dash) {
      int monthStart = isoMonthStart();
      if (monthStart < 0 || countDigits(monthStart) != 2) {
        return -1;
      }
      if (dash == monthStart - 1) {
        return 12;
      }
      double month = number(monthStart, 2);
      if (dash == monthStart + 2 && month >= 1 && month <= 12) {
        return 31;
      }
      return -1;
    }

    /**
     * The position the month of a dash separated ISO date at the start of the string starts at:
     * after a four digit year, or after a sign and a six digit year, or -1 when the string starts
     * with no such year followed by a dash.
     */
    private int isoMonthStart() {
      if (len == 0) {
        return -1;
      }
      char first = s.charAt(0);
      if (first == '+' || first == '-') {
        return countDigits(1) == 6 ? 8 : -1;
      }
      int yearDigits = countDigits(0);
      if (yearDigits != 4 || s.charAt(yearDigits) != '-') {
        return -1;
      }
      return yearDigits + 1;
    }

    /**
     * The numbers seen so far become the day and the year: the first the day (or the year when it
     * cannot be a day), the next one the other field. Returns whether they can be that.
     */
    private boolean assignForMonthName() {
      day = Double.NaN;
      year = Double.NaN;
      if (numberCount == 0) {
        return true;
      }
      double first = numbers[0];
      double second = numberCount > 1 ? numbers[1] : Double.NaN;
      if (first < 1 || first > 31) {
        year = first;
        if (Double.isNaN(second)) {
          return true;
        }
        if (second < 1 || second > 31) {
          return false;
        }
        day = second;
        return true;
      }
      day = first;
      if (!Double.isNaN(second)) {
        year = second;
      }
      return true;
    }

    /** After the obsolete zone names, an offset may follow, across separators, and replaces it. */
    private boolean readZoneOffsetAfterKeyword() {
      int save = pos;
      while (pos < len && (isSpace(s.charAt(pos)) || isSeparator(s.charAt(pos)))) {
        pos++;
      }
      if (pos < len && (s.charAt(pos) == '+' || s.charAt(pos) == '-')) {
        return readZoneOffset();
      }
      pos = save;
      return true;
    }

    /**
     * A time zone offset: a sign, then the digits of the hour and, when a colon follows them, one
     * or two digits of at most fifty-nine for the minutes. Without a colon the hour is one or two
     * digits, or three or four of which the last two are the minutes; five or more digits are no
     * offset. Minutes that are more than two digits or more than fifty-nine are left over: the
     * colon is consumed and they are read as a date number.
     */
    private boolean readZoneOffset() {
      char sign = s.charAt(pos);
      pos++;
      int start = pos;
      int digits = countDigits(start);
      if (digits == 0) {
        return false;
      }
      double hours;
      double minutes = 0;
      if (start + digits < len && s.charAt(start + digits) == ':') {
        int minuteStart = start + digits + 1;
        int minuteDigits = countDigits(minuteStart);
        hours = number(start, digits);
        pos = minuteStart;
        if (minuteDigits > 0 && minuteDigits <= 2) {
          double value = number(minuteStart, minuteDigits);
          if (value <= 59) {
            minutes = value;
            pos = minuteStart + minuteDigits;
          }
        }
      } else if (digits <= 2) {
        hours = number(start, digits);
        pos = start + digits;
      } else if (digits <= 4) {
        hours = number(start, digits - 2);
        minutes = number(start + digits - 2, 2);
        pos = start + digits;
      } else {
        return false;
      }
      zoneSet = true;
      zoneOffset = hours * 60 + minutes;
      if (sign == '-') {
        zoneOffset = -zoneOffset;
      }
      return true;
    }

    /**
     * Assigns the date numbers to the fields: with a known month they are the day and the year,
     * without one the first two make the month and the day, and the third the year.
     */
    private boolean assignNumbers() {
      if (month >= 0) {
        // A month name assigned the numbers before it; the rest are the day, then the year, and any
        // further one is ignored.
        for (int i = Math.max(numberCountAtName, 0); i < numberCount; i++) {
          double value = numbers[i];
          if (Double.isNaN(day)) {
            if (value >= 1 && value <= 31) {
              day = value;
            } else if (Double.isNaN(year)) {
              year = value;
            } else {
              return false;
            }
          } else if (Double.isNaN(year)) {
            year = value;
          }
        }
        return true;
      }
      double y = Double.NaN;
      int m = -1;
      double d = Double.NaN;
      double first = Double.NaN;
      for (int i = 0; i < numberCount; i++) {
        double value = numbers[i];
        if (!Double.isNaN(y)) {
          // The year came first: the next number is the month, then the day.
          if (m < 0) {
            if (value < 1 || value > 12) {
              return false;
            }
            m = (int) (value - 1);
          } else if (Double.isNaN(d)) {
            if (value < 1 || value > 31) {
              return false;
            }
            d = value;
          } else {
            return false;
          }
        } else if (m >= 0) {
          // A numeric month came first: the next number is the day, then the year.
          if (Double.isNaN(d)) {
            if (value < 1 || value > 31) {
              return false;
            }
            d = value;
          } else {
            y = value;
          }
        } else if (Double.isNaN(first)) {
          first = value;
        } else if (first < 1 || first > 31) {
          // The first number was the year: this one is the month.
          y = first;
          if (value < 1 || value > 12) {
            return false;
          }
          m = (int) (value - 1);
        } else if (value >= 1 && value <= 31) {
          // The first number was ambiguous: it is the month, and this one the day.
          if (first < 1 || first > 12) {
            return false;
          }
          m = (int) (first - 1);
          d = value;
        } else {
          return false;
        }
      }
      if (!Double.isNaN(first) && m < 0 && Double.isNaN(y)) {
        // The only numbers did not fill the month: the first is the day, or the year.
        if (first >= 1 && first <= 31) {
          d = first;
        } else {
          y = first;
        }
      }
      year = y;
      month = m;
      day = d;
      return true;
    }

    /** Assembles the date, with the defaults and the two digit year rule of the reference. */
    private double assemble() {
      if (!numberSeen) {
        return Double.NaN;
      }
      if (!assignNumbers()) {
        return Double.NaN;
      }
      double m = month;
      double d = day;
      double y = year;
      if (m < 0) {
        if (!Double.isNaN(d)) {
          // The only number was the month.
          if (d < 1 || d > 12) {
            return Double.NaN;
          }
          m = d - 1;
        } else {
          m = 0;
        }
        d = 1;
      }
      if (Double.isNaN(d)) {
        d = 1;
      }
      if (Double.isNaN(y)) {
        y = 2001;
      } else if (y >= 0 && y < 100) {
        y += y < 50 ? 2000 : 1900;
      }
      if (amPm != 0) {
        if (hour > 12) {
          return Double.NaN;
        }
        hour = amPm == 2 ? hour % 12 + 12 : hour % 12;
      }
      if (hour == 24 && timeSeen && (minute != 0 || second != 0 || milli != 0)) {
        return Double.NaN;
      }
      double dayValue = makeDay(y, m, d);
      if (Double.isNaN(dayValue)) {
        return Double.NaN;
      }
      double t = makeDate(dayValue, makeTime(hour, minute, second, milli));
      if (zoneSet) {
        t -= zoneOffset * 60000;
      }
      return timeClip(t);
    }

    /** Adds a date number; a fourth one is fatal. */
    private boolean addNumber(double value) {
      if (numberCount >= 3) {
        return false;
      }
      numbers[numberCount++] = value;
      numberSeen = true;
      return true;
    }

    private static final String[] MONTH_PREFIXES = {"jan", "feb", "mar", "apr", "may", "jun", "jul",
        "aug", "sep", "oct", "nov", "dec"};

    /** A month name, by its first three letters. */
    private static int monthIndex(String lower) {
      for (int i = 0; i < MONTH_PREFIXES.length; i++) {
        if (lower.startsWith(MONTH_PREFIXES[i])) {
          return i;
        }
      }
      return -1;
    }

    private static final String[] ZONE_KEYWORDS = {"gmt", "ut", "utc", "z", "est", "edt", "cst",
        "cdt", "mst", "mdt", "pst", "pdt"};
    private static final int[] ZONE_OFFSETS = {0, 0, 0, 0, -5 * 60, -4 * 60, -6 * 60, -5 * 60,
        -7 * 60, -6 * 60, -8 * 60, -7 * 60};

    /** The index of a time zone keyword, by its exact name, or -1. */
    private static int zoneIndexOf(String lower) {
      for (int i = 0; i < ZONE_KEYWORDS.length; i++) {
        if (lower.equals(ZONE_KEYWORDS[i])) {
          return i;
        }
      }
      return -1;
    }
  }
}
