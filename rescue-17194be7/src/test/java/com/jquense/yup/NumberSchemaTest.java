// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/number.ts: the number schema's casts, rounding and the comparisons it tests.
package com.jquense.yup;

import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.castFails;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.validateInvalid;
import static com.jquense.yup.TestValues.valid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Undefined;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the number schema: the casts, the rounding and truncating transforms, and its comparisons. */
class NumberSchemaTest {
  @Test
  void isExtensible() {
    class MyNumber extends NumberSchema {
      MyNumber foo() {
        return this;
      }
    }
    new MyNumber().foo().integer(Undefined.VALUE).required(Undefined.VALUE);
  }

  @Test
  void castsTheValuesToNumbers() {
    NumberSchema schema = new NumberSchema();
    assertValue(num(5), cast(schema, "5"));
    assertValue(num(3), cast(schema, num(3)));
    assertValue(num(5.656), cast(schema, " 5.656 "));
    castFails(schema, "");
    castFails(schema, Boolean.FALSE);
    castFails(schema, Boolean.TRUE);
    castFails(schema, JsDate.of(0));
  }

  @Test
  void roundsTheValue() {
    NumberSchema schema = new NumberSchema();
    assertValue(num(46), cast(schema.round("ceIl"), num(45.1111)));
    assertValue(num(45), cast(schema.round(Undefined.VALUE), num(45.444444)));
    assertValue(null, cast(schema.nullable(Undefined.VALUE).integer(Undefined.VALUE)
        .round(Undefined.VALUE), null));
    // a method the runtime's Math does not have, which the original refuses
    Object thrown = org.junit.jupiter.api.Assertions.assertThrows(RuntimeException.class,
        () -> schema.round("fasf"));
    assertTrue(thrown instanceof com.jquense.yup.js.JsThrow, "the call threw " + thrown);
  }

  @Test
  void truncatesTheValue() {
    assertValue(num(45), cast(new NumberSchema().truncate(), num(45.55)));
  }

  @Test
  void returnsNaNForFailedCasts() {
    Types.InternalOptions noAssert = new Types.InternalOptions();
    noAssert.assertValue = Boolean.FALSE;
    NumberSchema schema = new NumberSchema();
    assertTrue(((Double) schema.cast("asfasf", noAssert)).isNaN());
    assertTrue(((Double) schema.cast(JsDate.of(0), noAssert)).isNaN());
    assertValue(null, schema.cast(null, noAssert));
  }

  @Test
  void handlesTheDefault() {
    NumberSchema inst = new NumberSchema().default$(num(0));
    assertEquals(num(0), inst.getDefault(null));
    assertEquals(num(5), inst.default$(num(5)).required(Undefined.VALUE).getDefault(null));
  }

  @Test
  void typeChecks() {
    NumberSchema inst = new NumberSchema();
    assertTrue(inst.isType(num(5)));
    assertFalse(inst.isType(Boolean.FALSE));
    assertFalse(inst.isType(null));
    assertTrue(((Double) num(Double.NaN)).isNaN() && !inst.isType(num(Double.NaN)));
    assertTrue(inst.nullable(Undefined.VALUE).isType(null));
  }

  @Test
  void validates() {
    NumberSchema inst = new NumberSchema().min(num(4), Undefined.VALUE);
    assertFalse(valid(new NumberSchema(), null));
    assertTrue(valid(new NumberSchema().nullable(Undefined.VALUE), null));
    assertFalse(valid(new NumberSchema(), " "));
    assertFalse(valid(new NumberSchema(), "12abc"));
    assertTrue(valid(new NumberSchema(), num(0xff)));
    assertTrue(valid(new NumberSchema(), "0xff"));
    assertTrue(valid(inst, num(5)));
    assertFalse(valid(inst, num(2)));
    assertTrue(message(validateInvalid(inst.required(Undefined.VALUE), Undefined.VALUE))
        .contains("required"));
    assertTrue(message(validateInvalid(inst, null)).contains("cannot be null"));
    assertTrue(message(validateInvalid(inst, obj())).contains("must be a `number` type"));
  }

  @Test
  void checksMin() {
    NumberSchema schema = new NumberSchema().min(num(5), Undefined.VALUE);
    assertTrue(valid(schema, num(7)));
    assertTrue(valid(schema, num(35738787838d)));
    assertTrue(valid(schema.nullable(Undefined.VALUE), null));
    assertFalse(valid(schema, num(2)));
    assertFalse(valid(schema, null));
    assertFalse(valid(schema.min(num(10), Undefined.VALUE).min(num(15), Undefined.VALUE), num(14)));
  }

  @Test
  void checksMax() {
    NumberSchema schema = new NumberSchema().max(num(5), Undefined.VALUE);
    assertTrue(valid(schema, num(4)));
    assertTrue(valid(schema, num(-5222)));
    assertTrue(valid(schema.nullable(Undefined.VALUE), null));
    assertFalse(valid(schema, num(10)));
    assertFalse(valid(schema, null));
    assertFalse(valid(schema.max(num(20), Undefined.VALUE).max(num(15), Undefined.VALUE), num(16)));
  }

  @Test
  void checksLessThan() {
    NumberSchema schema = new NumberSchema().lessThan(num(5), Undefined.VALUE);
    assertTrue(valid(schema, num(4)));
    assertTrue(valid(schema, num(-10)));
    assertTrue(valid(schema.nullable(Undefined.VALUE), null));
    assertFalse(valid(schema, num(5)));
    assertFalse(valid(schema, num(7)));
    assertFalse(valid(schema, null));
    assertFalse(valid(schema.lessThan(num(10), Undefined.VALUE)
        .lessThan(num(14), Undefined.VALUE), num(14)));
    assertEquals("this must be less than 5",
        message(validateInvalid(schema, num(6))));
  }

  @Test
  void checksMoreThan() {
    NumberSchema schema = new NumberSchema().moreThan(num(5), Undefined.VALUE);
    assertTrue(valid(schema, num(6)));
    assertTrue(valid(schema, num(56445435)));
    assertTrue(valid(schema.nullable(Undefined.VALUE), null));
    assertFalse(valid(schema, num(5)));
    assertFalse(valid(schema, num(-10)));
    assertFalse(valid(schema, null));
    assertFalse(valid(schema.moreThan(num(52), Undefined.VALUE)
        .moreThan(num(74), Undefined.VALUE), num(64)));
    assertTrue(message(validateInvalid(schema, num(4))).contains("this must be greater than 5"));
  }

  @Test
  void checksInteger() {
    NumberSchema schema = new NumberSchema().integer(Undefined.VALUE);
    assertTrue(valid(schema, num(4)));
    assertTrue(valid(schema, num(-5222)));
    assertTrue(valid(schema, num(3.12312e51)));
    assertFalse(valid(schema, num(10.53)));
    assertFalse(valid(schema, num(0.1 * 0.2)));
    assertFalse(valid(schema, num(-34512535.626)));
    assertFalse(valid(schema, JsDate.of(0)));
    assertEquals("this must be an integer", message(validateInvalid(schema, num(10.53))));
  }

  @Test
  void checksPositive() {
    NumberSchema v = new NumberSchema().positive(Undefined.VALUE);
    assertTrue(valid(v, num(7)));
    assertFalse(valid(v, num(0)));
    assertEquals("this must be a positive number", message(validateInvalid(v, num(0))));
  }

  @Test
  void checksNegative() {
    NumberSchema v = new NumberSchema().negative(Undefined.VALUE);
    assertTrue(valid(v, num(-4)));
    assertFalse(valid(v, num(0)));
    assertEquals("this must be a negative number", message(validateInvalid(v, num(10))));
  }

  @Test
  void resolvesParamRefsWhenDescribing() {
    NumberSchema schema = new NumberSchema().min(new Reference("$foo", Undefined.VALUE),
        Undefined.VALUE);
    JsObject described = schema.describe(describeOptions(num(10), obj("foo", num(5))));
    JsArray tests = (JsArray) described.get("tests");
    JsObject params = (JsObject) ((JsObject) tests.get(0)).get("params");
    assertEquals(num(5), params.get("min"));

    ObjectSchema schema2 = new ObjectSchema(obj(
        "x", new NumberSchema().min(num(0), Undefined.VALUE),
        "y", new NumberSchema().min(new Reference("x", Undefined.VALUE), Undefined.VALUE)))
        .required(Undefined.VALUE);
    JsObject described2 = schema2.describe(
        describeOptions(obj("x", num(10)), obj("foo", num(5))));
    JsObject fields = (JsObject) described2.get("fields");
    JsArray yTests = (JsArray) ((JsObject) fields.get("y")).get("tests");
    JsObject yParams = (JsObject) ((JsObject) yTests.get(0)).get("params");
    assertEquals(num(10), yParams.get("min"));
  }

  /** The describe options of a value and a context. */
  private static Types.InternalOptions describeOptions(Object value, Object context) {
    Types.InternalOptions options = new Types.InternalOptions();
    options.value = value;
    options.context = context;
    return options;
  }
}
