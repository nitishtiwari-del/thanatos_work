/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.util.Arrays;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import org.yup.ISchema;
import org.yup.Locale;
import org.yup.Options;
import org.yup.Proto;
import org.yup.Reference;
import org.yup.Schema;
import org.yup.SchemaType;
import org.yup.ValidationError;
import org.yup.Yup;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.JSUndefined;
import org.yup.js.Jobs;
import org.yup.js.Json;
import org.yup.util.PrintValue;
import org.yup.util.Reach;

/** Answers one request. */
final class Requests {
  private static final Set<String> OPS = new HashSet<>(Arrays.asList("cast", "validate",
      "validateSync", "validateAt", "validateSyncAt", "isValid", "isValidSync", "isType",
      "describe", "resolve", "getDefault", "default", "meta", "reach", "getIn", "printValue",
      "isSchema", "validationError", "formatError", "isError", "standardValidate", "locale",
      "ref"));

  private static final List<String> OPTION_KEYS = Arrays.asList("strict", "abortEarly",
      "stripUnknown", "recursive", "disableStackTrace", "context", "assert", "path", "parent",
      "value");

  /** Every locale message as it was at startup, restored after each request. */
  private static final Map<String, Map<String, Object>> LOCALE_SNAPSHOT = new LinkedHashMap<>();

  static {
    for (String section : Locale.ALL.keys()) {
      Object messages = Locale.ALL.get(section);
      Map<String, Object> saved = new LinkedHashMap<>();
      for (String key : JS.keys(messages)) saved.put(key, JS.get(messages, key));
      LOCALE_SNAPSHOT.put(section, saved);
    }
  }

  private Requests() {}

  /** The result of a request: its response, or the promise that will produce it. */
  static Object respond(String line) {
    Object request = Json.parse(line);
    if (!Context.isObject(request)) {
      throw new RequestError("a request must be a JSON object");
    }
    Object op = JS.get(request, "op");
    if (!(op instanceof String) || !OPS.contains(op)) {
      throw new RequestError("unknown op: " + RequestError.quote(op));
    }
    Context ctx = Context.of(request);
    try {
      Object locale = JS.get(request, "locale");
      if (locale != JSUndefined.VALUE) Locale.setLocale(Decoder.decode(locale, ctx, null));
      Object methods = JS.get(request, "methods");
      if (methods != JSUndefined.VALUE) installMethods(methods, ctx);
      return handle(request, (String) op, ctx);
    } finally {
      // Let every promise job the request started finish before its methods and locale go away,
      // which is what the front end waits for an immediate callback for.
      Jobs.run();
      for (Context.Installed installed : ctx.installed) {
        installed.proto.remove(installed.name);
      }
      restoreLocale();
    }
  }

  private static void restoreLocale() {
    for (Map.Entry<String, Map<String, Object>> entry : LOCALE_SNAPSHOT.entrySet()) {
      Object target = Locale.ALL.get(entry.getKey());
      Map<String, Object> saved = entry.getValue();
      for (String key : JS.keys(target)) {
        if (!saved.containsKey(key)) ((JSObject) target).delete(key);
      }
      for (Map.Entry<String, Object> message : saved.entrySet()) {
        JS.set(target, message.getKey(), message.getValue());
      }
    }
  }

  private static void installMethods(Object raw, Context ctx) {
    if (!(raw instanceof JSArray)) throw new RequestError("methods must be an array");
    for (Object entry : ((JSArray) raw).toList()) {
      if (!Context.isObject(entry)) throw new RequestError("a method must be an object");
      Object type = JS.get(entry, "type");
      Object schemaType = type instanceof String && Yup.schemaType((String) type) != null
          ? Yup.schemaType((String) type) : Decoder.decode(type, ctx, null);
      Object name = Decoder.decode(JS.get(entry, "name"), ctx, null);
      Object fn = Decoder.decode(JS.get(entry, "fn"), ctx, null);
      Proto proto = schemaType instanceof SchemaType ? ((SchemaType) schemaType).proto() : null;
      boolean protoIsSchema = schemaType instanceof SchemaType
          && ((SchemaType) schemaType).prototypeIsSchema();
      if (protoIsSchema && name instanceof String && fn instanceof JSFunction
          && proto.has((String) name)) {
        throw new RequestError(
            "addMethod would replace the existing member " + RequestError.quote(name));
      }
      Yup.addMethod(schemaType, name, fn);
      ctx.installed.add(new Context.Installed(proto, (String) name));
      ctx.added.add((String) name);
    }
  }

  private static Options buildOptions(Object raw, Context ctx) {
    if (raw == JSUndefined.VALUE) return null;
    if (!Context.isObject(raw)) throw new RequestError("options must be an object");
    Options options = Options.empty();
    for (String key : OPTION_KEYS) {
      if (JS.hasOwn(raw, key)) options.put(key, Decoder.decode(JS.get(raw, key), ctx, null));
    }
    return options;
  }

  private static String pathMember(Object request) {
    Object path = JS.get(request, "path");
    if (!(path instanceof String)) throw new RequestError("path must be a string");
    return (String) path;
  }

  /** What a validation operation answers: the value, or the validation error. */
  private interface Validation {
    Object run();
  }

  private static JSPromise validation(Validation run) {
    Object result;
    try {
      result = run.run();
    } catch (RuntimeException error) {
      if (ValidationError.isError(error)) {
        return JSPromise.resolved(JSObject.of("invalid", Encoder.encodeError(error)));
      }
      throw error;
    }
    return JSPromise.resolved(result).then(
        value -> JSObject.of("value", Encoder.encode(value)),
        error -> {
          if (ValidationError.isError(error)) {
            return JSObject.of("invalid", Encoder.encodeError(error));
          }
          throw Schema.toThrowable(error);
        });
  }

  private static Object handle(Object request, String op, Context ctx) {
    switch (op) {
      case "cast": {
        ISchema schema = schemaOf(request, ctx);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Options options = buildOptions(JS.get(request, "options"), ctx);
        return JSObject.of("value", Encoder.encode(schema.cast(value, options)));
      }
      case "validate":
      case "validateSync":
      case "isValid":
      case "isValidSync": {
        ISchema schema = schemaOf(request, ctx);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Options options = buildOptions(JS.get(request, "options"), ctx);
        switch (op) {
          case "validate":
            return validation(() -> schema.validate(value, options));
          case "validateSync":
            return validation(() -> schema.validateSync(value, options));
          case "isValid":
            return JSPromise.resolved(schema.isValid(value, options))
                .then(result -> JSObject.of("result", Encoder.encode(result)));
          default:
            return JSObject.of("result", Encoder.encode(schema.isValidSync(value, options)));
        }
      }
      case "validateAt":
      case "validateSyncAt": {
        ISchema schema = schemaOf(request, ctx);
        String path = pathMember(request);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Options options = buildOptions(JS.get(request, "options"), ctx);
        return op.equals("validateAt")
            ? validation(() -> schema.validateAt(path, value, options))
            : validation(() -> schema.validateSyncAt(path, value, options));
      }
      case "isType": {
        ISchema schema = schemaOf(request, ctx);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Expressions.requireMethod(schema, "isType");
        return JSObject.of("result", Encoder.encode(((Schema) schema).isType(value)));
      }
      case "describe": {
        ISchema schema = schemaOf(request, ctx);
        Options options = buildOptions(JS.get(request, "options"), ctx);
        return JSObject.of("description", Encoder.encode(schema.describe(options)));
      }
      case "resolve": {
        ISchema schema = schemaOf(request, ctx);
        Options options = buildOptions(JS.get(request, "options"), ctx);
        Schema resolved = schema.resolve(options == null ? Options.empty() : options);
        return JSObject.of("description", Encoder.encode(resolved.describe(null)));
      }
      case "getDefault": {
        ISchema schema = schemaOf(request, ctx);
        Options options = buildOptions(JS.get(request, "options"), ctx);
        Expressions.requireMethod(schema, "getDefault");
        return JSObject.of("value", Encoder.encode(((Schema) schema).getDefault(options)));
      }
      case "default": {
        ISchema schema = schemaOf(request, ctx);
        Expressions.requireMethod(schema, "default");
        return JSObject.of("value", Encoder.encode(((Schema) schema).defaultMethod()));
      }
      case "meta": {
        ISchema schema = schemaOf(request, ctx);
        return JSObject.of("value", Encoder.encode(schema.metaOf()));
      }
      case "reach":
      case "getIn": {
        ISchema schema = schemaOf(request, ctx);
        String path = pathMember(request);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Object context = Decoder.decode(JS.get(request, "context"), ctx, null);
        if (op.equals("reach")) {
          Object found = Reach.reach(schema, path, value, context);
          return JSObject.of("description", Encoder.encode(describeAny(found)));
        }
        Reach.Found found = Reach.getIn(schema, path, value, context);
        return JSObject.of(
            "parentPath", Encoder.encode(found.parentPath),
            "parent", Encoder.encode(found.parent),
            "description", Encoder.encode(describeAny(found.schema)));
      }
      case "printValue": {
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Object quoteStrings = Decoder.decode(JS.get(request, "quoteStrings"), ctx, null);
        return JSObject.of("result",
            Encoder.encode(PrintValue.printValue(value, JS.truthy(quoteStrings))));
      }
      case "isSchema": {
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        return JSObject.of("result", Encoder.encode(Yup.isSchemaValue(value)));
      }
      case "validationError": {
        Object errors = Decoder.decode(JS.get(request, "errors"), ctx, null);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Object path = Decoder.decode(JS.get(request, "path"), ctx, null);
        Object type = Decoder.decode(JS.get(request, "type"), ctx, null);
        Object disableStack = Decoder.decode(JS.get(request, "disableStack"), ctx, null);
        return JSObject.of("error", Encoder.encodeError(
            new ValidationError(errors, value, path, type, disableStack)));
      }
      case "formatError": {
        Object message = Decoder.decode(JS.get(request, "message"), ctx, null);
        Object params = Decoder.decode(JS.get(request, "params"), ctx, null);
        return JSObject.of("result",
            Encoder.encode(ValidationError.formatError(message, params)));
      }
      case "isError": {
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        return JSObject.of("result", Encoder.encode(ValidationError.isErrorValue(value)));
      }
      case "standardValidate": {
        ISchema schema = schemaOf(request, ctx);
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        JSObject standard = schema.standard();
        Object result = JS.call(standard.get("validate"), "standard.validate", standard, value);
        return JSPromise.resolved(result).then(settled -> JSObject.of(
            "vendor", standard.get("vendor"),
            "version", standard.get("version"),
            "result", Encoder.encode(settled)));
      }
      case "locale":
        return JSObject.of("locale", Encoder.encode(Yup.defaultLocale()));
      default: {
        Object key = Decoder.decode(JS.get(request, "key"), ctx, null);
        Object map = JS.get(request, "map");
        Object options = map == JSUndefined.VALUE ? JSUndefined.VALUE
            : JSObject.of("map", Decoder.decode(map, ctx, null));
        Object value = Decoder.decode(JS.get(request, "value"), ctx, null);
        Object parent = Decoder.decode(JS.get(request, "parent"), ctx, null);
        Object context = Decoder.decode(JS.get(request, "context"), ctx, null);
        Reference reference = Yup.ref(key, options);
        return JSObject.of(
            "key", Encoder.encode(reference.key()),
            "isContext", Encoder.encode(reference.isContext()),
            "isValue", Encoder.encode(reference.isValue()),
            "isSibling", Encoder.encode(reference.isSibling()),
            "path", Encoder.encode(reference.path()),
            "string", Encoder.encode(reference.jsToString()),
            "description", Encoder.encode(reference.describe()),
            "value", Encoder.encode(reference.getValue(value, parent, context)));
      }
    }
  }

  private static ISchema schemaOf(Object request, Context ctx) {
    Object schema = Expressions.buildSchema(JS.get(request, "schema"), ctx, null);
    return (ISchema) schema;
  }

  /** {@code schema.describe()} for a schema or a reference. */
  private static Object describeAny(Object schema) {
    if (schema instanceof ISchema) return ((ISchema) schema).describe(null);
    if (schema instanceof Reference) return ((Reference) schema).describe();
    throw JSError.typeError("schema.describe is not a function");
  }

  /** The error response of a failed request. */
  static JSObject errorResponse(JSError error) {
    return JSObject.of("error",
        JSObject.of("name", error.jsName(), "message", error.jsMessage()));
  }
}
