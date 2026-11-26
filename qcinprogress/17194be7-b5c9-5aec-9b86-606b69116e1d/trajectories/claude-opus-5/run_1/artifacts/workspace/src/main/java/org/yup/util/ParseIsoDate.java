/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 *
 * A modified version of "Date.parse with progressive enhancement for ISO 8601", NON-CONFORMANT
 * EDITION (MIT, 2011 Colin Snover).
 */
package org.yup.util;

import org.yup.js.JS;
import org.yup.js.JSDate;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;

/** The ISO 8601 parsing of the date schema and of {@code string().datetime()}. */
public final class ParseIsoDate {
  private static final JSRegExp ISO = JSRegExp.of(
      "^(\\d{4}|[+-]\\d{6})(?:-?(\\d{2})(?:-?(\\d{2}))?)?(?:[ T]?(\\d{2}):?(\\d{2})"
          + "(?::?(\\d{2})(?:[,.](\\d{1,}))?)?(?:(Z)|([+-])(\\d{2})(?::?(\\d{2}))?)?)?$",
      "");

  private ParseIsoDate() {}

  /** The pieces of an ISO date string, or null when it is not one. */
  public static final class Struct {
    public final double year;
    public final double month;
    public final double day;
    public final double hour;
    public final double minute;
    public final double second;
    public final double millisecond;
    public final Object precision;
    public final Object z;
    public final Object plusMinus;
    public final double hourOffset;
    public final double minuteOffset;

    Struct(JSRegExp.Match match) {
      year = toNumber(match.group(1), 0);
      month = toNumber(match.group(2), 1) - 1;
      day = toNumber(match.group(3), 1);
      hour = toNumber(match.group(4), 0);
      minute = toNumber(match.group(5), 0);
      second = toNumber(match.group(6), 0);
      Object fraction = match.group(7);
      if (JS.truthy(fraction)) {
        String digits = (String) fraction;
        millisecond = toNumber(digits.substring(0, Math.min(3, digits.length())), 0);
        precision = (double) digits.length();
      } else {
        millisecond = 0;
        precision = JSUndefined.VALUE;
      }
      z = JS.truthy(match.group(8)) ? match.group(8) : JSUndefined.VALUE;
      plusMinus = JS.truthy(match.group(9)) ? match.group(9) : JSUndefined.VALUE;
      hourOffset = toNumber(match.group(10), 0);
      minuteOffset = toNumber(match.group(11), 0);
    }
  }

  /** {@code Number(str) || defaultValue}. */
  private static double toNumber(Object text, double defaultValue) {
    double value = JS.toNumber(text);
    return JS.truthy(value) ? value : defaultValue;
  }

  public static Struct parseDateStruct(String date) {
    JSRegExp.Match match = ISO.find(date, 0);
    return match == null ? null : new Struct(match);
  }

  /** The time value of an ISO date string, falling back to {@code Date.parse}. */
  public static double parseIsoDate(Object value) {
    String date = JS.toStr(value);
    Struct struct = parseDateStruct(date);
    if (struct == null) return JSDate.parse(date).time();

    if (struct.z == JSUndefined.VALUE && struct.plusMinus == JSUndefined.VALUE) {
      return JSDate.timeClip(JSDate.makeDate(JSDate.makeFullYear(struct.year), struct.month,
          struct.day, struct.hour, struct.minute, struct.second, struct.millisecond));
    }
    double totalMinutesOffset = 0;
    if (!"Z".equals(struct.z) && struct.plusMinus != JSUndefined.VALUE) {
      totalMinutesOffset = struct.hourOffset * 60 + struct.minuteOffset;
      if ("+".equals(struct.plusMinus)) totalMinutesOffset = 0 - totalMinutesOffset;
    }
    return JSDate.timeClip(JSDate.makeDate(JSDate.makeFullYear(struct.year), struct.month,
        struct.day, struct.hour, struct.minute + totalMinutesOffset, struct.second,
        struct.millisecond));
  }
}
