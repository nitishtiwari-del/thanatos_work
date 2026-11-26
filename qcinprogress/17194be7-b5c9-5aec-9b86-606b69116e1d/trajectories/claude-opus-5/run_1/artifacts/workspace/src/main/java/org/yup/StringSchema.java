/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;
import org.yup.util.ParseIsoDate;

/** {@code string()}: strings, and the built-in tests of their shape. */
public final class StringSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  // Taken from the HTML specification:
  // https://html.spec.whatwg.org/multipage/input.html#valid-e-mail-address
  private static final JSRegExp EMAIL = JSRegExp.of(
      "^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?"
          + "(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$", "");

  private static final JSRegExp URL = JSRegExp.of(
      "^((https?|ftp):)?\\/\\/(((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF"
          + "\\uFDF0-\\uFFEF])|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:)*@)?"
          + "(((\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])"
          + "\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d"
          + "|25[0-5]))|((([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])*"
          + "([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])))\\.)+"
          + "(([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])*"
          + "([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])))\\.?)(:\\d*)?)"
          + "(\\/((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)+"
          + "(\\/(([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)*)*)?)?"
          + "(\\?((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)|[\\uE000-\\uF8FF]|\\/|\\?)*)?"
          + "(\\#((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)|\\/|\\?)*)?$", "i");

  private static final JSRegExp UUID = JSRegExp.of(
      "^(?:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"
          + "|00000000-0000-0000-0000-000000000000)$", "i");

  private static final JSRegExp ISO_DATE_TIME = JSRegExp.of(
      "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}(\\.\\d+)?(([+-]\\d{2}(:?\\d{2})?)|Z)$", "");

  private static final String OBJECT_STRING_TAG = "[object Object]";

  public StringSchema() {
    super("string", (schema, value) -> value instanceof String, null);
    withMutation(schema -> {
      transform(JSFunction.of("", (self, args) -> {
        Object value = JSFunction.arg(args, 0);
        Schema ctx = (Schema) JSFunction.arg(args, 2);
        if (!ctx.spec().coerce() || ctx.isType(value)) return value;
        if (JS.isArray(value)) return value;
        Object stringValue = !JS.nullish(value) ? JS.invokeToString(value) : value;
        if (OBJECT_STRING_TAG.equals(stringValue)) return value;
        return stringValue;
      }));
      return null;
    });
  }

  private StringSchema(boolean shell) {
    super();
  }

  @Override
  public Schema required(Object... args) {
    Object message = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object testMessage = JS.truthy(message) ? message : Locale.MIXED.get("required");
    return super.required(args).withMutation(schema -> schema.test(Test.TestConfig.of(
        "message", testMessage,
        "name", "required",
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) ->
            JS.truthy(JS.get(JSFunction.arg(callArgs, 0), "length")))).raw()));
  }

  @Override
  public Schema notRequired() {
    Schema next = super.notRequired();
    return next.withMutation(schema -> {
      List<Test> kept = new ArrayList<>();
      for (Test test : schema.tests) {
        if (!JS.strictEq(test.options().name(), "required")) kept.add(test);
      }
      schema.tests = kept;
      return schema;
    });
  }

  /** {@code string().length(length, message)}. */
  public Schema length(Object... args) {
    Object length = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.STRING.get("length");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "length",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("length", length),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          return JS.strictEq(JS.get(value, "length"), ctx.resolve(length));
        })).raw());
  }

  /** {@code string().min(min, message)}. */
  public Schema min(Object... args) {
    Object min = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.STRING.get("min");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "min",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("min", min),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          return JS.ge(JS.get(value, "length"), ctx.resolve(min));
        })).raw());
  }

  /** {@code string().max(max, message)}. */
  public Schema max(Object... args) {
    Object max = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.STRING.get("max");
    return test(Test.TestConfig.of(
        "name", "max",
        "exclusive", Boolean.TRUE,
        "message", message,
        "params", JSObject.of("max", max),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          return JS.le(JS.get(value, "length"), ctx.resolve(max));
        })).raw());
  }

  /** {@code string().matches(regex, options)}. */
  public Schema matches(Object... args) {
    Object regex = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object options = args.length > 1 ? args[1] : JSUndefined.VALUE;
    boolean excludeEmptyString = false;
    Object message = JSUndefined.VALUE;
    Object name = JSUndefined.VALUE;
    if (JS.truthy(options)) {
      if (JS.typeOf(options).equals("object")) {
        excludeEmptyString = JS.truthy(JS.get(options, "excludeEmptyString"));
        message = JS.get(options, "message");
        name = JS.get(options, "name");
      } else {
        message = options;
      }
    }
    boolean skipEmpty = excludeEmptyString;
    return test(Test.TestConfig.of(
        "name", JS.truthy(name) ? name : "matches",
        "message", JS.truthy(message) ? message : Locale.STRING.get("matches"),
        "params", JSObject.of("regex", regex),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          if (JS.strictEq(value, "") && skipEmpty) return Boolean.TRUE;
          return !JS.strictEq(search(value, regex), -1.0);
        })).raw());
  }

  /** {@code value.search(regex)}. */
  private static Object search(Object value, Object regex) {
    if (!(value instanceof String)) throw JSError.typeError("value.search is not a function");
    if (!(regex instanceof JSRegExp)) {
      // String.prototype.search makes a regular expression of whatever it is given.
      return (double) JSRegExp.of(JS.nullish(regex) ? "" : JS.toStr(regex), "")
          .search((String) value);
    }
    return (double) ((JSRegExp) regex).search((String) value);
  }

  /** {@code string().email(message)}. */
  public Schema email(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.STRING.get("email");
    return matches(EMAIL, JSObject.of("name", "email", "message", message,
        "excludeEmptyString", Boolean.TRUE));
  }

  /** {@code string().url(message)}. */
  public Schema url(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.STRING.get("url");
    return matches(URL, JSObject.of("name", "url", "message", message,
        "excludeEmptyString", Boolean.TRUE));
  }

  /** {@code string().uuid(message)}. */
  public Schema uuid(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.STRING.get("uuid");
    return matches(UUID, JSObject.of("name", "uuid", "message", message,
        "excludeEmptyString", Boolean.FALSE));
  }

  /** {@code string().datetime(options)}. */
  public Schema datetime(Object... args) {
    Object options = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = "";
    Object allowOffset = JSUndefined.VALUE;
    Object precision = JSUndefined.VALUE;
    if (JS.truthy(options)) {
      if (JS.typeOf(options).equals("object")) {
        Object given = JS.get(options, "message");
        message = given == JSUndefined.VALUE ? "" : given;
        Object offset = JS.get(options, "allowOffset");
        allowOffset = offset == JSUndefined.VALUE ? Boolean.FALSE : offset;
        precision = JS.get(options, "precision");
      } else {
        message = options;
      }
    }
    Object offsetFlag = allowOffset;
    Object precisionValue = precision;
    Object chosenMessage = message;

    Schema next = matches(ISO_DATE_TIME, JSObject.of(
        "name", "datetime",
        "message", JS.truthy(chosenMessage) ? chosenMessage : Locale.STRING.get("datetime"),
        "excludeEmptyString", Boolean.TRUE));

    next = next.test(Test.TestConfig.of(
        "name", "datetime_offset",
        "message", JS.truthy(chosenMessage) ? chosenMessage
            : Locale.STRING.get("datetime_offset"),
        "params", JSObject.of("allowOffset", offsetFlag),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          if (!JS.truthy(value) || JS.truthy(offsetFlag)) return Boolean.TRUE;
          ParseIsoDate.Struct struct = ParseIsoDate.parseDateStruct(JS.toStr(value));
          if (struct == null) return Boolean.FALSE;
          return JS.truthy(struct.z);
        })).raw());

    return next.test(Test.TestConfig.of(
        "name", "datetime_precision",
        "message", JS.truthy(chosenMessage) ? chosenMessage
            : Locale.STRING.get("datetime_precision"),
        "params", JSObject.of("precision", precisionValue),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          if (!JS.truthy(value) || JS.nullish(precisionValue)) return Boolean.TRUE;
          ParseIsoDate.Struct struct = ParseIsoDate.parseDateStruct(JS.toStr(value));
          if (struct == null) return Boolean.FALSE;
          return JS.strictEq(struct.precision, precisionValue);
        })).raw());
  }

  /** {@code string().ensure()}. */
  public Schema ensure() {
    Schema withDefault = (Schema) defaultMethod("");
    return withDefault.transform(JSFunction.of("", (self, args) -> {
      Object value = JSFunction.arg(args, 0);
      return value == null ? "" : value;
    }));
  }

  /** {@code string().trim(message)}. */
  public Schema trim(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.STRING.get("trim");
    return transform(JSFunction.of("", (self, callArgs) -> {
      Object value = JSFunction.arg(callArgs, 0);
      return !JS.nullish(value) ? trimOf(value) : value;
    })).test(Test.TestConfig.of(
        "message", message,
        "name", "trim",
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          return JS.nullish(value) || JS.strictEq(value, trimOf(value));
        })).raw());
  }

  /** {@code value.trim()}. */
  private static Object trimOf(Object value) {
    if (!(value instanceof String)) throw JSError.typeError("val.trim is not a function");
    return trimJs((String) value);
  }

  /** {@code String.prototype.trim}, which trims the white space of ECMAScript. */
  private static String trimJs(String text) {
    int start = 0;
    int end = text.length();
    while (start < end && org.yup.js.JSNumber.isWhitespace(text.charAt(start))) start++;
    while (end > start && org.yup.js.JSNumber.isWhitespace(text.charAt(end - 1))) end--;
    return text.substring(start, end);
  }

  /** {@code string().lowercase(message)}. */
  public Schema lowercase(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.STRING.get("lowercase");
    return caseSchema(message, true);
  }

  /** {@code string().uppercase(message)}. */
  public Schema uppercase(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.STRING.get("uppercase");
    return caseSchema(message, false);
  }

  private Schema caseSchema(Object message, boolean lower) {
    return transform(JSFunction.of("", (self, callArgs) -> {
      Object value = JSFunction.arg(callArgs, 0);
      return !JS.nullish(value) ? changeCase(value, lower) : value;
    })).test(Test.TestConfig.of(
        "message", message,
        "name", "string_case",
        "exclusive", Boolean.TRUE,
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          return JS.nullish(value) || JS.strictEq(value, changeCase(value, lower));
        })).raw());
  }

  /** {@code value.toLowerCase()} and {@code value.toUpperCase()}. */
  private static Object changeCase(Object value, boolean lower) {
    if (!(value instanceof String)) {
      throw JSError.typeError("value." + (lower ? "toLowerCase" : "toUpperCase")
          + " is not a function");
    }
    String text = (String) value;
    return lower ? text.toLowerCase(java.util.Locale.ROOT)
        : text.toUpperCase(java.util.Locale.ROOT);
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(string, ...)} extends. */
  public static Proto stringProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new StringSchema(true);
  }
}
