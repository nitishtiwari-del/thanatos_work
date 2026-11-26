// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * The JavaScript {@code undefined} value. A singleton: every JavaScript undefined in the port is this object,
 * while JavaScript {@code null} is the Java {@code null} reference.
 */
public final class Undefined {
  public static final Undefined VALUE = new Undefined();

  private Undefined() {}

  @Override
  public String toString() {
    return "undefined";
  }
}
