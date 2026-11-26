// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/tuple.ts: the tuple schema's casts, defaults and fixed-length element tests.
package com.jquense.yup;

import static com.jquense.yup.TestValues.arr;
import static com.jquense.yup.TestValues.assertSameValue;
import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.validate;
import static com.jquense.yup.TestValues.validateInvalid;
import static com.jquense.yup.TestValues.valid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.Undefined;
import org.junit.jupiter.api.Test;

/** The tests of the tuple schema: the casts of its fixed elements and the length errors it reports. */
class TupleSchemaTest {
  @Test
  void failedCastsReturnTheInput() {
    assertSameValue("asfasf", cast(tuple(new NumberSchema(), new NumberSchema()), "asfasf",
        noAssert()));
  }

  @Test
  void recursivelyCastsTheElements() {
    assertSameValue(arr(num(4), num(5)), cast(tuple(new NumberSchema(), new NumberSchema()),
        arr("4", "5")));
    assertSameValue(arr("4", "5", "false"),
        cast(tuple(new StringSchema(), new StringSchema(), new StringSchema()),
            arr("4", num(5), Boolean.FALSE)));
  }

  @Test
  void handlesTheDefault() {
    TupleSchema inst = tuple(new NumberSchema(), new NumberSchema(), new NumberSchema());
    assertValue(Undefined.VALUE, inst.getDefault(null));
    assertSameValue(arr(num(1), num(2), num(3)), inst.default$(
        (JsFunction) (self, args) -> arr(num(1), num(2), num(3))).getDefault(null));
  }

  @Test
  void typeChecks() {
    TupleSchema inst = tuple(new NumberSchema());
    assertTrue(inst.isType(arr(num(1))));
    assertFalse(inst.isType(obj()));
    assertFalse(inst.isType("true"));
    assertFalse(inst.isType(num(Double.NaN)));
    assertFalse(inst.isType(num(34545)));
    assertFalse(inst.isType(null));
    assertTrue(inst.nullable(Undefined.VALUE).isType(null));
  }

  @Test
  void passesOptionsToTheChildren() {
    Types.InternalOptions strip = new Types.InternalOptions();
    strip.stripUnknown = Boolean.TRUE;
    assertSameValue(arr(obj("name", "john")),
        cast(tuple(new ObjectSchema(obj("name", new StringSchema()))),
            arr(obj("id", num(1), "name", "john")), strip));
  }

  @Test
  void basicValidationsFail() {
    assertFalse(valid(tuple(new MixedSchema(Undefined.VALUE)).required(Undefined.VALUE),
        Undefined.VALUE));
    assertFalse(valid(tuple(new MixedSchema(Undefined.VALUE)).required(Undefined.VALUE), null));
    assertFalse(valid(tuple(new MixedSchema(Undefined.VALUE)), null));
  }

  @Test
  void basicValidationsPass() {
    assertTrue(valid(tuple(new MixedSchema(Undefined.VALUE)).required(Undefined.VALUE),
        arr("any")));
    assertTrue(valid(tuple(new MixedSchema(Undefined.VALUE)).nullable(Undefined.VALUE), null));
  }

  @Test
  void allowsUndefined() {
    assertTrue(valid(tuple(new NumberSchema().defined(Undefined.VALUE)), Undefined.VALUE));
  }

  @Test
  void respectsTheSubTypeValidations() {
    TupleSchema inst = tuple(new NumberSchema().max(num(5), Undefined.VALUE), new StringSchema());
    assertFalse(valid(inst, arr("gg", "any")));
    assertFalse(valid(inst, arr(num(7), num(3))));
    assertSameValue(arr(num(4), "3"), validate(inst, arr("4", num(3))));
  }

  @Test
  void usesTheLabels() {
    TupleSchema schema = tuple(new StringSchema().label("name"),
        new NumberSchema().positive(Undefined.VALUE).integer(Undefined.VALUE).label("age"));
    assertEquals("age must be a positive number",
        message(validateInvalid(schema, arr("James", num(-24.55)))));
  }

  @Test
  void throwsUsefulLengthErrors() {
    TupleSchema schema = tuple(new StringSchema().label("name"),
        new NumberSchema().label("age"));
    // the original's toThrow checks the message it names as a substring, as the value follows it
    String tooFew = message(validateInvalid(schema, arr("James")));
    assertTrue(tooFew.contains("this tuple value has too few items, expected a length of 2 but got 1 for value"),
        tooFew);
    String tooMany = message(validateInvalid(schema, arr("James", num(2), num(4))));
    assertTrue(tooMany.contains("this tuple value has too many items, expected a length of 2 but got 3 for value"),
        tooMany);
  }

  private static TupleSchema tuple(Object... elements) {
    return new TupleSchema(com.jquense.yup.js.JsArray.of(elements));
  }

  /** Options with assert: false, the cast that answers what it could not cast. */
  private static Types.InternalOptions noAssert() {
    Types.InternalOptions options = new Types.InternalOptions();
    options.assertValue = Boolean.FALSE;
    return options;
  }
}
