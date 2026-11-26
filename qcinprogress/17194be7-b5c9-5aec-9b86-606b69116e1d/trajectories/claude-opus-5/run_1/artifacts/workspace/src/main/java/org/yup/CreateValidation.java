/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.JSUndefined;

/** Turns a test configuration into the test a schema runs. */
public final class CreateValidation {
  private CreateValidation() {}

  /** {@code createValidation(config)}. */
  public static Test create(Test.TestConfig config) {
    return Test.of(config, (args, panic, next) -> {
      Object value = args.value;
      Object path = args.path == JSUndefined.VALUE || args.path == null ? "" : args.path;
      Options options = args.options;
      Object originalValue = args.originalValue;
      Schema schema = args.schema;

      Object name = config.name();
      Object test = config.test();
      Object params = config.params();
      Object message = config.message();

      Object parent = options.parent();
      Object context = options.context();
      Object abortEarly = options.abortEarly() == JSUndefined.VALUE
          ? schema.spec().abortEarly() : options.abortEarly();
      Object disableStackTrace = options.disableStackTrace() == JSUndefined.VALUE
          ? schema.spec().disableStackTrace() : options.disableStackTrace();
      Options resolveOptions = Options.empty();
      resolveOptions.put("value", value);
      resolveOptions.put("parent", parent);
      resolveOptions.put("context", context);

      ErrorFactory createError = given -> {
        Object overrides = given == JSUndefined.VALUE ? new JSObject() : given;
        Object overridePath = JS.get(overrides, "path");
        Object overrideParams = JS.get(overrides, "params");
        JSObject nextParams = new JSObject();
        nextParams.put("value", value);
        nextParams.put("originalValue", originalValue);
        nextParams.put("label", schema.spec().label());
        nextParams.put("path", JS.truthy(overridePath) ? overridePath : path);
        nextParams.put("spec", schema.spec());
        Object overrideDisable = JS.get(overrides, "disableStackTrace");
        nextParams.put("disableStackTrace",
            JS.truthy(overrideDisable) ? overrideDisable : disableStackTrace);
        if (!JS.nullish(params)) {
          for (String key : JS.keys(params)) nextParams.put(key, JS.get(params, key));
        }
        if (!JS.nullish(overrideParams)) {
          for (String key : JS.keys(overrideParams)) {
            nextParams.put(key, JS.get(overrideParams, key));
          }
        }
        resolveParams(nextParams, resolveOptions);

        Object overrideMessage = JS.get(overrides, "message");
        Object overrideType = JS.get(overrides, "type");
        ValidationError error = new ValidationError(
            ValidationError.formatError(
                JS.truthy(overrideMessage) ? overrideMessage : message, nextParams),
            value, nextParams.get("path"), JS.truthy(overrideType) ? overrideType : name,
            nextParams.get("disableStackTrace"));
        error.setParams(nextParams);
        return error;
      };

      Test.Panic invalid = JS.truthy(abortEarly) ? panic : error -> next.call(error);

      TestContext ctx = new TestContext(path, parent, name, options.from(), options, originalValue,
          schema, createError, resolveOptions);

      Handler handleResult = validOrError -> {
        if (ValidationError.isError(validOrError)) {
          invalid.call(validOrError);
        } else if (!JS.truthy(validOrError)) {
          invalid.call(createError.create(JSUndefined.VALUE));
        } else {
          next.call(null);
        }
      };
      Handler handleError = error -> {
        if (ValidationError.isError(error)) {
          invalid.call(error);
        } else {
          panic.call(error);
        }
      };

      if (config.skipAbsent() && JS.nullish(value)) {
        handleResult.handle(Boolean.TRUE);
        return;
      }

      Object result;
      try {
        result = JS.call(test, "test", ctx, value, ctx);
        Object then = JS.nullish(result) ? JSUndefined.VALUE : JS.get(result, "then");
        if (then instanceof JSFunction) {
          if (options.sync()) {
            throw JSError.error("Validation test of type: \"" + printableType(name)
                + "\" returned a Promise during a synchronous validate. "
                + "This test will finish after the validate call has returned");
          }
          JSPromise.resolved(result).then(settled -> {
            handleResult.handle(settled);
            return JSUndefined.VALUE;
          }, failure -> {
            handleError.handle(failure);
            return JSUndefined.VALUE;
          });
          return;
        }
      } catch (JSError error) {
        handleError.handle(error);
        return;
      }
      handleResult.handle(result);
    });
  }

  private static String printableType(Object name) {
    return name == JSUndefined.VALUE ? "undefined" : JS.toStr(name);
  }

  /** Builds the error of a failed test. */
  public interface ErrorFactory {
    ValidationError create(Object overrides);
  }

  /** Handles the outcome of a test, whether it came back directly or from a promise. */
  private interface Handler {
    void handle(Object value);
  }

  /** Replaces every reference in a parameter object by its value. Mutates the input. */
  public static Object resolveParams(Object params, Options options) {
    if (!JS.truthy(params)) return params;
    for (String key : JS.keys(params)) {
      JS.set(params, key, resolveMaybeRef(JS.get(params, key), options));
    }
    return params;
  }

  /** Resolves a value that may be a reference. */
  public static Object resolveMaybeRef(Object item, Options options) {
    if (!Reference.isRef(item)) return item;
    return ((Reference) item).getValue(options.value(), options.parent(), options.context());
  }
}
