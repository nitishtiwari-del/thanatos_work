/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.util;

import org.yup.Schema;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.Json;

/** The transform of {@code object().json()} and {@code array().json()}. */
public final class ParseJson {
  /** {@code parseJson}: parses a string when the result is of the right type. */
  public static final JSFunction TRANSFORM = JSFunction.of("parseJson", (self, args) -> {
    Object value = JSFunction.arg(args, 0);
    Schema schema = (Schema) JSFunction.arg(args, 2);
    if (!(value instanceof String)) return value;
    Object parsed = value;
    try {
      parsed = Json.parse((String) value);
    } catch (JSError ignored) {
      // A string that is not JSON is left alone.
    }
    return schema.isType(parsed) ? parsed : value;
  });

  private ParseJson() {}
}
