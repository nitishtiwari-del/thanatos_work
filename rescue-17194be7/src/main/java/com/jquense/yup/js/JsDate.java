// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/** A JavaScript Date value: a double time value in milliseconds, with NaN as the invalid date. */
public final class JsDate {
  /** The largest time value a Date can hold (ECMAScript ±8.64e15 ms). */
  public static final double MAX_TIME = 8.64e15;

  private static final String[] WEEKDAYS = {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"};
  private static final String[] MONTHS =
      {"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"};

  private final double time;

  private JsDate(double time) {
    this.time = time;
  }

  public static JsDate of(double time) {
    return new JsDate(time);
  }

  /**
   * {@code new Date(year, month, day, hour, minute, second, millisecond)}, the parts constructor: the time
   * the parts name, which the runtime reads as local time and the command's {@code TZ=UTC} pins to UTC. The
   * parts it is not given are the date's zeroed ones, and out-of-range parts roll over as the runtime's
   * calendar does.
   */
  public static JsDate ofParts(double year, double month, double day, double hour, double minute,
      double second, double millisecond) {
    return new JsDate(timeValue(year, month, day, hour, minute, second, millisecond));
  }

  /** The invalid date, as {@code new Date("...")} with an unparseable argument. */
  public static JsDate invalid() {
    return new JsDate(Double.NaN);
  }

  public double time() {
    return time;
  }

  public boolean isValid() {
    return !Double.isNaN(time);
  }

  /** ECMAScript MakeDay, in days since 1970-01-01; month may be outside 0-11. */
  static long makeDay(long year, long month, long date) {
    year += Math.floorDiv(month, 12);
    month = Math.floorMod(month, 12);
    long t = (year - 1970) * 365
        + Math.floorDiv(year - 1969, 4)
        - Math.floorDiv(year - 1901, 100)
        + Math.floorDiv(year - 1601, 400);
    t += monthStartOffset(month, isLeapYear(year));
    return t + date - 1;
  }

  private static long monthStartOffset(long month, boolean leap) {
    long[] before = {0, 31, leap ? 60 : 59, leap ? 91 : 90, leap ? 121 : 120, leap ? 152 : 151,
        leap ? 182 : 181, leap ? 213 : 212, leap ? 244 : 243, leap ? 274 : 273, leap ? 305 : 304,
        leap ? 335 : 334};
    return before[(int) month];
  }

  static boolean isLeapYear(long y) {
    return y % 4 == 0 && (y % 100 != 0 || y % 400 == 0);
  }

  /** The calendar year holding the given day count. */
  static int yearOf(long days) {
    long year = 1970 + Math.floorDiv(days, 146_097L) * 400;
    while (makeDay(year, 0, 1) > days) {
      year--;
    }
    while (makeDay(year + 1, 0, 1) <= days) {
      year++;
    }
    return (int) year;
  }

  static int monthOf(long days) {
    return dayParts(days)[0];
  }

  static int dayOf(long days) {
    return dayParts(days)[1];
  }

  private static int[] dayParts(long days) {
    int year = yearOf(days);
    long dayOfYear = days - makeDay(year, 0, 1);
    boolean leap = isLeapYear(year);
    long[] lengths = {31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31};
    int month = 0;
    while (dayOfYear >= lengths[month]) {
      dayOfYear -= lengths[month];
      month++;
    }
    return new int[] {month, (int) dayOfYear + 1};
  }

  /** Date.prototype.toISOString, throwing a RangeError for the invalid date as the runtime does. */
  public String toISOString() {
    if (!isValid()) {
      throw JsThrow.rangeError("Invalid time value");
    }
    long millis = (long) time;
    long days = Math.floorDiv(millis, 86_400_000L);
    long dayMillis = millis - days * 86_400_000L;
    int hour = (int) Math.floorDiv(dayMillis, 3_600_000L);
    int minute = (int) Math.floorDiv(dayMillis - hour * 3_600_000L, 60_000L);
    int second = (int) Math.floorDiv(dayMillis - hour * 3_600_000L - minute * 60_000L, 1000L);
    int ms = (int) (dayMillis - hour * 3_600_000L - minute * 60_000L - second * 1000L);
    int year = yearOf(days);
    int month = monthOf(days);
    int day = dayOf(days);
    StringBuilder sb = new StringBuilder(24);
    if (year < 0 || year > 9999) {
      sb.append(year < 0 ? '-' : '+').append(String.format("%06d", Math.abs(year)));
    } else {
      sb.append(String.format("%04d", year));
    }
    sb.append('-').append(String.format("%02d", month + 1))
        .append('-').append(String.format("%02d", day))
        .append('T')
        .append(String.format("%02d", hour)).append(':')
        .append(String.format("%02d", minute)).append(':')
        .append(String.format("%02d", second)).append('.')
        .append(String.format("%03d", ms)).append('Z');
    return sb.toString();
  }

  /**
   * Date.prototype.toString in the command's UTC environment:
   * "EEE MMM dd yyyy HH:mm:ss GMT+0000 (Coordinated Universal Time)".
   */
  public String toDateString() {
    if (!isValid()) {
      return "Invalid Date";
    }
    long millis = (long) time;
    long days = Math.floorDiv(millis, 86_400_000L);
    long dayMillis = millis - days * 86_400_000L;
    int hour = (int) Math.floorDiv(dayMillis, 3_600_000L);
    int minute = (int) Math.floorDiv(dayMillis - hour * 3_600_000L, 60_000L);
    int second = (int) Math.floorDiv(dayMillis - hour * 3_600_000L - minute * 60_000L, 1000L);
    int year = yearOf(days);
    int month = monthOf(days);
    int day = dayOf(days);
    // 1970-01-01 was a Thursday.
    int weekday = (int) Math.floorMod(days + 4, 7);
    StringBuilder sb = new StringBuilder(60);
    sb.append(WEEKDAYS[weekday]).append(' ').append(MONTHS[month]).append(' ')
        .append(String.format("%02d", day)).append(' ');
    if (year < 0) {
      sb.append(String.format("-%06d", -year));
    } else {
      sb.append(String.format("%04d", year));
    }
    sb.append(' ')
        .append(String.format("%02d", hour)).append(':')
        .append(String.format("%02d", minute)).append(':')
        .append(String.format("%02d", second))
        .append(" GMT+0000 (Coordinated Universal Time)");
    return sb.toString();
  }

  @Override
  public String toString() {
    return toDateString();
  }

  /** Date.parse: the time value of a date string, as the runtime parses it with UTC as the local time. */
  public static double parse(String input) {
    return DateParse.parse(input);
  }

  /**
   * Date.UTC, and the Date constructor's parts: the time value of the given parts, which may be out of
   * range, NaN, or the parts of a time only. A year in 0-99 is a year of the 1900s. Values outside the range
   * of time values are NaN.
   */
  public static double utc(double year, double month, double day, double hour, double minute, double second,
      double millisecond) {
    if (year >= 0 && year <= 99) {
      year = 1900 + year;
    }
    return timeValue(year, month, day, hour, minute, second, millisecond);
  }

  /**
   * The time value of the given parts exactly as they are written: the date parts may be out of range and
   * normalize, and a value outside the range of time values is NaN. The date string parsers use this, where
   * a two-digit year is the runtime's rule, not the 1900s.
   */
  static double timeValue(double year, double month, double day, double hour, double minute, double second,
      double millisecond) {
    if (Double.isNaN(year) || Double.isNaN(month) || Double.isNaN(day) || Double.isNaN(hour)
        || Double.isNaN(minute) || Double.isNaN(second) || Double.isNaN(millisecond)) {
      return Double.NaN;
    }
    if (Math.abs(year) > 1e15 || Math.abs(month) > 1e15 || Math.abs(day) > 1e15) {
      return Double.NaN;
    }
    long days = makeDay((long) toInteger(year), (long) toInteger(month), (long) toInteger(day));
    double time = days * 86_400_000.0 + makeTime(hour, minute, second, millisecond);
    if (Double.isNaN(time) || Math.abs(time) > MAX_TIME) {
      return Double.NaN;
    }
    return time;
  }

  /** ECMAScript MakeTime, in milliseconds; the parts may be out of range or fractional. */
  private static double makeTime(double hour, double minute, double second, double millisecond) {
    if (Double.isInfinite(hour) || Double.isInfinite(minute) || Double.isInfinite(second)
        || Double.isInfinite(millisecond)) {
      return Double.NaN;
    }
    return toInteger(hour) * 3_600_000 + toInteger(minute) * 60_000 + toInteger(second) * 1000
        + toInteger(millisecond);
  }

  /** ECMAScript ToIntegerOrInfinity, which truncates towards zero. */
  private static double toInteger(double value) {
    if (Double.isNaN(value) || value == 0) {
      return 0;
    }
    return value < 0 ? Math.ceil(value) : Math.floor(value);
  }
}
