// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's schema expressions: a factory and the calls of its builder methods.
package com.jquense.yup.cli;

import static com.jquense.yup.cli.Context.quote;

import com.jquense.yup.ArraySchema;
import com.jquense.yup.BooleanSchema;
import com.jquense.yup.DateSchema;
import com.jquense.yup.Ischema;
import com.jquense.yup.LazySchema;
import com.jquense.yup.Locale;
import com.jquense.yup.MixedSchema;
import com.jquense.yup.NumberSchema;
import com.jquense.yup.ObjectSchema;
import com.jquense.yup.Schema;
import com.jquense.yup.StringSchema;
import com.jquense.yup.TupleSchema;
import com.jquense.yup.Types;
import com.jquense.yup.Validation;
import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;

/**
 * The schema expressions of a request: the factory a value names with its arguments, followed by the calls of
 * the builder methods the schema has, and the named definitions they share.
 */
public final class SchemaBuilder {
  private SchemaBuilder() {}

  /** The methods a schema expression can call, as the reference command's list of them. */
  static final List<String> METHODS = List.of(
      "label", "meta", "default", "strict", "optional", "defined", "nullable", "nonNullable", "required",
      "notRequired", "transform", "test", "when", "typeError", "oneOf", "equals", "is", "notOneOf", "not", "nope",
      "strip", "concat", "length", "min", "max", "matches", "email", "url", "uuid", "datetime", "ensure",
      "trim", "lowercase", "uppercase", "lessThan", "moreThan", "positive", "negative", "integer", "truncate",
      "round", "isTrue", "isFalse", "shape", "pick", "omit", "partial", "deepPartial", "from", "json", "exact",
      "stripUnknown", "noUnknown", "unknown", "transformKeys", "camelCase", "snakeCase", "constantCase", "of",
      "compact");

  /** The factories a schema expression can name. */
  private static Object factory(String name) {
    return switch (name) {
      case "mixed" -> (JsFunction) (self, args) -> new MixedSchema(arg(args, 0));
      case "string" -> (JsFunction) (self, args) -> new StringSchema();
      case "number" -> (JsFunction) (self, args) -> new NumberSchema();
      case "boolean", "bool" -> (JsFunction) (self, args) -> new BooleanSchema();
      case "date" -> (JsFunction) (self, args) -> new DateSchema();
      case "object" -> (JsFunction) (self, args) -> new ObjectSchema(arg(args, 0));
      case "array" -> (JsFunction) (self, args) -> new ArraySchema(arg(args, 0));
      case "tuple" -> (JsFunction) (self, args) -> new TupleSchema(arg(args, 0));
      case "lazy" -> (JsFunction) (self, args) -> new LazySchema(asLazyBuilder(arg(args, 0)));
      default -> Undefined.VALUE;
    };
  }

  /** The lazy builder, which fails as the lazy schema calls it when it is not a function. */
  private static JsFunction asLazyBuilder(Object builder) {
    if (builder instanceof JsFunction function) {
      return function;
    }
    return (self, args) -> {
      throw JsThrow.typeError("this.builder is not a function");
    };
  }

  /** buildSchema: the schema an expression builds, its factory and its method calls. */
  public static Object buildSchema(Object expr, Context ctx, List<Object> args) {
    if (!(expr instanceof JsArray expression) || expression.length() == 0) {
      throw new RequestError("a schema must be a non-empty array");
    }
    Object head = expression.get(0);
    String name;
    List<Object> rawArgs;
    if (head instanceof String string) {
      name = string;
      rawArgs = new ArrayList<>();
    } else if (head instanceof JsArray headArray && headArray.length() > 0
        && headArray.get(0) instanceof String type) {
      name = type;
      rawArgs = new ArrayList<>();
      for (int i = 1; i < headArray.length(); i++) {
        rawArgs.add(headArray.get(i));
      }
    } else {
      throw new RequestError("a schema must start with a type name or with an array of a type name and its arguments");
    }
    Object factory = factory(name);
    if (factory == Undefined.VALUE) {
      throw new RequestError("unknown schema type: " + quote(name));
    }
    List<Object> decoded = new ArrayList<>();
    for (Object raw : rawArgs) {
      decoded.add(Decode.decode(raw, ctx, args));
    }
    Object schema = ((JsFunction) factory).call(Undefined.VALUE, decoded);
    List<Object> calls = new ArrayList<>();
    for (int i = 1; i < expression.length(); i++) {
      calls.add(expression.get(i));
    }
    return applyCalls(schema, calls, ctx, args);
  }

  /** applyCalls: the schema with each method call applied, in order. */
  public static Object applyCalls(Object schema, List<Object> calls, Context ctx, List<Object> args) {
    for (Object call : calls) {
      if (!(call instanceof JsArray callArray) || callArray.length() == 0
          || !(callArray.get(0) instanceof String name)) {
        throw new RequestError("a method call must be an array that starts with a method name");
      }
      if (!(METHODS.contains(name) || ctx.added.contains(name)) || !Methods.has(schema, name)) {
        throw new RequestError(typeOf(schema) + " schema has no method " + quote(name));
      }
      List<Object> decoded = new ArrayList<>();
      for (int i = 1; i < callArray.length(); i++) {
        decoded.add(Decode.decode(callArray.get(i), ctx, args));
      }
      Object result = Methods.call(schema, name, decoded);
      if (!com.jquense.yup.util.JsValues.isSchema(result)) {
        throw new RequestError("method " + quote(name) + " did not return a schema");
      }
      schema = result;
    }
    return schema;
  }

  /** getDef: the named definition, built once for the request. */
  public static Object getDef(Context ctx, String name) {
    if (ctx.defs.containsKey(name)) {
      return ctx.defs.get(name);
    }
    if (ctx.defSpecs == Undefined.VALUE || !Decode.has(ctx.defSpecs, name)) {
      throw new RequestError("unknown definition: " + quote(name));
    }
    if (ctx.building.contains(name)) {
      throw new RequestError("definition " + quote(name) + " refers to itself");
    }
    ctx.building.add(name);
    Object schema = buildSchema(Js.getMember(ctx.defSpecs, name), ctx, null);
    ctx.building.remove(name);
    ctx.defs.put(name, schema);
    return schema;
  }

  /** requireMethod: an operation the schema does not have. */
  public static void requireMethod(Object schema, String name) {
    if (!Methods.has(schema, name)) {
      throw new RequestError(typeOf(schema) + " schema has no method " + quote(name));
    }
  }

  /** The schema's type, as the front end's error messages name it. */
  public static String typeOf(Object schema) {
    return Strings.jsToString(schema instanceof Ischema ischema ? ischema.schemaType() : schema);
  }

  /** The argument at an index, undefined when the call gave fewer. */
  static Object arg(List<Object> args, int index) {
    return index < args.size() ? args.get(index) : Undefined.VALUE;
  }
}
