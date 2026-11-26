// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

import com.jquense.yup.Lazy;
import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.ValidationError;
import com.jquense.yup.ValidationLike;
import com.jquense.yup.Yup;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsBigInt;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsJson;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsNumber;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.js.JsSymbol;
import java.util.ArrayList;
import java.util.List;
import com.jquense.yup.js.regexp.JsRegExp;

/** The encoding of the library's values as the responses carry them: JSON with tags. */
final class Encoder {
  private Encoder() {}

  /** E(value): the JSON value the response carries for it. */
  static Object encode(Object value) {
    if (value == null) return JsObject.of("$undefined", Boolean.TRUE);
    if (value == JsNull.NULL) return JsNull.NULL;
    if (value instanceof Boolean) return value;
    if (value instanceof String) return value;
    if (value instanceof Double) {
      double number = (Double) value;
      if (number != number) return JsObject.of("$number", "NaN");
      if (number == Double.POSITIVE_INFINITY) return JsObject.of("$number", "Infinity");
      if (number == Double.NEGATIVE_INFINITY) return JsObject.of("$number", "-Infinity");
      if (number == 0.0 && Double.doubleToRawLongBits(number) != 0L) {
        return JsObject.of("$number", "-0");
      }
      return value;
    }
    if (value instanceof JsBigInt) {
      return JsObject.of("$bigint", ((JsBigInt) value).value().toString());
    }
    if (value instanceof JsSymbol symbol) {
      return JsObject.of("$symbol", encode(symbol.description()));
    }
    if (value instanceof JsFunction) return JsObject.of("$function", ((JsFunction) value).name());
    if (value instanceof JsDate date) {
      return JsObject.of(
          "$date", date.time() == date.time() ? date.toISOString() : "Invalid Date");
    }
    if (value instanceof JsRegExp regex) {
      JsObject out = JsObject.of("$regex", regex.source());
      out.set("flags", regex.flags());
      return out;
    }
    if (Yup.isSchema(value)) {
      return JsObject.of("$schema", schemaTypeOf(value));
    }
    if (Reference.isRef(value)) {
      return JsObject.of("$ref", ((Reference) value).key);
    }
    if (value instanceof ValidationError) return JsObject.of("$validationError", validationError(value));
    if (value instanceof JsError error) {
      JsObject out = JsObject.of("$error", encode(error.getMessage()));
      out.set("name", encode(error.errorName()));
      return out;
    }
    if (value instanceof JsArray array) {
      JsArray out = new JsArray();
      for (int i = 0; i < array.size(); i++) {
        out.push(array.has(i) ? encode(array.get(i)) : JsObject.of("$hole", Boolean.TRUE));
      }
      return out;
    }
    if (value instanceof JsObject object) {
      JsObject out = new JsObject();
      boolean tagged = false;
      for (String key : object.keys()) {
        if (key.startsWith("$")) tagged = true;
        out.set(key, encode(object.get(key)));
      }
      return tagged ? JsObject.of("$object", out) : out;
    }
    return value;
  }

  /** EV(error): the validation error as the response carries it. */
  static Object validationError(Object error) {
    if (error == JsNull.NULL || !Js.isObjectLike(error)) return encode(error);
    if (error instanceof JsFunction) return encode(error);

    Object params = error instanceof ValidationLike like ? like.params() : Js.ownMember(error, "params");
    if (Js.isPlainObject(params)) {
      JsObject copy = ((JsObject) params).copy();
      copy.delete("spec");
      params = copy;
    }

    JsObject out = new JsObject();
    out.set("name", encode(nameOf(error)));
    out.set("message", encode(messageOf(error)));
    out.set("path", encode(pathOf(error)));
    out.set("type", encode(typeOf(error)));
    out.set("value", encode(valueOf(error)));
    out.set("errors", encode(errorsOf(error)));
    out.set("params", encode(params));
    List<Object> inner = innerOf(error);
    if (inner == null) {
      out.set("inner", encode(null));
    } else {
      JsArray innerOut = new JsArray();
      for (Object item : inner) innerOut.push(validationError(item));
      out.set("inner", innerOut);
    }
    out.set("native", error instanceof JsError);
    return out;
  }

  /** The name member of an error, whichever of the port's shapes it is in. */
  private static Object nameOf(Object error) {
    if (error instanceof ValidationLike like) return like.nameValue();
    return Js.ownMember(error, "name");
  }

  /** The message member of an error, whichever of the port's shapes it is in. */
  private static Object messageOf(Object error) {
    if (error instanceof ValidationLike like) return like.messageValue();
    return Js.ownMember(error, "message");
  }

  /** The path member of an error, whichever of the port's shapes it is in. */
  private static Object pathOf(Object error) {
    if (error instanceof ValidationLike like) return like.path();
    return Js.ownMember(error, "path");
  }

  /** The type member of an error, whichever of the port's shapes it is in. */
  private static Object typeOf(Object error) {
    if (error instanceof ValidationLike like) return like.type();
    return Js.ownMember(error, "type");
  }

  /** The value member of an error, whichever of the port's shapes it is in. */
  private static Object valueOf(Object error) {
    if (error instanceof ValidationLike like) return like.value();
    return Js.ownMember(error, "value");
  }

  /** The errors member of an error, whichever of the port's shapes it is in. */
  private static Object errorsOf(Object error) {
    if (error instanceof ValidationLike like) {
      JsArray out = new JsArray();
      for (Object item : like.errors()) out.push(item);
      return out;
    }
    return Js.ownMember(error, "errors");
  }

  /** The inner member of an error, as the port's shapes hold it: a list, or a raw value. */
  private static List<Object> innerOf(Object error) {
    if (error instanceof ValidationLike like) return like.inner();
    Object inner = Js.ownMember(error, "inner");
    if (!(inner instanceof JsArray array)) return null;
    List<Object> out = new ArrayList<>();
    for (Object item : array.elements()) out.add(item);
    return out;
  }

  /** The type member of a schema, which the encoder prints for a schema value. */
  private static Object schemaTypeOf(Object schema) {
    if (schema instanceof Schema plain) return plain.type;
    return Js.ownMember(schema, "type");
  }

  /** quote(value): JSON.stringify of a value in a template literal, for the command's messages. */
  static String quote(Object value) {
    String json = JsJson.stringify(value);
    return json == null ? "undefined" : json;
  }
}
