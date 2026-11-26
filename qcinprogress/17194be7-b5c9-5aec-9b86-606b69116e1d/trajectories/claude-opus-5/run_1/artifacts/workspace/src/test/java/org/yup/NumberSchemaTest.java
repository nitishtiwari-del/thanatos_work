/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.yup.TestSupport.invalid;
import static org.yup.TestSupport.settle;

import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSError;

/** Ported from test/number.ts. */
class NumberSchemaTest {
  private static final NumberSchema NUMBER = Yup.number();

  @Test
  void castsStringsAndBooleans() {
    assertEquals(5.0, NUMBER.cast("5", null));
    assertEquals(5.0, NUMBER.cast(" 5 ", null));
    assertEquals(5.0, NUMBER.cast("5.0", null));
    // Only strings go through the numeric conversion; parseFloat refuses the rest.
    assertThrows(JSError.class, () -> NUMBER.cast(Boolean.TRUE, null));
  }

  @Test
  void refusesValuesThatAreNotNumbers() {
    assertThrows(JSError.class, () -> NUMBER.cast("nope", null));
    assertThrows(JSError.class, () -> NUMBER.cast("", null));
    assertThrows(JSError.class, () -> NUMBER.cast(Double.NaN, null));
  }

  @Test
  void typeChecks() {
    assertTrue(NUMBER.isType(5.0));
    assertFalse(NUMBER.isType(Double.NaN));
    assertFalse(NUMBER.isType("5"));
    assertTrue(NUMBER.nullable().isType(null));
  }

  @Test
  void bounds() {
    assertEquals("this must be greater than or equal to 5",
        JS.toStr(invalid(NUMBER.min(5.0), 4.0, null).jsMessage()));
    assertEquals("this must be less than or equal to 5",
        JS.toStr(invalid(NUMBER.max(5.0), 6.0, null).jsMessage()));
    assertEquals("this must be less than 5",
        JS.toStr(invalid(NUMBER.lessThan(5.0), 5.0, null).jsMessage()));
    assertEquals("this must be greater than 5",
        JS.toStr(invalid(NUMBER.moreThan(5.0), 5.0, null).jsMessage()));
    assertEquals("this must be a positive number",
        JS.toStr(invalid(NUMBER.positive(), 0.0, null).jsMessage()));
    assertEquals("this must be a negative number",
        JS.toStr(invalid(NUMBER.negative(), 0.0, null).jsMessage()));
    assertEquals("this must be an integer",
        JS.toStr(invalid(NUMBER.integer(), 1.5, null).jsMessage()));
  }

  @Test
  void truncateAndRound() {
    assertEquals(5.0, NUMBER.truncate().cast("5.6", null));
    assertEquals(6.0, NUMBER.round().cast("5.6", null));
    assertEquals(6.0, NUMBER.round("ceil").cast("5.1", null));
    assertEquals(5.0, NUMBER.round("floor").cast("5.9", null));
    assertEquals(5.0, NUMBER.round("trunc").cast("5.9", null));
    // Math.round rounds a half towards positive infinity.
    assertEquals(-1.0, NUMBER.round().cast(-1.5, null));
  }

  @Test
  void roundRefusesOtherMethods() {
    JSError error = assertThrows(JSError.class, () -> NUMBER.round("nope"));
    assertEquals("Only valid options for round() are: ceil, floor, round, trunc",
        error.jsMessage());
  }

  @Test
  void minAndMaxResolveReferences() {
    Schema schema = Yup.object(TestSupport.obj(
        "min", Yup.number(),
        "max", Yup.number().min(new Reference("min"))));
    assertEquals(Boolean.TRUE,
        settle(schema.isValid(TestSupport.obj("min", 1.0, "max", 2.0), null)));
    assertEquals(Boolean.FALSE,
        settle(schema.isValid(TestSupport.obj("min", 3.0, "max", 2.0), null)));
  }

  @Test
  void keepsTheWayJavaScriptPrintsNumbers() {
    assertEquals("1e+21", JS.toStr(Yup.string().cast(1e21, null)));
    assertEquals("1e-7", JS.toStr(Yup.string().cast(1e-7, null)));
    assertEquals("0.1", JS.toStr(Yup.string().cast(0.1, null)));
    assertEquals("5e-324", JS.toStr(Yup.string().cast(Double.MIN_VALUE, null)));
  }
}
