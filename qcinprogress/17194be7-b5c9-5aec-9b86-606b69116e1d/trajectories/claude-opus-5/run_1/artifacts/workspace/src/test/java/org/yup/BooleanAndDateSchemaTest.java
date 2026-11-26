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
import static org.yup.TestSupport.invalid;
import static org.yup.TestSupport.obj;
import static org.yup.TestSupport.settle;

import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSDate;
import org.yup.js.JSError;
import org.yup.util.ParseIsoDate;

/** Ported from test/bool.ts, test/date.ts and test/util/parseIsoDate.ts. */
class BooleanAndDateSchemaTest {
  @Test
  void booleanCoercion() {
    BooleanSchema schema = Yup.bool();
    assertEquals(Boolean.TRUE, schema.cast("true", null));
    assertEquals(Boolean.TRUE, schema.cast("TRUE", null));
    assertEquals(Boolean.TRUE, schema.cast("1", null));
    assertEquals(Boolean.FALSE, schema.cast("false", null));
    assertEquals(Boolean.FALSE, schema.cast("0", null));
    assertThrows(JSError.class, () -> schema.cast("yes", null));
  }

  @Test
  void booleanTypeChecks() {
    BooleanSchema schema = Yup.bool();
    assertTrue(schema.isType(Boolean.TRUE));
    assertFalse(schema.isType("true"));
    assertFalse(schema.isType(null));
    assertTrue(schema.nullable().isType(null));
  }

  @Test
  void isTrueAndIsFalse() {
    assertEquals("this field must be true",
        JS.toStr(invalid(Yup.bool().isTrue(), Boolean.FALSE, null).jsMessage()));
    assertEquals("this field must be false",
        JS.toStr(invalid(Yup.bool().isFalse(), Boolean.TRUE, null).jsMessage()));
    assertEquals(Boolean.TRUE, settle(Yup.bool().isTrue().isValid(UNDEFINED, null)));
  }

  @Test
  void booleanDefaultWithoutArgumentsSetsTheDefaultToUndefined() {
    // The TypeScript class narrows the type of `default`, which always passes an argument.
    Object result = Yup.bool().defaultMethod();
    assertTrue(result instanceof Schema);
    assertEquals(UNDEFINED, ((Schema) result).getDefault(null));
  }

  @Test
  void dateCoercion() {
    DateSchema schema = Yup.date();
    assertEquals(1451606400000.0, ((JSDate) schema.cast("2016-01-01", null)).time());
    // A number is turned into a string first, which the legacy date parser reads as a year.
    assertEquals(946684800000.0, ((JSDate) schema.cast(0.0, null)).time());
    assertThrows(JSError.class, () -> schema.cast("nope", null));
    assertTrue(schema.isType(JSDate.ofTime(0)));
    assertFalse(schema.isType(JSDate.parse("nope")));
  }

  @Test
  void dateBounds() {
    Schema schema = Yup.date().min("2016-01-01");
    assertEquals(Boolean.TRUE, settle(schema.isValid("2017-01-01", null)));
    assertEquals("this field must be later than 2016-01-01",
        JS.toStr(invalid(schema, "2015-01-01", null).jsMessage()));
    assertEquals("this field must be at earlier than 2016-01-01",
        JS.toStr(invalid(Yup.date().max("2016-01-01"), "2017-01-01", null).jsMessage()));
  }

  @Test
  void dateBoundsRefuseValuesThatAreNotDates() {
    JSError error = assertThrows(JSError.class, () -> Yup.date().min(UNDEFINED));
    assertEquals("`min` must be a Date or a value that can be `cast()` to a Date",
        error.jsMessage());
  }

  @Test
  void dateBoundsResolveReferences() {
    Schema schema = Yup.object(obj(
        "from", Yup.date(),
        "to", Yup.date().min(new Reference("from"))));
    assertEquals(Boolean.TRUE,
        settle(schema.isValid(obj("from", "2016-01-01", "to", "2017-01-01"), null)));
    assertEquals(Boolean.FALSE,
        settle(schema.isValid(obj("from", "2016-01-01", "to", "2015-01-01"), null)));
  }

  @Test
  void parseIsoDateReadsTheFormatsOfTheSpecification() {
    assertEquals(0.0, ParseIsoDate.parseIsoDate("1970-01-01"));
    assertEquals(JSDate.makeDate(2001, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("2001"));
    assertEquals(JSDate.makeDate(2001, 1, 3, 0, 0, 0, 0),
        ParseIsoDate.parseIsoDate("2001-02-03"));
    assertEquals(JSDate.makeDate(-2001, 0, 1, 0, 0, 0, 0),
        ParseIsoDate.parseIsoDate("-002001"));
    assertEquals(1451643630400.0, ParseIsoDate.parseIsoDate("2016-01-01T10:20:30.400Z"));
    assertEquals(1451623830000.0, ParseIsoDate.parseIsoDate("2016-01-01T10:20:30+05:30"));
    assertTrue(Double.isNaN(ParseIsoDate.parseIsoDate("nope")));
  }

  @Test
  void parseIsoDateFallsBackToTheDateParserOfTheRuntime() {
    assertEquals(819849600000.0, ParseIsoDate.parseIsoDate("Dec 25 1995"));
    assertEquals(819849600000.0, ParseIsoDate.parseIsoDate("12/25/1995"));
  }

  @Test
  void twoDigitYearsOfTheIsoRegularExpressionAreMovedToTheTwentiethCentury() {
    // The parser hands the year to `new Date(y, m, d)`, which treats 0..99 as 1900 + y.
    assertEquals(JSDate.makeDate(1999, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("0099-01-01"));
  }
}
