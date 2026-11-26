// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/** A JavaScript-level throw: an exception carrying the thrown value. */
public final class JsThrow extends RuntimeException {
  private final Object value;

  public JsThrow(Object value) {
    super(null, null, false, false);
    this.value = value;
  }

  /** The thrown value. */
  public Object value() {
    return value;
  }

  /** Throws a value, letting Java errors pass through as themselves. */
  public static JsThrow of(Object value) {
    return new JsThrow(value);
  }
}
