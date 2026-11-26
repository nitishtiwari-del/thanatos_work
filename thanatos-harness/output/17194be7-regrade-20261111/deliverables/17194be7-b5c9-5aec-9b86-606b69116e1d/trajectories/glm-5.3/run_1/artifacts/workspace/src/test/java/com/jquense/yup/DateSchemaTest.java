// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/date.ts: the date schema's casts, its invalid-date fallback and its bounds.
package com.jquense.yup;

import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.context;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.validateInvalid;
import static com.jquense.yup.TestValues.valid;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.Undefined;
import org.junit.jupiter.api.Test;

/** The tests of the date schema: the casts of the strings the parser reads, and the min and max bounds. */
class DateSchemaTest {
  /** new Date(year, month, day), the parts the original's tests name their dates with. */
  private static JsDate date(int year, int month, int day) {
    return JsDate.ofParts(year, month, day, 0, 0, 0, 0);
  }

  @Test
  void castsTheValuesToDates() {
    DateSchema inst = new DateSchema();
    assertTrue(cast(inst, JsDate.of(0)) instanceof JsDate, "a date casts to a date");
    assertValue(date(2014, 0, 15), cast(inst, "jan 15 2014"));
    assertValue(JsDate.of(1411500325000d), cast(inst, "2014-09-23T19:25:25Z"));
    // leading-zero milliseconds
    assertValue(JsDate.of(1470828739012d), cast(inst, "2016-08-10T11:32:19.012Z"));
    // microsecond precision
    assertValue(JsDate.of(1470828739212d), cast(inst, "2016-08-10T11:32:19.2125Z"));
    assertValue(null, cast(inst, null, noAssert()));
  }

  @Test
  void returnsInvalidDatesForFailedNonNullCasts() {
    DateSchema inst = new DateSchema();
    assertValue(null, cast(inst, null, noAssert()));
    assertValue(Undefined.VALUE, cast(inst, Undefined.VALUE, noAssert()));
    assertTrue(isInvalidDate(cast(inst, "", noAssert())));
    assertTrue(isInvalidDate(cast(inst, obj(), noAssert())));
  }

  @Test
  void typeChecks() {
    DateSchema inst = new DateSchema();
    assertTrue(inst.isType(JsDate.of(0)));
    assertFalse(inst.isType(Boolean.FALSE));
    assertFalse(inst.isType(null));
    assertFalse(inst.isType(num(Double.NaN)));
    assertTrue(inst.nullable(Undefined.VALUE).isType(JsDate.of(0)));
  }

  @Test
  void validates() {
    DateSchema inst = new DateSchema().max(date(2014, 5, 15), Undefined.VALUE);
    assertFalse(valid(new DateSchema(), null));
    assertTrue(valid(new DateSchema().nullable(Undefined.VALUE), null));
    assertTrue(valid(inst, date(2014, 0, 15)));
    assertFalse(valid(inst, date(2014, 7, 15)));
    assertTrue(valid(inst, "5"));
    assertTrue(message(validateInvalid(inst.required(Undefined.VALUE), Undefined.VALUE))
        .contains("required"));
    assertTrue(message(validateInvalid(inst, null)).contains("cannot be null"));
    assertTrue(message(validateInvalid(inst, obj())).contains("must be a `date` type"));
  }

  @Test
  void checksMin() {
    JsDate min = date(2014, 3, 15);
    JsDate invalid = date(2014, 1, 15);
    JsDate validDate = date(2014, 5, 15);
    assertThrows(RuntimeException.class, () -> new DateSchema().max("hello", Undefined.VALUE));
    // a reference is allowed: it is resolved when the test runs
    new DateSchema().max(new Reference("$foo", Undefined.VALUE), Undefined.VALUE);
    assertTrue(valid(new DateSchema().min(min, Undefined.VALUE), validDate));
    assertFalse(valid(new DateSchema().min(min, Undefined.VALUE), invalid));
    assertFalse(valid(new DateSchema().min(min, Undefined.VALUE), null));
    DateSchema withRef = new DateSchema().min(new Reference("$foo", Undefined.VALUE),
        Undefined.VALUE);
    assertTrue(valid(withRef, validDate, context(obj("foo", min))));
    assertFalse(valid(withRef, invalid, context(obj("foo", min))));
  }

  @Test
  void checksMax() {
    JsDate max = date(2014, 7, 15);
    JsDate invalid = date(2014, 9, 15);
    JsDate validDate = date(2014, 5, 15);
    assertThrows(RuntimeException.class, () -> new DateSchema().max("hello", Undefined.VALUE));
    new DateSchema().max(new Reference("$foo", Undefined.VALUE), Undefined.VALUE);
    assertTrue(valid(new DateSchema().max(max, Undefined.VALUE), validDate));
    assertFalse(valid(new DateSchema().max(max, Undefined.VALUE), invalid));
    assertTrue(valid(new DateSchema().max(max, Undefined.VALUE).nullable(Undefined.VALUE), null));
    DateSchema withRef = new DateSchema().max(new Reference("$foo", Undefined.VALUE),
        Undefined.VALUE);
    assertTrue(valid(withRef, validDate, context(obj("foo", max))));
    assertFalse(valid(withRef, invalid, context(obj("foo", max))));
  }

  /** The original's isInvalidDate: a date whose time is NaN. */
  private static boolean isInvalidDate(Object value) {
    return value instanceof JsDate date && !date.isValid();
  }

  /** Options with assert: false, the cast that answers what it could not cast. */
  private static Types.InternalOptions noAssert() {
    Types.InternalOptions options = new Types.InternalOptions();
    options.assertValue = Boolean.FALSE;
    return options;
  }
}
