// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's response encoding: JavaScript values as JSON with the same tags.
package com.jquense.yup.cli;

import com.jquense.yup.Ischema;
import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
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
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import java.util.ArrayList;
import java.util.List;

/**
 * The encoding of a JavaScript value into the response language: the tags for what JSON cannot carry, and the
 * validation errors with their inner errors and parameters.
 */
public final class Encode {
  private Encode() {}

  /** E: the response form of a JavaScript value. */
  public static Object encode(Object value) {
    if (value == Undefined.VALUE) {
      return JsObject.of("$undefined", Boolean.TRUE);
    }
    if (value == null || value instanceof Boolean || value instanceof String) {
      return value;
    }
    if (value instanceof Double number) {
      if (number.isNaN()) {
        return JsObject.of("$number", "NaN");
      }
      if (number == Double.POSITIVE_INFINITY) {
        return JsObject.of("$number", "Infinity");
      }
      if (number == Double.NEGATIVE_INFINITY) {
        return JsObject.of("$number", "-Infinity");
      }
      if (number == 0.0 && 1 / number < 0) {
        return JsObject.of("$number", "-0");
      }
      return value;
    }
    if (value instanceof JsBigInt digits) {
      return JsObject.of("$bigint", digits.digits());
    }
    if (value instanceof JsSymbol symbol) {
      return JsObject.of("$symbol", encode(symbol.description()));
    }
    if (value instanceof JsFunction fn) {
      return JsObject.of("$function", fn.name());
    }
    if (value instanceof JsDate date) {
      return JsObject.of("$date", date.isValid() ? date.toISOString() : "Invalid Date");
    }
    if (value instanceof JsRegExp regexp) {
      return JsObject.of("$regex", regexp.source(), "flags", regexp.flags());
    }
    if (JsValues.isSchema(value)) {
      return JsObject.of("$schema", ((Ischema) value).schemaType());
    }
    if (Reference.isRef(value)) {
      return JsObject.of("$ref", ((Reference) value).key());
    }
    if (value instanceof ValidationError error) {
      return JsObject.of("$validationError", validationError(error));
    }
    if (value instanceof JsError error) {
      return JsObject.of("$error", encode(error.message()), "name", encode(error.name()));
    }
    if (value instanceof JsArray array) {
      JsArray out = new JsArray(array.length());
      for (int i = 0; i < array.length(); i++) {
        out.set(i, array.hasIndex(i) ? encode(array.get(i)) : JsObject.of("$hole", Boolean.TRUE));
      }
      return out;
    }
    JsObject out = new JsObject();
    boolean tagged = false;
    for (String key : ((HasOwnKeys) value).keys()) {
      if (key.startsWith("$")) {
        tagged = true;
      }
      out.set(key, encode(((HasOwnKeys) value).own(key)));
    }
    return tagged ? JsObject.of("$object", out) : out;
  }

  /**
   * EV: the response form of a validation error: its members in the order the command names them, with the
   * parameters' spec member left out and the inner errors as validation errors.
   */
  public static Object validationError(Object error) {
    if (error == null || !Js.typeOf(error).equals("object")) {
      return encode(error);
    }
    Object params = Js.getMember(error, "params");
    if (Context.isPlainObject(params)) {
      params = JsValues.spreadObject(params);
      ((JsObject) params).delete("spec");
    }

    JsObject out = new JsObject();
    out.set("name", encode(Js.getMember(error, "name")));
    out.set("message", encode(Js.getMember(error, "message")));
    out.set("path", encode(Js.getMember(error, "path")));
    out.set("type", encode(Js.getMember(error, "type")));
    out.set("value", encode(Js.getMember(error, "value")));
    out.set("errors", encode(Js.getMember(error, "errors")));
    out.set("params", encode(params));
    Object inner = Js.getMember(error, "inner");
    if (inner instanceof JsArray innerErrors) {
      List<Object> encoded = new ArrayList<>();
      for (int i = 0; i < innerErrors.length(); i++) {
        encoded.add(validationError(innerErrors.get(i)));
      }
      out.set("inner", JsArray.of(encoded.toArray()));
    } else {
      out.set("inner", encode(inner));
    }
    out.set("native", error instanceof ValidationError validationError ? !validationError.isStackless()
        : error instanceof JsError);
    return out;
  }
}
