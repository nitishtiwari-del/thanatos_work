// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Promise;

/**
 * The machinery behind a schema's tests: the configuration of a test, the context it runs in, and
 * the validation that runs it and reports what it found.
 */
public final class CreateValidation {
  private CreateValidation() {}

  /** The test function: the value and the context in, a result or an error out. */
  public interface TestFunction {
    Object apply(TestContext context, Object value);
  }

  /** A test function that is one of the command's catalog functions. */
  public static final class FunctionTest implements TestFunction {
    private final JsFunction function;

    public FunctionTest(JsFunction function) {
      this.function = function;
    }

    /** The function this test runs, which `test()` compares to tell one test from another. */
    public JsFunction function() {
      return function;
    }

    @Override
    public Object apply(TestContext context, Object value) {
      return function.call(context, new Object[] {value, context});
    }
  }

  /** The test function of one of the command's catalog functions. */
  public static TestFunction ofFunction(JsFunction function) {
    return new FunctionTest(function);
  }

  /** Whether two test functions are the same function, as `test()` dedupes them. */
  public static boolean sameTestFunction(Object one, Object other) {
    if (one == other) return true;
    return one instanceof FunctionTest a
        && other instanceof FunctionTest b
        && a.function() == b.function();
  }

  /** The configuration of a test, as `test()` accepts it. */
  public static final class TestConfig {
    public Object name;
    public Object message;
    public TestFunction test;
    public Object params;
    public Object exclusive;
    public Object skipAbsent;
  }

  /** The options a test runs with. */
  public static final class TestOptions {
    public Object value;
    public Object path;
    public JsObject options;
    public Object originalValue;
    public Schema schema;
  }

  /** The `panic` callback of a test: an error that is not a validation failure stops everything. */
  public interface TestPanic {
    void apply(Object error);
  }

  /** The `next` callback of a test: the validation failure of a test, or none. */
  public interface TestNext {
    void apply(Object errors);
  }

  /** A test of a schema, with the configuration it was built from. */
  public interface Test {
    void run(TestOptions options, TestPanic panic, TestNext next);

    TestConfig config();
  }

  /** createValidation(config): the test the configuration describes. */
  public static Test createValidation(TestConfig config) {
    return new Validation(config);
  }

  private static final class Validation implements Test {
    private final TestConfig config;

    Validation(TestConfig config) {
      this.config = config;
    }

    @Override
    public TestConfig config() {
      return config;
    }

    @Override
    public void run(TestOptions opts, TestPanic panic, TestNext next) {
      Object value = opts.value;
      Object path = opts.path == null ? "" : opts.path;
      JsObject options = opts.options == null ? new JsObject() : opts.options;
      Schema schema = opts.schema;

      Object name = config.name;
      Object message = config.message;
      Object params = config.params;
      Object skipAbsent = config.skipAbsent;

      Object parent = options.get("parent");
      Object context = options.get("context");
      Object abortEarly = Js.coalesce(options.get("abortEarly"), schema.spec().get("abortEarly"));
      Object disableStackTrace =
          Js.coalesce(options.get("disableStackTrace"), schema.spec().get("disableStackTrace"));

      JsObject resolveOptions = new JsObject();
      resolveOptions.set("value", value);
      resolveOptions.set("parent", parent);
      resolveOptions.set("context", context);

      TestContext ctx =
          new TestContext(
              path, parent, name, options.get("from"), opts.originalValue, schema, options);
      ctx.resolve = item -> resolveMaybeRef(item, resolveOptions);
      ctx.createError =
          overrides -> {
            JsObject overrideObject = overrides instanceof JsObject o ? o : new JsObject();
            JsObject nextParams = new JsObject();
            nextParams.set("value", value);
            nextParams.set("originalValue", opts.originalValue);
            nextParams.set("label", schema.spec().get("label"));
            nextParams.set("path", Js.or(overrideObject.get("path"), path));
            nextParams.set("spec", schema.spec().asObject());
            nextParams.set(
                "disableStackTrace",
                Js.or(overrideObject.get("disableStackTrace"), disableStackTrace));
            if (params instanceof JsObject object) {
              for (String key : object.keys()) nextParams.set(key, object.get(key));
            }
            if (overrideObject.get("params") instanceof JsObject object) {
              for (String key : object.keys()) nextParams.set(key, object.get(key));
            }
            resolveParams(nextParams, resolveOptions);

            Object error =
                ValidationError.create(
                    ValidationError.formatError(
                        Js.or(overrideObject.get("message"), message), nextParams),
                    value,
                    nextParams.get("path"),
                    Js.or(overrideObject.get("type"), name),
                    nextParams.get("disableStackTrace"));
            if (error instanceof ValidationError real) real.setParams(nextParams);
            else if (error instanceof ValidationError.NoStack noStack) noStack.setParams(nextParams);
            return error;
          };

      // With abortEarly a failure panics the whole validation; without it the failure is only
      // this test's.
      TestPanic invalid = Js.truthy(abortEarly) ? panic::apply : next::apply;

      java.util.function.Consumer<Object> handleResult =
          validOrError -> {
            if (ValidationError.isError(validOrError)) {
              invalid.apply(validOrError);
            } else if (!Js.truthy(validOrError)) {
              invalid.apply(ctx.createError.apply(new JsObject()));
            } else {
              next.apply(null);
            }
          };
      java.util.function.Consumer<Object> handleError =
          err -> {
            if (ValidationError.isError(err)) {
              invalid.apply(err);
            } else {
              panic.apply(err);
            }
          };

      if (Js.truthy(skipAbsent) && Js.isAbsent(value)) {
        handleResult.accept(Boolean.TRUE);
        return;
      }

      Object result;
      try {
        result = config.test.apply(ctx, value);
        if (Js.isThenable(result)) {
          if (Js.truthy(options.get("sync"))) {
            throw JsError.error(
                "Validation test of type: \""
                    + Js.stringify(ctx.type)
                    + "\" returned a Promise during a synchronous validate. "
                    + "This test will finish after the validate call has returned");
          }
          Promise.resolve(result)
              .then(
                  handled -> {
                    handleResult.accept(handled);
                    return null;
                  },
                  err -> {
                    handleError.accept(err);
                    return null;
                  });
          return;
        }
      } catch (RuntimeException err) {
        handleError.accept(thrown(err));
        return;
      }

      handleResult.accept(result);
    }
  }

  /** The value a Java exception carries when it stands for a JavaScript throw. */
  public static Object thrown(Throwable err) {
    if (err instanceof JsThrow jsThrow) return jsThrow.value();
    return err;
  }

  /** The context a test runs in, the `this` of its function. */
  public static final class TestContext {
    public final Object path;
    public final Object parent;
    public final Object type;
    public final Object from;
    public final Object originalValue;
    public final Schema schema;
    public final JsObject options;

    java.util.function.UnaryOperator<Object> resolve;
    java.util.function.UnaryOperator<Object> createError;

    TestContext(
        Object path,
        Object parent,
        Object type,
        Object from,
        Object originalValue,
        Schema schema,
        JsObject options) {
      this.path = path;
      this.parent = parent;
      this.type = type;
      this.from = from;
      this.originalValue = originalValue;
      this.schema = schema;
      this.options = options;
    }

    /** The context's `resolve`: a reference's value, or the value itself. */
    public Object resolve(Object item) {
      return resolve.apply(item);
    }

    /** The context's `createError`: the error of this test with these overrides. */
    public Object createError(Object overrides) {
      return createError.apply(overrides);
    }
  }

  /** resolveParams(params, options), warning: this mutates the params. */
  public static JsObject resolveParams(JsObject params, JsObject resolveOptions) {
    if (params == null) return null;
    for (String key : params.keys()) {
      params.set(key, resolveMaybeRef(params.get(key), resolveOptions));
    }
    return params;
  }

  /** A reference's value, or the value itself. */
  public static Object resolveMaybeRef(Object item, JsObject resolveOptions) {
    if (!Reference.isRef(item)) return item;
    return ((Reference) item)
        .getValue(
            resolveOptions.get("value"),
            resolveOptions.get("parent"),
            resolveOptions.get("context"));
  }
}
