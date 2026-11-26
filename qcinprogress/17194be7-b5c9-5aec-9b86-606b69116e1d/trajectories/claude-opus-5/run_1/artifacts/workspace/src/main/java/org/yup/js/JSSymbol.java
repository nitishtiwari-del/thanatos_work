/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

/** A JavaScript symbol. Symbols are distinct from one another whatever their description. */
public final class JSSymbol {
  private final Object description;

  public JSSymbol(Object description) {
    this.description = description;
  }

  /** The description, {@code undefined} when the symbol was made without one. */
  public Object description() {
    return description;
  }

  /** {@code Symbol.prototype.toString()}. */
  @Override
  public String toString() {
    return "Symbol(" + (description == JSUndefined.VALUE ? "" : JS.toStr(description)) + ")";
  }
}
