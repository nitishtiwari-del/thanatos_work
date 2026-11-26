// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

/** The single {@code undefined} value. */
public final class JsUndefined extends JsValue {

  static final JsUndefined INSTANCE = new JsUndefined();

  private JsUndefined() {
  }

  @Override
  public boolean isUndefined() {
    return true;
  }

  @Override
  public String toString() {
    return "undefined";
  }
}
