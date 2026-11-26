// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of the date schema, ported from test/date.ts. */
class DateTest {

  /** new Date(year, monthIndex, day), the time Node names for it with TZ=UTC. */
  private static JsDate localDate(double time) {
    return new JsDate(time);
  }

  @Test
  void castsCorrectly() {
    DateSchema inst = Yup.date();
    assertTrue(inst.cast(new JsDate(0.0), null) instanceof JsDate);
    assertEquals(localDate(1389744000000.0).time(), ((JsDate) inst.cast("jan 15 2014", null)).time());
    assertEquals(new JsDate(1411500325000.0).time(), ((JsDate) inst.cast("2014-09-23T19:25:25Z", null)).time());
    assertEquals(new JsDate(1470828739012.0).time(), ((JsDate) inst.cast("2016-08-10T11:32:19.012Z", null)).time());
    assertEquals(new JsDate(1470828739212.0).time(), ((JsDate) inst.cast("2016-08-10T11:32:19.2125Z", null)).time());
    assertEquals(JsNull.NULL, inst.cast(JsNull.NULL, optionsOf("assert", Boolean.FALSE)));
  }

  @Test
  void returnsAnInvalidDateForFailedNonNullableCasts() {
    DateSchema inst = Yup.date();
    assertEquals(JsNull.NULL, inst.cast(JsNull.NULL, optionsOf("assert", Boolean.FALSE)));
    assertEquals(null, inst.cast(null, optionsOf("assert", Boolean.FALSE)));
    JsDate empty = (JsDate) inst.cast("", optionsOf("assert", Boolean.FALSE));
    assertTrue(Double.isNaN(empty.time()));
    JsDate object = (JsDate) inst.cast(new JsObject(), optionsOf("assert", Boolean.FALSE));
    assertTrue(Double.isNaN(object.time()));
  }

  @Test
  void typeChecks() {
    DateSchema inst = Yup.date();
    assertEquals(true, inst.isType(new JsDate(0.0)));
    assertEquals(false, inst.isType(Boolean.FALSE));
    assertEquals(false, inst.isType(JsNull.NULL));
    assertEquals(false, inst.isType(Double.NaN));
    assertEquals(true, inst.nullable().isType(new JsDate(0.0)));
  }

  @Test
  void validatesCorrectly() {
    DateSchema inst = Yup.date().max(localDate(1402790400000.0), null);
    assertEquals(Boolean.FALSE, await(Yup.date().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(Yup.date().nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(inst.isValid(localDate(1389744000000.0), null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(localDate(1408060800000.0), null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("5", null)));

    ValidationError required = awaitRejection(inst.required(null).validate(null, null));
    assertEquals(java.util.List.of("this is a required field"), required.errors());
    ValidationError nullErr = awaitRejection(inst.validate(JsNull.NULL, null));
    assertTrue(nullErr.errors().get(0).toString().contains("cannot be null"), String.valueOf(nullErr.errors()));
    ValidationError type = awaitRejection(inst.validate(new JsObject(), null));
    assertTrue(type.errors().get(0).toString().contains("must be a `date` type"), String.valueOf(type.errors()));
  }

  @Test
  void checksMinCorrectly() {
    JsDate min = localDate(1397520000000.0);
    JsDate invalid = localDate(1392422400000.0);
    JsDate valid = localDate(1402790400000.0);
    assertThrows(RuntimeException.class, () -> Yup.date().min("hello", null));
    Yup.date().min(Yup.ref("$foo", null), null);

    assertEquals(Boolean.TRUE, await(Yup.date().min(min, null).isValid(valid, null)));
    assertEquals(Boolean.FALSE, await(Yup.date().min(min, null).isValid(invalid, null)));
    assertEquals(Boolean.FALSE, await(Yup.date().min(min, null).isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.TRUE,
        await(Yup.date().min(Yup.ref("$foo", null), null)
            .isValid(valid, optionsOf("context", optionsOf("foo", min)))));
    assertEquals(
        Boolean.FALSE,
        await(Yup.date().min(Yup.ref("$foo", null), null)
            .isValid(invalid, optionsOf("context", optionsOf("foo", min)))));
  }

  @Test
  void checksMaxCorrectly() {
    JsDate max = localDate(1408060800000.0);
    JsDate invalid = localDate(1413331200000.0);
    JsDate valid = localDate(1402790400000.0);
    assertThrows(RuntimeException.class, () -> Yup.date().max("hello", null));
    Yup.date().max(Yup.ref("$foo", null), null);

    assertEquals(Boolean.TRUE, await(Yup.date().max(max, null).isValid(valid, null)));
    assertEquals(Boolean.FALSE, await(Yup.date().max(max, null).isValid(invalid, null)));
    assertEquals(Boolean.TRUE, await(Yup.date().max(max, null).nullable().isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.TRUE,
        await(Yup.date().max(Yup.ref("$foo", null), null)
            .isValid(valid, optionsOf("context", optionsOf("foo", max)))));
    assertEquals(
        Boolean.FALSE,
        await(Yup.date().max(Yup.ref("$foo", null), null)
            .isValid(invalid, optionsOf("context", optionsOf("foo", max)))));
  }
}
