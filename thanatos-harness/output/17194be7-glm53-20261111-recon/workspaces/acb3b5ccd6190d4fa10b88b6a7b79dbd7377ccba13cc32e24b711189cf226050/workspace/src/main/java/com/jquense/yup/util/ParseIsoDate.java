// SPDX-License-Identifier: MIT
// Copyright (c) 2011 Colin Snover <http://zetafleet.com>
//
// Ported from yup's util/parseIsoDate.ts, a modified version of the file "Date.parse with progressive
// enhancement for ISO 8601" from <https://github.com/csnover/js-iso8601>, NON-CONFORMANT EDITION, released
// under the MIT license.
package com.jquense.yup.util;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;

/**
 * parseIsoDate: the ISO 8601 timestamps the date schema accepts, and the structure the date-time string tests
 * read.
 */
public final class ParseIsoDate {
  //          1 YYYY                2 MM        3 DD              4 HH     5 mm        6 ss           7 msec
  //          8 Z 9 ±   10 tzHH    11 tzmm
  private static final JsRegExp ISO_REG = JsRegExp.create(
      "^(\\d{4}|[+-]\\d{6})(?:-?(\\d{2})(?:-?(\\d{2}))?)?"
          + "(?:[ T]?(\\d{2}):?(\\d{2})(?::?(\\d{2})(?:[,.](\\d{1,}))?)?"
          + "(?:(Z)|([+-])(\\d{2})(?::?(\\d{2}))?)?)?$", "");

  /** The structure of an ISO date string: the parts the date-time tests read. */
  public static final class DateStruct {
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

    DateStruct(double year, double month, double day, double hour, double minute, double second,
        double millisecond, Object precision, Object z, Object plusMinus, double hourOffset,
        double minuteOffset) {
      this.year = year;
      this.month = month;
      this.day = day;
      this.hour = hour;
      this.minute = minute;
      this.second = second;
      this.millisecond = millisecond;
      this.precision = precision;
      this.z = z;
      this.plusMinus = plusMinus;
      this.hourOffset = hourOffset;
      this.minuteOffset = minuteOffset;
    }

    public Object z() {
      return z;
    }

    public Object precision() {
      return precision;
    }
  }

  private ParseIsoDate() {}

  /** parseIsoDate: the time value of an ISO date string, or the runtime's Date.parse of it. */
  public static double parseIsoDate(Object date) {
    DateStruct struct = parseDateStruct(date);
    if (struct == null) {
      return JsDate.parse(Strings.jsToString(date));
    }

    // timestamps without timezone identifiers are local time, which is UTC here
    if (struct.z == Undefined.VALUE && struct.plusMinus == Undefined.VALUE) {
      return JsDate.utc(struct.year, struct.month, struct.day, struct.hour, struct.minute,
          struct.second, struct.millisecond);
    }

    double totalMinutesOffset = 0;
    if (!"Z".equals(struct.z) && struct.plusMinus != Undefined.VALUE) {
      totalMinutesOffset = struct.hourOffset * 60 + struct.minuteOffset;
      if ("+".equals(struct.plusMinus)) {
        totalMinutesOffset = 0 - totalMinutesOffset;
      }
    }

    return JsDate.utc(struct.year, struct.month, struct.day, struct.hour,
        struct.minute + totalMinutesOffset, struct.second, struct.millisecond);
  }

  /** parseDateStruct: the structure of an ISO date string, or null when it is not one. */
  public static DateStruct parseDateStruct(Object date) {
    JsRegExp.Result match = ISO_REG.exec(Strings.jsToString(date));
    if (match == null) {
      return null;
    }
    java.util.List<Object> matches = match.captures();

    Object msec = matches.get(7);
    Object precision = msec == Undefined.VALUE ? Undefined.VALUE
        : (Object) (double) ((String) msec).length();
    Object z = Js.truthy(matches.get(8)) ? matches.get(8) : Undefined.VALUE;
    Object plusMinus = Js.truthy(matches.get(9)) ? matches.get(9) : Undefined.VALUE;
    String msecString = msec == Undefined.VALUE ? "" : (String) msec;

    return new DateStruct(
        toNumber(matches.get(1), 0),
        toNumber(matches.get(2), 1) - 1,
        toNumber(matches.get(3), 1),
        toNumber(matches.get(4), 0),
        toNumber(matches.get(5), 0),
        toNumber(matches.get(6), 0),
        // `substring(0, 3)` of a shorter string is the whole string; any sub-second precision is allowed.
        msec == Undefined.VALUE ? 0 : toNumber(msecString.substring(0, Math.min(3, msecString.length())), 0),
        precision,
        z,
        plusMinus,
        toNumber(matches.get(10), 0),
        toNumber(matches.get(11), 0));
  }

  /** The library's own toNumber: `Number(str) || defaultValue`, so 0 and NaN take the default. */
  private static double toNumber(Object str, double defaultValue) {
    double number = com.jquense.yup.js.Js.toNumber(str);
    return number != number || number == 0 ? defaultValue : number;
  }
}
