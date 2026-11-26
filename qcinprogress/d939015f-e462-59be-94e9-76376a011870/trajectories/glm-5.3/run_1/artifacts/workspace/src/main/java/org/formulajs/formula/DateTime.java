/*
  The date and time functions of date-time.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsDate;
import org.formulajs.js.JsError;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/** The date and time functions of date-time.js. */
public final class DateTime {
  private DateTime() {}

  private static final double[] WEEK_STARTS =
      {Js.NONE, 0, 1, Js.NONE, Js.NONE, Js.NONE, Js.NONE, Js.NONE, Js.NONE, Js.NONE, Js.NONE,
          Js.NONE, 1, 2, 3, 4, 5, 6, 0};

  /** WEEK_STARTS as a JavaScript array, so that WEEK_STARTS[return_type] reads as it does. */
  private static final List<Object> WEEK_STARTS_LIST = startsList();

  private static List<Object> startsList() {
    List<Object> list = new ArrayList<>(WEEK_STARTS.length);
    for (double v : WEEK_STARTS) {
      list.add(v);
    }
    return list;
  }

  private static final double[][] WEEK_TYPES =
      {{}, {1, 2, 3, 4, 5, 6, 7}, {7, 1, 2, 3, 4, 5, 6}, {6, 0, 1, 2, 3, 4, 5}, {}, {}, {}, {},
          {}, {}, {}, {7, 1, 2, 3, 4, 5, 6}, {6, 7, 1, 2, 3, 4, 5}, {5, 6, 7, 1, 2, 3, 4},
          {4, 5, 6, 7, 1, 2, 3}, {3, 4, 5, 6, 7, 1, 2}, {2, 3, 4, 5, 6, 7, 1},
          {1, 2, 3, 4, 5, 6, 7}};

  private static final double[][] WEEKEND_TYPES =
      {{}, {6, 0}, {0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, null, null, null, {0, 0},
          {1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}};

  /** WEEK_TYPES as a JavaScript array, so that WEEK_TYPES[return_type] reads as it does. */
  private static final List<Object> WEEK_TYPES_LIST = weekTypesList();

  private static List<Object> weekTypesList() {
    List<Object> out = new ArrayList<>();
    for (double[] types : WEEK_TYPES) {
      JsArray row = new JsArray();
      for (double value : types) {
        row.add(value);
      }
      out.add(row);
    }
    return out;
  }

  /** DATE. */
  public static Object DATE(Object[] args) {
    Object year = Common.parseNumber(arg(args, 0));
    Object month = Common.parseNumber(arg(args, 1));
    Object day = Common.parseNumber(arg(args, 2));
    Object result;
    if (Common.anyIsError(year, month, day)) {
      result = Errors.VALUE;
    } else {
      JsDate date =
          JsDate.create(asDouble(year), asDouble(month) - 1, asDouble(day), 0, 0, 0, 0);
      if (date.getFullYear() < 0) {
        result = Errors.NUM;
      } else {
        result = date;
      }
    }
    return DateUtil.isSerial() ? DateUtil.dateToSerial(result) : result;
  }

  /** DATEDIF. */
  public static Object DATEDIF(Object[] args) {
    Object unit = arg(args, 2);
    String unitString = Js.requireString(unit, "unit", "toUpperCase").toUpperCase();
    Object startValue = Common.parseDate(arg(args, 0));
    Object endValue = Common.parseDate(arg(args, 1));
    if (startValue instanceof JsError) {
      return startValue;
    }
    if (endValue instanceof JsError) {
      return endValue;
    }
    JsDate startDate = (JsDate) startValue;
    JsDate endDate = (JsDate) endValue;
    double startDateYear = startDate.getFullYear();
    double startDateMonth = startDate.getMonth();
    double startDateDay = startDate.getDate();
    double endDateYear = endDate.getFullYear();
    double endDateMonth = endDate.getMonth();
    double endDateDay = endDate.getDate();
    double result = Js.NONE;
    switch (unitString) {
      case "Y":
        result = Math.floor(asDouble(YEARFRAC(new Object[] {startDate, endDate})));
        break;
      case "D":
        return DAYS(new Object[] {endDate, startDate});
      case "M":
        result =
            Js.plus(
                Js.minus(endDateMonth, startDateMonth),
                Js.times(12, Js.minus(endDateYear, startDateYear)));
        if (Js.lessThan(endDateDay, startDateDay)) {
          result = Js.minus(result, 1);
        }
        break;
      case "MD":
        if (Js.lessThanOrEqual(startDateDay, endDateDay)) {
          result = Js.minus(endDateDay, startDateDay);
        } else {
          if (endDateMonth == 0) {
            startDate.setFullYear(Js.minus(endDateYear, 1));
            startDate.setMonth(12);
          } else {
            startDate.setFullYear(endDateYear);
            startDate.setMonth(Js.minus(endDateMonth, 1));
          }
          result = asDouble(DAYS(new Object[] {endDate, startDate}));
        }
        break;
      case "YM":
        result =
            Js.plus(
                Js.minus(endDateMonth, startDateMonth),
                Js.times(12, Js.minus(endDateYear, startDateYear)));
        if (Js.lessThan(endDateDay, startDateDay)) {
          result = Js.minus(result, 1);
        }
        result = Js.mod(result, 12);
        break;
      case "YD":
        if (Js.greaterThan(endDateMonth, startDateMonth)
            || (endDateMonth == startDateMonth && Js.lessThan(endDateDay, startDateDay))) {
          startDate.setFullYear(endDateYear);
        } else {
          startDate.setFullYear(Js.minus(endDateYear, 1));
        }
        result = asDouble(DAYS(new Object[] {endDate, startDate}));
        break;
      default:
        return Undefined.VALUE;
    }
    return result;
  }

  /** DATEVALUE. */
  public static Object DATEVALUE(Object[] args) {
    Object dateText = arg(args, 0);
    if (!(dateText instanceof String)) {
      return Errors.VALUE;
    }
    double date = JsDate.parse((String) dateText);
    if (Double.isNaN(date)) {
      return Errors.VALUE;
    }
    JsDate dateValue = new JsDate(JsDate.parse((String) dateText));
    return DateUtil.isSerial() ? DateUtil.dateToSerial(dateValue) : dateValue;
  }

  /** DAY. */
  public static Object DAY(Object[] args) {
    Object date = Common.parseDate(arg(args, 0));
    if (date instanceof JsError) {
      return date;
    }
    return ((JsDate) date).getDate();
  }

  /** startOfDay. */
  private static JsDate startOfDay(JsDate date) {
    JsDate newDate = date.copy();
    newDate.setHours(0, 0, 0, 0);
    return newDate;
  }

  /** DAYS. */
  public static Object DAYS(Object[] args) {
    Object endDate = Common.parseDate(arg(args, 0));
    Object startDate = Common.parseDate(arg(args, 1));
    if (endDate instanceof JsError) {
      return endDate;
    }
    if (startDate instanceof JsError) {
      return startDate;
    }
    return Js.minus(
        DateUtil.dateToSerial(startOfDay((JsDate) endDate)),
        DateUtil.dateToSerial(startOfDay((JsDate) startDate)));
  }

  /** DAYS360. */
  public static Object DAYS360(Object[] args) {
    Object methodValue = args.length > 2 ? args[2] : Undefined.VALUE;
    Object method = Common.parseBool(Js.toBoolean(methodValue) ? methodValue : "false");
    Object startValue = Common.parseDate(arg(args, 0));
    Object endValue = Common.parseDate(arg(args, 1));
    if (startValue instanceof JsError) {
      return startValue;
    }
    if (endValue instanceof JsError) {
      return endValue;
    }
    if (method instanceof JsError) {
      return method;
    }
    JsDate startDate = (JsDate) startValue;
    JsDate endDate = (JsDate) endValue;
    double sm = startDate.getMonth();
    double em = endDate.getMonth();
    double sd;
    double ed;
    if (Js.toBoolean(method)) {
      sd = startDate.getDate() == 31 ? 30 : startDate.getDate();
      ed = endDate.getDate() == 31 ? 30 : endDate.getDate();
    } else {
      double smd = JsDate.create(startDate.getFullYear(), sm + 1, 0, 0, 0, 0, 0).getDate();
      double emd = JsDate.create(endDate.getFullYear(), em + 1, 0, 0, 0, 0, 0).getDate();
      sd = startDate.getDate() == smd ? 30 : startDate.getDate();
      if (endDate.getDate() == emd) {
        if (Js.lessThan(sd, 30)) {
          em = Js.plus(em, 1);
          ed = 1;
        } else {
          ed = 30;
        }
      } else {
        ed = endDate.getDate();
      }
    }
    return Js.plus(
        Js.plus(
            Js.times(360, Js.minus(endDate.getFullYear(), startDate.getFullYear())),
            Js.times(30, Js.minus(em, sm))),
        Js.minus(ed, sd));
  }

  /** EDATE. */
  public static Object EDATE(Object[] args) {
    Object startValue = Common.parseDate(arg(args, 0));
    if (startValue instanceof JsError) {
      return startValue;
    }
    JsDate startDate = (JsDate) startValue;
    Object monthsValue = args.length > 1 ? args[1] : Undefined.VALUE;
    if (Double.isNaN(Js.toNumber(monthsValue))) {
      return Errors.VALUE;
    }
    double storedDay = startDate.getDate();
    startDate.setDate(1);
    double months = org.formulajs.js.Num.parseInt(Js.toString(monthsValue), 10);
    startDate.setMonth(Js.plus(startDate.getMonth(), months));
    double targetMonth = startDate.getMonth();
    if (storedDay > 28) {
      Object[] daysInMonth =
          {31.0, 28.0, 31.0, 30.0, 31.0, 30.0, 31.0, 31.0, 30.0, 31.0, 30.0, 31.0};
      double daysInTargetMonth = Js.toNumber(Js.elementOf(daysInMonth, targetMonth));
      double targetYear = startDate.getFullYear();
      if (targetMonth == 1
          && ((targetYear % 4 == 0 && targetYear % 100 != 0) || targetYear % 400 == 0)) {
        daysInTargetMonth = 29;
      }
      storedDay = Js.min(storedDay, daysInTargetMonth);
    }
    startDate.setDate(storedDay);
    return DateUtil.isSerial() ? DateUtil.dateToSerial(startDate) : startDate;
  }

  /** EOMONTH. */
  public static Object EOMONTH(Object[] args) {
    Object startValue = Common.parseDate(arg(args, 0));
    if (startValue instanceof JsError) {
      return startValue;
    }
    JsDate startDate = (JsDate) startValue;
    Object monthsValue = args.length > 1 ? args[1] : Undefined.VALUE;
    if (Double.isNaN(Js.toNumber(monthsValue))) {
      return Errors.VALUE;
    }
    double months = org.formulajs.js.Num.parseInt(Js.toString(monthsValue), 10);
    JsDate eoMonth =
        JsDate.create(
            startDate.getFullYear(),
            Js.plus(Js.plus(startDate.getMonth(), months), 1),
            0, 0, 0, 0, 0);
    return DateUtil.isSerial() ? DateUtil.dateToSerial(eoMonth) : eoMonth;
  }

  /** HOUR. */
  public static Object HOUR(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    return ((JsDate) serial).getHours();
  }

  /** ISOWEEKNUM. */
  public static Object ISOWEEKNUM(Object[] args) {
    Object dateValue = Common.parseDate(arg(args, 0));
    if (dateValue instanceof JsError) {
      return dateValue;
    }
    JsDate date = startOfDay((JsDate) dateValue);
    date.setDate(
        Js.minus(Js.plus(date.getDate(), 4), date.getDay() == 0 ? 7 : date.getDay()));
    JsDate yearStart = JsDate.create(date.getFullYear(), 0, 1, 0, 0, 0, 0);
    return Math.ceil(Js.plus(Js.divide(Js.minus(date.time, yearStart.time), 86400000), 1) / 7);
  }

  /** MINUTE. */
  public static Object MINUTE(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    return ((JsDate) serial).getMinutes();
  }

  /** MONTH. */
  public static Object MONTH(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    return Js.plus(((JsDate) serial).getMonth(), 1);
  }

  /** NETWORKDAYS. */
  public static Object NETWORKDAYS(Object[] args) {
    Object startDate = arg(args, 0);
    Object endDate = arg(args, 1);
    Object holidays = args.length > 2 ? args[2] : Undefined.VALUE;
    return NETWORKDAYS_INTL(new Object[] {startDate, endDate, 1.0, holidays});
  }

  /** NETWORKDAYS.INTL. */
  public static Object NETWORKDAYS_INTL(Object[] args) {
    Object startValue = Common.parseDate(arg(args, 0));
    if (startValue instanceof JsError) {
      return startValue;
    }
    Object endValue = Common.parseDate(arg(args, 1));
    if (endValue instanceof JsError) {
      return endValue;
    }
    JsDate startDate = (JsDate) startValue;
    JsDate endDate = (JsDate) endValue;
    Object weekendValue = args.length > 2 ? args[2] : Undefined.VALUE;
    boolean isMask = false;
    java.util.List<Double> maskDays = new java.util.ArrayList<>();
    double[] maskIndex = {1, 2, 3, 4, 5, 6, 0};
    java.util.regex.Pattern maskRegex = java.util.regex.Pattern.compile("^[0|1]{7}$");
    double[] weekend;
    if (weekendValue instanceof Undefined) {
      weekend = WEEKEND_TYPES[1];
    } else if (weekendValue instanceof String && maskRegex.matcher((String) weekendValue).find()) {
      isMask = true;
      String mask = (String) weekendValue;
      for (int i = 0; i < mask.length(); i++) {
        if (mask.charAt(i) == '1') {
          maskDays.add(maskIndex[i]);
        }
      }
      weekend = null;
    } else {
      double index = Js.toNumber(weekendValue);
      weekend = Js.isNumber(weekendValue) && index >= 0 && index < WEEKEND_TYPES.length
          && Double.isNaN(index) == false
          ? WEEKEND_TYPES[(int) index]
          : null;
      if (weekend == null) {
        return Errors.VALUE;
      }
    }
    Object holidaysValue = args.length > 3 ? args[3] : Undefined.VALUE;
    java.util.List<Object> holidays;
    if (holidaysValue instanceof Undefined) {
      holidays = new java.util.ArrayList<>();
    } else if (holidaysValue instanceof java.util.List) {
      holidays = new java.util.ArrayList<>((java.util.List<Object>) holidaysValue);
    } else {
      holidays = new java.util.ArrayList<>();
      holidays.add(holidaysValue);
    }
    for (int i = 0; i < holidays.size(); i++) {
      Object h = Common.parseDate(holidays.get(i));
      if (h instanceof JsError) {
        return h;
      }
      holidays.set(i, h);
    }
    double days =
        Js.plus(
            Js.round(Js.divide(Js.minus(endDate.time, startDate.time), 1000 * 60 * 60 * 24)),
            1);
    double total = days;
    JsDate day = startDate;
    for (double i = 0; i < days; i++) {
      double d = day.getDay();
      boolean dec;
      if (isMask) {
        dec = maskDays.contains(d);
      } else {
        dec = d == weekend[0] || d == weekend[1];
      }
      for (Object holidayValue : holidays) {
        JsDate holiday = (JsDate) holidayValue;
        if (holiday.getDate() == day.getDate()
            && holiday.getMonth() == day.getMonth()
            && holiday.getFullYear() == day.getFullYear()) {
          dec = true;
          break;
        }
      }
      if (dec) {
        total = Js.minus(total, 1);
      }
      day.setDate(Js.plus(day.getDate(), 1));
    }
    return total;
  }

  /** SECOND. */
  public static Object SECOND(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    return ((JsDate) serial).getSeconds();
  }

  /** TIME. */
  public static Object TIME(Object[] args) {
    Object hour = Common.parseNumber(arg(args, 0));
    Object minute = Common.parseNumber(arg(args, 1));
    Object second = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(hour, minute, second)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(asDouble(hour), 0) || Js.lessThan(asDouble(minute), 0)
        || Js.lessThan(asDouble(second), 0)) {
      return Errors.NUM;
    }
    return Js.divide(
        Js.plus(Js.plus(Js.times(3600, asDouble(hour)), Js.times(60, asDouble(minute))),
            asDouble(second)),
        86400);
  }

  /** TIMEVALUE. */
  public static Object TIMEVALUE(Object[] args) {
    Object timeText = Common.parseDate(arg(args, 0));
    if (timeText instanceof JsError) {
      return timeText;
    }
    JsDate time = (JsDate) timeText;
    return Js.divide(
        Js.plus(
            Js.plus(Js.times(3600, time.getHours()), Js.times(60, time.getMinutes())),
            time.getSeconds()),
        86400);
  }

  /** WEEKDAY. */
  public static Object WEEKDAY(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    Object returnTypeValue = args.length > 1 ? args[1] : Undefined.VALUE;
    if (returnTypeValue instanceof Undefined) {
      returnTypeValue = 1.0;
    }
    double day = ((JsDate) serial).getDay();
    // WEEK_TYPES[return_type][day]
    return Js.readIndex(Js.elementOf(WEEK_TYPES_LIST, returnTypeValue), day);
  }

  /** WEEKNUM. */
  public static Object WEEKNUM(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    JsDate serialDate = (JsDate) serial;
    Object returnTypeValue = args.length > 1 ? args[1] : Undefined.VALUE;
    if (returnTypeValue instanceof Undefined) {
      returnTypeValue = 1.0;
    }
    // return_type === 21, and WEEK_STARTS[return_type], whose key is whatever it is
    if (Js.strictEquals(returnTypeValue, 21.0)) {
      return ISOWEEKNUM(new Object[] {serialDate});
    }
    double weekStart = Js.toNumber(Js.elementOf(WEEK_STARTS_LIST, returnTypeValue));
    JsDate jan = JsDate.create(serialDate.getFullYear(), 0, 1, 0, 0, 0, 0);
    double inc = Js.lessThan(jan.getDay(), weekStart) ? 1 : 0;
    double janTime =
        Js.minus(jan.time, Js.times(Js.abs(Js.minus(jan.getDay(), weekStart)),
            24 * 60 * 60 * 1000));
    return Js.plus(
        Math.floor(Js.plus(Js.divide(
            Js.minus(serialDate.time, janTime), 1000 * 60 * 60 * 24) / 7, 1)),
        inc);
  }

  /** WORKDAY. */
  public static Object WORKDAY(Object[] args) {
    Object startDate = arg(args, 0);
    Object days = arg(args, 1);
    Object holidays = args.length > 2 ? args[2] : Undefined.VALUE;
    return WORKDAY_INTL(new Object[] {startDate, days, 1.0, holidays});
  }

  /** WORKDAY.INTL. */
  public static Object WORKDAY_INTL(Object[] args) {
    Object startValue = Common.parseDate(arg(args, 0));
    if (startValue instanceof JsError) {
      return startValue;
    }
    JsDate startDate = (JsDate) startValue;
    Object days = Common.parseNumber(arg(args, 1));
    if (days instanceof JsError) {
      return days;
    }
    Object weekendValue = args.length > 2 ? args[2] : Undefined.VALUE;
    double[] weekend;
    if (weekendValue instanceof Undefined) {
      weekend = WEEKEND_TYPES[1];
    } else {
      double index = Js.toNumber(weekendValue);
      weekend = Js.isNumber(weekendValue) && !Double.isNaN(index) && index >= 0
          && index < WEEKEND_TYPES.length
          ? WEEKEND_TYPES[(int) index]
          : null;
    }
    if (weekend == null) {
      return Errors.VALUE;
    }
    Object holidaysValue = args.length > 3 ? args[3] : Undefined.VALUE;
    java.util.List<Object> holidays;
    if (holidaysValue instanceof Undefined) {
      holidays = new java.util.ArrayList<>();
    } else if (holidaysValue instanceof java.util.List) {
      holidays = new java.util.ArrayList<>((java.util.List<Object>) holidaysValue);
    } else {
      holidays = new java.util.ArrayList<>();
      holidays.add(holidaysValue);
    }
    for (int i = 0; i < holidays.size(); i++) {
      Object h = Common.parseDate(holidays.get(i));
      if (h instanceof JsError) {
        return h;
      }
      holidays.set(i, h);
    }
    double d = 0;
    double daysValue = Js.toNumber(days);
    double sign = Js.sign(daysValue);
    while (Js.lessThan(d, Js.times(daysValue, sign))) {
      startDate.setDate(Js.plus(startDate.getDate(), sign));
      double day = startDate.getDay();
      if (day == weekend[0] || day == weekend[1]) {
        continue;
      }
      for (Object holidayValue : holidays) {
        JsDate holiday = (JsDate) holidayValue;
        if (holiday.getDate() == startDate.getDate()
            && holiday.getMonth() == startDate.getMonth()
            && holiday.getFullYear() == startDate.getFullYear()) {
          d = Js.minus(d, 1);
          break;
        }
      }
      d = Js.plus(d, 1);
    }
    if (Js.lessThan(startDate.getFullYear(), 1900)) {
      return Errors.VALUE;
    }
    return startDate;
  }

  /** YEAR. */
  public static Object YEAR(Object[] args) {
    Object serial = Common.parseDate(arg(args, 0));
    if (serial instanceof JsError) {
      return serial;
    }
    return ((JsDate) serial).getFullYear();
  }

  private static boolean isLeapYear(double year) {
    return JsDate.create(year, 1, 29, 0, 0, 0, 0).getMonth() == 1;
  }

  private static double daysBetween(JsDate startDate, JsDate endDate) {
    return Math.ceil(Js.divide(Js.minus(endDate.time, startDate.time), 1000 * 60 * 60 * 24));
  }

  /** YEARFRAC. */
  public static Object YEARFRAC(Object[] args) {
    Object startValue = Common.parseDate(arg(args, 0));
    if (startValue instanceof JsError) {
      return startValue;
    }
    Object endValue = Common.parseDate(arg(args, 1));
    if (endValue instanceof JsError) {
      return endValue;
    }
    JsDate startDate = (JsDate) startValue;
    JsDate endDate = (JsDate) endValue;
    Object basisValue = args.length > 2 ? args[2] : Undefined.VALUE;
    Object basis = Js.toBoolean(basisValue) ? basisValue : (Object) Double.valueOf(0.0);
    double sd = startDate.getDate();
    double sm = Js.plus(startDate.getMonth(), 1);
    double sy = startDate.getFullYear();
    double ed = endDate.getDate();
    double em = Js.plus(endDate.getMonth(), 1);
    double ey = endDate.getFullYear();
    if (Js.strictEquals(basis, Double.valueOf(0.0))) {
      if (sd == 31 && ed == 31) {
        sd = 30;
        ed = 30;
      } else if (sd == 31) {
        sd = 30;
      } else if (sd == 30 && ed == 31) {
        ed = 30;
      }
      return Js.divide(
          Js.minus(
              Js.plus(Js.plus(ed, Js.times(em, 30)), Js.times(ey, 360)),
              Js.plus(Js.plus(sd, Js.times(sm, 30)), Js.times(sy, 360))),
          360);
    } else if (Js.strictEquals(basis, Double.valueOf(1.0))) {
      double ylength = 365;
      if (sy == ey || (Js.plus(sy, 1) == ey && (Js.greaterThan(sm, em)
          || (sm == em && Js.greaterThanOrEqual(sd, ed))))) {
        if ((sy == ey && isLeapYear(sy))
            || feb29Between(startDate, endDate)
            || (em == 1 && ed == 29)) {
          ylength = 366;
        }
        return Js.divide(daysBetween(startDate, endDate), ylength);
      }
      double years = Js.minus(Js.plus(ey, 1), sy);
      double days =
          Js.divide(
              Js.minus(
                  JsDate.create(Js.plus(ey, 1), 0, 1, 0, 0, 0, 0).time,
                  JsDate.create(sy, 0, 1, 0, 0, 0, 0).time),
              1000 * 60 * 60 * 24);
      double average = Js.divide(days, years);
      return Js.divide(daysBetween(startDate, endDate), average);
    } else if (Js.strictEquals(basis, Double.valueOf(2.0))) {
      return Js.divide(daysBetween(startDate, endDate), 360);
    } else if (Js.strictEquals(basis, Double.valueOf(3.0))) {
      return Js.divide(daysBetween(startDate, endDate), 365);
    } else if (Js.strictEquals(basis, Double.valueOf(4.0))) {
      return Js.divide(
          Js.minus(
              Js.plus(Js.plus(ed, Js.times(em, 30)), Js.times(ey, 360)),
              Js.plus(Js.plus(sd, Js.times(sm, 30)), Js.times(sy, 360))),
          360);
    }
    return Undefined.VALUE;
  }

  /** Whether a February 29 lies between the two dates. */
  private static boolean feb29Between(JsDate date1, JsDate date2) {
    double year1 = date1.getFullYear();
    JsDate mar1year1 = JsDate.create(year1, 2, 1, 0, 0, 0, 0);
    if (isLeapYear(year1) && Js.lessThan(date1.time, mar1year1.time)
        && Js.greaterThanOrEqual(date2.time, mar1year1.time)) {
      return true;
    }
    double year2 = date2.getFullYear();
    JsDate mar1year2 = JsDate.create(year2, 2, 1, 0, 0, 0, 0);
    return isLeapYear(year2) && Js.greaterThanOrEqual(date2.time, mar1year2.time)
        && Js.lessThan(date1.time, mar1year2.time);
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }

  private static double asDouble(Object value) {
    return Js.toNumber(value);
  }
}
