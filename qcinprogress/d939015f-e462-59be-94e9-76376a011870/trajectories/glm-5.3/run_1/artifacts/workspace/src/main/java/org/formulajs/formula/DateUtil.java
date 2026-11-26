package org.formulajs.formula;

import org.formulajs.js.Js;
import org.formulajs.js.JsDate;

/**
 * The serial-number date conversion and the serial/date return switch of the library's
 * utils/date.js.
 */
public final class DateUtil {
  private DateUtil() {}

  /** The serial mode of utils/date.js. */
  private static boolean returnSerial = false;

  public static void useSerial() {
    returnSerial = true;
  }

  public static void useDate() {
    returnSerial = false;
  }

  public static boolean isSerial() {
    return returnSerial;
  }

  // -----------------------------------------------------------------------------------------
  // The library's serial conversion (utils/date.js)
  // -----------------------------------------------------------------------------------------

  /** serialToDate of utils/date.js, which reads its argument with JavaScript's semantics. */
  public static JsDate serialToDate(Object serialValue) {
    Object serial = serialValue;
    if (Js.lessThan(serial, 60.0)) {
      serial = Js.plus(serial, 1);
    }
    double serialNumber = Js.toNumber(serial);
    double utcDays = Math.floor(Js.minus(serialNumber, 25569));
    double utcValue = utcDays * 86400;
    JsDate dateInfo = new JsDate(utcValue * 1000);
    double fractionalDay = serialNumber - Math.floor(serialNumber) + 0.0000001;
    double totalSeconds = Math.floor(86400 * fractionalDay);
    double seconds = totalSeconds % 60;
    totalSeconds -= seconds;
    double hours = Math.floor(totalSeconds / (60 * 60));
    double minutes = Math.floor(totalSeconds / 60) % 60;
    double days = JsDate.utcDate(dateInfo.time);
    double month = JsDate.utcMonth(dateInfo.time);
    if (Js.greaterThanOrEqual(serial, 60.0) && Js.lessThan(serial, 61.0)) {
      days = 29;
      month = 1;
    }
    return JsDate.create(JsDate.utcYear(dateInfo.time), month, days, hours, minutes, seconds, 0);
  }

  /** dateToSerial of utils/date.js. */
  public static double dateToSerial(Object date) {
    double time = date instanceof JsDate ? ((JsDate) date).time : Js.toNumber(date);
    JsDate d1900 = JsDate.create(1900, 0, 1, 0, 0, 0, 0);
    double addOn = time > -2203891200000.0 ? 2 : 1;
    return Math.ceil((time - d1900.time) / 86400000.0) + addOn;
  }
}
