// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.EventLoop;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsPromise;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import java.util.List;

/**
 * The helpers the ported tests share: the values the library answers, the assertions the original's
 * {@code helpers.ts} wraps, and the event loop every awaited validation drains.
 */
public final class TestValues {
  private TestValues() {}

  /** A number value, the runtime's only numeric type. */
  public static Double num(double value) {
    return value;
  }

  /** An object with the given members, in order. */
  public static JsObject obj(Object... pairs) {
    return JsObject.of(pairs);
  }

  /** An array with the given values. */
  public static JsArray arr(Object... values) {
    return JsArray.of(values);
  }

  /** A schema's options with a context. */
  public static Types.InternalOptions context(Object value) {
    Types.InternalOptions options = new Types.InternalOptions();
    options.context = value;
    return options;
  }

  /** The settled value of a promise, with the jobs it started run and its rejection re-thrown. */
  public static Object await(Object maybePromise) {
    Object result = maybePromise;
    if (result instanceof JsPromise promise) {
      EventLoop.global().drainMicrotasks();
      if (!promise.isFulfilled()) {
        throw JsThrow.of(promise.settledValue());
      }
      return promise.settledValue();
    }
    return result;
  }

  /** The validation error a promise rejects with, with the jobs it started run. */
  public static ValidationError awaitInvalid(Object maybePromise) {
    JsPromise promise = (JsPromise) maybePromise;
    EventLoop.global().drainMicrotasks();
    Object reason = promise.settledValue();
    assertTrue(reason instanceof ValidationError, "the validation rejected with " + reason);
    return (ValidationError) reason;
  }

  /** cast: the value the schema casts to, or the TypeError the cast throws. */
  public static Object cast(Ischema schema, Object value) {
    return schema.cast(value, new Types.InternalOptions());
  }

  /** cast with the options, the assert: false form the original reads the failed casts through. */
  public static Object cast(Ischema schema, Object value, Types.InternalOptions options) {
    return schema.cast(value, options);
  }

  /** The original's castAndShouldFail: the TypeError the cast throws for a value it cannot cast. */
  public static void castFails(Ischema schema, Object value) {
    Object thrown = assertThrows(RuntimeException.class, () -> schema.cast(value, new Types.InternalOptions()));
    assertTrue(thrown instanceof JsThrow || thrown instanceof ValidationError,
        "the cast threw " + thrown + ", not the TypeError the original reports");
    assertTrue(JsThrow.of(thrown).errorValue().name().equals("TypeError"),
        "the cast threw " + thrown + ", not a TypeError");
  }

  /** validateSync: the value the schema validates, or the ValidationError it throws. */
  public static Object validateSync(Ischema schema, Object value) {
    return schema.validateSync(value, new Types.InternalOptions());
  }

  /** The ValidationError the synchronous validation throws for an invalid value. */
  public static ValidationError validateSyncInvalid(Ischema schema, Object value) {
    Object thrown = assertThrows(RuntimeException.class,
        () -> schema.validateSync(value, new Types.InternalOptions()));
    // a validation error travels as the value a thrown value carries, as the command's responses read it
    Object error = thrown instanceof JsThrow jsThrow ? jsThrow.value() : thrown;
    assertTrue(error instanceof ValidationError, "the validation threw " + thrown);
    return (ValidationError) error;
  }

  /** isValidSync: whether the value validates. */
  public static boolean valid(Ischema schema, Object value) {
    return schema.isValidSync(value, new Types.InternalOptions());
  }

  /** isValidSync with the options: whether the value validates. */
  public static boolean valid(Ischema schema, Object value, Object options) {
    return schema.isValidSync(value, options instanceof Types.InternalOptions internal
        ? internal : new Types.InternalOptions());
  }

  /** validate: the value the schema validates, or the ValidationError it rejects with. */
  public static Object validate(Ischema schema, Object value) {
    return await(schema.validate(value, new Types.InternalOptions()));
  }

  /** validate with the options, or the ValidationError it rejects with. */
  public static Object validate(Ischema schema, Object value, Types.InternalOptions options) {
    return await(schema.validate(value, options));
  }

  /** The ValidationError the validation rejects with for an invalid value. */
  public static ValidationError validateInvalid(Ischema schema, Object value) {
    return awaitInvalid(schema.validate(value, new Types.InternalOptions()));
  }

  /** The ValidationError the validation with the options rejects with for an invalid value. */
  public static ValidationError validateInvalid(Ischema schema, Object value, Types.InternalOptions options) {
    return awaitInvalid(schema.validate(value, options));
  }

  /** validateSync with the options. */
  public static Object validateSync(Ischema schema, Object value, Types.InternalOptions options) {
    return schema.validateSync(value, options);
  }

  /** The messages of the errors a validation failed with, in order. */
  public static List<Object> messages(ValidationError error) {
    return error.errors();
  }

  /** The message of the error a validation failed with. */
  public static String message(ValidationError error) {
    return com.jquense.yup.js.Strings.jsToString(error.message());
  }

  /** assertJs: the value the library answers, comparing undefined and null as the runtime does. */
  public static void assertValue(Object expected, Object actual) {
    if (expected == null) {
      assertTrue(actual == null, "expected null but was " + actual);
      return;
    }
    if (expected == Undefined.VALUE) {
      assertTrue(actual == Undefined.VALUE, "expected undefined but was " + actual);
      return;
    }
    assertTrue(jsEquals(expected, actual), () -> describe(expected) + " != " + describe(actual));
  }

  /** assertEquals with the runtime's value comparison, for the objects and arrays the library answers. */
  public static void assertSameValue(Object expected, Object actual) {
    assertTrue(jsEquals(expected, actual), () -> describe(expected) + " != " + describe(actual));
  }

  /** The strict equality the runtime defines, structurally for the objects and arrays it carries. */
  public static boolean jsEquals(Object a, Object b) {
    if (a == b) {
      return true;
    }
    if (a instanceof JsDate date && b instanceof JsDate other) {
      // the original's expect(...).toEqual(new Date(...)) compares the time values
      return date.time() == other.time();
    }
    if (a instanceof JsObject || a instanceof JsArray || b instanceof JsObject || b instanceof JsArray) {
      return com.jquense.yup.js.Json.stringify(a).equals(com.jquense.yup.js.Json.stringify(b));
    }
    return a != null && a.equals(b);
  }

  /** The value as the tests name it in their failure messages. */
  public static String describe(Object value) {
    if (value == Undefined.VALUE) {
      return "undefined";
    }
    if (value == null) {
      return "null";
    }
    return com.jquense.yup.js.Json.stringify(value);
  }

  /** The test configuration of a test that always answers the given result, with its name and message. */
  public static Validation.TestConfig test(Object name, Object message, Object result) {
    return Validation.TestConfig.of(name, message,
        (com.jquense.yup.js.JsFunction) (self, args) -> result, Undefined.VALUE, false, false);
  }
}
