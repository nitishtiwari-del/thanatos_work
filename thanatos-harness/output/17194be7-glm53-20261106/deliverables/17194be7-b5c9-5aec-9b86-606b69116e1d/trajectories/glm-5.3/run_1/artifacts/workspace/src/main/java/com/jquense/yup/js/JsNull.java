// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/** JavaScript's null, a single value. */
public final class JsNull {
  public static final JsNull NULL = new JsNull();

  private JsNull() {}

  @Override
  public String toString() {
    return "null";
  }
}
