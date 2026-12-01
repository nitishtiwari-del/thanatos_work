/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

/**
 * The JavaScript {@code null} value.
 *
 * <p>The port uses Java {@code null} for JavaScript {@code undefined}, so a distinct singleton is
 * needed for {@code null}. {@code typeof null} is {@code "object"} and {@code null} is falsy.</p>
 */
public final class JSNull {

  /** The one and only {@code null} value. */
  public static final JSNull NULL = new JSNull();

  private JSNull() {
  }

  @Override
  public String toString() {
    return "null";
  }
}
