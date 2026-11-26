// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's operations: each request's answer, in the order the front end answers it.
package com.jquense.yup.cli;

import com.jquense.yup.BooleanSchema;
import com.jquense.yup.Ischema;
import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.Types;
import com.jquense.yup.ValidationError;
import com.jquense.yup.js.EventLoop;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsPromise;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import com.jquense.yup.util.Reach;
import java.util.List;
import java.util.function.Supplier;

/**
 * The operations a request can name, each answering the response the reference command answers: the value it
 * computed, encoded, or the invalid answer of a validation that failed.
 */
public final class Ops {
  private Ops() {}

  /** The options a request gives an operation: the members the library knows, decoded. */
  static Types.InternalOptions buildOptions(Object raw, Context ctx) {
    if (raw == Undefined.VALUE) {
      return null;
    }
    if (!Context.isObject(raw)) {
      throw new RequestError("options must be an object");
    }
    Types.InternalOptions options = new Types.InternalOptions();
    for (String key : new String[] {"strict", "abortEarly", "stripUnknown", "recursive", "disableStackTrace",
        "context", "assert", "path", "parent", "value"}) {
      if (Decode.has(raw, key)) {
        switch (key) {
          case "strict" -> options.strict = Decode.decode(Decode.member(raw, key), ctx);
          case "abortEarly" -> options.abortEarly = Decode.decode(Decode.member(raw, key), ctx);
          case "stripUnknown" -> options.stripUnknown = Decode.decode(Decode.member(raw, key), ctx);
          case "recursive" -> options.recursive = Decode.decode(Decode.member(raw, key), ctx);
          case "disableStackTrace" -> options.disableStackTrace =
              Decode.decode(Decode.member(raw, key), ctx);
          case "context" -> options.context = Decode.decode(Decode.member(raw, key), ctx);
          case "assert" -> options.assertValue = Decode.decode(Decode.member(raw, key), ctx);
          case "path" -> options.path = Decode.decode(Decode.member(raw, key), ctx);
          case "parent" -> options.parent = Decode.decode(Decode.member(raw, key), ctx);
          case "value" -> {
            options.value = Decode.decode(Decode.member(raw, key), ctx);
            options.valueSet = true;
          }
          default -> throw new AssertionError(key);
        }
      }
    }
    return options;
  }

  /** The path a request gives an operation that walks into a value. */
  private static String pathMember(Object request) {
    Object path = Decode.member(request, "path");
    if (!(path instanceof String string)) {
      throw new RequestError("path must be a string");
    }
    return string;
  }

  /**
   * validation: the answer of an operation that validates, the value it returned or the invalid answer of the
   * validation error it threw or rejected with.
   */
  static Object validation(EventLoop loop, Supplier<Object> run) {
    Object result;
    try {
      result = run.get();
    } catch (RuntimeException error) {
      return validationOrRethrow(JsThrow.of(error).value());
    }
    JsPromise out = loop.newPromise();
    JsPromise.await(loop, result,
        value -> out.resolve(JsObject.of("value", Encode.encode(value))),
        error -> {
          Object reason = error instanceof JsThrow thrown ? thrown.value() : error;
          Object answer;
          try {
            answer = validationOrRethrow(reason);
          } catch (RuntimeException rethrow) {
            // A re-thrown value travels as the promise's reason, not as the wrapper Java carries it in.
            out.reject(JsThrow.of(rethrow).value());
            return;
          }
          out.resolve(answer);
        });
    return out;
  }

  /** The invalid answer of a validation error, or the error re-thrown when it is not one. */
  private static Object validationOrRethrow(Object error) {
    if (ValidationError.isError(error)) {
      return JsObject.of("invalid", Encode.validationError(error));
    }
    throw new JsThrow(error);
  }

  /** The response of one request, or a promise that settles to it. */
  static Object handle(EventLoop loop, Object request, Context ctx) {
    String op = (String) Js.getMember(request, "op");
    switch (op) {
      case "cast": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Types.InternalOptions options = buildOptions(Js.getMember(request, "options"), ctx);
        return JsObject.of("value", Encode.encode(((Ischema) schema).cast(value, options)));
      }
      case "validate":
      case "validateSync":
      case "isValid":
      case "isValidSync": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Types.InternalOptions options = buildOptions(Js.getMember(request, "options"), ctx);
        Ischema ischema = (Ischema) schema;
        switch (op) {
          case "validate":
            return validation(loop, () -> ischema.validate(value, options));
          case "validateSync":
            return validation(loop, () -> ischema.validateSync(value, options));
          case "isValid": {
            JsPromise out = loop.newPromise();
            JsPromise.await(loop, ischema.isValid(value, options),
                valid -> out.resolve(JsObject.of("result", Encode.encode(valid))),
                error -> out.reject(error));
            return out;
          }
          default:
            return JsObject.of("result", Encode.encode(ischema.isValidSync(value, options)));
        }
      }
      case "validateAt":
      case "validateSyncAt": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        String path = pathMember(request);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Types.InternalOptions options = buildOptions(Js.getMember(request, "options"), ctx);
        Ischema ischema = (Ischema) schema;
        return op.equals("validateAt")
            ? validation(loop, () -> ischema.validateAt(path, value, options))
            : validation(loop, () -> ischema.validateSyncAt(path, value, options));
      }
      case "isType": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        SchemaBuilder.requireMethod(schema, "isType");
        return JsObject.of("result", Encode.encode(((Schema) schema).isType(value)));
      }
      case "describe": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Types.InternalOptions options = buildOptions(Js.getMember(request, "options"), ctx);
        return JsObject.of("description",
            Encode.encode(((Ischema) schema).describe(options == null ? null : options)));
      }
      case "resolve": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Types.InternalOptions options = buildOptions(Js.getMember(request, "options"), ctx);
        Types.InternalOptions resolved = options == null ? new Types.InternalOptions() : options;
        return JsObject.of("description",
            Encode.encode(((Ischema) schema).resolve(resolved).describe(null)));
      }
      case "getDefault": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Types.InternalOptions options = buildOptions(Js.getMember(request, "options"), ctx);
        SchemaBuilder.requireMethod(schema, "getDefault");
        return JsObject.of("value",
            Encode.encode(options == null ? ((Schema) schema).getDefault(null)
                : ((Schema) schema).getDefault(options)));
      }
      case "default": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        SchemaBuilder.requireMethod(schema, "default");
        // `schema.default()`: the boolean schema's override forwards an argument, so it clones instead of
        // answering the current default.
        Object result = schema instanceof BooleanSchema bool ? bool.default$(Undefined.VALUE)
            : ((Schema) schema).defaultValue();
        return JsObject.of("value", Encode.encode(result));
      }
      case "meta": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        return JsObject.of("value", Encode.encode(Methods.call(schema, "meta", new java.util.ArrayList<>())));
      }
      case "reach":
      case "getIn": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        String path = pathMember(request);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Object context = Decode.decode(Js.getMember(request, "context"), ctx);
        if (op.equals("reach")) {
          Object reached = Reach.reach(schema, path, value, context);
          return JsObject.of("description", Encode.encode(describeOf(reached, "yup.reach(...).describe")));
        }
        Reach.In result = Reach.getIn(schema, path, value, context);
        JsObject out = new JsObject();
        out.set("parentPath", Encode.encode(result.parentPath()));
        out.set("parent", Encode.encode(result.parent()));
        out.set("description", Encode.encode(describeOf(result.schema(), "result.schema.describe")));
        return out;
      }
      case "printValue": {
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Object quoteStrings = Decode.decode(Js.getMember(request, "quoteStrings"), ctx);
        return JsObject.of("result", Encode.encode(
            com.jquense.yup.util.PrintValue.printValue(value, Js.truthy(quoteStrings))));
      }
      case "isSchema":
        return JsObject.of("result", Encode.encode(JsValues.isSchemaRaw(
            Decode.decode(Js.getMember(request, "value"), ctx))));
      case "validationError": {
        Object errors = Decode.decode(Js.getMember(request, "errors"), ctx);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Object path = Decode.decode(Js.getMember(request, "path"), ctx);
        Object type = Decode.decode(Js.getMember(request, "type"), ctx);
        Object disableStack = Decode.decode(Js.getMember(request, "disableStack"), ctx);
        return JsObject.of("error", Encode.validationError(
            ValidationError.of(errors, value, path, type, disableStack)));
      }
      case "formatError": {
        Object message = Decode.decode(Js.getMember(request, "message"), ctx);
        Object params = Decode.decode(Js.getMember(request, "params"), ctx);
        return JsObject.of("result",
            Encode.encode(ValidationError.formatError(message, params)));
      }
      case "isError":
        return JsObject.of("result", Encode.encode(ValidationError.isErrorRaw(
            Decode.decode(Js.getMember(request, "value"), ctx))));
      case "standardValidate": {
        Object schema = SchemaBuilder.buildSchema(Js.getMember(request, "schema"), ctx, null);
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Object standard = standardProps(schema);
        JsPromise out = loop.newPromise();
        JsPromise.await(loop, standardValidate(standard, value),
            result -> {
              JsObject response = new JsObject();
              response.set("vendor", Js.getMember(standard, "vendor"));
              response.set("version", Js.getMember(standard, "version"));
              response.set("result", Encode.encode(result));
              out.resolve(response);
            },
            error -> out.reject(error));
        return out;
      }
      case "locale":
        return JsObject.of("locale", Encode.encode(com.jquense.yup.Locale.locale()));
      default: {
        // ref: the reference the request describes, with its members and its value.
        Object key = Decode.decode(Js.getMember(request, "key"), ctx);
        Object mapValue = Js.getMember(request, "map");
        Object options = mapValue == Undefined.VALUE ? null
            : JsObject.of("map", Decode.decode(mapValue, ctx));
        Object value = Decode.decode(Js.getMember(request, "value"), ctx);
        Object parent = Decode.decode(Js.getMember(request, "parent"), ctx);
        Object context = Decode.decode(Js.getMember(request, "context"), ctx);
        Reference reference = new Reference(key, options);
        JsObject out = new JsObject();
        out.set("key", Encode.encode(reference.key()));
        out.set("isContext", Encode.encode(reference.isContext()));
        out.set("isValue", Encode.encode(reference.isValue()));
        out.set("isSibling", Encode.encode(reference.isSibling()));
        out.set("path", Encode.encode(reference.pathString()));
        out.set("string", Encode.encode(reference.toString()));
        out.set("description", Encode.encode(reference.describe()));
        out.set("value", Encode.encode(reference.getValue(value, parent, context)));
        return out;
      }
    }
  }

  /** The standard schema properties of a schema, as the command reads them. */
  private static Object standardProps(Object schema) {
    if (schema instanceof Ischema ischema) {
      return ischema.standardProps();
    }
    return Js.getMember(schema, "~standard");
  }

  /** The schema's description, with the runtime's error when the value it reached is not a schema. */
  private static Object describeOf(Object schema, String site) {
    if (schema instanceof Ischema ischema) {
      return ischema.describe(null);
    }
    Object describeMember = Js.getMember(schema, "describe");
    if (describeMember instanceof JsFunction fn) {
      return Js.callFunction(fn, schema, List.of(), site);
    }
    throw JsThrow.typeError(site + " is not a function");
  }

  /** The standard validation of a value, which the command awaits. */
  private static Object standardValidate(Object standard, Object value) {
    return Js.callFunction(Js.getMember(standard, "validate"), standard, java.util.Arrays.asList(value), "standard.validate");
  }
}
