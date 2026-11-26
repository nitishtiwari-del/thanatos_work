/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.math.BigInteger;
import org.yup.ISchema;
import org.yup.Reference;
import org.yup.ValidationError;
import org.yup.Yup;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSDate;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSRegExp;
import org.yup.js.JSSymbol;
import org.yup.js.JSUndefined;

/** Encodes the values of a response, with tags for what JSON cannot carry. */
final class Encoder {
  private Encoder() {}

  /** {@code E(value)}. */
  static Object encode(Object value) {
    if (value == JSUndefined.VALUE) return JSObject.of("$undefined", Boolean.TRUE);
    if (value == null || value instanceof Boolean || value instanceof String) return value;
    if (value instanceof Double) {
      double number = (Double) value;
      if (Double.isNaN(number)) return JSObject.of("$number", "NaN");
      if (number == Double.POSITIVE_INFINITY) return JSObject.of("$number", "Infinity");
      if (number == Double.NEGATIVE_INFINITY) return JSObject.of("$number", "-Infinity");
      if (number == 0 && Double.doubleToRawLongBits(number) != 0) {
        return JSObject.of("$number", "-0");
      }
      return value;
    }
    if (value instanceof BigInteger) return JSObject.of("$bigint", value.toString());
    if (value instanceof JSSymbol) {
      return JSObject.of("$symbol", encode(((JSSymbol) value).description()));
    }
    if (value instanceof JSFunction) {
      return JSObject.of("$function", ((JSFunction) value).name());
    }
    if (value instanceof JSDate) {
      JSDate date = (JSDate) value;
      return JSObject.of("$date", date.isValid() ? date.toISOString() : "Invalid Date");
    }
    if (value instanceof JSRegExp) {
      JSRegExp regex = (JSRegExp) value;
      return JSObject.of("$regex", regex.source(), "flags", regex.flags());
    }
    if (Yup.isSchema(value)) {
      return JSObject.of("$schema", ((ISchema) value).typeValue());
    }
    if (Reference.isRef(value)) {
      return JSObject.of("$ref", ((Reference) value).key());
    }
    if (value instanceof ValidationError) {
      return JSObject.of("$validationError", encodeError(value));
    }
    if (value instanceof JSError) {
      JSError error = (JSError) value;
      return JSObject.of("$error", encode(error.jsMessage()), "name", encode(error.jsName()));
    }
    if (value instanceof JSArray) {
      JSArray array = (JSArray) value;
      JSArray out = new JSArray();
      for (int i = 0; i < array.length(); i++) {
        out.push(array.hasIndex(i) ? encode(array.get(i)) : JSObject.of("$hole", Boolean.TRUE));
      }
      return out;
    }
    JSObject out = new JSObject();
    boolean tagged = false;
    for (String key : JS.keys(value)) {
      if (key.startsWith("$")) tagged = true;
      out.put(key, encode(JS.get(value, key)));
    }
    return tagged ? JSObject.of("$object", out) : out;
  }

  /** {@code EV(error)}. */
  static Object encodeError(Object error) {
    if (error == null || !JS.typeOf(error).equals("object")) return encode(error);
    Object params = JS.get(error, "params");
    if (JS.isPlainObject(params)) {
      JSObject copy = new JSObject();
      for (String key : JS.keys(params)) copy.put(key, JS.get(params, key));
      copy.delete("spec");
      params = copy;
    }
    JSObject out = new JSObject();
    out.put("name", encode(JS.get(error, "name")));
    out.put("message", encode(JS.get(error, "message")));
    out.put("path", encode(JS.get(error, "path")));
    out.put("type", encode(JS.get(error, "type")));
    out.put("value", encode(JS.get(error, "value")));
    out.put("errors", encode(JS.get(error, "errors")));
    out.put("params", encode(params));
    Object inner = JS.get(error, "inner");
    if (inner instanceof JSArray) {
      JSArray encoded = new JSArray();
      for (Object item : ((JSArray) inner).toList()) encoded.push(encodeError(item));
      out.put("inner", encoded);
    } else {
      out.put("inner", encode(inner));
    }
    out.put("native", error instanceof JSError && ((JSError) error).isNativeError());
    return out;
  }
}
