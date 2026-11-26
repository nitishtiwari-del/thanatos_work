// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

import com.jquense.yup.Lazy;
import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.ValidationError;
import com.jquense.yup.Yup;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Promise;
import com.jquense.yup.util.PrintValue;
import com.jquense.yup.util.Reach;
import java.util.Set;
import java.util.HashSet;

/** The operations of a request: the member the `op` names, run on the request's members. */
final class Handler {
  private final JsObject request;
  private final Context ctx;
  private final Decoder decoder;

  private Handler(JsObject request, Context ctx) {
    this.request = request;
    this.ctx = ctx;
    this.decoder = new Decoder(ctx);
  }

  /** The names of the operations, in the order the request members are read. */
  static final Set<String> OPS = new HashSet<>();

  static {
    for (String name :
        new String[] {
          "cast", "validate", "validateSync", "validateAt", "validateSyncAt", "isValid",
          "isValidSync", "isType", "describe", "resolve", "getDefault", "default", "meta",
          "reach", "getIn", "printValue", "isSchema", "validationError", "formatError", "isError",
          "standardValidate", "locale", "ref"
        }) {
      OPS.add(name);
    }
  }

  /** handle(request, ctx): the response, a value or a promise of one. */
  static Object handle(JsObject request, Context ctx) {
    return new Handler(request, ctx).handle();
  }

  private Object handle() {
    String op = request.get("op") instanceof String name ? name : null;
    switch (op) {
      case "cast":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          Object value = decoder.decode(request.get("value"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          return JsObject.of("value", Encoder.encode(cast(schema, value, options)));
        }
      case "validate":
      case "validateSync":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          Object value = decoder.decode(request.get("value"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          if (op.equals("validate")) {
            return validation(
                () -> validateAsync(schema, value, options));
          }
          return validation(() -> validateSync(schema, value, options));
        }
      case "isValid":
      case "isValidSync":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          Object value = decoder.decode(request.get("value"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          if (op.equals("isValid")) {
            Promise promise = isValidAsync(schema, value, options);
            return Promise.resolve(promise)
                .then(result -> JsObject.of("result", Encoder.encode(result)), null);
          }
          Object result = isValidSync(schema, value, options);
          return JsObject.of("result", Encoder.encode(result));
        }
      case "validateAt":
      case "validateSyncAt":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          String path = pathMember();
          Object value = decoder.decode(request.get("value"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          if (op.equals("validateAt")) {
            return validation(() -> validateAtAsync(schema, path, value, options));
          }
          return validation(() -> validateAtSync(schema, path, value, options));
        }
      case "isType":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          Object value = decoder.decode(request.get("value"), null);
          Decoder.requireMethod(schema, "isType");
          return JsObject.of("result", Encoder.encode(isType(schema, value)));
        }
      case "describe":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          Object description = describe(schema, options, "schema");
          return JsObject.of("description", Encoder.encode(description));
        }
      case "resolve":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          JsObject resolveOptions = options == null ? new JsObject() : options;
          Object resolved = resolve(schema, resolveOptions);
          return JsObject.of(
              "description", Encoder.encode(describe(resolved, null, "schema")));
        }
      case "getDefault":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          JsObject options = decoder.buildOptions(request.get("options"));
          Decoder.requireMethod(schema, "getDefault");
          Object value = getDefault(schema, options);
          return JsObject.of("value", Encoder.encode(value));
        }
      case "default":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          Decoder.requireMethod(schema, "default");
          return JsObject.of("value", Encoder.encode(defaultOf(schema)));
        }
      case "meta":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          return JsObject.of("value", Encoder.encode(metaOf(schema)));
        }
      case "reach":
      case "getIn":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          String path = pathMember();
          Object value = decoder.decode(request.get("value"), null);
          Object context = decoder.decode(request.get("context"), null);
          if (op.equals("reach")) {
            Object reached = Reach.reach(schema, path, value, context);
            return JsObject.of(
                "description", Encoder.encode(describe(reached, null, "yup.reach(...)")));
          }
          Reach.Result result = Reach.getIn(schema, path, value, context);
          JsObject out = new JsObject();
          out.set("parentPath", Encoder.encode(result.parentPath));
          out.set("parent", Encoder.encode(result.parent));
          out.set(
              "description", Encoder.encode(describe(result.schema, null, "result.schema")));
          return out;
        }
      case "printValue":
        {
          Object value = decoder.decode(request.get("value"), null);
          Object quoteStrings = decoder.decode(request.get("quoteStrings"), null);
          return JsObject.of(
              "result",
              Encoder.encode(
                  PrintValue.printValue(value, Js.truthy(quoteStrings))));
        }
      case "isSchema":
        {
          Object value = decoder.decode(request.get("value"), null);
          return JsObject.of("result", Encoder.encode(Yup.schemaValue(value)));
        }
      case "validationError":
        {
          Object errors = decoder.decode(request.get("errors"), null);
          Object value = decoder.decode(request.get("value"), null);
          Object path = decoder.decode(request.get("path"), null);
          Object type = decoder.decode(request.get("type"), null);
          Object disableStack = decoder.decode(request.get("disableStack"), null);
          return JsObject.of(
              "error",
              Encoder.validationError(
                  ValidationError.create(errors, value, path, type, disableStack)));
        }
      case "formatError":
        {
          Object message = decoder.decode(request.get("message"), null);
          Object params = decoder.decode(request.get("params"), null);
          return JsObject.of(
              "result", Encoder.encode(ValidationError.formatError(message, params)));
        }
      case "isError":
        {
          Object value = decoder.decode(request.get("value"), null);
          return JsObject.of("result", Encoder.encode(ValidationError.isError(value)));
        }
      case "standardValidate":
        {
          Object schema = decoder.buildSchema(request.get("schema"), null);
          Object value = decoder.decode(request.get("value"), null);
          JsObject props = standardProps(schema);
          Object validate = props.get("validate");
          if (!(validate instanceof com.jquense.yup.js.JsFunction)) {
            throw com.jquense.yup.js.JsError.typeError("standard.validate is not a function");
          }
          Promise started = Promise.resolve(
              ((com.jquense.yup.js.JsFunction) validate).call(null, new Object[] {value}));
          return started.then(
              result -> {
                JsObject out = new JsObject();
                out.set("vendor", props.get("vendor"));
                out.set("version", props.get("version"));
                out.set("result", Encoder.encode(result));
                return out;
              },
              null);
        }
      case "locale":
        return JsObject.of("locale", Encoder.encode(Yup.defaultLocale()));
      default:
        {
          // The `ref` operation, the one operation left.
          Object key = decoder.decode(request.get("key"), null);
          Object options =
              request.has("map")
                  ? Reference.options(decoder.decode(request.get("map"), null))
                  : null;
          Object value = decoder.decode(request.get("value"), null);
          Object parent = decoder.decode(request.get("parent"), null);
          Object context = decoder.decode(request.get("context"), null);
          Reference reference = new Reference(key, options);
          JsObject out = new JsObject();
          out.set("key", Encoder.encode(reference.key));
          out.set("isContext", Encoder.encode(reference.isContext));
          out.set("isValue", Encoder.encode(reference.isValue));
          out.set("isSibling", Encoder.encode(reference.isSibling));
          out.set("path", Encoder.encode(reference.path));
          out.set("string", Encoder.encode(reference.toString()));
          out.set("description", Encoder.encode(reference.describe()));
          out.set(
              "value",
              Encoder.encode(reference.getValue(value, parent, context)));
          return out;
        }
    }
  }

  // -------------------------------------------------------------------------------------------------------------------
  // The library calls, through whichever of the port's shapes the schema is in

  private static Object cast(Object schema, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).cast(value, options);
    return ((Lazy) schema).cast(value, options);
  }

  private static Promise validateAsync(Object schema, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).validate(value, options);
    return ((Lazy) schema).validate(value, options);
  }

  private static Object validateSync(Object schema, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).validateSync(value, options);
    return ((Lazy) schema).validateSync(value, options);
  }

  private static Promise validateAtAsync(Object schema, String path, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).validateAt(path, value, options);
    return ((Lazy) schema).validateAt(path, value, options);
  }

  private static Object validateAtSync(Object schema, String path, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).validateSyncAt(path, value, options);
    return ((Lazy) schema).validateSyncAt(path, value, options);
  }

  private static Promise isValidAsync(Object schema, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).isValid(value, options);
    return ((Lazy) schema).isValid(value, options);
  }

  private static Object isValidSync(Object schema, Object value, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).isValidSync(value, options);
    return ((Lazy) schema).isValidSync(value, options);
  }

  private static boolean isType(Object schema, Object value) {
    if (schema instanceof Schema) return ((Schema) schema).isType(value);
    throw new IllegalStateException("a lazy schema has no isType");
  }

  /** The schema's describe, with the receiver the command's own source names for its errors. */
  private static Object describe(Object schema, JsObject options, String receiver) {
    if (schema instanceof Schema) return ((Schema) schema).describe(options);
    if (schema instanceof Lazy) return ((Lazy) schema).describe(options);
    if (schema instanceof Reference) return ((Reference) schema).describe();
    throw JsError.typeError(receiver + ".describe is not a function");
  }

  private static Object resolve(Object schema, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).resolve(options);
    return ((Lazy) schema).resolve(options);
  }

  private static Object getDefault(Object schema, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).getDefault(options);
    return ((Lazy) schema).getDefault(options);
  }

  private static Object defaultOf(Object schema) {
    return ((Schema) schema).default_(new Object[0]);
  }

  private static Object metaOf(Object schema) {
    if (schema instanceof Schema) return ((Schema) schema).meta();
    return ((Lazy) schema).meta();
  }

  private static JsObject standardProps(Object schema) {
    if (schema instanceof Schema) return ((Schema) schema).standardProps();
    return ((Lazy) schema).standardProps();
  }

  // -------------------------------------------------------------------------------------------------------------------
  // The response of a validation

  /** validation(run): the value the validation produced, or its invalid response. */
  private static Object validation(Supplier run) {
    Promise started;
    try {
      Object result = run.get();
      started = Promise.resolve(result);
    } catch (RuntimeException err) {
      Object thrown = thrownOf(err);
      if (ValidationError.isError(thrown)) {
        return JsObject.of("invalid", Encoder.validationError(thrown));
      }
      throw err;
    }
    return started.then(
        result -> JsObject.of("value", Encoder.encode(result)),
        err -> {
          Object thrown = thrownOf(err);
          if (ValidationError.isError(thrown)) {
            return JsObject.of("invalid", Encoder.validationError(thrown));
          }
          throw asRuntime(thrown);
        });
  }

  /** A supplier that may throw, the sync part of a validation. */
  @FunctionalInterface
  private interface Supplier {
    Object get();
  }

  /** The value a Java exception carries when it stands for a JavaScript throw. */
  private static Object thrownOf(Object err) {
    if (err instanceof JsThrow jsThrow) return jsThrow.value();
    return err;
  }

  private static RuntimeException asRuntime(Object thrown) {
    if (thrown instanceof RuntimeException runtime) return runtime;
    if (thrown instanceof Throwable throwable) return new RuntimeException(throwable);
    return JsThrow.of(thrown);
  }

  private String pathMember() {
    if (!(request.get("path") instanceof String path)) {
      throw new RequestError("path must be a string");
    }
    return path;
  }
}
