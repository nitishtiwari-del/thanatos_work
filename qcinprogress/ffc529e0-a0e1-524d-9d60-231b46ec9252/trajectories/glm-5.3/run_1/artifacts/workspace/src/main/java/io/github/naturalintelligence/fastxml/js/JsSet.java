// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.List;

/**
 * The runtime's Set: the values it was built from, compared the way the Set constructor
 * compares them (SameValueZero), which distinguishes the string "1" from the number 1.
 */
public final class JsSet {

  private final List<JsValue> values = new ArrayList<>();

  /** Creates the empty set. */
  public JsSet() {
  }

  /**
   * Creates the set the Set constructor builds from the value, throwing the error the
   * runtime reports when the value is not iterable.
   */
  public static JsSet of(JsValue iterable) {
    JsSet set = new JsSet();
    if (iterable.isUndefined() || iterable.isNull()) {
      return set;
    }
    if (iterable.isString()) {
      String text = iterable.asString();
      int index = 0;
      while (index < text.length()) {
        int codePoint = text.codePointAt(index);
        set.add(JsValue.of(new String(Character.toChars(codePoint))));
        index += Character.charCount(codePoint);
      }
      return set;
    }
    if (iterable.isArray()) {
      for (JsValue member : iterable.asArray().elementList()) {
        set.add(member);
      }
      return set;
    }
    throw JsError.typeError(typeDescription(iterable)
        + " is not iterable (cannot read property Symbol(Symbol.iterator))");
  }

  /** Adds the value when the set does not hold it yet. */
  public void add(JsValue value) {
    if (!has(value)) {
      values.add(value);
    }
  }

  /** Returns true when the set holds the value. */
  public boolean has(JsValue value) {
    for (JsValue member : values) {
      if (JsValue.sameValueZero(member, value)) {
        return true;
      }
    }
    return false;
  }

  /** Returns the values in the order they were added. */
  public List<JsValue> values() {
    return values;
  }

  /** Returns the value's type as the runtime's error message describes it. */
  private static String typeDescription(JsValue value) {
    if (value.isNumber()) {
      return "number " + JsStrings.toString(value);
    }
    if (value.isObject()) {
      return "object";
    }
    if (value.isBoolean()) {
      return "boolean " + (value.asBoolean() ? "true" : "false");
    }
    if (value.isString()) {
      return "string";
    }
    return "value";
  }
}
