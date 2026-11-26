// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.List;

/** A JavaScript string value: a sequence of UTF-16 code units. */
public final class JsStr extends JsValue {

  private final String value;

  public JsStr(String value) {
    this.value = value;
  }

  /** Creates a string value, mapping null to undefined. */
  public static JsValue of(String value) {
    return value == null ? UNDEFINED : new JsStr(value);
  }

  @Override
  public boolean isString() {
    return true;
  }

  @Override
  public String asString() {
    return value;
  }

  /**
   * Reads a property of the string: an index yields the single code unit there, and
   * {@code length} yields the number of code units; other names come from String.prototype.
   */
  @Override
  public JsValue get(String name) {
    if ("length".equals(name)) {
      return JsValue.of(value.length());
    }
    int index = JsStrings.asArrayIndex(name, value.length());
    if (index >= 0) {
      return new JsStr(String.valueOf(value.charAt(index)));
    }
    return UNDEFINED;
  }

  @Override
  public List<String> ownKeys() {
    List<String> keys = new ArrayList<>(value.length() + 1);
    for (int i = 0; i < value.length(); i++) {
      keys.add(Integer.toString(i));
    }
    keys.add("length");
    return keys;
  }

  @Override
  public String toString() {
    return value;
  }
}
