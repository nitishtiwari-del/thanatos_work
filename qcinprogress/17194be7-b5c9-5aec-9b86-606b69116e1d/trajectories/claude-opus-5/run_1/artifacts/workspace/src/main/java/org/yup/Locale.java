/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.util.PrintValue;

/** The default error messages, which {@code setLocale} may change. */
public final class Locale {
  /** {@code locale.mixed}. */
  public static final JSObject MIXED = JSObject.of(
      "default", "${path} is invalid",
      "required", "${path} is a required field",
      "defined", "${path} must be defined",
      "notNull", "${path} cannot be null",
      "oneOf", "${path} must be one of the following values: ${values}",
      "notOneOf", "${path} must not be one of the following values: ${values}",
      "notType", JSFunction.of("notType", (self, args) -> notType(JSFunction.arg(args, 0))));

  /** {@code locale.string}. */
  public static final JSObject STRING = JSObject.of(
      "length", "${path} must be exactly ${length} characters",
      "min", "${path} must be at least ${min} characters",
      "max", "${path} must be at most ${max} characters",
      "matches", "${path} must match the following: \"${regex}\"",
      "email", "${path} must be a valid email",
      "url", "${path} must be a valid URL",
      "uuid", "${path} must be a valid UUID",
      "datetime", "${path} must be a valid ISO date-time",
      "datetime_precision",
      "${path} must be a valid ISO date-time with a sub-second precision of exactly ${precision}"
          + " digits",
      "datetime_offset", "${path} must be a valid ISO date-time with UTC \"Z\" timezone",
      "trim", "${path} must be a trimmed string",
      "lowercase", "${path} must be a lowercase string",
      "uppercase", "${path} must be a upper case string");

  /** {@code locale.number}. */
  public static final JSObject NUMBER = JSObject.of(
      "min", "${path} must be greater than or equal to ${min}",
      "max", "${path} must be less than or equal to ${max}",
      "lessThan", "${path} must be less than ${less}",
      "moreThan", "${path} must be greater than ${more}",
      "positive", "${path} must be a positive number",
      "negative", "${path} must be a negative number",
      "integer", "${path} must be an integer");

  /** {@code locale.date}. */
  public static final JSObject DATE = JSObject.of(
      "min", "${path} field must be later than ${min}",
      "max", "${path} field must be at earlier than ${max}");

  /** {@code locale.boolean}. */
  public static final JSObject BOOLEAN = JSObject.of("isValue", "${path} field must be ${value}");

  /** {@code locale.object}. */
  public static final JSObject OBJECT = JSObject.of(
      "noUnknown", "${path} field has unspecified keys: ${unknown}",
      "exact", "${path} object contains unknown properties: ${properties}");

  /** {@code locale.array}. */
  public static final JSObject ARRAY = JSObject.of(
      "min", "${path} field must have at least ${min} items",
      "max", "${path} field must have less than or equal to ${max} items",
      "length", "${path} must have ${length} items");

  /** {@code locale.tuple}. */
  public static final JSObject TUPLE =
      JSObject.of("notType", JSFunction.of("notType", (self, args) -> tupleNotType(
          JSFunction.arg(args, 0))));

  /** {@code defaultLocale}. */
  public static final JSObject ALL = JSObject.of(
      "mixed", MIXED,
      "string", STRING,
      "number", NUMBER,
      "date", DATE,
      "object", OBJECT,
      "array", ARRAY,
      "boolean", BOOLEAN,
      "tuple", TUPLE);

  private Locale() {}

  private static Object notType(Object params) {
    Object path = JS.get(params, "path");
    Object type = JS.get(params, "type");
    Object value = JS.get(params, "value");
    Object originalValue = JS.get(params, "originalValue");
    String castMessage = !JS.nullish(originalValue) && !JS.strictEq(originalValue, value)
        ? " (cast from the value `" + PrintValue.printValue(originalValue, true) + "`)."
        : ".";
    if (!JS.strictEq(type, "mixed")) {
      return JS.toStr(path) + " must be a `" + JS.toStr(type) + "` type, "
          + "but the final value was: `" + PrintValue.printValue(value, true) + "`" + castMessage;
    }
    return JS.toStr(path) + " must match the configured type. The validated value was: `"
        + PrintValue.printValue(value, true) + "`" + castMessage;
  }

  private static Object tupleNotType(Object params) {
    Object path = JS.get(params, "path");
    Object value = JS.get(params, "value");
    Object spec = JS.get(params, "spec");
    double typeLength = JS.toNumber(JS.get(JS.get(spec, "types"), "length"));
    if (value instanceof JSArray) {
      int length = ((JSArray) value).length();
      if (length < typeLength) {
        return JS.toStr(path) + " tuple value has too few items, expected a length of "
            + JS.toStr(typeLength) + " but got " + length + " for value: `"
            + PrintValue.printValue(value, true) + "`";
      }
      if (length > typeLength) {
        return JS.toStr(path) + " tuple value has too many items, expected a length of "
            + JS.toStr(typeLength) + " but got " + length + " for value: `"
            + PrintValue.printValue(value, true) + "`";
      }
    }
    return ValidationError.formatError(MIXED.get("notType"), params);
  }

  /** {@code setLocale(custom)}. */
  public static void setLocale(Object custom) {
    for (String type : JS.keys(custom)) {
      Object section = JS.get(custom, type);
      for (String method : JS.keys(section)) {
        JS.set(JS.get(ALL, type), method, JS.get(section, method));
      }
    }
  }
}
