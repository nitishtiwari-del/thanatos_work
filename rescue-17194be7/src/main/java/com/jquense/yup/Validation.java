// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's util/createValidation.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import java.util.ArrayList;
import java.util.List;

/**
 * A validation, the function a test's configuration becomes: it runs the test with its context, reports the
 * error it creates, and follows the promise a test returns. The original's validations are functions named
 * "validate" with the configuration as their {@code OPTIONS} member, which is what the command prints of them.
 */
public class Validation implements com.jquense.yup.js.JsFunction {
  /** The configuration the validation was made from, which the schema's test list carries. */
  public final TestConfig options;

  private final Runner runner;

  /** The run of a validation that is not built from a test configuration, as the nested tests are. */
  public interface Runner {
    void run(Types.TestOptions options, Types.Panic panic, Types.TestNext next);
  }

  public Validation(TestConfig options) {
    this(options, null);
  }

  private Validation(TestConfig options, Runner runner) {
    this.options = options;
    this.runner = runner;
  }

  /** The validation of a raw run, the nested tests of a parent schema's fields and elements. */
  public static Validation ofRunner(Runner runner) {
    return new Validation(new TestConfig(), runner);
  }

  /** The original's validation function is named "validate". */
  @Override
  public String name() {
    return "validate";
  }

  /** The validation function itself: the run of a validation with the arguments it takes. */
  @Override
  public Object call(Object self, List<Object> args) {
    run((Types.TestOptions) args.get(0), (Types.Panic) args.get(1), (Types.TestNext) args.get(2));
    return Undefined.VALUE;
  }

  /** The configuration of a test: its name, its function, its message, its parameters and its flags. */
  public static final class TestConfig implements com.jquense.yup.js.HasOwnKeys {
    public Object name = Undefined.VALUE;
    public JsFunction test;
    public Object params = Undefined.VALUE;
    public Object message = Undefined.VALUE;
    public boolean exclusive;
    public boolean skipAbsent;

    /** The config of a test call, the shape the library's test() method reads. */
    public static TestConfig of(Object name, Object message, JsFunction test, Object params, boolean exclusive,
        boolean skipAbsent) {
      TestConfig config = new TestConfig();
      config.name = name;
      config.message = message;
      config.test = test;
      config.params = params;
      config.exclusive = exclusive;
      config.skipAbsent = skipAbsent;
      return config;
    }

    @Override
    public List<String> keys() {
      List<String> keys = new ArrayList<>();
      keys.add("name");
      keys.add("message");
      keys.add("params");
      keys.add("test");
      keys.add("exclusive");
      keys.add("skipAbsent");
      return keys;
    }

    @Override
    public Object own(String key) {
      return switch (key) {
        case "name" -> name;
        case "message" -> message;
        case "params" -> params;
        case "test" -> test;
        case "exclusive" -> exclusive ? Boolean.TRUE : Boolean.FALSE;
        case "skipAbsent" -> skipAbsent ? Boolean.TRUE : Undefined.VALUE;
        default -> Undefined.VALUE;
      };
    }

    @Override
    public String toString() {
      return "[object Object]";
    }
  }

  /** The run of the validation over one value, as createValidation's validate function does. */
  public void run(Types.TestOptions testOptions, Types.Panic panic, Types.TestNext next) {
    if (runner != null) {
      runner.run(testOptions, panic, next);
      return;
    }
    Object name = options.name;
    JsFunction test = options.test;
    Object params = options.params;
    Object message = options.message;
    boolean skipAbsent = options.skipAbsent;

    Types.InternalOptions options = testOptions.options;
    Object parent = options.parent;
    Object context = options.context;
    boolean abortEarly = options.abortEarly == Undefined.VALUE
        ? testOptions.schema.spec.flag("abortEarly")
        : Js.truthy(options.abortEarly);
    Object disableStackTrace = options.disableStackTrace == Undefined.VALUE
        ? testOptions.schema.spec.get("disableStackTrace")
        : options.disableStackTrace;

    Object value = testOptions.value;
    Object path = testOptions.path == Undefined.VALUE ? "" : testOptions.path;
    Object originalValue = testOptions.originalValue;
    Schema schema = testOptions.schema;

    JsObject resolveOptions = JsObject.of("value", value, "parent", parent, "context", context);

    // createError, the closure that builds the error of this test with its parameters resolved.
    Types.CreateError createError = overrides -> {
      JsObject nextParams = new JsObject();
      nextParams.set("value", value);
      nextParams.set("originalValue", originalValue);
      nextParams.set("label", schema.spec.get("label"));
      nextParams.set("path", firstPresent(overrides, "path", path));
      nextParams.set("spec", schema.spec);
      nextParams.set("disableStackTrace", firstPresent(overrides, "disableStackTrace", disableStackTrace));
      copyParams(params, nextParams);
      copyParams(Js.ownMember(overrides, "params"), nextParams);
      resolveParams(nextParams, resolveOptions);

      Object overrideMessage = Js.ownMember(overrides, "message");
      Object theMessage = Js.truthy(overrideMessage) ? overrideMessage : message;
      Object type = Js.ownMember(overrides, "type");
      Object errorType = Js.truthy(type) ? type : name;
      ValidationError error = new ValidationError(
          ValidationError.formatError(theMessage, nextParams),
          value,
          nextParams.get("path"),
          errorType,
          nextParams.get("disableStackTrace"));
      error.setParams(nextParams);
      return error;
    };

    Types.TestNext invalid = err -> {
      if (abortEarly) {
        panic.panic(err);
      } else {
        next.next(err);
      }
    };

    Types.Resolve resolve = item -> Reference.isRef(item)
        ? ((Reference) item).getValue(value, parent, context)
        : item;

    Types.TestContext ctx = new Types.TestContext(path, parent, name, options.from, options, originalValue,
        schema, createError, resolve);

    java.util.function.Consumer<Object> handleResult = validOrError -> {
      if (ValidationError.isError(validOrError)) {
        invalid.next(validOrError);
      } else if (!Js.truthy(validOrError)) {
        invalid.next(createError.create(new JsObject()));
      } else {
        next.next(null);
      }
    };

    java.util.function.Consumer<Object> handleError = err -> {
      if (ValidationError.isError(err)) {
        invalid.next(err);
      } else {
        panic.panic(err);
      }
    };

    boolean shouldSkip = skipAbsent && JsValues.isAbsent(value);
    if (shouldSkip) {
      handleResult.accept(Boolean.TRUE);
      return;
    }

    Object result;
    try {
      result = test.call(ctx, java.util.Arrays.asList(value, ctx));
      if (com.jquense.yup.js.JsPromise.isThenable(result)) {
        if (options.sync) {
          throw JsThrow.plainError(
              "Validation test of type: \"" + com.jquense.yup.js.Strings.jsToString(name)
                  + "\" returned a Promise during a synchronous validate. "
                  + "This test will finish after the validate call has returned");
        }
        com.jquense.yup.js.JsPromise.await(com.jquense.yup.js.EventLoop.global(), result,
            handleResult::accept, handleError::accept);
        return;
      }
    } catch (RuntimeException e) {
      handleError.accept(JsThrow.of(e).value());
      return;
    }

    handleResult.accept(result);
  }

  private static Object firstPresent(Object overrides, String key, Object fallback) {
    Object value = Js.ownMember(overrides, key);
    if (value == Undefined.VALUE || !Js.truthy(value)) {
      return fallback;
    }
    return value;
  }

  private static void copyParams(Object params, JsObject target) {
    if (params == null || params == Undefined.VALUE) {
      // An object spread of null and undefined adds nothing.
      return;
    }
    // An object spread copies an array's and a string's index members like every own member of an object.
    for (String key : Js.objectKeys(params)) {
      target.set(key, params instanceof com.jquense.yup.js.HasOwnKeys has ? has.own(key) : Undefined.VALUE);
    }
  }

  /**
   * resolveParams: the parameters' references resolved in place, as the description of a schema and the error
   * of a test see them.
   */
  public static Object resolveParams(Object params, JsObject resolveOptions) {
    if (!(params instanceof com.jquense.yup.js.HasOwnKeys has)) {
      return params;
    }
    for (String key : has.keys()) {
      Object item = has.own(key);
      Object resolved = Reference.isRef(item)
          ? ((Reference) item).getValue(resolveOptions.get("value"), resolveOptions.get("parent"),
              resolveOptions.get("context"))
          : item;
      if (params instanceof JsObject object) {
        object.set(key, resolved);
      } else if (params instanceof com.jquense.yup.js.JsArray array) {
        array.set(Integer.parseInt(key), resolved);
      } else {
        throw new IllegalStateException("unreachable params form");
      }
    }
    return params;
  }
}
