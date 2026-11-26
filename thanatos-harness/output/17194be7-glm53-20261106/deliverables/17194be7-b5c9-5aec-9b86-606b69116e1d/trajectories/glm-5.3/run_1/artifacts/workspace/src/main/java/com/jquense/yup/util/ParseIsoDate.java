// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Date.parse with progressive enhancement for ISO 8601 <https://github.com/csnover/js-iso8601>,
// NON-CONFORMANT EDITION, © 2011 Colin Snover <http://zetafleet.com>, MIT licensed, as the
// original library carried it.
package com.jquense.yup.util;

import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsDateParse;
import com.jquense.yup.js.JsNumber;

/**
 * The library's own ISO 8601 reader, a little more permissive than the runtime's: it decides the
 * timezone of a timestamp and hands everything else to {@link JsDateParse}.
 */
public final class ParseIsoDate {
  private ParseIsoDate() {}

  // 1 YYYY  2 MM  3 DD  4 HH  5 mm  6 ss  7 msec  8 Z  9 ±  10 tzHH  11 tzmm
  private static final java.util.regex.Pattern ISO =
      java.util.regex.Pattern.compile(
          "^(\\d{4}|[+-]\\d{6})(?:-?(\\d{2})(?:-?(\\d{2}))?)?"
              + "(?:[ T]?(\\d{2}):?(\\d{2})(?::?(\\d{2})(?:[,.](\\d{1,}))?)?"
              + "(?:(Z)|([+-])(\\d{2})(?::?(\\d{2}))?)?)?$");

  /** The fields of a timestamp as the reader sees them. */
  public static final class Struct {
    public double year;
    public double month;
    public double day = 1;
    public double hour;
    public double minute;
    public double second;
    public double millisecond;
    public Object precision; // the number of sub-second digits or undefined
    public Object z; // "Z" or undefined
    public Object plusMinus; // "+" or "-" or undefined
    public double hourOffset;
    public double minuteOffset;
  }

  /** The fields of an ISO 8601 timestamp, or null when the value is not one. */
  public static Struct parseDateStruct(String date) {
    java.util.regex.Matcher matcher = ISO.matcher(date);
    if (!matcher.find()) return null;

    Struct struct = new Struct();
    struct.year = toNumber(matcher.group(1));
    struct.month = toNumber(matcher.group(2), 1) - 1;
    struct.day = toNumber(matcher.group(3), 1);
    struct.hour = toNumber(matcher.group(4));
    struct.minute = toNumber(matcher.group(5));
    struct.second = toNumber(matcher.group(6));
    struct.millisecond =
        matcher.group(7) != null ? toNumber(jsSubstring(matcher.group(7), 0, 3)) : 0;
    struct.precision = matcher.group(7) != null ? (double) matcher.group(7).length() : null;
    struct.z = matcher.group(8) != null ? matcher.group(8) : null;
    struct.plusMinus = matcher.group(9) != null ? matcher.group(9) : null;
    struct.hourOffset = toNumber(matcher.group(10));
    struct.minuteOffset = toNumber(matcher.group(11));
    return struct;
  }

  /** String.prototype.substring, which swaps and clamps its bounds instead of throwing. */
  private static String jsSubstring(String value, int start, int end) {
    if (start < 0) start = 0;
    if (end > value.length()) end = value.length();
    if (start > end) {
      int swap = start;
      start = end;
      end = swap;
    }
    return value.substring(start, end);
  }

  /** The time an ISO 8601 string names, NaN when it names nothing. */
  public static double parseIsoDate(String date) {
    Struct struct = parseDateStruct(date);
    if (struct == null) return JsDateParse.parse(date);

    // Timestamps without a timezone identifier are local time.
    if (struct.z == null && struct.plusMinus == null) {
      return JsDateParse.make(
          struct.year,
          struct.month,
          struct.day,
          struct.hour,
          struct.minute,
          struct.second,
          struct.millisecond);
    }

    double totalMinutesOffset = 0;
    if (!"Z".equals(struct.z) && struct.plusMinus != null) {
      totalMinutesOffset = struct.hourOffset * 60 + struct.minuteOffset;
      if ("+".equals(struct.plusMinus)) totalMinutesOffset = 0 - totalMinutesOffset;
    }

    return JsDateParse.makeUtc(
        (long) struct.year,
        (long) struct.month,
        (long) struct.day,
        (long) struct.hour,
        (long) struct.minute + (long) totalMinutesOffset,
        (long) struct.second,
        struct.millisecond);
  }

  /** `Number(str) || defaultValue`: the number when it is truthy, the default otherwise. */
  private static double toNumber(String value) {
    return toNumber(value, 0);
  }

  private static double toNumber(String value, double defaultValue) {
    double parsed = value == null ? Double.NaN : JsNumber.toNumber(value);
    return parsed == parsed && parsed != 0 ? parsed : defaultValue;
  }
}
