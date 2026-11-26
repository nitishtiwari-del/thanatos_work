// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of the number schema, ported from test/number.ts. */
class NumberTest {

  @Test
  void castsTheValuesANumberAccepts() {
    NumberSchema schema = Yup.number();
    assertEquals(5.0, schema.cast("5", null));
    assertEquals(3.0, schema.cast(3.0, null));
    assertEquals(5.656, schema.cast(" 5.656 ", null));
    assertThrows(RuntimeException.class, () -> schema.cast("", null));
    assertThrows(RuntimeException.class, () -> schema.cast(Boolean.FALSE, null));
    assertThrows(RuntimeException.class, () -> schema.cast(Boolean.TRUE, null));
    assertThrows(RuntimeException.class, () -> schema.cast(new com.jquense.yup.js.JsDate(0.0), null));
  }

  @Test
  void rounds() {
    NumberSchema schema = Yup.number();
    assertEquals(46.0, schema.round("ceIl").cast(45.1111, null));
    assertEquals(45.0, schema.round(null).cast(45.444444, null));
    NumberSchema nullable = ((NumberSchema) Yup.number().nullable()).integer(null).round(null);
    assertEquals(JsNull.NULL, nullable.cast(JsNull.NULL, null));
    assertThrows(RuntimeException.class, () -> Yup.number().round("fasf"));
  }

  @Test
  void truncates() {
    assertEquals(45.0, Yup.number().truncate().cast(45.55, null));
  }

  @Test
  void returnsNaNForFailedCasts() {
    assertTrue(((Number) Yup.number().cast("asfasf", optionsOf("assert", Boolean.FALSE))).doubleValue() != ((Number) Yup.number().cast("asfasf", optionsOf("assert", Boolean.FALSE))).doubleValue());
    assertTrue(((Number) Yup.number().cast(new com.jquense.yup.js.JsDate(0.0), optionsOf("assert", Boolean.FALSE))).doubleValue() != ((Number) Yup.number().cast(new com.jquense.yup.js.JsDate(0.0), optionsOf("assert", Boolean.FALSE))).doubleValue());
    assertEquals(JsNull.NULL, Yup.number().cast(JsNull.NULL, optionsOf("assert", Boolean.FALSE)));
  }

  @Test
  void handlesDefault() {
    Schema inst = (Schema) Yup.number().default_(new Object[] {0.0});
    assertEquals(0.0, inst.getDefault(null));
    Schema next = (Schema) ((Schema) Yup.number().default_(new Object[] {0.0})).required(null);
    assertEquals(0.0, next.getDefault(null));
  }

  @Test
  void typeChecks() {
    NumberSchema inst = Yup.number();
    assertEquals(true, inst.isType(5.0));
    assertEquals(false, inst.isType(Boolean.FALSE));
    assertEquals(false, inst.isType(JsNull.NULL));
    assertEquals(false, inst.isType(Double.NaN));
    assertEquals(true, inst.nullable().isType(JsNull.NULL));
  }

  @Test
  void validatesCorrectly() {
    NumberSchema inst = Yup.number().min(4.0, null);
    assertEquals(Boolean.FALSE, await(Yup.number().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(Yup.number().nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(Yup.number().isValid(" ", null)));
    assertEquals(Boolean.FALSE, await(Yup.number().isValid("12abc", null)));
    assertEquals(Boolean.TRUE, await(Yup.number().isValid(255.0, null)));
    assertEquals(Boolean.TRUE, await(Yup.number().isValid("0xff", null)));
    assertEquals(Boolean.TRUE, await(inst.isValid(5.0, null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(2.0, null)));

    ValidationError required = awaitRejection(inst.required(null).validate(null, null));
    assertTrue(required.errors().get(0).toString().contains("required"), String.valueOf(required.errors()));
    ValidationError nullErr = awaitRejection(inst.validate(JsNull.NULL, null));
    assertTrue(nullErr.errors().get(0).toString().contains("cannot be null"), String.valueOf(nullErr.errors()));
    ValidationError type = awaitRejection(inst.validate(new JsObject(), null));
    assertTrue(type.errors().get(0).toString().contains("must be a `number` type"), String.valueOf(type.errors()));
  }

  @Test
  void checksMinCorrectly() {
    NumberSchema schema = Yup.number().min(5.0, null);
    assertEquals(Boolean.TRUE, await(schema.isValid(7.0, null)));
    assertEquals(Boolean.TRUE, await(schema.isValid(35738787838.0, null)));
    assertEquals(Boolean.TRUE, await(schema.nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(2.0, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.min(10.0, null).min(15.0, null).isValid(14.0, null)));
  }

  @Test
  void checksMaxCorrectly() {
    NumberSchema schema = Yup.number().max(5.0, null);
    assertEquals(Boolean.TRUE, await(schema.isValid(4.0, null)));
    assertEquals(Boolean.TRUE, await(schema.isValid(-5222.0, null)));
    assertEquals(Boolean.TRUE, await(schema.nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(10.0, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.max(20.0, null).max(15.0, null).isValid(16.0, null)));
  }

  @Test
  void checksLessThanCorrectly() {
    NumberSchema schema = Yup.number().lessThan(5.0, null);
    assertEquals(Boolean.TRUE, await(schema.isValid(4.0, null)));
    assertEquals(Boolean.TRUE, await(schema.isValid(-10.0, null)));
    assertEquals(Boolean.TRUE, await(schema.nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(5.0, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(7.0, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.lessThan(10.0, null).lessThan(14.0, null).isValid(14.0, null)));

    ValidationError err = awaitRejection(schema.validate(6.0, null));
    assertEquals(java.util.List.of("this must be less than 5"), err.errors());
  }

  @Test
  void checksMoreThanCorrectly() {
    NumberSchema schema = Yup.number().moreThan(5.0, null);
    assertEquals(Boolean.TRUE, await(schema.isValid(6.0, null)));
    assertEquals(Boolean.TRUE, await(schema.isValid(56445435.0, null)));
    assertEquals(Boolean.TRUE, await(schema.nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(5.0, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(-10.0, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(schema.moreThan(52.0, null).moreThan(74.0, null).isValid(64.0, null)));

    ValidationError err = awaitRejection(schema.validate(4.0, null));
    assertTrue(err.errors().get(0).toString().contains("this must be greater than 5"), String.valueOf(err.errors()));
  }

  @Test
  void checksIntegerCorrectly() {
    NumberSchema schema = Yup.number().integer(null);
    assertEquals(Boolean.TRUE, await(schema.isValid(4.0, null)));
    assertEquals(Boolean.TRUE, await(schema.isValid(-5222.0, null)));
    assertEquals(Boolean.TRUE, await(schema.isValid(3.12312e51, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(10.53, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(0.1 * 0.2, null)));
    assertEquals(Boolean.FALSE, await(schema.isValid(-34512535.626, null)));

    ValidationError err = awaitRejection(schema.validate(10.53, null));
    assertEquals(java.util.List.of("this must be an integer"), err.errors());
  }

  @Test
  void checksPositiveCorrectly() {
    NumberSchema v = Yup.number().positive(null);
    assertEquals(Boolean.TRUE, await(v.isValid(7.0, null)));
    assertEquals(Boolean.FALSE, await(v.isValid(0.0, null)));
    ValidationError err = awaitRejection(v.validate(0.0, null));
    assertEquals(java.util.List.of("this must be a positive number"), err.errors());
  }

  @Test
  void checksNegativeCorrectly() {
    NumberSchema v = Yup.number().negative(null);
    assertEquals(Boolean.TRUE, await(v.isValid(-4.0, null)));
    assertEquals(Boolean.FALSE, await(v.isValid(0.0, null)));
    ValidationError err = awaitRejection(v.validate(10.0, null));
    assertEquals(java.util.List.of("this must be a negative number"), err.errors());
  }

  @Test
  void resolvesParamRefsWhenDescribing() {
    Schema schema = Yup.number().min(Yup.ref("$foo", null), null);
    JsObject described = schema.describe(optionsOf("value", 10.0, "context", optionsOf("foo", 5.0)));
    JsObject params = (JsObject) ((JsObject) ((com.jquense.yup.js.JsArray) described.get("tests")).get(0)).get("params");
    assertEquals(5.0, params.get("min"));

    ObjectSchema schema2 =
        (ObjectSchema)
            Yup.object(null)
                .shape(
                    optionsOf(
                        "x", Yup.number().min(0.0, null),
                        "y", Yup.number().min(Yup.ref("x", null), null)),
                    null)
                .required(null);
    JsObject fields = (JsObject) schema2.describe(optionsOf("value", optionsOf("x", 10.0), "context", optionsOf("foo", 5.0))).get("fields");
    JsObject y = (JsObject) fields.get("y");
    JsObject yParams = (JsObject) ((JsObject) ((com.jquense.yup.js.JsArray) y.get("tests")).get(0)).get("params");
    assertEquals(10.0, yParams.get("min"));
  }
}
