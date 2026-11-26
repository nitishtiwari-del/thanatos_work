/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.junit.jupiter.api.Assertions.fail;

import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.JSUndefined;
import org.yup.js.Jobs;
import org.yup.js.Json;

/** Helpers the tests share: values, promises and assertions. */
public final class TestSupport {
  public static final Object UNDEFINED = JSUndefined.VALUE;

  private TestSupport() {}

  /** An object of alternating keys and values. */
  public static JSObject obj(Object... keyValues) {
    JSObject out = new JSObject();
    for (int i = 0; i < keyValues.length; i += 2) out.put((String) keyValues[i], keyValues[i + 1]);
    return out;
  }

  public static JSArray arr(Object... values) {
    return JSArray.of(values);
  }

  /** Options from alternating keys and values. */
  public static Options options(Object... keyValues) {
    Options out = Options.empty();
    for (int i = 0; i < keyValues.length; i += 2) out.put((String) keyValues[i], keyValues[i + 1]);
    return out;
  }

  /** The value of a settled promise, running every job it waits for. */
  public static Object settle(JSPromise promise) {
    Jobs.run();
    if (promise.state() == JSPromise.PENDING) return fail("the promise never settled");
    if (promise.state() == JSPromise.REJECTED) {
      Object reason = promise.value();
      if (reason instanceof RuntimeException) throw (RuntimeException) reason;
      return fail("rejected with " + JS.toStr(reason));
    }
    return promise.value();
  }

  /** The error a rejected promise carries. */
  public static ValidationError rejection(JSPromise promise) {
    Jobs.run();
    assertEquals(JSPromise.REJECTED, promise.state(), "the promise was not rejected");
    Object reason = promise.value();
    assertTrue(reason instanceof ValidationError, "rejected with " + JS.toStr(reason));
    return (ValidationError) reason;
  }

  /** The validation error of a synchronous validation. */
  public static ValidationError invalid(ISchema schema, Object value, Options options) {
    return assertThrows(ValidationError.class, () -> schema.validateSync(value, options));
  }

  /** Compares values as JSON, which keeps the difference readable. */
  public static void assertValue(Object expected, Object actual) {
    assertEquals(Json.stringify(expected), Json.stringify(actual));
  }

  /** The messages of an error, in order. */
  public static String errors(ValidationError error) {
    return String.join("|", stringsOf(error.errors()));
  }

  private static java.util.List<String> stringsOf(JSArray array) {
    java.util.List<String> out = new java.util.ArrayList<>();
    for (Object item : array.toList()) out.add(JS.toStr(item));
    return out;
  }
}
