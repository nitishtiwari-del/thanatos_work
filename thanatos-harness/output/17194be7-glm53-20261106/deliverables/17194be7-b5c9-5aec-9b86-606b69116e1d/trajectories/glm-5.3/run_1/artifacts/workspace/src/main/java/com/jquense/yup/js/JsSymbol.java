// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.concurrent.atomic.AtomicLong;

/** A JavaScript symbol: an identity with a description. */
public final class JsSymbol {
  private static final AtomicLong NEXT = new AtomicLong();

  private final Object description; // a String or undefined
  private final long id = NEXT.incrementAndGet();

  public JsSymbol(Object description) {
    this.description = description;
  }

  public Object description() {
    return description;
  }

  @Override
  public String toString() {
    return "Symbol(" + (description == null ? "" : (String) description) + ")";
  }
}
