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

import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSArray;

/** Ported from test/array.ts and test/tuple.ts. */
class ArrayAndTupleSchemaTest {
  @Test
  void castsEveryElement() {
    ArraySchema schema = Yup.array(Yup.number());
    assertValue(arr(1.0, 2.0), schema.cast(arr("1", "2"), null));
    assertValue(arr(), schema.cast(arr(), null));
  }

  @Test
  void aFailedCastReturnsTheInput() {
    assertEquals("nope", Yup.array(Yup.number()).cast("nope", options("assert", Boolean.FALSE)));
  }

  @Test
  void emptySlotsStayEmpty() {
    JSArray sparse = new JSArray(3);
    sparse.set(0, "1");
    sparse.set(2, "3");
    JSArray result = (JSArray) Yup.array(Yup.string()).cast(sparse, null);
    assertFalse(result.hasIndex(1));
    assertEquals("1", result.get(0));
  }

  @Test
  void emptySlotsAreStillValidated() {
    Schema schema = Yup.array(Yup.string().required());
    JSArray sparse = new JSArray(2);
    sparse.set(0, "a");
    ValidationError error = invalid(schema, sparse, options("abortEarly", Boolean.FALSE));
    assertEquals("[1] is a required field", errors(error));
  }

  @Test
  void lengthBounds() {
    assertEquals("this field must have at least 2 items",
        JS.toStr(invalid(Yup.array(Yup.string()).min(2.0), arr("a"), null).jsMessage()));
    assertEquals("this field must have less than or equal to 1 items",
        JS.toStr(invalid(Yup.array(Yup.string()).max(1.0), arr("a", "b"), null).jsMessage()));
    assertEquals("this must have 2 items",
        JS.toStr(invalid(Yup.array(Yup.string()).length(2.0), arr("a"), null).jsMessage()));
  }

  @Test
  void ensureAndCompact() {
    Schema ensure = Yup.array(Yup.string()).ensure();
    assertValue(arr(), ensure.cast(null, null));
    assertValue(arr("a"), ensure.cast("a", null));
    Schema compact = Yup.array(Yup.string()).compact();
    assertValue(arr("a"), compact.cast(arr("a", ""), null));
  }

  @Test
  void ofRefusesSomethingThatIsNotASchema() {
    org.yup.js.JSError error =
        org.junit.jupiter.api.Assertions.assertThrows(org.yup.js.JSError.class,
            () -> Yup.array().of(5.0));
    assertEquals("`array.of()` sub-schema must be a valid yup schema not: 5", error.jsMessage());
  }

  @Test
  void elementErrorsCarryTheirIndex() {
    Schema schema = Yup.array(Yup.string().min(2.0));
    ValidationError error = invalid(schema, arr("a", "bb", "c"),
        options("abortEarly", Boolean.FALSE));
    assertEquals("[0] must be at least 2 characters|[2] must be at least 2 characters",
        errors(error));
  }

  @Test
  void jsonParsesAString() {
    Schema schema = Yup.array(Yup.string()).json();
    assertValue(arr("a"), schema.cast("[\"a\"]", null));
  }

  @Test
  void describeIncludesTheElementSchema() {
    Object description = Yup.array(Yup.string()).describe(null);
    assertEquals("string", JS.get(JS.get(description, "innerType"), "type"));
  }

  @Test
  void tupleCastsEveryPosition() {
    TupleSchema schema = Yup.tuple(arr(Yup.number(), Yup.number()));
    assertValue(arr(4.0, 5.0), schema.cast(arr("4", "5"), null));
    assertValue(arr("4", "5", "false"),
        Yup.tuple(arr(Yup.string(), Yup.string(), Yup.string()))
            .cast(arr("4", 5.0, Boolean.FALSE), null));
  }

  @Test
  void tupleTypeChecksTheLength() {
    TupleSchema schema = Yup.tuple(arr(Yup.number()));
    assertTrue(schema.isType(arr(1.0)));
    assertFalse(schema.isType(arr(1.0, 2.0)));
    assertFalse(schema.isType(obj()));
    assertFalse(schema.isType(null));
    assertTrue(schema.nullable().isType(null));
  }

  @Test
  void tupleReportsTooFewAndTooManyItems() {
    TupleSchema schema = Yup.tuple(arr(Yup.string(), Yup.number()));
    // printValue writes an array over several lines, as JSON.stringify with an indent does.
    assertEquals("this tuple value has too few items, expected a length of 2 but got 1 for"
        + " value: `[\n  \"\\\"a\\\"\"\n]`",
        JS.toStr(invalid(schema, arr("a"), null).jsMessage()));
    assertEquals("this tuple value has too many items, expected a length of 2 but got 3 for"
            + " value: `[\n  \"\\\"a\\\"\",\n  \"1\",\n  \"2\"\n]`",
        JS.toStr(invalid(schema, arr("a", 1.0, 2.0), null).jsMessage()));
  }

  @Test
  void tupleValidatesEveryPosition() {
    TupleSchema schema = Yup.tuple(arr(Yup.string().min(2.0), Yup.number().min(10.0)));
    ValidationError error = invalid(schema, arr("a", 1.0), options("abortEarly", Boolean.FALSE));
    assertEquals("[0] must be at least 2 characters|[1] must be greater than or equal to 10",
        errors(error));
  }

  @Test
  void tupleDefault() {
    assertEquals(UNDEFINED, Yup.tuple(arr(Yup.number())).getDefault(null));
    Schema withDefault = (Schema) Yup.tuple(arr(Yup.number())).defaultMethod(arr(1.0));
    assertValue(arr(1.0), withDefault.getDefault(null));
  }

  @Test
  void tuplePassesOptionsToItsElements() {
    Schema schema = Yup.tuple(arr(Yup.object(obj("name", Yup.string()))));
    assertValue(arr(obj("name", "john")),
        schema.cast(arr(obj("id", 1.0, "name", "john")), options("stripUnknown", Boolean.TRUE)));
  }
}
