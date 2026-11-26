// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.util;

import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsJson;

/** The transform behind an object or array schema's `json()`. */
public final class ParseJson {
  private ParseJson() {}

  /**
   * The value a JSON string names, or the string itself when it names nothing the schema accepts.
   */
  public static Object parse(Object value, Object originalValue, SchemaLike ctx) {
    if (!(value instanceof String string)) return value;

    Object parsed = value;
    try {
      parsed = JsJson.parse(string);
    } catch (JsError err) {
      // The library swallows parse errors and hands the string back.
    }
    return ctx.isType(parsed) ? parsed : value;
  }

  /** The part of a schema `parseJson` needs, so the transform can live in this package. */
  public interface SchemaLike {
    boolean isType(Object value);
  }
}
