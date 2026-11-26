// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// The ISO 8601 date and time format and the legacy formats the ECMAScript implementation-defined parser
// accepts, as V8 accepts them, with UTC as the local time.
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;

/**
 * Date.parse: the time value of a date string, as V8 computes it with the local timezone UTC. The ISO 8601
 * format first, then the legacy formats the runtime accepts: month names, weekdays, times with AM and PM, the
 * named timezones, and the timezone offsets.
 */
final class DateParse {
  private DateParse() {}

  /** The components a legacy string scans into. */
  private static final class Legacy {
    /** The date numbers in the order they appear, with the count of digits their token was written with. */
    final List<double[]> numbers = new ArrayList<>();
    double month = -1;
    boolean hasMonth;
    double hour;
    double minute;
    double second;
    double millisecond;
    boolean hasTime;
    double ampm = -1;
    double tzOffset;
    boolean hasTz;
    /** Set when a timezone offset, not a bare timezone name, ends the scan. */
    boolean tzEnded;
  }

  /** parse: the time value of the string, or NaN when the runtime cannot parse it. */
  static double parse(String input) {
    // The ISO path must consume the whole input, whitespace included; only the legacy path skips it.
    double iso = parseIso(input);
    if (!Double.isNaN(iso)) {
      return iso;
    }

    String s = input;
    int start = 0;
    int end = s.length();
    while (start < end && isSpace(s.charAt(start))) {
      start++;
    }
    while (end > start && isSpace(s.charAt(end - 1))) {
      end--;
    }
    if (start >= end) {
      return Double.NaN;
    }
    return parseLegacy(s.substring(start, end));
  }

  private static boolean isSpace(char c) {
    return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\u000B';
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static boolean readTwo(String s, int pos, int len) {
    return pos + 1 < len && isDigit(s.charAt(pos)) && isDigit(s.charAt(pos + 1));
  }

  /** The milliseconds of a fraction: the first three digits, scaled to milliseconds. */
  private static double fraction(String digits) {
    String part = digits.substring(0, Math.min(3, digits.length()));
    double value = Double.parseDouble(part);
    if (part.length() == 1) {
      return value * 100;
    }
    if (part.length() == 2) {
      return value * 10;
    }
    return value;
  }

  // ---------------------------------------------------------------- ISO 8601

  private static double parseIso(String s) {
    int pos = 0;
    int len = s.length();
    if (len == 0) {
      return Double.NaN;
    }

    // The sign belongs to the six-digit extended year only.
    int sign = 1;
    boolean signed = s.charAt(pos) == '+' || s.charAt(pos) == '-';
    if (signed) {
      sign = s.charAt(pos) == '-' ? -1 : 1;
      pos++;
    }

    int yearStart = pos;
    while (pos < len && isDigit(s.charAt(pos))) {
      pos++;
    }
    int yearDigits = pos - yearStart;
    if (yearDigits != 4 && !(signed && yearDigits == 6)) {
      return Double.NaN;
    }
    double year = sign * Double.parseDouble(s.substring(yearStart, pos));

    double month = 1;
    double day = 1;
    if (pos < len && s.charAt(pos) == '-') {
      int monthStart = ++pos;
      while (pos < len && isDigit(s.charAt(pos))) {
        pos++;
      }
      if (pos - monthStart != 2) {
        return Double.NaN;
      }
      month = Double.parseDouble(s.substring(monthStart, pos));
      if (month < 1 || month > 12) {
        return Double.NaN;
      }
      if (pos < len && (s.charAt(pos) == '-' || s.charAt(pos) == ':')) {
        int dayStart = ++pos;
        while (pos < len && isDigit(s.charAt(pos))) {
          pos++;
        }
        if (pos - dayStart != 2) {
          return Double.NaN;
        }
        day = Double.parseDouble(s.substring(dayStart, pos));
        if (day < 1 || day > 31) {
          return Double.NaN;
        }
      }
    }

    double hour = 0;
    double minute = 0;
    double second = 0;
    double millisecond = 0;
    boolean hasTime = false;
    if (pos < len && (s.charAt(pos) == 'T' || s.charAt(pos) == 't')) {
      pos++;
      hasTime = true;
      if (!readTwo(s, pos, len)) {
        return Double.NaN;
      }
      hour = Double.parseDouble(s.substring(pos, pos + 2));
      pos += 2;
      if (pos >= len || s.charAt(pos) != ':') {
        return Double.NaN;
      }
      pos++;
      if (!readTwo(s, pos, len)) {
        return Double.NaN;
      }
      minute = Double.parseDouble(s.substring(pos, pos + 2));
      pos += 2;
      if (hour > 24 || minute > 59) {
        return Double.NaN;
      }
      if (pos < len && s.charAt(pos) == ':') {
        pos++;
        if (!readTwo(s, pos, len)) {
          return Double.NaN;
        }
        second = Double.parseDouble(s.substring(pos, pos + 2));
        pos += 2;
        if (second > 59) {
          return Double.NaN;
        }
      }
      if (pos < len && s.charAt(pos) == '.') {
        int fractionStart = ++pos;
        while (pos < len && isDigit(s.charAt(pos))) {
          pos++;
        }
        if (pos == fractionStart) {
          return Double.NaN;
        }
        millisecond = fraction(s.substring(fractionStart, pos));
      }
      if (hour == 24 && (minute != 0 || second != 0 || millisecond != 0)) {
        return Double.NaN;
      }
    }

    double offsetMinutes = 0;
    if (pos < len) {
      char c = s.charAt(pos);
      if ((c == 'Z' || c == 'z') && hasTime) {
        pos++;
      } else if ((c == '+' || c == '-') && hasTime) {
        boolean negative = c == '-';
        pos++;
        if (!readTwo(s, pos, len)) {
          return Double.NaN;
        }
        double offsetHour = Double.parseDouble(s.substring(pos, pos + 2));
        pos += 2;
        double offsetMinute;
        if (pos < len && s.charAt(pos) == ':') {
          pos++;
          if (!readTwo(s, pos, len)) {
            return Double.NaN;
          }
          offsetMinute = Double.parseDouble(s.substring(pos, pos + 2));
          pos += 2;
        } else if (readTwo(s, pos, len)) {
          offsetMinute = Double.parseDouble(s.substring(pos, pos + 2));
          pos += 2;
        } else {
          return Double.NaN;
        }
        if (offsetHour > 23 || offsetMinute > 59) {
          return Double.NaN;
        }
        offsetMinutes = (negative ? -1 : 1) * (offsetHour * 60 + offsetMinute);
      } else {
        return Double.NaN;
      }
    }

    if (pos != len) {
      return Double.NaN;
    }
    return JsDate.timeValue(year, month - 1, day, hour, minute - offsetMinutes, second, millisecond);
  }

  // ------------------------------------------------------------------ legacy

  private static double parseLegacy(String s) {
    Legacy data = new Legacy();
    int len = s.length();
    int pos = 0;
    // A sign before a number is ignored for the number's value but counts as one of its digits.
    boolean signSeen = false;

    // A timezone the date has not started with yet is not the date's timezone.
    boolean dateStarted = false;
    // Whether the sign a number was introduced with was a plus, which the runtime does not accept.
    boolean signWasPlus = false;
    while (pos < len) {
      char c = s.charAt(pos);

      if (isSpace(c) || c == ',' || c == '/' || c == '.') {
        pos++;
        continue;
      }
      if (c == '+' || c == '-') {
        boolean plus = c == '+';
        if (data.hasTime && !data.tzEnded) {
          // After the time, a sign and digits are a timezone offset, and the scan ends with it.
          double[] offset = readOffset(s, pos + 1, len, true);
          if (offset != null) {
            data.tzOffset = (c == '-' ? -1 : 1) * (offset[0] * 60 + offset[1]);
            data.hasTz = true;
            data.tzEnded = true;
            break;
          }
        }
        // A plus breaks the date: a number it introduces is neither the time nor a later date number.
        if (plus && (data.hasTime || !data.numbers.isEmpty())) {
          return Double.NaN;
        }
        signSeen = true;
        signWasPlus = plus;
        pos++;
        continue;
      }
      if (c == '(') {
        int close = s.indexOf(')', pos + 1);
        if (close < 0) {
          return Double.NaN;
        }
        pos = close + 1;
        continue;
      }
      if (isDigit(c)) {
        int numberStart = pos;
        while (pos < len && isDigit(s.charAt(pos))) {
          pos++;
        }
        int digits = pos - numberStart;
        String number = s.substring(numberStart, pos);

        // A number followed by ':' is the time, unless a plus introduced the number.
        if (pos < len && s.charAt(pos) == ':' && !signWasPlus) {
          if (data.hasTime || digits > 2) {
            return Double.NaN;
          }
          double hour = Double.parseDouble(number);
          pos++;
          int minuteStart = pos;
          while (pos < len && isDigit(s.charAt(pos))) {
            pos++;
          }
          if (pos == minuteStart || pos - minuteStart > 2) {
            return Double.NaN;
          }
          double minute = Double.parseDouble(s.substring(minuteStart, pos));
          // A minute out of range is dropped when no second follows, and the time composes without it.
          boolean minuteDropped = minute > 59;
          double second = 0;
          double millisecond = 0;
          boolean hadFraction = false;
          boolean secondDropped = false;
          if (pos < len && s.charAt(pos) == ':') {
            pos++;
            int secondStart = pos;
            while (pos < len && isDigit(s.charAt(pos))) {
              pos++;
            }
            if (pos == secondStart || pos - secondStart > 2) {
              return Double.NaN;
            }
            second = Double.parseDouble(s.substring(secondStart, pos));
            // A second out of range is dropped when no fraction follows.
            secondDropped = second > 59;
            if (pos < len && s.charAt(pos) == '.') {
              int fractionStart = ++pos;
              while (pos < len && isDigit(s.charAt(pos))) {
                pos++;
              }
              if (pos == fractionStart) {
                return Double.NaN;
              }
              millisecond = fraction(s.substring(fractionStart, pos));
              hadFraction = true;
            }
          }
          if (hour > 24) {
            return Double.NaN;
          }
          // The runtime drops an out-of-range minute or second only when the month is named.
          if (secondDropped && (!data.hasMonth || hadFraction)) {
            return Double.NaN;
          }
          if (minuteDropped) {
            if (!data.hasMonth || secondDropped || second != 0) {
              return Double.NaN;
            }
            minute = 0;
          }
          if (secondDropped) {
            second = 0;
          }
          if (hour == 24 && (minute != 0 || second != 0 || millisecond != 0)) {
            return Double.NaN;
          }
          // Only a timezone, a separator or the end may follow the time.
          if (pos < len) {
            char next = s.charAt(pos);
            if (next == 'Z' || next == 'z') {
              data.tzOffset = 0;
              data.hasTz = true;
              pos++;
            } else if (next != ' ' && !isSpace(next) && next != '(' && next != '+' && next != '-'
                && next != '.' && !hadFraction) {
              return Double.NaN;
            }
          }
          data.hour = hour;
          data.minute = minute;
          data.second = second;
          data.millisecond = millisecond;
          data.hasTime = true;
          dateStarted = true;
          continue;
        }

        if (data.numbers.size() == 3) {
          return Double.NaN;
        }
        if (signSeen && signWasPlus && !data.numbers.isEmpty()) {
          return Double.NaN;
        }
        signSeen = false;
        signWasPlus = false;
        dateStarted = true;
        data.numbers.add(new double[] {Double.parseDouble(number), digits});
        continue;
      }

      if (Character.isLetter(c)) {
        int wordStart = pos;
        while (pos < len && Character.isLetter(s.charAt(pos))) {
          pos++;
        }
        String word = s.substring(wordStart, pos).toLowerCase(java.util.Locale.ROOT);

        Integer month = monthOf(word);
        if (month != null) {
          data.month = month;
          data.hasMonth = true;
          dateStarted = true;
          signSeen = false;
          continue;
        }
        if (isWeekday(word)) {
          dateStarted = true;
          signSeen = false;
          continue;
        }
        if (word.equals("am") || word.equals("pm")) {
          if (data.ampm != -1 || !data.hasTime) {
            return Double.NaN;
          }
          data.ampm = word.equals("am") ? 0 : 1;
          continue;
        }
        Double namedZone = namedZone(word);
        if (namedZone != null) {
          if (dateStarted) {
            data.tzOffset = namedZone;
            data.hasTz = true;
          }
          continue;
        }
        if (word.equals("z")) {
          if (dateStarted) {
            data.tzOffset = 0;
            data.hasTz = true;
          }
          continue;
        }
        if (word.equals("gmt") || word.equals("utc") || word.equals("ut")) {
          double offset = 0;
          boolean consumed = false;
          if (pos < len && (s.charAt(pos) == '+' || s.charAt(pos) == '-')) {
            double[] parts = readOffset(s, pos + 1, len, false);
            if (parts != null) {
              offset = (s.charAt(pos) == '-' ? -1 : 1) * (parts[0] * 60 + parts[1]);
              // Consume the hours and minutes, and the colon between them when there is one.
              while (pos < len && (isDigit(s.charAt(pos)) || s.charAt(pos) == ':')) {
                pos++;
              }
              consumed = true;
            }
          }
          if (dateStarted || consumed) {
            data.tzOffset = offset;
            data.hasTz = true;
          }
          if (consumed) {
            data.tzEnded = true;
            break;
          }
          continue;
        }
        return Double.NaN;
      }

      return Double.NaN;
    }

    return combine(data);
  }

  /**
   * A timezone offset's hours and minutes, or null when the characters do not name one. After the time a
   * single hour digit is an offset too; after a timezone name it is a date number.
   */
  private static double[] readOffset(String s, int start, int len, boolean afterTime) {
    int pos = start;
    while (pos < len && isDigit(s.charAt(pos))) {
      pos++;
    }
    int digits = pos - start;
    if (digits > 0 && digits <= 2 && pos < len && s.charAt(pos) == ':') {
      int minuteStart = pos + 1;
      int minutePos = minuteStart;
      while (minutePos < len && isDigit(s.charAt(minutePos))) {
        minutePos++;
      }
      if (minutePos == minuteStart || minutePos - minuteStart > 2) {
        return null;
      }
      return new double[] {Double.parseDouble(s.substring(start, pos)),
          Double.parseDouble(s.substring(minuteStart, minutePos))};
    }
    if (digits == 0 || digits > 4) {
      return null;
    }
    if (digits == 1 && !afterTime) {
      return null;
    }
    String text = s.substring(start, pos);
    if (digits == 1 || digits == 2) {
      return new double[] {Double.parseDouble(text), 0};
    }
    if (digits == 3) {
      return new double[] {Double.parseDouble(text.substring(0, 1)), Double.parseDouble(text.substring(1, 3))};
    }
    return new double[] {Double.parseDouble(text.substring(0, 2)), Double.parseDouble(text.substring(2, 4))};
  }

  /** The date of the scanned components, or NaN when they do not name a date. */
  private static double combine(Legacy data) {
    double year;
    double month;
    double day;

    if (data.numbers.isEmpty()) {
      if (data.hasTime || !data.tzEnded) {
        return Double.NaN;
      }
      // Nothing but a timezone with an offset: the runtime's default date, with the month named.
      return finish(data, 2000, data.hasMonth ? data.month : 0, 1);
    }

    if (data.hasMonth) {
      double[] first = data.numbers.get(0);
      double[] second = data.numbers.size() > 1 ? data.numbers.get(1) : null;
      month = data.month;
      if (isYearLooking(first)) {
        year = yearValue(first);
        if (second != null) {
          if (second[0] < 1 || second[0] > 31) {
            return Double.NaN;
          }
          day = second[0];
        } else {
          day = 1;
        }
      } else if (first[0] >= 1 && first[0] <= 31) {
        day = first[0];
        year = second != null ? yearValue(second) : 2001;
      } else {
        return Double.NaN;
      }
    } else {
      int count = data.numbers.size();
      double[] first = data.numbers.get(0);
      double[] second = count > 1 ? data.numbers.get(1) : null;
      double[] third = count > 2 ? data.numbers.get(2) : null;
      if (count == 1) {
        if (first[0] >= 1 && first[0] <= 12) {
          month = first[0] - 1;
          day = 1;
          year = 2001;
        } else if (isYearLooking(first)) {
          year = yearValue(first);
          month = 0;
          day = 1;
        } else {
          return Double.NaN;
        }
      } else if (count == 2) {
        if (first[0] >= 1 && first[0] <= 12 && second[0] >= 1 && second[0] <= 31) {
          month = first[0] - 1;
          day = second[0];
          year = 2001;
        } else if (isYearLooking(first) && second[0] >= 1 && second[0] <= 12) {
          year = yearValue(first);
          month = second[0] - 1;
          day = 1;
        } else {
          return Double.NaN;
        }
      } else {
        if (first[0] >= 1 && first[0] <= 12 && second[0] >= 1 && second[0] <= 31) {
          month = first[0] - 1;
          day = second[0];
          year = yearValue(third);
        } else if (isYearLooking(first) && second[0] >= 1 && second[0] <= 12 && third[0] >= 1
            && third[0] <= 31) {
          year = yearValue(first);
          month = second[0] - 1;
          day = third[0];
        } else {
          return Double.NaN;
        }
      }
    }

    return finish(data, year, month, day);
  }

  private static double finish(Legacy data, double year, double month, double day) {
    double hour = data.hour;
    double minute = data.minute;

    if (data.ampm != -1) {
      if (hour > 12) {
        return Double.NaN;
      }
      hour = data.ampm == 0 ? (hour == 12 ? 0 : hour) : (hour == 12 ? 12 : hour + 12);
    }

    double offset = data.hasTz ? data.tzOffset : 0;
    return JsDate.timeValue(year, month, day, hour, minute - offset, data.second, data.millisecond);
  }

  /** True when the number can only be a year: four digits, or a value no day or month could have. */
  private static boolean isYearLooking(double[] number) {
    return number[1] >= 4 || number[0] > 31 || number[0] < 1;
  }

  /** The year of a number: values below a hundred by the runtime's two-digit rule, otherwise themselves. */
  private static double yearValue(double[] number) {
    double value = number[0];
    if (value >= 100) {
      return value;
    }
    return value < 50 ? 2000 + value : 1900 + value;
  }

  private static Integer monthOf(String word) {
    String[] names = {"january", "february", "march", "april", "may", "june", "july", "august", "september",
        "october", "november", "december", "jan", "feb", "mar", "apr", "jun", "jul", "aug", "sep", "sept",
        "oct", "nov", "dec"};
    int[] months = {0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 0, 1, 2, 3, 5, 6, 7, 8, 8, 9, 10, 11};
    for (int i = 0; i < names.length; i++) {
      if (names[i].equals(word)) {
        return months[i];
      }
    }
    return null;
  }

  private static boolean isWeekday(String word) {
    return switch (word) {
      case "sun", "mon", "tue", "tues", "wed", "thu", "thur", "thurs", "fri", "sat", "sunday", "monday",
          "tuesday", "wednesday", "thursday", "friday", "saturday" -> true;
      default -> false;
    };
  }

  /** The named timezone offsets, in minutes ahead of UTC, as the runtime knows them. */
  private static Double namedZone(String word) {
    return switch (word) {
      case "est" -> -5 * 60.0;
      case "edt" -> -4 * 60.0;
      case "cst" -> -6 * 60.0;
      case "cdt" -> -5 * 60.0;
      case "mst" -> -7 * 60.0;
      case "mdt" -> -6 * 60.0;
      case "pst" -> -8 * 60.0;
      case "pdt" -> -7 * 60.0;
      default -> null;
    };
  }
}
