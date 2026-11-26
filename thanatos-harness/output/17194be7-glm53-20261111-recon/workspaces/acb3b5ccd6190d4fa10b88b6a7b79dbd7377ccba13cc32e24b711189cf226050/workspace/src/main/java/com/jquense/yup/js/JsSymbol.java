// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/** A JavaScript {@code symbol} value with its optional description. */
public final class JsSymbol {
  private final Object description;

  private JsSymbol(Object description) {
    this.description = description;
  }

  public static JsSymbol of(Object description) {
    return new JsSymbol(description);
  }

  public Object description() {
    return description;
  }

  /** Symbol.prototype.toString. */
  @Override
  public String toString() {
    if (description == null || description == Undefined.VALUE) {
      return "Symbol()";
    }
    return "Symbol(" + Strings.jsToString(description) + ")";
  }
}
