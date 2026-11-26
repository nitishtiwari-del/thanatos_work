/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

/** The JavaScript {@code undefined} value. JavaScript {@code null} is Java {@code null}. */
public final class JSUndefined {
  public static final JSUndefined VALUE = new JSUndefined();

  private JSUndefined() {}

  @Override
  public String toString() {
    return "undefined";
  }
}
