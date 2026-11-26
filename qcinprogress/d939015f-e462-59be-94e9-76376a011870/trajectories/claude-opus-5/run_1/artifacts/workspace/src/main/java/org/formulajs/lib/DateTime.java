// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Undefined;

/** The date and time functions. */
public final class DateTime {
  private static final Object U = Undefined.VALUE;

  private static final JSArray WEEK_STARTS = JSArray.of(
      U, 0.0, 1.0, U, U, U, U, U, U, U, U, U, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 0.0);

  private static final JSArray WEEK_TYPES = JSArray.of(
      JSArray.of(),
      JSArray.of(1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0),
      JSArray.of(7.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0),
      JSArray.of(6.0, 0.0, 1.0, 2.0, 3.0, 4.0, 5.0),
      JSArray.of(),
      JSArray.of(),
      JSArray.of(),
      JSArray.of(),
      JSArray.of(),
      JSArray.of(),
      JSArray.of(),
      JSArray.of(7.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0),
      JSArray.of(6.0, 7.0, 1.0, 2.0, 3.0, 4.0, 5.0),
      JSArray.of(5.0, 6.0, 7.0, 1.0, 2.0, 3.0, 4.0),
      JSArray.of(4.0, 5.0, 6.0, 7.0, 1.0, 2.0, 3.0),
      JSArray.of(3.0, 4.0, 5.0, 6.0, 7.0, 1.0, 2.0),
      JSArray.of(2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 1.0),
      JSArray.of(1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0));

  private static final JSArray WEEKEND_TYPES = JSArray.of(
      JSArray.of(),
      JSArray.of(6.0, 0.0),
      JSArray.of(0.0, 1.0),
      JSArray.of(1.0, 2.0),
      JSArray.of(2.0, 3.0),
      JSArray.of(3.0, 4.0),
      JSArray.of(4.0, 5.0),
      JSArray.of(5.0, 6.0),
      U, U, U,
      JSArray.of(0.0, 0.0),
      JSArray.of(1.0, 1.0),
      JSArray.of(2.0, 2.0),
      JSArray.of(3.0, 3.0),
      JSArray.of(4.0, 4.0),
      JSArray.of(5.0, 5.0),
      JSArray.of(6.0, 6.0));

  private DateTime() {}

  public static Object DATE(Object yearArg, Object monthArg, Object dayArg) {
    Object year = Common.parseNumber(yearArg);
    Object month = Common.parseNumber(monthArg);
    Object day = Common.parseNumber(dayArg);
    Object result;
    if (Common.anyIsError(year, month, day)) {
      result = Errors.VALUE;
    } else {
      JSDate date = JSDate.ofComponents(JS.d(year), JS.d(month) - 1, JS.d(day));
      result = date.getFullYear() < 0 ? Errors.NUM : date;
    }
    return DateUtil.returnSerial() ? DateUtil.dateToSerial(result) : result;
  }

  public static Object DATEDIF(Object startDateArg, Object endDateArg, Object unitArg) {
    String unit = JS.toUpperCase(JS.stringReceiver(unitArg, "unit.toUpperCase", "toUpperCase"));
    Object start = Common.parseDate(startDateArg);
    Object end = Common.parseDate(endDateArg);
    JSDate startDate = JS.dateReceiver(start, "start_date.getFullYear", "getFullYear");
    JSDate endDate = JS.dateReceiver(end, "end_date.getFullYear", "getFullYear");

    double startYear = startDate.getFullYear();
    double startMonth = startDate.getMonth();
    double startDay = startDate.getDate();
    double endYear = endDate.getFullYear();
    double endMonth = endDate.getMonth();
    double endDay = endDate.getDate();

    Object result = Undefined.VALUE;
    switch (unit) {
      case "Y":
        result = Double.valueOf(Math.floor(JS.toNumber(YEARFRAC(startDate, endDate, U))));
        break;
      case "D":
        result = DAYS(endDate, startDate);
        break;
      case "M": {
        double months = endMonth - startMonth + 12 * (endYear - startYear);
        if (endDay < startDay) {
          months--;
        }
        result = Double.valueOf(months);
        break;
      }
      case "MD":
        if (startDay <= endDay) {
          result = Double.valueOf(endDay - startDay);
        } else {
          if (endMonth == 0) {
            startDate.setFullYear(endYear - 1);
            startDate.setMonth(12);
          } else {
            startDate.setFullYear(endYear);
            startDate.setMonth(endMonth - 1);
          }
          result = DAYS(endDate, startDate);
        }
        break;
      case "YM": {
        double months = endMonth - startMonth + 12 * (endYear - startYear);
        if (endDay < startDay) {
          months--;
        }
        result = Double.valueOf(months % 12);
        break;
      }
      case "YD":
        if (endMonth > startMonth || (endMonth == startMonth && endDay < startDay)) {
          startDate.setFullYear(endYear);
        } else {
          startDate.setFullYear(endYear - 1);
        }
        result = DAYS(endDate, startDate);
        break;
      default:
        break;
    }
    return result;
  }

  public static Object DATEVALUE(Object dateText) {
    if (!JS.isString(dateText)) {
      return Errors.VALUE;
    }
    double date = JSDate.parse((String) dateText);
    if (Double.isNaN(date)) {
      return Errors.VALUE;
    }
    JSDate dateValue = JSDate.of(dateText);
    return DateUtil.returnSerial() ? DateUtil.dateToSerial(dateValue) : dateValue;
  }

  public static Object DAY(Object serialNumber) {
    Object date = Common.parseDate(serialNumber);
    if (JS.isError(date)) {
      return date;
    }
    return Double.valueOf(((JSDate) date).getDate());
  }

  private static JSDate startOfDay(Object date) {
    JSDate newDate = JSDate.of(date);
    newDate.setHours(0, 0, 0, 0);
    return newDate;
  }

  public static Object DAYS(Object endDateArg, Object startDateArg) {
    Object endDate = Common.parseDate(endDateArg);
    Object startDate = Common.parseDate(startDateArg);
    if (JS.isError(endDate)) {
      return endDate;
    }
    if (JS.isError(startDate)) {
      return startDate;
    }
    return Double.valueOf(JS.toNumber(DateUtil.dateToSerial(startOfDay(endDate)))
        - JS.toNumber(DateUtil.dateToSerial(startOfDay(startDate))));
  }

  public static Object DAYS360(Object startDateArg, Object endDateArg, Object methodArg) {
    Object method = Common.parseBool(JS.truthy(methodArg) ? methodArg : "false");
    Object start = Common.parseDate(startDateArg);
    Object end = Common.parseDate(endDateArg);
    if (JS.isError(start)) {
      return start;
    }
    if (JS.isError(end)) {
      return end;
    }
    if (JS.isError(method)) {
      return method;
    }
    JSDate startDate = (JSDate) start;
    JSDate endDate = (JSDate) end;
    double sm = startDate.getMonth();
    double em = endDate.getMonth();
    double sd;
    double ed;
    if (JS.truthy(method)) {
      sd = startDate.getDate() == 31 ? 30 : startDate.getDate();
      ed = endDate.getDate() == 31 ? 30 : endDate.getDate();
    } else {
      double smd = JSDate.ofComponents(startDate.getFullYear(), sm + 1, 0).getDate();
      double emd = JSDate.ofComponents(endDate.getFullYear(), em + 1, 0).getDate();
      sd = startDate.getDate() == smd ? 30 : startDate.getDate();
      if (endDate.getDate() == emd) {
        if (sd < 30) {
          em++;
          ed = 1;
        } else {
          ed = 30;
        }
      } else {
        ed = endDate.getDate();
      }
    }
    return Double.valueOf(360 * (endDate.getFullYear() - startDate.getFullYear()) + 30 * (em - sm) + (ed - sd));
  }

  public static Object EDATE(Object startDateArg, Object monthsArg) {
    Object start = Common.parseDate(startDateArg);
    if (JS.isError(start)) {
      return start;
    }
    if (JS.isNaNLoose(monthsArg)) {
      return Errors.VALUE;
    }
    JSDate startDate = (JSDate) start;
    double storedDay = startDate.getDate();
    startDate.setDate(1);
    double months = JSNumber.parseInt(JS.toStr(monthsArg), 10);
    startDate.setMonth(startDate.getMonth() + months);
    double targetMonth = startDate.getMonth();
    if (storedDay > 28) {
      double[] daysInMonth = {31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31};
      double daysInTargetMonth = targetMonth >= 0 && targetMonth < 12 ? daysInMonth[(int) targetMonth] : Double.NaN;
      double targetYear = startDate.getFullYear();
      if (targetMonth == 1 && ((targetYear % 4 == 0 && targetYear % 100 != 0) || targetYear % 400 == 0)) {
        daysInTargetMonth = 29;
      }
      storedDay = Math.min(storedDay, daysInTargetMonth);
    }
    startDate.setDate(storedDay);
    return DateUtil.returnSerial() ? DateUtil.dateToSerial(startDate) : startDate;
  }

  public static Object EOMONTH(Object startDateArg, Object monthsArg) {
    Object start = Common.parseDate(startDateArg);
    if (JS.isError(start)) {
      return start;
    }
    if (JS.isNaNLoose(monthsArg)) {
      return Errors.VALUE;
    }
    JSDate startDate = (JSDate) start;
    double months = JSNumber.parseInt(JS.toStr(monthsArg), 10);
    JSDate eoMonth = JSDate.ofComponents(startDate.getFullYear(), startDate.getMonth() + months + 1, 0);
    return DateUtil.returnSerial() ? DateUtil.dateToSerial(eoMonth) : eoMonth;
  }

  public static Object HOUR(Object serialNumber) {
    Object date = Common.parseDate(serialNumber);
    if (JS.isError(date)) {
      return date;
    }
    return Double.valueOf(((JSDate) date).getHours());
  }

  public static Object ISOWEEKNUM(Object dateArg) {
    Object parsed = Common.parseDate(dateArg);
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSDate date = startOfDay(parsed);
    date.setDate(date.getDate() + 4 - (JS.truthy(Double.valueOf(date.getDay())) ? date.getDay() : 7));
    JSDate yearStart = JSDate.ofComponents(date.getFullYear(), 0, 1);
    return Double.valueOf(Math.ceil(((date.time() - yearStart.time()) / 86400000 + 1) / 7));
  }

  public static Object MINUTE(Object serialNumber) {
    Object date = Common.parseDate(serialNumber);
    if (JS.isError(date)) {
      return date;
    }
    return Double.valueOf(((JSDate) date).getMinutes());
  }

  public static Object MONTH(Object serialNumber) {
    Object date = Common.parseDate(serialNumber);
    if (JS.isError(date)) {
      return date;
    }
    return Double.valueOf(((JSDate) date).getMonth() + 1);
  }

  public static Object NETWORKDAYS(Object startDate, Object endDate, Object holidays) {
    return networkdaysIntl(startDate, endDate, Double.valueOf(1), holidays);
  }

  public static Object networkdaysIntl(Object startDateArg, Object endDateArg, Object weekendArg,
      Object holidaysArg) {
    Object start = Common.parseDate(startDateArg);
    if (JS.isError(start)) {
      return start;
    }
    Object end = Common.parseDate(endDateArg);
    if (JS.isError(end)) {
      return end;
    }
    JSDate startDate = (JSDate) start;
    JSDate endDate = (JSDate) end;

    boolean isMask = false;
    JSArray maskDays = JSArray.empty();
    double[] maskIndex = {1, 2, 3, 4, 5, 6, 0};
    Object weekend;
    if (JS.isUndefined(weekendArg)) {
      weekend = WEEKEND_TYPES.get(1);
    } else if (weekendArg instanceof String text && text.matches("[0|1]{7}")) {
      isMask = true;
      JSArray characters = JS.split(text, "");
      for (int i = 0; i < characters.length(); i++) {
        if (JS.strictEquals(characters.get(i), "1")) {
          maskDays.push(Double.valueOf(maskIndex[i]));
        }
      }
      weekend = characters;
    } else {
      weekend = JS.property(WEEKEND_TYPES, weekendArg);
    }

    if (!JS.isArray(weekend)) {
      return Errors.VALUE;
    }
    JSArray weekendDays = (JSArray) weekend;

    JSArray holidays;
    if (JS.isUndefined(holidaysArg)) {
      holidays = JSArray.empty();
    } else if (!JS.isArray(holidaysArg)) {
      holidays = JSArray.of(holidaysArg);
    } else {
      holidays = (JSArray) holidaysArg;
    }

    for (int i = 0; i < holidays.length(); i++) {
      Object h = Common.parseDate(holidays.get(i));
      if (JS.isError(h)) {
        return h;
      }
      holidays.set(i, h);
    }

    double days = JS.round((endDate.time() - startDate.time()) / (1000 * 60 * 60 * 24)) + 1;
    double total = days;
    JSDate day = startDate;

    for (int i = 0; i < days; i++) {
      double d = day.getDay();
      boolean dec = isMask ? maskDays.includes(Double.valueOf(d))
          : JS.strictEquals(Double.valueOf(d), weekendDays.get(0))
              || JS.strictEquals(Double.valueOf(d), weekendDays.get(1));
      for (int j = 0; j < holidays.length(); j++) {
        JSDate holiday = (JSDate) holidays.get(j);
        if (holiday.getDate() == day.getDate() && holiday.getMonth() == day.getMonth()
            && holiday.getFullYear() == day.getFullYear()) {
          dec = true;
          break;
        }
      }
      if (dec) {
        total--;
      }
      day.setDate(day.getDate() + 1);
    }
    return Double.valueOf(total);
  }

  /**
   * The current date and time. The command leaves this function out of its operations because its answer is not
   * deterministic.
   */
  public static Object NOW() {
    JSDate now = JSDate.ofTime(System.currentTimeMillis());
    return DateUtil.returnSerial() ? DateUtil.dateToSerial(now) : now;
  }

  /** Today's date, which the command leaves out of its operations for the same reason as NOW. */
  public static Object TODAY() {
    JSDate today = startOfDay(JSDate.ofTime(System.currentTimeMillis()));
    return DateUtil.returnSerial() ? DateUtil.dateToSerial(today) : today;
  }

  public static Object SECOND(Object serialNumber) {
    Object date = Common.parseDate(serialNumber);
    if (JS.isError(date)) {
      return date;
    }
    return Double.valueOf(((JSDate) date).getSeconds());
  }

  public static Object TIME(Object hourArg, Object minuteArg, Object secondArg) {
    Object hour = Common.parseNumber(hourArg);
    Object minute = Common.parseNumber(minuteArg);
    Object second = Common.parseNumber(secondArg);
    if (Common.anyIsError(hour, minute, second)) {
      return Errors.VALUE;
    }
    if (JS.d(hour) < 0 || JS.d(minute) < 0 || JS.d(second) < 0) {
      return Errors.NUM;
    }
    return Double.valueOf((3600 * JS.d(hour) + 60 * JS.d(minute) + JS.d(second)) / 86400);
  }

  public static Object TIMEVALUE(Object timeTextArg) {
    Object timeText = Common.parseDate(timeTextArg);
    if (JS.isError(timeText)) {
      return timeText;
    }
    JSDate date = (JSDate) timeText;
    return Double.valueOf((3600 * date.getHours() + 60 * date.getMinutes() + date.getSeconds()) / 86400);
  }

  public static Object WEEKDAY(Object serialNumberArg, Object returnTypeArg) {
    Object serialNumber = Common.parseDate(serialNumberArg);
    if (JS.isError(serialNumber)) {
      return serialNumber;
    }
    Object returnType = JS.isUndefined(returnTypeArg) ? Double.valueOf(1) : returnTypeArg;
    double day = ((JSDate) serialNumber).getDay();
    return JS.index(JS.property(WEEK_TYPES, returnType), day);
  }

  public static Object WEEKNUM(Object serialNumberArg, Object returnTypeArg) {
    Object serialNumber = Common.parseDate(serialNumberArg);
    if (JS.isError(serialNumber)) {
      return serialNumber;
    }
    Object returnType = JS.isUndefined(returnTypeArg) ? Double.valueOf(1) : returnTypeArg;
    if (JS.strictEquals(returnType, Double.valueOf(21))) {
      return ISOWEEKNUM(serialNumber);
    }
    JSDate date = (JSDate) serialNumber;
    Object weekStart = JS.property(WEEK_STARTS, returnType);
    JSDate january = JSDate.ofComponents(date.getFullYear(), 0, 1);
    double inc = JS.lt(Double.valueOf(january.getDay()), weekStart) ? 1 : 0;
    double jan = january.time() - Math.abs(january.getDay() - JS.toNumber(weekStart)) * 24 * 60 * 60 * 1000;
    return Double.valueOf(Math.floor((date.time() - jan) / (1000 * 60 * 60 * 24) / 7 + 1) + inc);
  }

  public static Object WORKDAY(Object startDate, Object days, Object holidays) {
    return workdayIntl(startDate, days, Double.valueOf(1), holidays);
  }

  public static Object workdayIntl(Object startDateArg, Object daysArg, Object weekendArg, Object holidaysArg) {
    Object start = Common.parseDate(startDateArg);
    if (JS.isError(start)) {
      return start;
    }
    Object daysValue = Common.parseNumber(daysArg);
    if (JS.isError(daysValue)) {
      return daysValue;
    }
    JSDate startDate = (JSDate) start;
    double days = JS.d(daysValue);

    Object weekend = JS.isUndefined(weekendArg)
        ? WEEKEND_TYPES.get(1)
        : JS.property(WEEKEND_TYPES, weekendArg);
    if (!JS.isArray(weekend)) {
      return Errors.VALUE;
    }
    JSArray weekendDays = (JSArray) weekend;

    JSArray holidays;
    if (JS.isUndefined(holidaysArg)) {
      holidays = JSArray.empty();
    } else if (!JS.isArray(holidaysArg)) {
      holidays = JSArray.of(holidaysArg);
    } else {
      holidays = (JSArray) holidaysArg;
    }
    for (int i = 0; i < holidays.length(); i++) {
      Object h = Common.parseDate(holidays.get(i));
      if (JS.isError(h)) {
        return h;
      }
      holidays.set(i, h);
    }

    double d = 0;
    double sign = JS.sign(days);
    while (d < days * sign) {
      startDate.setDate(startDate.getDate() + sign);
      double day = startDate.getDay();
      if (JS.strictEquals(Double.valueOf(day), weekendDays.get(0))
          || JS.strictEquals(Double.valueOf(day), weekendDays.get(1))) {
        continue;
      }
      for (int j = 0; j < holidays.length(); j++) {
        JSDate holiday = (JSDate) holidays.get(j);
        if (holiday.getDate() == startDate.getDate() && holiday.getMonth() == startDate.getMonth()
            && holiday.getFullYear() == startDate.getFullYear()) {
          d--;
          break;
        }
      }
      d++;
    }

    if (startDate.getFullYear() < 1900) {
      return Errors.VALUE;
    }
    return startDate;
  }

  public static Object YEAR(Object serialNumber) {
    Object date = Common.parseDate(serialNumber);
    if (JS.isError(date)) {
      return date;
    }
    return Double.valueOf(((JSDate) date).getFullYear());
  }

  private static boolean isLeapYear(double year) {
    return JSDate.ofComponents(year, 1, 29).getMonth() == 1;
  }

  private static double daysBetween(JSDate startDate, JSDate endDate) {
    return Math.ceil((endDate.time() - startDate.time()) / 1000 / 60 / 60 / 24);
  }

  public static Object YEARFRAC(Object startDateArg, Object endDateArg, Object basisArg) {
    Object start = Common.parseDate(startDateArg);
    if (JS.isError(start)) {
      return start;
    }
    Object end = Common.parseDate(endDateArg);
    if (JS.isError(end)) {
      return end;
    }
    Object basis = JS.truthy(basisArg) ? basisArg : Double.valueOf(0);
    JSDate startDate = (JSDate) start;
    JSDate endDate = (JSDate) end;
    double sd = startDate.getDate();
    double sm = startDate.getMonth() + 1;
    double sy = startDate.getFullYear();
    double ed = endDate.getDate();
    double em = endDate.getMonth() + 1;
    double ey = endDate.getFullYear();

    if (JS.strictEquals(basis, Double.valueOf(0))) {
      if (sd == 31 && ed == 31) {
        sd = 30;
        ed = 30;
      } else if (sd == 31) {
        sd = 30;
      } else if (sd == 30 && ed == 31) {
        ed = 30;
      }
      return Double.valueOf((ed + em * 30 + ey * 360 - (sd + sm * 30 + sy * 360)) / 360);
    }
    if (JS.strictEquals(basis, Double.valueOf(1))) {
      double ylength = 365;
      if (sy == ey || (sy + 1 == ey && (sm > em || (sm == em && sd >= ed)))) {
        if ((sy == ey && isLeapYear(sy)) || feb29Between(startDate, endDate) || (em == 1 && ed == 29)) {
          ylength = 366;
        }
        return Double.valueOf(daysBetween(startDate, endDate) / ylength);
      }
      double years = ey - sy + 1;
      double days = (JSDate.ofComponents(ey + 1, 0, 1).time() - JSDate.ofComponents(sy, 0, 1).time())
          / 1000 / 60 / 60 / 24;
      double average = days / years;
      return Double.valueOf(daysBetween(startDate, endDate) / average);
    }
    if (JS.strictEquals(basis, Double.valueOf(2))) {
      return Double.valueOf(daysBetween(startDate, endDate) / 360);
    }
    if (JS.strictEquals(basis, Double.valueOf(3))) {
      return Double.valueOf(daysBetween(startDate, endDate) / 365);
    }
    if (JS.strictEquals(basis, Double.valueOf(4))) {
      return Double.valueOf((ed + em * 30 + ey * 360 - (sd + sm * 30 + sy * 360)) / 360);
    }
    return Undefined.VALUE;
  }

  private static boolean feb29Between(JSDate date1, JSDate date2) {
    double year1 = date1.getFullYear();
    JSDate mar1year1 = JSDate.ofComponents(year1, 2, 1);
    if (isLeapYear(year1) && date1.time() < mar1year1.time() && date2.time() >= mar1year1.time()) {
      return true;
    }
    double year2 = date2.getFullYear();
    JSDate mar1year2 = JSDate.ofComponents(year2, 2, 1);
    return isLeapYear(year2) && date2.time() >= mar1year2.time() && date1.time() < mar1year2.time();
  }
}
