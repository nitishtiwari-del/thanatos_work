/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.yup.TestSupport.UNDEFINED;
import static org.yup.TestSupport.arr;
import static org.yup.TestSupport.assertValue;
import static org.yup.TestSupport.errors;
import static org.yup.TestSupport.obj;
import static org.yup.TestSupport.options;
import static org.yup.TestSupport.rejection;
import static org.yup.TestSupport.settle;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.Jobs;

/** Ported from test/lazy.ts, test/ValidationError.ts, test/setLocale.ts and standardSchema.ts. */
class LazyAndErrorTest {
  @AfterEach
  void restoreLocale() {
    Locale.MIXED.put("required", "${path} is a required field");
    Locale.STRING.put("min", "${path} must be at least ${min} characters");
    Jobs.reset();
  }

  private static Lazy byType() {
    return Yup.lazy(JSFunction.of("", (self, args) -> {
      Object value = JSFunction.arg(args, 0);
      return value instanceof String ? Yup.string().min(2.0) : Yup.number().min(2.0);
    }));
  }

  @Test
  void lazyChoosesTheSchemaFromTheValue() {
    Lazy schema = byType();
    assertEquals("lazy", schema.typeValue());
    assertEquals(Boolean.TRUE, settle(schema.isValid("ab", null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid("a", null)));
    assertEquals(Boolean.TRUE, settle(schema.isValid(3.0, null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid(1.0, null)));
  }

  @Test
  void lazyRefusesABuilderThatDoesNotReturnASchema() {
    Lazy schema = Yup.lazy(JSFunction.of("", (self, args) -> 5.0));
    JSError error = assertThrows(JSError.class, () -> schema.cast("a", null));
    assertEquals("lazy() functions must return a valid schema", error.jsMessage());
  }

  @Test
  void lazyDescribesItselfWithoutOptions() {
    assertValue(obj("type", "lazy", "meta", UNDEFINED, "label", UNDEFINED),
        byType().describe(null));
    assertEquals("string", JS.get(byType().describe(options("value", "ab")), "type"));
  }

  @Test
  void lazyKeepsMetadata() {
    Lazy schema = (Lazy) byType().meta(obj("a", 1.0));
    assertValue(obj("a", 1.0), schema.metaOf());
    assertEquals(UNDEFINED, byType().metaOf());
  }

  @Test
  void lazyInsideAnObject() {
    Schema schema = Yup.object(obj("a", byType()));
    assertEquals(Boolean.TRUE, settle(schema.isValid(obj("a", "ab"), null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid(obj("a", "a"), null)));
  }

  @Test
  void validationErrorCollectsMessagesAndInnerErrors() {
    ValidationError one = new ValidationError("first", 1.0, "a", "t", UNDEFINED);
    ValidationError two = new ValidationError("second", 2.0, "b", "t", UNDEFINED);
    ValidationError both = new ValidationError(arr(one, two), UNDEFINED, UNDEFINED, UNDEFINED,
        UNDEFINED);
    assertEquals("first|second", errors(both));
    assertEquals("2 errors occurred", JS.toStr(both.jsMessage()));
    assertEquals(2, both.inner().length());
  }

  @Test
  void validationErrorWithoutAStackIsNotAnError() {
    ValidationError error = new ValidationError("x", 1.0, "p", "t", Boolean.TRUE);
    assertFalse(error.isNativeError());
    assertTrue(ValidationError.isError(error));
    assertTrue(new ValidationError("x").isNativeError());
  }

  @Test
  void formatErrorFillsInTheParameters() {
    assertEquals("p must be at least 2 characters",
        ValidationError.formatError("${path} must be at least ${min} characters",
            obj("path", "p", "min", 2.0)));
    assertEquals("this is odd", ValidationError.formatError("${path} is odd", obj()));
    assertEquals("L is odd",
        ValidationError.formatError("${path} is odd", obj("path", "p", "label", "L")));
    assertEquals("undefined", ValidationError.formatError("${nope}", obj()));
  }

  @Test
  void formatErrorCallsAMessageFunction() {
    Object message = JSFunction.of("", (self, args) ->
        "path=" + JS.toStr(JS.get(JSFunction.arg(args, 0), "path")));
    assertEquals("path=p", ValidationError.formatError(message, obj("path", "p")));
  }

  @Test
  void setLocaleReplacesMessages() {
    Locale.setLocale(obj("mixed", obj("required", "NEEDED ${path}")));
    assertEquals("NEEDED this",
        JS.toStr(TestSupport.invalid(Yup.string().required(), UNDEFINED, null).jsMessage()));
  }

  @Test
  void setLocaleAcceptsFunctions() {
    Locale.setLocale(obj("string", obj("min",
        JSFunction.of("", (self, args) -> "SHORT"))));
    assertEquals("SHORT",
        JS.toStr(TestSupport.invalid(Yup.string().min(3.0), "a", null).jsMessage()));
  }

  @Test
  void standardValidateAnswersValuesAndIssues() {
    JSObject standard = Yup.string().min(2.0).standard();
    assertEquals(1.0, standard.get("version"));
    assertEquals("yup", standard.get("vendor"));
    JSPromise ok = (JSPromise) JS.call(standard.get("validate"), "validate", standard, "ab");
    assertValue(obj("value", "ab"), settle(ok));

    JSObject nested = Yup.object(obj("a", Yup.string().min(2.0))).standard();
    JSPromise bad = (JSPromise) JS.call(nested.get("validate"), "validate", nested,
        obj("a", "x"));
    assertValue(obj("issues", arr(obj("message", "a must be at least 2 characters",
        "path", arr("a")))), settle(bad));
  }

  @Test
  void asynchronousTestsSettleInJobOrder() {
    Schema schema = Yup.string()
        .test(obj("name", "slow", "message", "slow", "test", async(3, Boolean.FALSE)))
        .test(obj("name", "fast", "message", "fast", "test", async(1, Boolean.FALSE)));
    ValidationError error = rejection(schema.validate("x",
        options("abortEarly", Boolean.FALSE)));
    assertEquals("fast|slow", errors(error));
  }

  @Test
  void aSynchronousValidationRefusesAPromise() {
    Schema schema = Yup.string()
        .test(obj("name", "t", "message", "m", "test", async(0, Boolean.TRUE)));
    JSError error = assertThrows(JSError.class, () -> schema.validateSync("x", null));
    assertEquals("Validation test of type: \"t\" returned a Promise during a synchronous"
        + " validate. This test will finish after the validate call has returned",
        error.jsMessage());
  }

  /** A test function that answers after a number of promise jobs. */
  private static JSFunction async(int ticks, Object result) {
    return JSFunction.of("", (self, args) -> {
      JSPromise promise = JSPromise.resolved(UNDEFINED);
      for (int i = 0; i < ticks; i++) promise = promise.then(value -> UNDEFINED);
      return promise.then(value -> result);
    });
  }
}
