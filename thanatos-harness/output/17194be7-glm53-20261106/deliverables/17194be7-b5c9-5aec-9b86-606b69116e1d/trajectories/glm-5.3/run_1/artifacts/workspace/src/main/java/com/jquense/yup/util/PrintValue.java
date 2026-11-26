// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.util;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsJson;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsNumber;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.js.JsSymbol;
import com.jquense.yup.js.regexp.JsRegExp;

/** The library's own printer of a value, the one its error messages quote with. */
public final class PrintValue {
  private PrintValue() {}

  /** printValue(value, quoteStrings). */
  public static String printValue(Object value, boolean quoteStrings) {
    String result = printSimpleValue(value, quoteStrings);
    if (result != null) return result;

    // The runtime's stringify walks the value and hands this printer every member, so that dates,
    // errors and regular expressions inside objects keep their own printed form.
    return JsJson.stringify(
        value,
        (holder, key, memberValue) -> {
          String simple = printSimpleValue(memberValue, quoteStrings);
          return simple != null ? simple : memberValue;
        },
        "  ");
  }

  /**
   * printSimpleValue: the printed form of the values the library quotes in messages, and null for
   * everything that is printed as JSON instead.
   */
  static String printSimpleValue(Object value, boolean quoteStrings) {
    if (value == null) return "undefined";
    if (value == JsNull.NULL) return "null";
    if (value instanceof Boolean b) return b ? "true" : "false";

    String typeOf = Js.typeOf(value);
    if (typeOf.equals("number")) return printNumber((Double) value);
    if (typeOf.equals("string")) return quoteStrings ? "\"" + value + "\"" : (String) value;
    if (typeOf.equals("function"))
      return "[Function " + (nameOf((JsFunction) value).isEmpty() ? "anonymous"
          : nameOf((JsFunction) value)) + "]";
    if (typeOf.equals("symbol")) return symbolToString((JsSymbol) value);

    String tag = objectTag(value);
    if (tag.equals("Date")) {
      JsDate date = (JsDate) value;
      return date.isValid() ? date.toISOString() : JsString.toStringJs(date);
    }
    if (tag.equals("Error") || value instanceof JsError) {
      return "[" + JsString.toStringJs(value) + "]";
    }
    if (tag.equals("RegExp")) return ((JsRegExp) value).toString();
    return null;
  }

  private static String nameOf(JsFunction function) {
    return function.name() == null ? "" : function.name();
  }

  /** Object.prototype.toString.call(value).slice(8, -1). */
  static String objectTag(Object value) {
    if (value == JsNull.NULL) return "Null";
    if (value instanceof JsDate) return "Date";
    if (value instanceof JsRegExp) return "RegExp";
    if (value instanceof JsError) return "Error";
    if (value instanceof JsArray) return "Array";
    if (value instanceof JsFunction) return "Function";
    if (value instanceof JsSymbol) return "Symbol";
    if (value instanceof com.jquense.yup.js.JsBigInt) return "BigInt";
    if (value instanceof com.jquense.yup.js.ValidationErrorBase) return "Error";
    return "Object";
  }

  /** Symbol.prototype.toString, whose form the library's own replace keeps unchanged. */
  private static String symbolToString(JsSymbol symbol) {
    Object description = symbol.description();
    return "Symbol(" + (description == null ? "" : (String) description) + ")";
  }

  /** printNumber: the runtime's own number printing, with -0 and NaN called by name. */
  static String printNumber(double value) {
    if (value != value) return "NaN";
    boolean isNegativeZero = value == 0 && 1 / value < 0;
    return isNegativeZero ? "-0" : JsNumber.toString(value);
  }
}
