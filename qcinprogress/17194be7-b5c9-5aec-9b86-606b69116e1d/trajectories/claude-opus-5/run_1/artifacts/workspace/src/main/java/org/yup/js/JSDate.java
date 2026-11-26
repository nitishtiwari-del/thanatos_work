/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

/**
 * A JavaScript {@code Date}: one time value in milliseconds since the epoch, NaN when invalid. The
 * local time zone is UTC, as the command runs with {@code TZ=UTC}.
 */
public final class JSDate implements JSMembers, JS.Stringly {
  private static final String[] WEEKDAYS = {"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"};
  private static final String[] MONTHS = {
    "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"
  };
  private static final double MS_PER_DAY = 86400000.0;

  private final double time;

  private JSDate(double time) {
    this.time = time;
  }

  /** {@code new Date(timeValue)}. */
  public static JSDate ofTime(double time) {
    return new JSDate(timeClip(time));
  }

  /** {@code new Date(string)}. */
  public static JSDate parse(String text) {
    return new JSDate(timeClip(DateParse.parse(text)));
  }

  /** {@code new Date(value)} for an arbitrary JavaScript value. */
  public static JSDate of(Object value) {
    Object primitive = JS.toPrimitive(value, "default");
    if (primitive instanceof String) return parse((String) primitive);
    return ofTime(JS.toNumber(primitive));
  }

  public double time() {
    return time;
  }

  public boolean isValid() {
    return !Double.isNaN(time);
  }

  /** {@code TimeClip}. */
  public static double timeClip(double time) {
    if (Double.isNaN(time) || Double.isInfinite(time) || Math.abs(time) > 8.64e15) {
      return Double.NaN;
    }
    double truncated = time < 0 ? Math.ceil(time) : Math.floor(time);
    return truncated == 0 ? 0 : truncated;
  }

  /** {@code Date.UTC}-style construction from broken-down fields. */
  public static double makeDate(double year, double month, double day, double hour, double minute,
      double second, double millisecond) {
    if (Double.isNaN(year) || Double.isNaN(month) || Double.isNaN(day) || Double.isNaN(hour)
        || Double.isNaN(minute) || Double.isNaN(second) || Double.isNaN(millisecond)) {
      return Double.NaN;
    }
    double days = makeDay(year, month, day);
    double timeOfDay = hour * 3600000.0 + minute * 60000.0 + second * 1000.0 + millisecond;
    return days * MS_PER_DAY + timeOfDay;
  }

  /** {@code MakeDay(year, month, date)}. */
  public static double makeDay(double year, double month, double date) {
    double ym = year + Math.floor(month / 12);
    if (Double.isNaN(ym) || Double.isInfinite(ym) || Math.abs(ym) > 400000) return Double.NaN;
    int mn = (int) (month - Math.floor(month / 12) * 12);
    long days = daysFromYear((long) ym);
    for (int i = 0; i < mn; i++) days += daysInMonth(i, isLeapYear((long) ym));
    return days + date - 1;
  }

  private static boolean isLeapYear(long year) {
    return (year % 4 == 0 && year % 100 != 0) || year % 400 == 0;
  }

  private static int daysInMonth(int month, boolean leap) {
    switch (month) {
      case 1:
        return leap ? 29 : 28;
      case 3:
      case 5:
      case 8:
      case 10:
        return 30;
      default:
        return 31;
    }
  }

  /** The day number of January 1st of a year. */
  private static long daysFromYear(long year) {
    return 365 * (year - 1970) + floorDiv(year - 1969, 4) - floorDiv(year - 1901, 100)
        + floorDiv(year - 1601, 400);
  }

  private static long floorDiv(long a, long b) {
    return Math.floorDiv(a, b);
  }

  private long day() {
    return (long) Math.floor(time / MS_PER_DAY);
  }

  public int year() {
    long days = day();
    long year = 1970 + (long) Math.floor(days / 365.2425);
    while (daysFromYear(year) > days) year--;
    while (daysFromYear(year + 1) <= days) year++;
    return (int) year;
  }

  public int month() {
    long days = day() - daysFromYear(year());
    boolean leap = isLeapYear(year());
    int month = 0;
    while (days >= daysInMonth(month, leap)) {
      days -= daysInMonth(month, leap);
      month++;
    }
    return month;
  }

  public int dayOfMonth() {
    long days = day() - daysFromYear(year());
    boolean leap = isLeapYear(year());
    int month = 0;
    while (days >= daysInMonth(month, leap)) {
      days -= daysInMonth(month, leap);
      month++;
    }
    return (int) days + 1;
  }

  public int weekDay() {
    return (int) Math.floorMod(day() + 4, 7L);
  }

  public int hours() {
    return (int) Math.floorMod((long) Math.floor(time / 3600000.0), 24L);
  }

  public int minutes() {
    return (int) Math.floorMod((long) Math.floor(time / 60000.0), 60L);
  }

  public int seconds() {
    return (int) Math.floorMod((long) Math.floor(time / 1000.0), 60L);
  }

  public int milliseconds() {
    return (int) Math.floorMod((long) Math.floor(time), 1000L);
  }

  /** {@code MakeFullYear}: the two-digit years of {@code new Date(y, m)} and {@code Date.UTC}. */
  public static double makeFullYear(double year) {
    if (Double.isNaN(year)) return Double.NaN;
    double integral = year < 0 ? Math.ceil(year) : Math.floor(year);
    return integral >= 0 && integral <= 99 ? 1900 + integral : integral;
  }

  /** {@code Date.prototype.toISOString()}. */
  public String toISOString() {
    if (!isValid()) throw JSError.rangeError("Invalid time value");
    int year = year();
    String yearText;
    if (year < 0) {
      yearText = "-" + pad(-year, 6);
    } else if (year > 9999) {
      yearText = "+" + pad(year, 6);
    } else {
      yearText = pad(year, 4);
    }
    return yearText + "-" + pad(month() + 1, 2) + "-" + pad(dayOfMonth(), 2) + "T" + pad(hours(), 2)
        + ":" + pad(minutes(), 2) + ":" + pad(seconds(), 2) + "." + pad(milliseconds(), 3) + "Z";
  }

  /** {@code Date.prototype.toString()}. */
  public String dateToString() {
    if (!isValid()) return "Invalid Date";
    int year = year();
    String yearText = year < 0 ? "-" + pad(-year, 4) : pad(year, 4);
    return WEEKDAYS[weekDay()] + " " + MONTHS[month()] + " " + pad(dayOfMonth(), 2) + " " + yearText
        + " " + pad(hours(), 2) + ":" + pad(minutes(), 2) + ":" + pad(seconds(), 2)
        + " GMT+0000 (Coordinated Universal Time)";
  }

  private static String pad(int value, int width) {
    String text = String.valueOf(value);
    return "0".repeat(Math.max(0, width - text.length())) + text;
  }

  @Override
  public String jsToString() {
    return dateToString();
  }

  @Override
  public Object getMember(String key) {
    return JSUndefined.VALUE;
  }

  @Override
  public String toString() {
    return dateToString();
  }
}
