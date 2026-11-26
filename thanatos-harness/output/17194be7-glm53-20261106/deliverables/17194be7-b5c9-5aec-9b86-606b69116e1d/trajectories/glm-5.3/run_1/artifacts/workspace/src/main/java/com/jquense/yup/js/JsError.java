// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * A JavaScript Error. The name and message are the only parts of an error this port and the
 * command's responses see.
 */
public class JsError extends RuntimeException {
  private final String name;

  protected JsError(String name, String message) {
    super(message);
    this.name = name;
  }

  public static JsError error(String message) {
    return new JsError("Error", message);
  }

  public static JsError error(String name, String message) {
    return new JsError(name, message);
  }

  public static JsError typeError(String message) {
    return new JsError("TypeError", message);
  }

  public static JsError rangeError(String message) {
    return new JsError("RangeError", message);
  }

  public static JsError syntaxError(String message) {
    return new JsError("SyntaxError", message);
  }

  public static JsError stackOverflow() {
    return new JsError("RangeError", "Maximum call stack size exceeded");
  }

  /** The runtime's error for reading a member of a value that has none, as `value.member` throws it. */
  public static JsError cannotRead(Object value, String member) {
    if (value == JsNull.NULL) {
      return typeError("Cannot read properties of null (reading '" + member + "')");
    }
    return typeError("Cannot read properties of undefined (reading '" + member + "')");
  }

  /** The runtime's error for calling a member that is not a function, as `expr(...)` throws it. */
  public static JsError notAFunction(String expression) {
    return typeError(expression + " is not a function");
  }

  /** The runtime's error for iterating a value that is not iterable, as `for (.. of expr)` throws it. */
  public static JsError notIterable(String expression) {
    return typeError(expression + " is not iterable");
  }

  /** The runtime's error for the `in` operator on a value it cannot search for a member. */
  public static JsError cannotUseIn(String member, Object value) {
    return typeError(
        "Cannot use 'in' operator to search for '" + member + "' in " + JsString.toStringJs(value));
  }

  /**
   * The runtime's strict-mode error for writing a member onto a value that cannot carry one, as
   * `value.member = x` throws it. The command runs in strict mode, and so does the library it runs.
   */
  public static JsError cannotCreate(String member, Object value) {
    if (value == JsNull.NULL) {
      return typeError("Cannot set properties of null (setting '" + member + "')");
    }
    if (value == null) {
      return typeError("Cannot set properties of undefined (setting '" + member + "')");
    }
    return typeError("Cannot create property '" + member + "' on " + described(value));
  }

  /** The runtime's own description of a value, as it names the value in the errors above. */
  private static String described(Object value) {
    if (value instanceof Double) {
      return "number '" + JsNumber.toString((Double) value) + "'";
    }
    if (value instanceof JsBigInt) {
      return "bigint '" + ((JsBigInt) value).value() + "'";
    }
    if (value instanceof Boolean) {
      return "boolean '" + JsString.toStringJs(value) + "'";
    }
    if (value instanceof JsSymbol symbol) {
      return "symbol '" + symbol + "'";
    }
    return "string '" + JsString.toStringJs(value) + "'";
  }

  public String errorName() {
    return name;
  }

  @Override
  public String toString() {
    return name + ": " + getMessage();
  }
}
