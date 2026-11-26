// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's request value decoding: JSON with the tags for what JSON cannot carry.
package com.jquense.yup.cli;

import static com.jquense.yup.cli.Context.quote;

import com.jquense.yup.Reference;
import com.jquense.yup.Types;
import com.jquense.yup.ValidationError;
import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsBigInt;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.JsSymbol;
import com.jquense.yup.js.Num;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.List;

/**
 * The decoding of a request value: a plain object with its member values decoded, or a tagged value, a schema
 * expression, a catalog function, a definition or one of the other tags the request language carries.
 */
public final class Decode {
  private Decode() {}

  /** The tag of a tagged value, or null for a plain object: the first member whose name starts with "$". */
  static String tagOf(Object raw) {
    if (!(raw instanceof HasOwnKeys has)) {
      return null;
    }
    String tag = null;
    for (String key : has.keys()) {
      if (!key.startsWith("$")) {
        continue;
      }
      if (tag != null) {
        throw new RequestError("a tagged value must have exactly one member whose name starts with \"$\"");
      }
      tag = key;
    }
    return tag;
  }

  /** The raw member of a value, as the tags' parameters are read. */
  static Object member(Object raw, String name) {
    return raw instanceof HasOwnKeys has ? has.own(name) : Undefined.VALUE;
  }

  /** Whether a value has its own member. */
  static boolean has(Object raw, String name) {
    return raw instanceof HasOwnKeys has && has.keys().contains(name);
  }

  /** decode: the JavaScript value the request's tag stands for. */
  public static Object decode(Object raw, Context ctx, List<Object> args) {
    if (raw instanceof JsArray array) {
      JsArray out = new JsArray(array.length());
      for (int i = 0; i < array.length(); i++) {
        if (!array.hasIndex(i)) {
          continue;
        }
        Object item = array.get(i);
        // An empty slot inside an array stays empty.
        if (item instanceof HasOwnKeys has && has.keys().contains("$hole") && "$hole".equals(tagOf(item))) {
          continue;
        }
        out.set(i, decode(item, ctx, args));
      }
      return out;
    }
    if (!(raw instanceof HasOwnKeys)) {
      return raw;
    }
    String tag = tagOf(raw);
    if (tag == null) {
      JsObject out = new JsObject();
      for (String key : ((HasOwnKeys) raw).keys()) {
        // `out[key] = value` assigns: __proto__ sets the prototype instead of an own member, and a value that is
        // not an object leaves it alone.
        if ("__proto__".equals(key)) {
          continue;
        }
        out.set(key, decode(member(raw, key), ctx, args));
      }
      return out;
    }
    Object value = member(raw, tag);
    switch (tag) {
      case "$undefined":
        return Undefined.VALUE;
      case "$number":
        if ("NaN".equals(value)) {
          return Double.NaN;
        }
        if ("Infinity".equals(value)) {
          return Double.POSITIVE_INFINITY;
        }
        if ("-Infinity".equals(value)) {
          return Double.NEGATIVE_INFINITY;
        }
        if ("-0".equals(value)) {
          return -0.0;
        }
        throw new RequestError("$number must be \"NaN\", \"Infinity\", \"-Infinity\" or \"-0\"");
      case "$date":
        if (!(value instanceof Double) && !(value instanceof String)) {
          throw new RequestError("$date must be a number or a string");
        }
        return value instanceof Double number ? JsDate.of(number)
            : JsDate.of(JsDate.parse((String) value));
      case "$regex": {
        if (!(value instanceof String source)) {
          throw new RequestError("$regex must be a string");
        }
        Object flagsValue = member(raw, "flags");
        Object flags = flagsValue == Undefined.VALUE ? "" : flagsValue;
        if (!(flags instanceof String flagString)) {
          throw new RequestError("flags must be a string");
        }
        if (flagString.contains("u") || flagString.contains("v")) {
          throw new RequestError("the u and v flags are not supported");
        }
        return JsRegExp.create(source, flagString);
      }
      case "$ref":
        return member(raw, "map") == Undefined.VALUE
            ? new Reference(value, null)
            : new Reference(value, JsObject.of("map", decode(member(raw, "map"), ctx, args)));
      case "$schema":
        return SchemaBuilder.buildSchema(value, ctx, args);
      case "$def":
        if (!(value instanceof String name)) {
          throw new RequestError("$def must be a string");
        }
        return SchemaBuilder.getDef(ctx, name);
      case "$fn":
        return Catalog.makeFunction(raw, ctx, args);
      case "$object": {
        if (!Context.isObject(value)) {
          throw new RequestError("$object must be an object");
        }
        JsObject out = new JsObject();
        for (String key : ((HasOwnKeys) value).keys()) {
          // `out[key] = value` assigns: __proto__ sets the prototype, not an own member.
          if ("__proto__".equals(key)) {
            continue;
          }
          out.set(key, decode(member(value, key), ctx, args));
        }
        return out;
      }
      case "$hole":
        throw new RequestError("$hole is only allowed as an array element");
      case "$symbol":
        if (!(value instanceof String description)) {
          throw new RequestError("$symbol must be a string");
        }
        return JsSymbol.of(description);
      case "$bigint":
        if (!(value instanceof String digits) || !JsRegExp.create("^-?[0-9]+$", "").test(digits)) {
          throw new RequestError("$bigint must be a string of decimal digits");
        }
        return JsBigInt.of(digits);
      case "$error": {
        if (!(value instanceof String message)) {
          throw new RequestError("$error must be a string");
        }
        Object name = member(raw, "name");
        if (name == Undefined.VALUE) {
          return new JsError("Error", message);
        }
        if (!(name instanceof String nameString)) {
          throw new RequestError("name must be a string");
        }
        return new JsError(nameString, message);
      }
      case "$validationError":
        if (!Context.isObject(value)) {
          throw new RequestError("$validationError must be an object");
        }
        return ValidationError.of(
            decode(member(value, "errors"), ctx, args),
            decode(member(value, "value"), ctx, args),
            decode(member(value, "path"), ctx, args),
            decode(member(value, "type"), ctx, args),
            decode(member(value, "disableStack"), ctx, args));
      case "$arg":
        if (!(value instanceof Double index) || index < 0 || index != Math.floor(index)) {
          throw new RequestError("$arg must be a non-negative integer");
        }
        if (args == null) {
          throw new RequestError("$arg is only allowed in the calls of a \"method\" function");
        }
        int idx = (int) (double) index;
        return idx < args.size() ? args.get(idx) : Undefined.VALUE;
      default:
        throw new RequestError("unknown tag: " + quote(tag));
    }
  }

  /** decode without the argument list of a "method" function. */
  public static Object decode(Object raw, Context ctx) {
    return decode(raw, ctx, null);
  }

  /** stringParam: a parameter that must be a string. */
  static String stringParam(Object spec, String key) {
    Object value = member(spec, key);
    if (!(value instanceof String string)) {
      throw new RequestError(key + " must be a string");
    }
    return string;
  }

  /** intParam: a parameter that must be an integer from 0 to 1000. */
  static int intParam(Object spec, String key) {
    Object value = member(spec, key);
    if (!(value instanceof Double number) || number != Math.floor(number) || number < 0 || number > 1000
        || number.isNaN()) {
      throw new RequestError(key + " must be an integer from 0 to 1000");
    }
    return (int) (double) number;
  }

  /** stringsParam: a parameter that must be an array of strings. */
  static List<String> stringsParam(Object spec, String key) {
    Object value = member(spec, key);
    if (!(value instanceof JsArray array)) {
      throw new RequestError(key + " must be an array of strings");
    }
    for (int i = 0; i < array.length(); i++) {
      if (!(array.get(i) instanceof String)) {
        throw new RequestError(key + " must be an array of strings");
      }
    }
    java.util.List<String> out = new java.util.ArrayList<>();
    for (int i = 0; i < array.length(); i++) {
      out.add((String) array.get(i));
    }
    return out;
  }

  /** callsParam: a parameter that must be an array of method calls. */
  static JsArray callsParam(Object spec, String key) {
    Object value = member(spec, key);
    if (!(value instanceof JsArray array)) {
      throw new RequestError(key + " must be an array of method calls");
    }
    return array;
  }

  /** fnParam: a parameter that must decode to a function. */
  static Object fnParam(Object spec, String key, Context ctx, List<Object> args) {
    Object value = decode(member(spec, key), ctx, args);
    if (!(value instanceof JsFunction)) {
      throw new RequestError(key + " must be a function");
    }
    return value;
  }

  /** fnsParam: the functions of the "fns" parameter. */
  static List<Object> fnsParam(Object spec, Context ctx, List<Object> args) {
    Object value = member(spec, "fns");
    if (!(value instanceof JsArray array)) {
      throw new RequestError("fns must be an array of functions");
    }
    java.util.List<Object> fns = new java.util.ArrayList<>();
    for (int i = 0; i < array.length(); i++) {
      fns.add(decode(array.get(i), ctx, args));
    }
    for (Object fn : fns) {
      if (!(fn instanceof JsFunction)) {
        throw new RequestError("fns must be an array of functions");
      }
    }
    return fns;
  }

  /** casesParam: the [value, result] pairs of a "cases" parameter. */
  static JsArray casesParam(Object spec) {
    Object value = member(spec, "cases");
    if (!(value instanceof JsArray array)) {
      throw new RequestError("cases must be an array of [value, result] pairs");
    }
    for (int i = 0; i < array.length(); i++) {
      Object item = array.get(i);
      if (!(item instanceof JsArray pair) || pair.length() != 2) {
        throw new RequestError("cases must be an array of [value, result] pairs");
      }
    }
    return array;
  }

  /** The comparison operator of a "compare" or "compareRef" parameter. */
  interface Comparison {
    boolean apply(Object a, Object b);
  }

  /** compareParam: the comparison operator a "compare" parameter names. */
  static Comparison compareParam(Object spec) {
    Object op = member(spec, "op");
    if (!(op instanceof String opString)) {
      throw new RequestError("op must be one of < <= > >= == != === !==");
    }
    return switch (opString) {
      case "<" -> (a, b) -> Js.isLessThan(a, b);
      case "<=" -> (a, b) -> Js.isLessThanOrEqual(a, b);
      case ">" -> (a, b) -> Js.isGreaterThan(a, b);
      case ">=" -> (a, b) -> Js.isGreaterThanOrEqual(a, b);
      case "==" -> Js::looseEquals;
      case "!=" -> (a, b) -> !Js.looseEquals(a, b);
      case "===" -> Js::strictEquals;
      case "!==" -> (a, b) -> !Js.strictEquals(a, b);
      default -> throw new RequestError("op must be one of < <= > >= == != === !==");
    };
  }

  /** requireTestContext: the check of the receiver a test-context function needs. */
  static void requireTestContext(Object self, String name) {
    if (self == null || !Js.typeOf(self).equals("object")
        || !(Js.getMember(self, "createError") instanceof JsFunction)) {
      throw new RequestError(name + " needs a test context");
    }
  }

  /** ownMember: the own member of an object or array, undefined for anything else. */
  static Object ownMember(Object value, String key) {
    return value != null && value != Undefined.VALUE && Js.typeOf(value).equals("object")
        && has(value, key) ? member(value, key) : Undefined.VALUE;
  }

  /** The number a decoded value names, as the "arg" index of a function is read. */
  static double toNumber(Object value) {
    return Num.toNumber(Strings.jsToString(value));
  }
}
