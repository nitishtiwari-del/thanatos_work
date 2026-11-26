/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.yup.TestSupport.UNDEFINED;
import static org.yup.TestSupport.arr;
import static org.yup.TestSupport.assertValue;
import static org.yup.TestSupport.errors;
import static org.yup.TestSupport.invalid;
import static org.yup.TestSupport.obj;
import static org.yup.TestSupport.options;
import static org.yup.TestSupport.settle;

import java.util.Arrays;
import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSObject;

/** Ported from test/object.ts. */
class ObjectSchemaTest {
  private static ObjectSchema user() {
    return Yup.object(obj(
        "name", Yup.string().required(),
        "age", Yup.number().min(0.0)));
  }

  @Test
  void castsEveryField() {
    // The fields come out in the order the dependency sort gives them.
    assertValue(obj("age", 24.0, "name", "jim"),
        user().cast(obj("name", "jim", "age", "24"), null));
  }

  @Test
  void keepsUnknownKeysUnlessToldOtherwise() {
    assertValue(obj("name", "jim", "extra", 1.0),
        user().cast(obj("name", "jim", "extra", 1.0), null));
    assertValue(obj("name", "jim"),
        user().cast(obj("name", "jim", "extra", 1.0), options("stripUnknown", Boolean.TRUE)));
    assertValue(obj("name", "jim"),
        user().stripUnknown().cast(obj("name", "jim", "extra", 1.0), null));
  }

  @Test
  void noUnknownAndExactReportUnknownKeys() {
    // noUnknown also strips, so the unknown key only reaches the test of a strict validation.
    assertEquals("this field has unspecified keys: extra",
        JS.toStr(invalid(user().noUnknown(), obj("name", "jim", "extra", 1.0),
            options("strict", Boolean.TRUE)).jsMessage()));
    assertEquals("this object contains unknown properties: extra",
        JS.toStr(invalid(user().exact(), obj("name", "jim", "extra", 1.0), null).jsMessage()));
    assertEquals(Boolean.TRUE,
        settle(user().unknown().isValid(obj("name", "jim", "extra", 1.0), null)));
  }

  @Test
  void defaultIsBuiltFromTheFields() {
    assertValue(obj("name", UNDEFINED, "age", UNDEFINED), user().getDefault(null));
    Schema withDefault = (Schema) Yup.object(obj("name", Yup.string().defaultMethod("jim")));
    assertValue(obj("name", "jim"), withDefault.getDefault(null));
    assertEquals(UNDEFINED, Yup.object().getDefault(null));
  }

  @Test
  void errorsFollowTheOrderOfTheFields() {
    Schema schema = Yup.object(obj(
        "a", Yup.string().required(),
        "b", Yup.string().required(),
        "c", Yup.string().required()));
    ValidationError error = invalid(schema, obj(), options("abortEarly", Boolean.FALSE));
    assertEquals("a is a required field|b is a required field|c is a required field",
        errors(error));
  }

  @Test
  void fieldsAreOrderedByTheirDependencies() {
    ObjectSchema schema = Yup.object(obj(
        "b", Yup.string().when("a", obj(
            "is", "x",
            "then", org.yup.js.JSFunction.of("", (self, args) ->
                ((Schema) org.yup.js.JSFunction.arg(args, 0)).required()))),
        "a", Yup.string()));
    assertEquals(Arrays.asList("a", "b"), schema.nodes());
  }

  @Test
  void pickOmitAndPartial() {
    ObjectSchema schema = user();
    assertValue(arr("name"), arr(((ObjectSchema) schema.pick(arr("name"))).fields().keys()
        .toArray()[0]));
    assertEquals(Boolean.TRUE,
        settle(schema.omit(arr("name")).isValid(obj("age", 1.0), null)));
    assertEquals(Boolean.TRUE, settle(schema.partial().isValid(obj(), null)));
  }

  @Test
  void shapeAddsFields() {
    ObjectSchema schema = (ObjectSchema) user().shape(obj("extra", Yup.string().required()));
    assertEquals("extra is a required field",
        JS.toStr(invalid(schema, obj("name", "x"), null).jsMessage()));
  }

  @Test
  void fromMovesAField() {
    Schema schema = Yup.object(obj("b", Yup.string())).from("a", "b");
    assertValue(obj("b", "x"), schema.cast(obj("a", "x"), null));
    Schema aliased = Yup.object(obj("b", Yup.string())).from("a", "b", Boolean.TRUE);
    assertValue(obj("a", "x", "b", "x"), aliased.cast(obj("a", "x"), null));
  }

  @Test
  void jsonParsesAString() {
    Schema schema = Yup.object(obj("a", Yup.string())).json();
    assertValue(obj("a", "x"), schema.cast("{\"a\":\"x\"}", null));
    assertEquals("not json", schema.cast("not json", options("assert", Boolean.FALSE)));
  }

  @Test
  void keyTransforms() {
    Schema camel = Yup.object().camelCase();
    assertValue(obj("firstName", 1.0), camel.cast(obj("first_name", 1.0), null));
    Schema snake = Yup.object().snakeCase();
    assertValue(obj("first_name", 1.0), snake.cast(obj("firstName", 1.0), null));
    Schema constant = Yup.object().constantCase();
    assertValue(obj("FIRST_NAME", 1.0), constant.cast(obj("firstName", 1.0), null));
  }

  @Test
  void integerKeysComeFirstInPropertyOrder() {
    JSObject value = obj("2", "a", "b", "c", "1", "d");
    assertEquals(Arrays.asList("1", "2", "b"), value.keys());
  }

  @Test
  void nestedObjectsReportNestedPaths() {
    Schema schema = Yup.object(obj("nested", Yup.object(obj("a", Yup.string().required()))));
    assertEquals("nested.a is a required field",
        JS.toStr(invalid(schema, obj("nested", obj()), null).jsMessage()));
  }

  @Test
  void recursiveFalseSkipsTheFields() {
    Schema schema = Yup.object(obj("a", Yup.string().required()));
    assertEquals(Boolean.TRUE,
        settle(schema.isValid(obj(), options("recursive", Boolean.FALSE))));
  }

  @Test
  void typeChecks() {
    ObjectSchema schema = Yup.object();
    assertTrue(schema.isType(obj()));
    assertFalse(schema.isType(arr()));
    assertFalse(schema.isType("{}"));
    assertFalse(schema.isType(null));
    assertTrue(schema.nullable().isType(null));
  }

  @Test
  void describeIncludesTheFields() {
    JSObject description = (JSObject) user().describe(null);
    JSObject fields = (JSObject) description.get("fields");
    assertEquals(Arrays.asList("name", "age"), fields.keys());
    assertEquals("string", JS.get(fields.get("name"), "type"));
  }
}
