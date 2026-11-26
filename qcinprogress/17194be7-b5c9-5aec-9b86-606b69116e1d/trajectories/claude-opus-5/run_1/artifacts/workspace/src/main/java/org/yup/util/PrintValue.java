/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.util;

import org.yup.js.JS;
import org.yup.js.JSDate;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSRegExp;
import org.yup.js.JSSymbol;
import org.yup.js.Json;

/** Prints a value the way yup's error messages show it. */
public final class PrintValue {
  private PrintValue() {}

  private static String printNumber(double value) {
    if (Double.isNaN(value)) return "NaN";
    boolean negativeZero = value == 0 && 1 / value < 0;
    return negativeZero ? "-0" : JS.toStr(value);
  }

  /** The printed form of a value that needs no recursion, or null when it does. */
  private static String printSimpleValue(Object value, boolean quoteStrings) {
    if (JS.nullish(value) || Boolean.TRUE.equals(value) || Boolean.FALSE.equals(value)) {
      return JS.toStr(value);
    }
    if (value instanceof Double) return printNumber((Double) value);
    if (value instanceof String) return quoteStrings ? "\"" + value + "\"" : (String) value;
    if (value instanceof JSFunction) {
      String name = ((JSFunction) value).name();
      return "[Function " + (name == null || name.isEmpty() ? "anonymous" : name) + "]";
    }
    if (value instanceof JSSymbol) return value.toString();
    if (value instanceof JSDate) {
      JSDate date = (JSDate) value;
      return date.isValid() ? date.toISOString() : date.dateToString();
    }
    if (value instanceof JSError) return "[" + ((JSError) value).errorToString() + "]";
    if (value instanceof JSRegExp) return ((JSRegExp) value).regExpToString();
    return null;
  }

  public static String printValue(Object value) {
    return printValue(value, false);
  }

  /** {@code printValue(value, quoteStrings)}. */
  public static String printValue(Object value, boolean quoteStrings) {
    String result = printSimpleValue(value, quoteStrings);
    if (result != null) return result;
    JSFunction replacer = JSFunction.of("", (holder, args) -> {
      Object raw = JS.get(holder, JS.toStr(JSFunction.arg(args, 0)));
      String printed = printSimpleValue(raw, quoteStrings);
      return printed != null ? printed : JSFunction.arg(args, 1);
    });
    return Json.stringify(value, replacer, 2);
  }
}
