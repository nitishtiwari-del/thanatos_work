// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.json.JsonParser;

/**
 * The helpers the ported spec tests share: JSON literals as values, the deep equality the
 * specs' {@code toEqual} asserts, and the error assertions of the specs that expect a throw.
 */
public final class Spec {

  private Spec() {
  }

  /** Parses the JSON literal, or undefined when the literal is "undefined". */
  public static JsValue json(String literal) {
    if ("undefined".equals(literal)) {
      return JsValue.UNDEFINED;
    }
    return JsonParser.parse(literal);
  }

  /** The undefined value. */
  public static JsValue undefined() {
    return JsValue.UNDEFINED;
  }

  /** Returns true when the values are equal the way the specs' toEqual compares them. */
  public static boolean equal(JsValue actual, JsValue expected) {
    if (actual == expected) {
      return true;
    }
    if (actual == null || expected == null) {
      return (actual == null || actual.isUndefined())
          && (expected == null || expected.isUndefined());
    }
    // toEqual treats undefined values as absent members, and undefined as undefined.
    if (actual.isUndefined() || expected.isUndefined()) {
      return actual.isUndefined() && expected.isUndefined();
    }
    if (actual.isNull() || expected.isNull()) {
      return actual.isNull() && expected.isNull();
    }
    if (actual.isArray() != expected.isArray()) {
      return false;
    }
    if (actual.isArray()) {
      if (actual.asArray().size() != expected.asArray().size()) {
        return false;
      }
      for (int i = 0; i < actual.asArray().size(); i++) {
        if (!equal(actual.asArray().at(i), expected.asArray().at(i))) {
          return false;
        }
      }
      return true;
    }
    if (!actual.isObject() || !expected.isObject()) {
      return JsValue.sameValueZero(actual, expected);
    }
    return equalObjects(actual, expected);
  }

  /** Returns true when both objects hold the same members, whatever their order. */
  private static boolean equalObjects(JsValue actual, JsValue expected) {
    for (String key : actual.asObject().keys()) {
      JsValue left = actual.asObject().get(key);
      if (left.isUndefined()) {
        continue;
      }
      if (!expected.asObject().containsKey(key)) {
        return false;
      }
      if (!equal(left, expected.asObject().get(key))) {
        return false;
      }
    }
    for (String key : expected.asObject().keys()) {
      JsValue right = expected.asObject().get(key);
      if (right.isUndefined()) {
        continue;
      }
      if (!actual.asObject().containsKey(key)) {
        return false;
      }
    }
    return true;
  }

  /** The names of the value's own members, as Object.keys returns them. */
  public static JsValue keys(JsValue value) {
    io.github.naturalintelligence.fastxml.js.JsArray array =
        new io.github.naturalintelligence.fastxml.js.JsArray();
    for (String key : value.asObject().keys()) {
      array.push(JsValue.of(key));
    }
    return array;
  }

  /** Asserts that the value is the boolean the spec expects. */
  public static boolean is(JsValue actual, boolean expected) {
    return actual.isBoolean() && actual.asBoolean() == expected;
  }

  /** Asserts the error the spec expects the call to throw. */
  public static void assertThrows(JsError error, String name, String message) {
    org.junit.jupiter.api.Assertions.assertEquals(name, error.getName(),
        "the thrown error's name");
    org.junit.jupiter.api.Assertions.assertEquals(message, error.getMessageText(),
        "the thrown error's message");
  }
}
