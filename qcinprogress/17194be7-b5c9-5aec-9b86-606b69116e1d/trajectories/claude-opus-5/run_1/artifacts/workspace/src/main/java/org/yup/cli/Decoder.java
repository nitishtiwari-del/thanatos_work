/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.math.BigInteger;
import java.util.List;
import org.yup.ValidationError;
import org.yup.Yup;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSDate;
import org.yup.js.JSError;
import org.yup.js.JSObject;
import org.yup.js.JSRegExp;
import org.yup.js.JSSymbol;
import org.yup.js.JSUndefined;

/** Turns the JSON of a request into the values the library works with. */
final class Decoder {
  private Decoder() {}

  /** {@code decode(raw, ctx, args)}. */
  static Object decode(Object raw, Context ctx, List<Object> args) {
    if (raw instanceof JSArray) {
      JSArray source = (JSArray) raw;
      JSArray out = new JSArray(source.length());
      for (int i = 0; i < source.length(); i++) {
        Object item = source.get(i);
        if (Context.isObject(item) && JS.hasOwn(item, "$hole") && "$hole".equals(tagOf(item))) {
          continue;
        }
        out.set(i, decode(item, ctx, args));
      }
      return out;
    }
    if (!Context.isObject(raw)) return raw;

    String tag = tagOf(raw);
    if (tag == null) {
      JSObject out = new JSObject();
      for (String key : JS.keys(raw)) out.put(key, decode(JS.get(raw, key), ctx, args));
      return out;
    }
    Object value = JS.get(raw, tag);
    switch (tag) {
      case "$undefined":
        return JSUndefined.VALUE;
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
        return value instanceof String ? JSDate.parse((String) value)
            : JSDate.ofTime((Double) value);
      case "$regex": {
        if (!(value instanceof String)) throw new RequestError("$regex must be a string");
        Object rawFlags = JS.get(raw, "flags");
        Object flags = rawFlags == JSUndefined.VALUE ? "" : rawFlags;
        if (!(flags instanceof String)) throw new RequestError("flags must be a string");
        String text = (String) flags;
        if (text.indexOf('u') >= 0 || text.indexOf('v') >= 0) {
          throw new RequestError("the u and v flags are not supported");
        }
        return JSRegExp.of((String) value, text);
      }
      case "$ref": {
        Object map = JS.get(raw, "map");
        if (map == JSUndefined.VALUE) return Yup.ref(value);
        return Yup.ref(value, JSObject.of("map", decode(map, ctx, args)));
      }
      case "$schema":
        return Expressions.buildSchema(value, ctx, args);
      case "$def":
        if (!(value instanceof String)) throw new RequestError("$def must be a string");
        return Expressions.getDef(ctx, (String) value);
      case "$fn":
        return Catalog.makeFunction(raw, ctx, args);
      case "$object": {
        if (!Context.isObject(value)) throw new RequestError("$object must be an object");
        JSObject out = new JSObject();
        for (String key : JS.keys(value)) out.put(key, decode(JS.get(value, key), ctx, args));
        return out;
      }
      case "$hole":
        throw new RequestError("$hole is only allowed as an array element");
      case "$symbol":
        if (!(value instanceof String)) throw new RequestError("$symbol must be a string");
        return new JSSymbol(value);
      case "$bigint":
        if (!(value instanceof String) || !((String) value).matches("-?[0-9]+")) {
          throw new RequestError("$bigint must be a string of decimal digits");
        }
        return new BigInteger((String) value);
      case "$error": {
        if (!(value instanceof String)) throw new RequestError("$error must be a string");
        JSError error = JSError.error((String) value);
        Object name = JS.get(raw, "name");
        if (name != JSUndefined.VALUE) {
          if (!(name instanceof String)) throw new RequestError("name must be a string");
          error.setJsName((String) name);
        }
        return error;
      }
      case "$validationError":
        if (!Context.isObject(value)) {
          throw new RequestError("$validationError must be an object");
        }
        return new ValidationError(
            decode(JS.get(value, "errors"), ctx, args),
            decode(JS.get(value, "value"), ctx, args),
            decode(JS.get(value, "path"), ctx, args),
            decode(JS.get(value, "type"), ctx, args),
            decode(JS.get(value, "disableStack"), ctx, args));
      case "$arg": {
        if (!(value instanceof Double) || !org.yup.js.JSNumber.isInteger((Double) value)
            || (Double) value < 0) {
          throw new RequestError("$arg must be a non-negative integer");
        }
        if (args == null) {
          throw new RequestError("$arg is only allowed in the calls of a \"method\" function");
        }
        int index = (int) (double) (Double) value;
        return index < args.size() ? args.get(index) : JSUndefined.VALUE;
      }
      default:
        throw new RequestError("unknown tag: " + RequestError.quote(tag));
    }
  }

  /** The tag of a tagged value, null for a plain object. */
  static String tagOf(Object raw) {
    String tag = null;
    for (String key : JS.keys(raw)) {
      if (!key.startsWith("$")) continue;
      if (tag != null) {
        throw new RequestError(
            "a tagged value must have exactly one member whose name starts with \"$\"");
      }
      tag = key;
    }
    return tag;
  }
}
