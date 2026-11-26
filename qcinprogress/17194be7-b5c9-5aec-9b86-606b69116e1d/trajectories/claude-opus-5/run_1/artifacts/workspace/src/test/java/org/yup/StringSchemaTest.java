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
import static org.yup.TestSupport.invalid;
import static org.yup.TestSupport.obj;
import static org.yup.TestSupport.settle;

import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSDate;
import org.yup.js.JSRegExp;

/** Ported from test/string.ts. */
class StringSchemaTest {
  private static final StringSchema STRING = Yup.string();

  @Test
  void castsToString() {
    assertEquals("5", STRING.cast(5.0, null));
    assertEquals("true", STRING.cast(Boolean.TRUE, null));
    // The coercion calls toString(), which is not the ISO form of a date.
    assertEquals("Thu Jan 01 1970 00:00:00 GMT+0000 (Coordinated Universal Time)",
        STRING.cast(JSDate.ofTime(0), null));
    assertEquals("", STRING.cast("", null));
  }

  @Test
  void leavesObjectsAndArraysAlone() {
    Options lenient = Options.empty().with("assert", Boolean.FALSE);
    assertValue(obj("a", 1.0), STRING.cast(obj("a", 1.0), lenient));
    assertValue(arr("a"), STRING.cast(arr("a"), lenient));
  }

  @Test
  void typeChecks() {
    assertTrue(STRING.isType("5"));
    assertFalse(STRING.isType(5.0));
    assertFalse(STRING.isType(null));
    assertTrue(STRING.nullable().isType(null));
  }

  @Test
  void requiredRejectsTheEmptyString() {
    Schema schema = STRING.required();
    assertEquals(Boolean.FALSE, settle(schema.isValid("", null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid(UNDEFINED, null)));
    assertEquals(Boolean.TRUE, settle(schema.isValid("a", null)));
  }

  @Test
  void notRequiredDropsTheRequiredTest() {
    Schema schema = STRING.required().notRequired();
    assertEquals(Boolean.TRUE, settle(schema.isValid("", null)));
    assertEquals(Boolean.TRUE, settle(schema.isValid(UNDEFINED, null)));
  }

  @Test
  void lengthMinAndMax() {
    assertEquals("this must be exactly 3 characters",
        JS.toStr(invalid(STRING.length(3.0), "ab", null).jsMessage()));
    assertEquals("this must be at least 3 characters",
        JS.toStr(invalid(STRING.min(3.0), "ab", null).jsMessage()));
    assertEquals("this must be at most 1 characters",
        JS.toStr(invalid(STRING.max(1.0), "ab", null).jsMessage()));
  }

  @Test
  void matches() {
    Schema schema = STRING.matches(JSRegExp.of("^a+$", ""));
    assertEquals(Boolean.TRUE, settle(schema.isValid("aa", null)));
    assertEquals("this must match the following: \"/^a+$/\"",
        JS.toStr(invalid(schema, "b", null).jsMessage()));
    assertEquals(Boolean.FALSE, settle(schema.isValid("", null)));
    Schema excluding = STRING.matches(JSRegExp.of("^a+$", ""),
        obj("excludeEmptyString", Boolean.TRUE));
    assertEquals(Boolean.TRUE, settle(excluding.isValid("", null)));
  }

  @Test
  void email() {
    Schema schema = STRING.email();
    assertEquals(Boolean.TRUE, settle(schema.isValid("name@example.com", null)));
    assertEquals(Boolean.TRUE, settle(schema.isValid("", null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid("name@@example.com", null)));
    assertEquals("this must be a valid email",
        JS.toStr(invalid(schema, "nope", null).jsMessage()));
  }

  @Test
  void url() {
    Schema schema = STRING.url();
    assertEquals(Boolean.TRUE, settle(schema.isValid("http://example.com", null)));
    assertEquals(Boolean.TRUE, settle(schema.isValid("//example.com/a?b#c", null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid("example", null)));
  }

  @Test
  void uuid() {
    Schema schema = STRING.uuid();
    assertEquals(Boolean.TRUE,
        settle(schema.isValid("123e4567-e89b-12d3-a456-426614174000", null)));
    assertEquals(Boolean.TRUE,
        settle(schema.isValid("00000000-0000-0000-0000-000000000000", null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid("", null)));
  }

  @Test
  void datetime() {
    Schema schema = STRING.datetime();
    assertEquals(Boolean.TRUE, settle(schema.isValid("2016-01-01T10:20:30Z", null)));
    assertEquals("this must be a valid ISO date-time with UTC \"Z\" timezone",
        JS.toStr(invalid(schema, "2016-01-01T10:20:30+05:00", null).jsMessage()));
    Schema offsets = STRING.datetime(obj("allowOffset", Boolean.TRUE));
    assertEquals(Boolean.TRUE, settle(offsets.isValid("2016-01-01T10:20:30+05:00", null)));
    Schema precise = STRING.datetime(obj("precision", 3.0));
    assertEquals(Boolean.TRUE, settle(precise.isValid("2016-01-01T10:20:30.123Z", null)));
    assertEquals("this must be a valid ISO date-time with a sub-second precision of exactly 3"
        + " digits", JS.toStr(invalid(precise, "2016-01-01T10:20:30Z", null).jsMessage()));
  }

  @Test
  void trimLowercaseAndUppercase() {
    assertEquals("ab", STRING.trim().cast(" ab ", null));
    assertEquals("this must be a trimmed string",
        JS.toStr(invalid(STRING.trim().strict(), " ab ", null).jsMessage()));
    assertEquals("ab", STRING.lowercase().cast("AB", null));
    assertEquals("AB", STRING.uppercase().cast("ab", null));
    assertEquals("this must be a lowercase string",
        JS.toStr(invalid(STRING.lowercase().strict(), "AB", null).jsMessage()));
  }

  @Test
  void ensureTurnsAbsentValuesIntoTheEmptyString() {
    Schema schema = STRING.ensure();
    assertEquals("", schema.cast(UNDEFINED, null));
    assertEquals("", schema.cast(null, null));
    assertEquals("a", schema.cast("a", null));
  }

  @Test
  void casePreservesUnicode() {
    assertEquals("STRASSE", STRING.uppercase().cast("stra\u00dfe", null));
    assertEquals("i\u0307", STRING.lowercase().cast("\u0130", null));
    assertEquals(2, JS.toStr(STRING.cast("\ud83d\ude00", null)).length());
  }
}
