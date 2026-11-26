// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * A JavaScript Date: a number of milliseconds since the epoch, or NaN.
 *
 * <p>All conversions are the ECMAScript ones, with the fractional part of the time value dropped
 * the way V8 drops it (truncation toward zero) before the value is split into fields.
 */
public final class JsDate {
  private static final double MAX_TIME = 8.64e15;

  /** Milliseconds in a day. */
  static final double MS_PER_DAY = 8.64e7;

  private static final String[] WEEKDAYS = {
    "Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"
  };
  private static final String[] MONTHS = {
    "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"
  };

  private final double time;

  public JsDate(double time) {
    this.time = time;
  }

  public static JsDate invalid() {
    return new JsDate(Double.NaN);
  }

  public double time() {
    return time;
  }

  /** TimeClip: whether the value is a valid date. */
  public boolean isValid() {
    return time == time && Math.abs(time) <= MAX_TIME;
  }

  /** The whole milliseconds of the value, truncated toward zero the way V8 does. */
  long millis() {
    return (long) time;
  }

  private static long floorDiv(long x, long y) {
    return Math.floorDiv(x, y);
  }

  private static long floorMod(long x, long y) {
    return Math.floorMod(x, y);
  }

  /** The number of days since the epoch. */
  long day() {
    return floorDiv(millis(), (long) MS_PER_DAY);
  }

  /** The milliseconds within the current day, always in [0, 86400000). */
  long msInDay() {
    return floorMod(millis(), (long) MS_PER_DAY);
  }

  /** The year, per ECMAScript's YearFromTime. */
  public long year() {
    return yearFromTime(day());
  }

  private static long yearFromTime(long day) {
    // The year that contains the given day; ECMAScript's own year computation.
    long year = (long) Math.floor(day / 365.2425) + 1970;
    while (dayFromYear(year) > day) year--;
    while (dayFromYear(year + 1) <= day) year++;
    return year;
  }

  private static boolean inLeapYear(long year) {
    long y = year;
    return (y % 4 == 0 && y % 100 != 0) || y % 400 == 0;
  }

  private static long dayFromYear(long year) {
    long y = year;
    long days = 365 * (y - 1970) + Math.floorDiv(y - 1969, 4) - Math.floorDiv(y - 1901, 100)
        + Math.floorDiv(y - 1601, 400);
    return days;
  }

  private static final long[] DAYS_BEFORE_MONTH = {
    0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334
  };

  /** The month of the year, 0-based. */
  public int month() {
    long day = day();
    long year = yearFromTime(day);
    long dayInYear = day - dayFromYear(year);
    int leap = inLeapYear(year) ? 1 : 0;
    int month = 0;
    while (month < 11 && dayInYear >= DAYS_BEFORE_MONTH[month + 1] + (month >= 1 ? leap : 0)) {
      month++;
    }
    return month;
  }

  /** The day of the month, 1-based. */
  public long dayOfMonth() {
    long day = day();
    long year = yearFromTime(day);
    long dayInYear = day - dayFromYear(year);
    int leap = inLeapYear(year) ? 1 : 0;
    int month = month();
    return dayInYear - DAYS_BEFORE_MONTH[month] - (month >= 2 ? leap : 0) + 1;
  }

  /** The weekday, 0-based from Sunday. */
  public int weekday() {
    long day = day();
    long k = floorMod(day + 4, 7); // 1970-01-01 was a Thursday
    return (int) k;
  }

  public long hour() {
    return msInDay() / 3600000;
  }

  public long minute() {
    return (msInDay() % 3600000) / 60000;
  }

  public long second() {
    return (msInDay() % 60000) / 1000;
  }

  public long millisecond() {
    return msInDay() % 1000;
  }

  /** Date.prototype.toISOString. */
  public String toISOString() {
    if (!isValid()) {
      throw JsError.rangeError("Invalid time value");
    }
    long year = year();
    StringBuilder sb = new StringBuilder();
    if (year < 0 || year > 9999) {
      sb.append(year < 0 ? '-' : '+');
      String digits = Long.toString(Math.abs(year));
      sb.append(digits.length() >= 6 ? digits : "000000".substring(digits.length()) + digits);
    } else {
      String digits = Long.toString(year);
      sb.append(digits.length() >= 4 ? digits : "0000".substring(digits.length()) + digits);
    }
    sb.append('-');
    pad2(sb, month() + 1);
    sb.append('-');
    pad2(sb, dayOfMonth());
    sb.append('T');
    pad2(sb, hour());
    sb.append(':');
    pad2(sb, minute());
    sb.append(':');
    pad2(sb, second());
    sb.append('.');
    pad3(sb, millisecond());
    sb.append('Z');
    return sb.toString();
  }

  /** Date.prototype.toString, as Node prints it with TZ=UTC. */
  public String toStringJs() {
    if (!isValid()) return "Invalid Date";
    StringBuilder sb = new StringBuilder();
    sb.append(WEEKDAYS[weekday()]).append(' ');
    sb.append(MONTHS[month()]).append(' ');
    pad2(sb, dayOfMonth());
    sb.append(' ');
    sb.append(yearString());
    sb.append(' ');
    pad2(sb, hour());
    sb.append(':');
    pad2(sb, minute());
    sb.append(':');
    pad2(sb, second());
    sb.append(" GMT+0000 (Coordinated Universal Time)");
    return sb.toString();
  }

  private String yearString() {
    long year = year();
    if (year < 0) {
      return Long.toString(year);
    }
    String digits = Long.toString(year);
    return digits.length() >= 4 ? digits : "0000".substring(digits.length()) + digits;
  }

  private static void pad2(StringBuilder sb, long value) {
    if (value < 10) sb.append('0');
    sb.append(Long.toString(value));
  }

  private static void pad3(StringBuilder sb, long value) {
    if (value < 100) sb.append('0');
    if (value < 10) sb.append('0');
    sb.append(Long.toString(value));
  }

  @Override
  public String toString() {
    return toStringJs();
  }
}
