// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

import com.jquense.yup.Lazy;
import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.Yup;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsBigInt;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsDateParse;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.js.JsSymbol;
import com.jquense.yup.js.regexp.JsRegExp;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/** The decoding of a request's values: JSON with tags, into the values the library works with. */
final class Decoder {
  private final Context ctx;

  Decoder(Context ctx) {
    this.ctx = ctx;
  }

  /** The methods the schema expressions may call. */
  static final Set<String> METHODS = new HashSet<>();

  static {
    for (String name :
        new String[] {
          "label", "meta", "default", "strict", "optional", "defined", "nullable", "nonNullable",
          "required", "notRequired", "transform", "test", "when", "typeError", "oneOf", "equals",
          "is", "notOneOf", "not", "nope", "strip", "concat", "length", "min", "max", "matches",
          "email", "url", "uuid", "datetime", "ensure", "trim", "lowercase", "uppercase",
          "lessThan", "moreThan", "positive", "negative", "integer", "truncate", "round",
          "isTrue", "isFalse", "shape", "pick", "omit", "partial", "deepPartial", "from", "json",
          "exact", "stripUnknown", "noUnknown", "unknown", "transformKeys", "camelCase",
          "snakeCase", "constantCase", "of", "compact"
        }) {
      METHODS.add(name);
    }
  }

  /** The option members the library sees; everything else the request carries is left out. */
  static final String[] OPTION_KEYS = {
    "strict", "abortEarly", "stripUnknown", "recursive", "disableStackTrace", "context", "assert",
    "path", "parent", "value"
  };

  /** decode(raw, args?): the value the library sees. */
  Object decode(Object raw, Object[] args) {
    if (raw instanceof JsArray array) {
      JsArray out = JsArray.withLength(array.size());
      for (int i = 0; i < array.size(); i++) {
        Object item = array.get(i);
        if (item instanceof JsObject object
            && object.has("$hole")
            && tagOf(object).equals("$hole")) {
          continue;
        }
        out.set(i, decode(item, args));
      }
      return out;
    }
    if (!(raw instanceof JsObject object)) {
      return raw;
    }
    String tag = tagOf(object);
    if (tag == null) {
      JsObject out = new JsObject();
      for (String key : object.keys()) {
        out.set(key, decode(object.get(key), args));
      }
      return out;
    }
    Object value = object.get(tag);
    switch (tag) {
      case "$undefined":
        return null;
      case "$number":
        if ("NaN".equals(value)) return Double.NaN;
        if ("Infinity".equals(value)) return Double.POSITIVE_INFINITY;
        if ("-Infinity".equals(value)) return Double.NEGATIVE_INFINITY;
        if ("-0".equals(value)) return -0.0;
        throw new RequestError("$number must be \"NaN\", \"Infinity\", \"-Infinity\" or \"-0\"");
      case "$date":
        if (!(value instanceof Double) && !(value instanceof String)) {
          throw new RequestError("$date must be a number or a string");
        }
        return new JsDate(JsDateParse.construct(value));
      case "$regex":
        {
          if (!(value instanceof String pattern)) throw new RequestError("$regex must be a string");
          Object flags = object.has("flags") ? object.get("flags") : null;
          if (flags != null && !(flags instanceof String)) {
            throw new RequestError("flags must be a string");
          }
          String flagString = flags == null ? "" : (String) flags;
          if (flagString.contains("u") || flagString.contains("v")) {
            throw new RequestError("the u and v flags are not supported");
          }
          return new JsRegExp(pattern, flagString);
        }
      case "$ref":
        if (!object.has("map")) {
          return Yup.ref(value, null);
        }
        Object map = decode(object.get("map"), args);
        return Yup.ref(value, map == null ? null : JsObject.of("map", map));
      case "$schema":
        return buildSchema(value, args);
      case "$def":
        if (!(value instanceof String name)) throw new RequestError("$def must be a string");
        return getDef(name);
      case "$fn":
        return Catalog.make(this, object, args);
      case "$object":
        {
          if (!isObject(value)) throw new RequestError("$object must be an object");
          JsObject inner = (JsObject) value;
          JsObject out = new JsObject();
          for (String key : inner.keys()) {
            out.set(key, decode(inner.get(key), args));
          }
          return out;
        }
      case "$hole":
        throw new RequestError("$hole is only allowed as an array element");
      case "$symbol":
        if (!(value instanceof String description)) {
          throw new RequestError("$symbol must be a string");
        }
        return new JsSymbol(description);
      case "$bigint":
        if (!(value instanceof String digits) || !digits.matches("^-?[0-9]+$")) {
          throw new RequestError("$bigint must be a string of decimal digits");
        }
        return new JsBigInt(new java.math.BigInteger(digits));
      case "$error":
        {
          if (!(value instanceof String message)) throw new RequestError("$error must be a string");
          String name = "Error";
          if (object.has("name")) {
            Object member = object.get("name");
            if (!(member instanceof String)) throw new RequestError("name must be a string");
            name = (String) member;
          }
          return JsError.error(name, message);
        }
      case "$validationError":
        if (!isObject(value)) throw new RequestError("$validationError must be an object");
        JsObject inner = (JsObject) value;
        return com.jquense.yup.ValidationError.create(
            decode(inner.get("errors"), args),
            decode(inner.get("value"), args),
            decode(inner.get("path"), args),
            decode(inner.get("type"), args),
            decode(inner.get("disableStack"), args));
      case "$arg":
        if (!(value instanceof Double number) || number != Math.floor(number) || number < 0) {
          throw new RequestError("$arg must be a non-negative integer");
        }
        if (args == null) {
          throw new RequestError("$arg is only allowed in the calls of a \"method\" function");
        }
        int index = (int) (double) number;
        return index < args.length ? args[index] : null;
      default:
        throw new RequestError("unknown tag: " + Encoder.quote(tag));
    }
  }

  /** The tag of a tagged value, null for a plain object. */
  static String tagOf(JsObject raw) {
    String tag = null;
    for (String key : raw.keys()) {
      if (!key.startsWith("$")) continue;
      if (tag != null) {
        throw new RequestError(
            "a tagged value must have exactly one member whose name starts with \"$\"");
      }
      tag = key;
    }
    return tag;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Schema expressions

  /** buildSchema(expr, args?): the schema the expression builds. */
  Object buildSchema(Object expr, Object[] args) {
    if (!(expr instanceof JsArray array) || array.isEmpty()) {
      throw new RequestError("a schema must be a non-empty array");
    }
    Object head = array.get(0);
    String name;
    Object[] rawArgs;
    if (head instanceof String string) {
      name = string;
      rawArgs = new Object[0];
    } else if (head instanceof JsArray headArray
        && headArray.size() > 0
        && headArray.get(0) instanceof String) {
      name = (String) headArray.get(0);
      Object[] rest = new Object[headArray.size() - 1];
      for (int i = 1; i < headArray.size(); i++) rest[i - 1] = headArray.get(i);
      rawArgs = rest;
    } else {
      throw new RequestError(
          "a schema must start with a type name or with an array of a type name and its arguments");
    }

    Object[] decoded = new Object[rawArgs.length];
    for (int i = 0; i < rawArgs.length; i++) decoded[i] = decode(rawArgs[i], args);

    Object schema = factory(name, decoded);
    List<Object> calls = new ArrayList<>();
    for (int i = 1; i < array.size(); i++) calls.add(array.get(i));
    return applyCalls(schema, calls, args);
  }

  /** The factory the name names, with its arguments. */
  private static Object factory(String name, Object[] args) {
    switch (name) {
      case "mixed":
        return Yup.mixed();
      case "string":
        return Yup.string();
      case "number":
        return Yup.number();
      case "boolean":
      case "bool":
        return Yup.booleanSchema();
      case "date":
        return Yup.date();
      case "object":
        return Yup.object(args.length > 0 ? (JsObject) args[0] : null);
      case "array":
        return Yup.array(args.length > 0 ? args[0] : null);
      case "tuple":
        return Yup.tuple(args.length > 0 ? args[0] : null);
      case "lazy":
        return Yup.lazy(args.length > 0 ? (JsFunction) args[0] : null);
      default:
        throw new RequestError("unknown schema type: " + Encoder.quote(name));
    }
  }

  /** applyCalls(schema, calls, args?): the schema with every call applied. */
  Object applyCalls(Object schema, List<Object> calls, Object[] args) {
    for (Object call : calls) {
      if (!(call instanceof JsArray callArray)
          || callArray.size() == 0
          || !(callArray.get(0) instanceof String)) {
        throw new RequestError("a method call must be an array that starts with a method name");
      }
      String name = (String) callArray.get(0);
      if (!(METHODS.contains(name) || ctx.added.contains(name)) || !hasMethod(schema, name)) {
        throw new RequestError(typeOf(schema) + " schema has no method " + Encoder.quote(name));
      }
      Object[] rest = new Object[callArray.size() - 1];
      for (int i = 1; i < callArray.size(); i++) rest[i - 1] = decode(callArray.get(i), args);
      Object result = callMethod(schema, name, rest);
      if (!Yup.isSchema(result)) {
        throw new RequestError("method " + Encoder.quote(name) + " did not return a schema");
      }
      schema = result;
    }
    return schema;
  }

  /** schema.type, as the error messages read it. */
  static String typeOf(Object schema) {
    if (schema instanceof Schema) return ((Schema) schema).type;
    if (schema instanceof Lazy) return "lazy";
    return "undefined";
  }

  /** `name in schema`, the methods the schema's prototype chain carries. */
  static boolean hasMethod(Object schema, String name) {
    if (schema instanceof Schema) return ((Schema) schema).hasMethod(name);
    if (schema instanceof Lazy) return name.equals("optional") || name.equals("meta");
    return false;
  }

  /** schema[name](...args), the builder methods first, then the installed ones. */
  private static Object callMethod(Object schema, String name, Object[] args) {
    if (schema instanceof Schema) return ((Schema) schema).callMethod(name, args);
    Lazy lazy = (Lazy) schema;
    if (name.equals("optional")) return lazy.optional();
    if (name.equals("meta")) return args.length == 0 ? lazy.meta() : lazy.meta(args[0]);
    throw JsError.typeError("schema[name] is not a function");
  }

  /** getDef(name): the schema a definition names, built once. */
  Object getDef(String name) {
    Object existing = ctx.defs.get(name);
    if (existing != null) return existing;
    if (!(ctx.defSpecs instanceof JsObject specs) || !specs.has(name)) {
      throw new RequestError("unknown definition: " + Encoder.quote(name));
    }
    if (ctx.building.contains(name)) {
      throw new RequestError("definition " + Encoder.quote(name) + " refers to itself");
    }
    ctx.building.add(name);
    Object schema = buildSchema(specs.get(name), null);
    ctx.building.remove(name);
    ctx.defs.put(name, schema);
    return schema;
  }

  /** requireMethod(schema, name): the operation the schema does not have. */
  static void requireMethod(Object schema, String name) {
    if (!hasMethod(schema, name)) {
      throw new RequestError(typeOf(schema) + " schema has no method " + Encoder.quote(name));
    }
  }

  /** buildOptions(raw): the options the library sees, undefined when the request has none. */
  JsObject buildOptions(Object raw) {
    if (raw == null) return null;
    if (!isObject(raw)) throw new RequestError("options must be an object");
    JsObject object = (JsObject) raw;
    JsObject options = new JsObject();
    for (String key : OPTION_KEYS) {
      if (object.has(key)) {
        options.set(key, decode(object.get(key), null));
      }
    }
    return options;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // The small helpers the command's own code shares with the catalog

  /** Whether the value is an object, not an array and not null. */
  static boolean isObject(Object value) {
    return value instanceof JsObject;
  }

  /** Whether the value is a plain object, as Object.prototype.toString sees it. */
  static boolean isPlainObject(Object value) {
    return Js.isPlainObject(value);
  }

  /** The own member `key` of an object or array, undefined for anything else. */
  static Object ownMember(Object value, String key) {
    if (value instanceof JsObject object) return object.has(key) ? object.get(key) : null;
    if (value instanceof JsArray array) {
      int index = JsObject.arrayIndex(key);
      if (index >= 0) return array.has(index) ? array.get(index) : null;
      Object extra = array.extra(key);
      return extra;
    }
    return null;
  }

  /** A string parameter of a function spec. */
  static String stringParam(JsObject spec, String key) {
    if (!(spec.get(key) instanceof String value)) throw new RequestError(key + " must be a string");
    return value;
  }

  /** An integer parameter of a function spec, from 0 to 1000. */
  static int intParam(JsObject spec, String key) {
    Object value = spec.get(key);
    if (!(value instanceof Double number)
        || number != Math.floor(number)
        || number < 0
        || number > 1000) {
      throw new RequestError(key + " must be an integer from 0 to 1000");
    }
    return (int) (double) number;
  }

  /** An array-of-strings parameter of a function spec. */
  static List<String> stringsParam(JsObject spec, String key) {
    Object value = spec.get(key);
    if (!(value instanceof JsArray)) {
      throw new RequestError(key + " must be an array of strings");
    }
    List<String> strings = new ArrayList<>();
    for (Object item : ((JsArray) value).elements()) {
      if (!(item instanceof String)) {
        throw new RequestError(key + " must be an array of strings");
      }
      strings.add((String) item);
    }
    return strings;
  }

  /** An array-of-method-calls parameter of a function spec. */
  static List<Object> callsParam(JsObject spec, String key) {
    Object value = spec.get(key);
    if (!(value instanceof JsArray)) {
      throw new RequestError(key + " must be an array of method calls");
    }
    return ((JsArray) value).elements();
  }

  /** The functions parameter of a function spec. */
  List<Object> fnsParam(JsObject spec, Object[] args) {
    Object value = spec.get("fns");
    if (!(value instanceof JsArray array)) throw new RequestError("fns must be an array of functions");
    List<Object> fns = new ArrayList<>();
    for (Object raw : array.elements()) {
      Object fn = decode(raw, args);
      if (!(fn instanceof JsFunction)) throw new RequestError("fns must be an array of functions");
      fns.add(fn);
    }
    return fns;
  }

  /** A function parameter of a function spec. */
  Object fnParam(JsObject spec, String key, Object[] args) {
    Object value = decode(spec.get(key), args);
    if (!(value instanceof JsFunction)) {
      throw new RequestError(key + " must be a function");
    }
    return value;
  }

  /** The cases parameter of a function spec: [value, result] pairs. */
  static List<Object[]> casesParam(JsObject spec) {
    Object value = spec.get("cases");
    if (!(value instanceof JsArray array)) {
      throw new RequestError("cases must be an array of [value, result] pairs");
    }
    List<Object[]> cases = new ArrayList<>();
    for (Object item : array.elements()) {
      if (!(item instanceof JsArray pair) || pair.size() != 2) {
        throw new RequestError("cases must be an array of [value, result] pairs");
      }
      cases.add(new Object[] {pair.get(0), pair.get(1)});
    }
    return cases;
  }

  /** A comparison operator parameter of a function spec. */
  static int compareParam(JsObject spec) {
    Object op = spec.get("op");
    if (!(op instanceof String name)) {
      throw new RequestError("op must be one of < <= > >= == != === !==");
    }
    switch (name) {
      case "<":
        return 0;
      case "<=":
        return 1;
      case ">":
        return 2;
      case ">=":
        return 3;
      case "==":
        return 4;
      case "!=":
        return 5;
      case "===":
        return 6;
      case "!==":
        return 7;
      default:
        throw new RequestError("op must be one of < <= > >= == != === !==");
    }
  }

  /** String(value), the runtime's own conversion. */
  static String string(Object value) {
    return JsString.toStringJs(value);
  }

  /** The context the functions of a request share. */
  Context context() {
    return ctx;
  }

  /** typeof value, the runtime's own type names. */
  static String typeOfValue(Object value) {
    if (value == null) return "undefined";
    if (value == JsNull.NULL) return "object";
    if (value instanceof String) return "string";
    if (value instanceof Double) return "number";
    if (value instanceof Boolean) return "boolean";
    if (value instanceof JsFunction) return "function";
    if (value instanceof JsSymbol) return "symbol";
    if (value instanceof JsBigInt) return "bigint";
    return "object";
  }
}
