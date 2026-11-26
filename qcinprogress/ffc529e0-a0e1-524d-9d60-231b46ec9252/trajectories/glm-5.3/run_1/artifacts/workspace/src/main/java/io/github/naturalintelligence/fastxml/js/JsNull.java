// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

/** The single {@code null} value. */
public final class JsNull extends JsValue {

  static final JsNull INSTANCE = new JsNull();

  private JsNull() {
  }

  @Override
  public boolean isNull() {
    return true;
  }

  @Override
  public String toString() {
    return "null";
  }
}
