// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import org.formulajs.js.JS;
import org.formulajs.js.JSDate;

/** {@code utils/date.js}: the switch between dates and serial numbers, and the conversions between them. */
public final class DateUtil {
  private static boolean returnSerial = false;

  private DateUtil() {}

  public static boolean returnSerial() {
    return returnSerial;
  }

  public static void useSerial() {
    returnSerial = true;
  }

  public static void useDate() {
    returnSerial = false;
  }

  /** The date a serial number stands for. */
  public static Object serialToDate(Object serialArg) {
    Object serial = serialArg;
    if (JS.lt(serial, 60.0)) {
      serial = JS.add(serial, 1.0);
    }
    double serialNumber = JS.toNumber(serial);
    double utcDays = Math.floor(serialNumber - 25569);
    double utcValue = utcDays * 86400;
    JSDate dateInfo = JSDate.ofTime(utcValue * 1000);
    double fractionalDay = serialNumber - Math.floor(serialNumber) + 0.0000001;
    double totalSeconds = Math.floor(86400 * fractionalDay);
    double seconds = totalSeconds % 60;
    totalSeconds -= seconds;
    double hours = Math.floor(totalSeconds / (60 * 60));
    double minutes = Math.floor(totalSeconds / 60) % 60;
    double days = dateInfo.getDate();
    double month = dateInfo.getMonth();
    if (JS.ge(serial, 60.0) && JS.lt(serial, 61.0)) {
      days = 29;
      month = 1;
    }
    return JSDate.ofComponents(dateInfo.getFullYear(), month, days, hours, minutes, seconds, 0);
  }

  /** The serial number of a date. */
  public static Object dateToSerial(Object date) {
    JSDate d1900 = JSDate.ofComponents(1900, 0, 1);
    double addOn = JS.gt(date, -2203891200000.0) ? 2 : 1;
    return Math.ceil((JS.toNumber(date) - d1900.time()) / 86400000) + addOn;
  }
}
