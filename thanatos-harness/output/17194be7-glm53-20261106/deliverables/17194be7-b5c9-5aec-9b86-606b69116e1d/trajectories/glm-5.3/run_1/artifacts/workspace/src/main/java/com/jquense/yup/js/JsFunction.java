// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * A JavaScript function value. Every callable the port handles is one of these: library
 * transforms, tests, message functions and the catalog functions the command decodes.
 */
public abstract class JsFunction {
  private final String name;

  protected JsFunction(String name) {
    this.name = name;
  }

  /** fn.name. */
  public String name() {
    return name;
  }

  /** fn.length, the number of declared parameters, as far as the port needs it. */
  public int length() {
    return 0;
  }

  /**
   * Calls the function. A JavaScript-level throw is a {@link JsThrow} carrying the thrown value.
   */
  public abstract Object call(Object thisArg, Object[] args);

  @Override
  public String toString() {
    return "[Function " + (name.isEmpty() ? "anonymous" : name) + "]";
  }
}
