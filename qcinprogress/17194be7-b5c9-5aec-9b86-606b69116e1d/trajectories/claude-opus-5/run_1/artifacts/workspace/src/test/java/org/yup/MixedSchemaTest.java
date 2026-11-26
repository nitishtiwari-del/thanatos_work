/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.yup.TestSupport.UNDEFINED;
import static org.yup.TestSupport.arr;
import static org.yup.TestSupport.assertValue;
import static org.yup.TestSupport.errors;
import static org.yup.TestSupport.invalid;
import static org.yup.TestSupport.obj;
import static org.yup.TestSupport.options;
import static org.yup.TestSupport.settle;

import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;

/** Ported from test/mixed.ts: the behaviour every schema shares. */
class MixedSchemaTest {
  @Test
  void isNotNullableByDefault() {
    assertEquals(Boolean.FALSE, settle(Yup.mixed().isValid(null, null)));
    assertEquals(Boolean.TRUE, settle(Yup.mixed().nullable().isValid(null, null)));
  }

  @Test
  void castReturnsTheDefaultForUndefined() {
    Schema schema = (Schema) Yup.mixed().defaultMethod("hello");
    assertEquals("hello", schema.cast(UNDEFINED, null));
  }

  @Test
  void getDefaultReturnsTheDefault() {
    Schema schema = (Schema) Yup.string().defaultMethod("hi");
    assertEquals("hi", schema.getDefault(Options.empty()));
    assertEquals("hi", schema.getDefault(null));
  }

  @Test
  void getDefaultUsesTheContext() {
    Schema schema = Yup.string().when("$foo", obj(
        "is", "greet",
        "then", JSFunction.of("", (self, args) ->
            ((Schema) JSFunction.arg(args, 0)).defaultMethod("hi"))));
    assertEquals("hi", schema.getDefault(options("context", obj("foo", "greet"))));
  }

  @Test
  void usesTheCheckOfTheMixedFactory() {
    MixedSchema schema = Yup.mixed(JSFunction.of("",
        (self, args) -> JSFunction.arg(args, 0) instanceof String));
    assertFalse(schema.isType(1.0));
    assertTrue(schema.isType("foo"));
    ValidationError error = invalid(schema, 1.0, null);
    assertEquals("this must match the configured type. The validated value was: `1`.",
        JS.toStr(error.jsMessage()));
  }

  @Test
  void typeAndCheckOfTheMixedFactory() {
    MixedSchema schema = Yup.mixed(obj("type", "string",
        "check", JSFunction.of("", (self, args) -> JSFunction.arg(args, 0) instanceof String)));
    assertEquals("string", schema.typeValue());
    ValidationError error = invalid(schema, 1.0, null);
    assertEquals("this must be a `string` type, but the final value was: `1`.",
        JS.toStr(error.jsMessage()));
  }

  @Test
  void schemasAreImmutable() {
    Schema one = Yup.mixed();
    Schema two = one.defaultMethod("hi") instanceof Schema
        ? (Schema) one.defaultMethod("hi") : null;
    assertEquals(UNDEFINED, one.getDefault(null));
    assertEquals("hi", two.getDefault(null));
    assertSame(one.typeValue(), two.typeValue());
  }

  @Test
  void concatCombinesTestsAndSpecs() {
    Schema base = Yup.string().required();
    Schema combined = base.concat(Yup.string().notRequired());
    assertEquals(Boolean.TRUE, settle(combined.isValid(UNDEFINED, null)));
    assertEquals(Boolean.FALSE, settle(base.isValid(UNDEFINED, null)));
  }

  @Test
  void concatRefusesOtherTypes() {
    JSError error = assertThrows(JSError.class, () -> Yup.string().concat(Yup.number()));
    assertEquals("You cannot `concat()` schema's of different types: string and number",
        error.jsMessage());
  }

  @Test
  void oneOfAndNotOneOf() {
    Schema schema = Yup.mixed().oneOf(arr("a", "b"));
    assertEquals(Boolean.TRUE, settle(schema.isValid("a", null)));
    ValidationError error = invalid(schema, "c", null);
    assertEquals("this must be one of the following values: a, b", JS.toStr(error.jsMessage()));

    Schema not = Yup.mixed().notOneOf(arr("a"));
    assertEquals("this must not be one of the following values: a",
        JS.toStr(invalid(not, "a", null).jsMessage()));
    assertEquals(Boolean.TRUE, settle(not.isValid("b", null)));
  }

  @Test
  void oneOfResolvesReferences() {
    Schema schema = Yup.object(obj(
        "a", Yup.string(),
        "b", Yup.string().oneOf(arr(new Reference("a")))));
    assertEquals(Boolean.TRUE, settle(schema.isValid(obj("a", "x", "b", "x"), null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid(obj("a", "x", "b", "y"), null)));
  }

  @Test
  void testsRunInOrderAndCollectEveryError() {
    Schema schema = Yup.string()
        .test(obj("name", "a", "message", "first", "test",
            JSFunction.of("", (self, args) -> Boolean.FALSE)))
        .test(obj("name", "b", "message", "second", "test",
            JSFunction.of("", (self, args) -> Boolean.FALSE)));
    ValidationError error = invalid(schema, "x", options("abortEarly", Boolean.FALSE));
    assertEquals("first|second", errors(error));
    assertEquals("2 errors occurred", JS.toStr(error.jsMessage()));
  }

  @Test
  void exclusiveTestsReplaceEachOther() {
    JSObject first = obj("name", "x", "exclusive", Boolean.TRUE, "message", "one", "test",
        JSFunction.of("", (self, args) -> Boolean.FALSE));
    JSObject second = obj("name", "x", "exclusive", Boolean.TRUE, "message", "two", "test",
        JSFunction.of("", (self, args) -> Boolean.FALSE));
    Schema schema = Yup.mixed().test(first).test(second);
    assertEquals("two", errors(invalid(schema, "a", options("abortEarly", Boolean.FALSE))));
  }

  @Test
  void transformsRunInOrder() {
    Schema schema = Yup.mixed()
        .transform(JSFunction.of("", (self, args) ->
            JS.toStr(JSFunction.arg(args, 0)) + "-one"))
        .transform(JSFunction.of("", (self, args) ->
            JS.toStr(JSFunction.arg(args, 0)) + "-two"));
    assertEquals("x-one-two", schema.cast("x", null));
  }

  @Test
  void strictSkipsTheCast() {
    Schema schema = Yup.string().strict();
    assertEquals(Boolean.FALSE, settle(schema.isValid(5.0, null)));
    assertEquals(Boolean.TRUE, settle(Yup.string().isValid(5.0, null)));
  }

  @Test
  void whenChoosesASchema() {
    Schema schema = Yup.object(obj(
        "a", Yup.bool(),
        "b", Yup.string().when("a", obj(
            "is", Boolean.TRUE,
            "then", JSFunction.of("", (self, args) ->
                ((Schema) JSFunction.arg(args, 0)).required())))));
    assertEquals(Boolean.FALSE, settle(schema.isValid(obj("a", Boolean.TRUE), null)));
    assertEquals(Boolean.TRUE, settle(schema.isValid(obj("a", Boolean.FALSE), null)));
  }

  @Test
  void whenRequiresThenOrOtherwise() {
    JSError error = assertThrows(JSError.class,
        () -> Yup.string().when("a", obj("is", Boolean.TRUE)));
    assertEquals("either `then:` or `otherwise:` is required for `when()` conditions",
        error.jsMessage());
  }

  @Test
  void describeTellsEverythingAboutTheSchema() {
    Schema schema = (Schema) Yup.string().min(2.0).label("Name").meta(obj("hint", "short"));
    JSObject description = (JSObject) schema.describe(null);
    assertEquals("string", description.get("type"));
    assertEquals("Name", description.get("label"));
    assertValue(obj("hint", "short"), description.get("meta"));
    assertValue(arr(obj("name", "min", "params", obj("min", 2.0))), description.get("tests"));
  }

  @Test
  void stripRemovesTheFieldFromAnObject() {
    Schema schema = Yup.object(obj("a", Yup.string().strip(), "b", Yup.string()));
    assertValue(obj("b", "y"), schema.cast(obj("a", "x", "b", "y"), null));
  }

  @Test
  void castThrowsWhenTheValueDoesNotFit() {
    JSError error = assertThrows(JSError.class, () -> Yup.number().cast("nope", null));
    assertTrue(JS.toStr(error.jsMessage()).startsWith(
        "The value of field could not be cast to a value that satisfies the schema type:"
            + " \"number\"."));
  }

  @Test
  void validateAtWalksIntoTheValue() {
    Schema schema = Yup.object(obj("list", Yup.array(Yup.object(obj("a", Yup.string().min(3.0))))));
    JSObject value = obj("list", arr(obj("a", "x")));
    ValidationError error = assertThrows(ValidationError.class,
        () -> schema.validateSyncAt("list[0].a", value, null));
    assertEquals("list[0].a must be at least 3 characters", JS.toStr(error.jsMessage()));
  }
}
