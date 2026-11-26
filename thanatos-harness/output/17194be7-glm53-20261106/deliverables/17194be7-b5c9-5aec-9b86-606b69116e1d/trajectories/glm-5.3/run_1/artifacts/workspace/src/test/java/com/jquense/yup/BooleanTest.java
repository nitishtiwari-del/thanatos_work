// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import com.jquense.yup.js.JsNull;
import org.junit.jupiter.api.Test;

/** The tests of the boolean schema, ported from test/bool.ts. */
class BooleanTest {

  @Test
  void castsCorrectly() {
    BooleanSchema inst = Yup.bool();
    assertEquals(Boolean.TRUE, inst.cast("true", null));
    assertEquals(Boolean.TRUE, inst.cast("True", null));
    assertEquals(Boolean.FALSE, inst.cast("false", null));
    assertEquals(Boolean.FALSE, inst.cast("False", null));
    assertEquals(Boolean.TRUE, inst.cast(1.0, null));
    assertEquals(Boolean.FALSE, inst.cast(0.0, null));
    assertThrows(RuntimeException.class, () -> inst.cast("foo", null));
    assertThrows(RuntimeException.class, () -> inst.cast("bar1", null));
  }

  @Test
  void handlesDefault() {
    BooleanSchema inst = Yup.bool();
    assertEquals(null, inst.getDefault(null));
    Schema next = (Schema) ((Schema) Yup.bool().default_(new Object[] {Boolean.TRUE})).required(null);
    assertEquals(Boolean.TRUE, next.getDefault(null));
  }

  @Test
  void typeChecks() {
    BooleanSchema inst = Yup.bool();
    assertEquals(false, inst.isType(1.0));
    assertEquals(true, inst.isType(Boolean.FALSE));
    assertEquals(false, inst.isType("true"));
    assertEquals(false, inst.isType(Double.NaN));
    assertEquals(false, inst.isType(34545.0));
    assertEquals(false, inst.isType(JsNull.NULL));
    assertEquals(true, inst.nullable().isType(JsNull.NULL));
  }

  @Test
  void validatesCorrectly() {
    Schema inst = Yup.bool().required(null);
    assertEquals(Boolean.TRUE, await(Yup.bool().isValid("1", null)));
    assertEquals(Boolean.FALSE, await(Yup.bool().strict().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(Yup.bool().nullable().isValid(JsNull.NULL, null)));
    ValidationError err = awaitRejection(inst.validate(null, null));
    assertEquals(java.util.List.of("this is a required field"), err.errors());
  }

  @Test
  void checksIsTrueCorrectly() {
    assertEquals(Boolean.TRUE, await(Yup.bool().isTrue(null).isValid(Boolean.TRUE, null)));
    assertEquals(Boolean.FALSE, await(Yup.bool().isTrue(null).isValid(Boolean.FALSE, null)));
  }

  @Test
  void checksIsFalseCorrectly() {
    assertEquals(Boolean.TRUE, await(Yup.bool().isFalse(null).isValid(Boolean.FALSE, null)));
    assertEquals(Boolean.FALSE, await(Yup.bool().isFalse(null).isValid(Boolean.TRUE, null)));
  }
}
