/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import org.yup.ISchema;
import org.yup.Schema;
import org.yup.Yup;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSFunction;
import org.yup.js.JSUndefined;

/** Builds schemas from the expressions of a request. */
final class Expressions {
  /** The builder methods a schema expression may call. */
  private static final Set<String> METHODS = new HashSet<>(Arrays.asList("label", "meta", "default",
      "strict", "optional", "defined", "nullable", "nonNullable", "required", "notRequired",
      "transform", "test", "when", "typeError", "oneOf", "equals", "is", "notOneOf", "not", "nope",
      "strip", "concat", "length", "min", "max", "matches", "email", "url", "uuid", "datetime",
      "ensure", "trim", "lowercase", "uppercase", "lessThan", "moreThan", "positive", "negative",
      "integer", "truncate", "round", "isTrue", "isFalse", "shape", "pick", "omit", "partial",
      "deepPartial", "from", "json", "exact", "stripUnknown", "noUnknown", "unknown",
      "transformKeys", "camelCase", "snakeCase", "constantCase", "of", "compact"));

  private Expressions() {}

  /** {@code buildSchema(expr, ctx, args)}. */
  static Object buildSchema(Object expr, Context ctx, List<Object> args) {
    if (!(expr instanceof JSArray) || ((JSArray) expr).length() == 0) {
      throw new RequestError("a schema must be a non-empty array");
    }
    JSArray expression = (JSArray) expr;
    Object head = expression.get(0);
    String name;
    JSArray rawArgs = new JSArray();
    if (head instanceof String) {
      name = (String) head;
    } else if (head instanceof JSArray && ((JSArray) head).get(0) instanceof String) {
      JSArray parts = (JSArray) head;
      name = (String) parts.get(0);
      for (int i = 1; i < parts.length(); i++) rawArgs.push(parts.get(i));
    } else {
      throw new RequestError(
          "a schema must start with a type name or with an array of a type name and its arguments");
    }

    Object[] factoryArgs = new Object[rawArgs.length()];
    for (int i = 0; i < rawArgs.length(); i++) {
      factoryArgs[i] = Decoder.decode(rawArgs.get(i), ctx, args);
    }
    Object schema = factory(name, factoryArgs);

    JSArray calls = new JSArray();
    for (int i = 1; i < expression.length(); i++) calls.push(expression.get(i));
    return applyCalls(schema, calls, ctx, args);
  }

  private static Object factory(String name, Object[] args) {
    switch (name) {
      case "mixed":
        return Yup.mixed(args);
      case "string":
        return Yup.string();
      case "number":
        return Yup.number();
      case "boolean":
      case "bool":
        return Yup.bool();
      case "date":
        return Yup.date();
      case "object":
        return Yup.object(args);
      case "array":
        return Yup.array(args);
      case "tuple":
        return Yup.tuple(args);
      case "lazy":
        return Yup.lazy(args);
      default:
        throw new RequestError("unknown schema type: " + RequestError.quote(name));
    }
  }

  /** {@code applyCalls(schema, calls, ctx, args)}. */
  static Object applyCalls(Object schema, Object calls, Context ctx, List<Object> args) {
    if (!(calls instanceof JSArray)) throw new RequestError("method calls must be an array");
    Object current = schema;
    for (Object rawCall : ((JSArray) calls).toList()) {
      if (!(rawCall instanceof JSArray) || !(((JSArray) rawCall).get(0) instanceof String)) {
        throw new RequestError("a method call must be an array that starts with a method name");
      }
      JSArray call = (JSArray) rawCall;
      String name = (String) call.get(0);
      JSFunction method = methodOf(current, name);
      if (!(METHODS.contains(name) || ctx.added.contains(name)) || method == null) {
        throw new RequestError(
            typeName(current) + " schema has no method " + RequestError.quote(name));
      }
      Object[] callArgs = new Object[call.length() - 1];
      for (int i = 1; i < call.length(); i++) {
        callArgs[i - 1] = Decoder.decode(call.get(i), ctx, args);
      }
      Object result = method.call(current, callArgs);
      if (!Yup.isSchema(result)) {
        throw new RequestError("method " + RequestError.quote(name) + " did not return a schema");
      }
      current = result;
    }
    return current;
  }

  private static JSFunction methodOf(Object schema, String name) {
    if (schema instanceof ISchema) return ((ISchema) schema).proto().lookup(name);
    return null;
  }

  private static String typeName(Object schema) {
    return JS.toStr(JS.optionalGet(schema, "type"));
  }

  /** {@code getDef(ctx, name)}. */
  static Object getDef(Context ctx, String name) {
    if (ctx.defs.containsKey(name)) return ctx.defs.get(name);
    if (ctx.defSpecs == JSUndefined.VALUE || !JS.hasOwn(ctx.defSpecs, name)) {
      throw new RequestError("unknown definition: " + RequestError.quote(name));
    }
    if (ctx.building.contains(name)) {
      throw new RequestError("definition " + RequestError.quote(name) + " refers to itself");
    }
    ctx.building.add(name);
    Object schema = buildSchema(JS.get(ctx.defSpecs, name), ctx, null);
    ctx.building.remove(name);
    ctx.defs.put(name, schema);
    return schema;
  }

  /** {@code requireMethod(schema, name)} for the operations a lazy schema does not have. */
  static void requireMethod(Object schema, String name) {
    if (schema instanceof Schema) return;
    throw new RequestError(typeName(schema) + " schema has no method "
        + RequestError.quote(name));
  }
}
