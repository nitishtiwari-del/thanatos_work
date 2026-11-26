// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/** A thrown JavaScript value travelling through Java code: the exception wrapper around any thrown value. */
public final class JsThrow extends RuntimeException {
  private final Object thrown;

  public JsThrow(Object thrown) {
    super(thrown == null ? "null" : thrown.toString(), null, false, false);
    this.thrown = thrown;
  }

  public static JsThrow of(Object thrown) {
    return thrown instanceof JsThrow ? (JsThrow) thrown : new JsThrow(thrown);
  }

  public static JsThrow error(String name, String message) {
    return new JsThrow(new JsError(name, message));
  }

  public static JsThrow typeError(String message) {
    return error("TypeError", message);
  }

  public static JsThrow rangeError(String message) {
    return error("RangeError", message);
  }

  public static JsThrow plainError(String message) {
    return error("Error", message);
  }

  public static JsThrow syntaxError(String message) {
    return error("SyntaxError", message);
  }

  /** The runtime's TypeError for calling a value that is not a function, by the call site's source text. */
  public static JsThrow notAFunction(String site) {
    return typeError(site + " is not a function");
  }

  /** The thrown value, which is not necessarily an error: JavaScript can throw anything. */
  public Object value() {
    return thrown;
  }

  /** The thrown value as a JsError, describing it as the runtime would if it is not one. */
  public JsError errorValue() {
    if (thrown instanceof JsError e) {
      return e;
    }
    return new JsError("Error", "Uncaught " + Strings.jsToString(thrown));
  }
}
