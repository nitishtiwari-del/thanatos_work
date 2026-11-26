// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Microtasks;
import com.jquense.yup.js.Promise;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Assertions;

/** The helpers the original's tests share: awaiting a validation and running whole batteries. */
public final class TestSupport {
  private TestSupport() {}

  /** The value a validation settled with, after the runtime's jobs ran to the end. */
  public static Object await(Promise promise) {
    List<Object> out = new ArrayList<>(1);
    List<Throwable> failure = new ArrayList<>(1);
    promise.then(
        value -> {
          out.add(value);
          return null;
        },
        reason -> {
          if (reason instanceof Throwable err) failure.add(err);
          else failure.add(new AssertionError(String.valueOf(reason)));
          return null;
        });
    Microtasks.drain();
    if (!failure.isEmpty()) throw failure.get(0) instanceof RuntimeException err
        ? err
        : new RuntimeException(failure.get(0));
    return out.isEmpty() ? null : out.get(0);
  }

  /** The error a validation failed with, as the runtime's rejection value. */
  public static ValidationError awaitRejection(Promise promise) {
    Object reason = awaitReason(promise);
    if (reason instanceof ValidationError err) return err;
    if (reason instanceof Throwable err) throw new AssertionError(
        "expected a ValidationError, got " + err.getClass().getSimpleName() + ": " + err.getMessage());
    throw new AssertionError("expected a ValidationError, got " + reason);
  }

  /** The reason a promise rejected with. */
  public static Object awaitReason(Promise promise) {
    List<Object> out = new ArrayList<>(1);
    List<Object> fulfilled = new ArrayList<>(1);
    promise.then(
        value -> {
          fulfilled.add(value);
          return null;
        },
        reason -> {
          out.add(reason);
          return null;
        });
    Microtasks.drain();
    if (!fulfilled.isEmpty()) throw new AssertionError("expected a rejection, got " + fulfilled.get(0));
    return out.get(0);
  }

  /** castAll: every valid pair, and a TypeError for every value that has no cast. */
  public static void castAll(Schema inst, Object[][] valid, Object[] invalid) {
    for (Object[] pair : valid) {
      Object value = pair[0];
      Object expected = pair[1];
      Schema schema = pair.length > 2 && pair[2] instanceof Schema s ? s : inst;
      Assertions.assertEquals(
          expected, schema.cast(value, null), "should cast " + Js.stringify(value));
    }
    for (Object value : invalid) {
      Assertions.assertThrows(
          JsError.class, () -> inst.cast(value, null), "should not cast " + Js.stringify(value));
    }
  }

  /** validateAll: every value that is valid and every value that is not. */
  public static void validateAll(Schema inst, Object[] valid, Object[] invalid) {
    for (Object config : valid) {
      Object value = config instanceof Object[] pair ? pair[0] : config;
      Schema schema = config instanceof Object[] pair && pair.length > 1 && pair[1] instanceof Schema s
          ? s
          : inst;
      Object result = await(schema.isValid(value, null));
      Assertions.assertEquals(Boolean.TRUE, result, "should be valid: " + Js.stringify(value));
    }
    for (Object config : invalid) {
      Object value = config instanceof Object[] pair ? pair[0] : config;
      Schema schema = config instanceof Object[] pair && pair.length > 1 && pair[1] instanceof Schema s
          ? s
          : inst;
      Object result = await(schema.isValid(value, null));
      Assertions.assertNotEquals(Boolean.TRUE, result, "should be invalid: " + Js.stringify(value));
    }
  }

  /** The schema's cast, with the option object the original's tests write inline. */
  public static Object cast(Schema schema, Object value, Object... options) {
    return schema.cast(value, optionsOf(options));
  }

  /** The schema's validation, awaited. */
  public static Object validate(Schema schema, Object value, Object... options) {
    return await(schema.validate(value, optionsOf(options)));
  }

  /** The schema's validation, and the error it failed with. */
  public static ValidationError validateRejection(Schema schema, Object value, Object... options) {
    return awaitRejection(schema.validate(value, optionsOf(options)));
  }

  /** The schema's synchronous validation, and the error it failed with. */
  public static ValidationError validateSyncRejection(Schema schema, Object value, Object... options) {
    try {
      schema.validateSync(value, optionsOf(options));
    } catch (ValidationError err) {
      return err;
    }
    throw new AssertionError("expected the validation to fail");
  }

  /** An option object from the pairs the tests name. */
  public static JsObject optionsOf(Object... pairs) {
    JsObject out = new JsObject();
    for (int i = 0; i + 1 < pairs.length; i += 2) {
      out.set((String) pairs[i], pairs[i + 1]);
    }
    return out;
  }

  /** A function of one schema, as the original's builders take for their branches. */
  public static JsFunction branch(java.util.function.UnaryOperator<Object> fn) {
    return new JsFunction("branch") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return fn.apply(args.length > 0 ? args[0] : null);
      }
    };
  }

  /** A function the original's `is` takes, with the values the references resolved to. */
  public static JsFunction isOf(java.util.function.Predicate<Object[]> fn) {
    return new JsFunction("is") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return Boolean.valueOf(fn.test(args));
      }
    };
  }

  /** The message of the error a validation failed with, as the port reports it. */
  public static String messageOf(Object err) {
    return err instanceof ValidationError validation ? validation.getMessage() : String.valueOf(err);
  }

  /** Whether two JavaScript values are the same value, as the runtime's strict equality sees them. */
  public static void assertSameValue(Object expected, Object actual, String what) {
    Assertions.assertEquals(
        expected == null ? null : Js.stringify(expected),
        actual == null ? null : Js.stringify(actual),
        what);
  }
}
