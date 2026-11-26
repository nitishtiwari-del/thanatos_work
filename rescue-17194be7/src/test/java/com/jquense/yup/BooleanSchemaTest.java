// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/bool.ts: the boolean schema's casts, default and the values it accepts.
package com.jquense.yup;

import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.castFails;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.validateInvalid;
import static com.jquense.yup.TestValues.valid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.Undefined;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the boolean schema: the casts of the strings and numbers the coercion accepts. */
class BooleanSchemaTest {
  @Test
  void castsTheValuesToBooleans() {
    BooleanSchema inst = new BooleanSchema();
    assertValue(Boolean.TRUE, cast(inst, "true"));
    assertValue(Boolean.TRUE, cast(inst, "True"));
    assertValue(Boolean.FALSE, cast(inst, "false"));
    assertValue(Boolean.FALSE, cast(inst, "False"));
    assertValue(Boolean.TRUE, cast(inst, num(1)));
    assertValue(Boolean.FALSE, cast(inst, num(0)));
    castFails(inst, "foo");
    castFails(inst, "bar1");
  }

  @Test
  void handlesTheDefault() {
    BooleanSchema inst = new BooleanSchema();
    assertValue(Undefined.VALUE, inst.getDefault(null));
    assertValue(Boolean.TRUE, inst.default$(Boolean.TRUE).required(Undefined.VALUE).getDefault(null));
  }

  @Test
  void typeChecks() {
    BooleanSchema inst = new BooleanSchema();
    assertFalse(inst.isType(num(1)));
    assertTrue(inst.isType(Boolean.FALSE));
    assertFalse(inst.isType("true"));
    assertFalse(inst.isType(num(Double.NaN)));
    assertFalse(inst.isType(num(34545)));
    assertFalse(inst.isType(null));
    assertTrue(inst.nullable(Undefined.VALUE).isType(null));
  }

  @Test
  void validates() {
    BooleanSchema inst = new BooleanSchema().required(Undefined.VALUE);
    assertTrue(valid(new BooleanSchema(), "1"));
    assertFalse(valid(new BooleanSchema().strict(Undefined.VALUE), null));
    assertTrue(valid(new BooleanSchema().nullable(Undefined.VALUE), null));
    ValidationError error = validateInvalid(inst, Undefined.VALUE);
    List<Object> errorMessages = TestValues.messages(error);
    assertEquals(1, errorMessages.size());
    assertEquals("this is a required field", message(error));
  }

  @Test
  void checksIsTrue() {
    BooleanSchema v = new BooleanSchema().isTrue(Undefined.VALUE);
    assertTrue(valid(v, Boolean.TRUE));
    assertFalse(valid(v, Boolean.FALSE));
  }

  @Test
  void checksIsFalse() {
    BooleanSchema v = new BooleanSchema().isFalse(Undefined.VALUE);
    assertTrue(valid(v, Boolean.FALSE));
    assertFalse(valid(v, Boolean.TRUE));
  }
}
