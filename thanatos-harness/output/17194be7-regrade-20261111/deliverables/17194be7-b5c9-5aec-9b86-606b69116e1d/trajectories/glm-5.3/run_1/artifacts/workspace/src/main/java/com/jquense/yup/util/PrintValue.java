// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's util/printValue.ts, which is itself adapted from nanoclone.
package com.jquense.yup.util;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.JsSymbol;
import com.jquense.yup.js.Json;
import com.jquense.yup.js.Num;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;

/** printValue, the value printer of the library's error messages and the command's printValue operation. */
public final class PrintValue {
  private PrintValue() {}

  private static String printNumber(double val) {
    if (val != +val) {
      return "NaN";
    }
    boolean isNegativeZero = val == 0 && 1 / val < 0;
    return isNegativeZero ? "-0" : Num.toString(val);
  }

  /**
   * printSimpleValue: the printed form of the value, or null when the value has none and JSON.stringify is
   * asked for it instead.
   */
  private static String printSimpleValue(Object val, boolean quoteStrings) {
    // val == null || val === true || val === false → '' + val
    if (val == null || val == Undefined.VALUE) {
      return Strings.jsToString(val);
    }
    if (val instanceof Boolean b) {
      return b ? "true" : "false";
    }
    if (val instanceof Double d) {
      return printNumber(d);
    }
    if (val instanceof String s) {
      return quoteStrings ? '"' + s + '"' : s;
    }
    if (val instanceof JsFunction fn) {
      return "[Function " + (fn.name().isEmpty() ? "anonymous" : fn.name()) + "]";
    }
    if (val instanceof JsSymbol symbol) {
      return symbol.toString();
    }
    if (val instanceof JsDate date) {
      return !date.isValid() ? Strings.jsToString(val) : date.toISOString();
    }
    if (val instanceof JsError || isErrorValue(val)) {
      return "[" + errorToString(val) + "]";
    }
    if (val instanceof JsRegExp regexp) {
      return regexp.regExpToString();
    }
    return null;
  }

  /** True when the value is an Error instance, which every validation error's toString tag names. */
  public static boolean isErrorValue(Object val) {
    return val instanceof JsError || val instanceof com.jquense.yup.ValidationError;
  }

  /** Error.prototype.toString of an error value: its name, a colon, and its message. */
  public static String errorToString(Object val) {
    Object name;
    Object message;
    if (val instanceof com.jquense.yup.ValidationError e) {
      name = "ValidationError";
      message = e.message();
    } else if (val instanceof JsError error) {
      name = error.name() == null ? "Error" : error.name();
      message = error.message() == null ? "" : error.message();
    } else {
      name = Js.ownMember(val, "name");
      message = Js.ownMember(val, "message");
    }
    String messageString = Strings.jsToString(message);
    String nameString = Strings.jsToString(name);
    return messageString.isEmpty() ? nameString : nameString + ": " + messageString;
  }

  /**
   * printValue: the printed form of a value, with strings optionally quoted, and objects and arrays printed by
   * JSON.stringify with the printed forms of their members.
   */
  public static String printValue(Object value, Boolean quoteStrings) {
    boolean quote = quoteStrings != null && quoteStrings;
    String result = printSimpleValue(value, quote);
    if (result != null) {
      return result;
    }
    return Json.stringify(value, (key, v) -> {
      String printed = printSimpleValue(v, quote);
      return printed != null ? (Object) printed : v;
    }, "  ");
  }
}
