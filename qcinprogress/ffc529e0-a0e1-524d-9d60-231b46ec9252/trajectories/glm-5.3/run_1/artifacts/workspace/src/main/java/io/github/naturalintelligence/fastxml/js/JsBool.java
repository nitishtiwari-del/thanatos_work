// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

/** A JavaScript boolean value. */
public final class JsBool extends JsValue {

  private final boolean value;

  JsBool(boolean value) {
    this.value = value;
  }

  /** Creates the boolean value, returning the shared singletons. */
  public static JsValue of(boolean value) {
    return value ? TRUE : FALSE;
  }

  @Override
  public boolean isBoolean() {
    return true;
  }

  @Override
  public boolean asBoolean() {
    return value;
  }

  @Override
  public String toString() {
    return value ? "true" : "false";
  }
}
