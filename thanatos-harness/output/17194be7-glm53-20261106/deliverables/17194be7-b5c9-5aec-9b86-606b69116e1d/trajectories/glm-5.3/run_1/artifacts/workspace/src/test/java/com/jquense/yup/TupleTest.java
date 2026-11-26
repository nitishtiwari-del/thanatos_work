// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of the tuple schema, ported from test/tuple.ts. */
class TupleTest {

  @Test
  void failedCastsReturnTheInput() {
    assertEquals(
        "asfasf",
        Yup.tuple(JsArray.of(Yup.number(), Yup.number()))
            .cast("asfasf", optionsOf("assert", Boolean.FALSE)));
  }

  @Test
  void recursivelyCastsFields() {
    assertSameValue(
        JsArray.of(4.0, 5.0),
        Yup.tuple(JsArray.of(Yup.number(), Yup.number())).cast(JsArray.of("4", "5"), null),
        "the cast");
    assertSameValue(
        JsArray.of("4", "5", "false"),
        Yup.tuple(JsArray.of(Yup.string(), Yup.string(), Yup.string()))
            .cast(JsArray.of("4", 5.0, Boolean.FALSE), null),
        "the cast");
  }

  @Test
  void handlesDefault() {
    assertEquals(null, Yup.tuple(JsArray.of(Yup.number(), Yup.number(), Yup.number())).getDefault(null));
    Schema withDefault =
        (Schema)
            Yup.tuple(JsArray.of(Yup.number(), Yup.number(), Yup.number()))
                .default_(new Object[] {defaultsToThree()});
    assertSameValue(JsArray.of(1.0, 2.0, 3.0), withDefault.getDefault(null), "the default");
  }

  private static com.jquense.yup.js.JsFunction defaultsToThree() {
    return new com.jquense.yup.js.JsFunction("default") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return JsArray.of(1.0, 2.0, 3.0);
      }
    };
  }

  @Test
  void typeChecks() {
    TupleSchema inst = Yup.tuple(JsArray.of(Yup.number()));
    assertEquals(true, inst.isType(JsArray.of(1.0)));
    assertEquals(false, inst.isType(new JsObject()));
    assertEquals(false, inst.isType("true"));
    assertEquals(false, inst.isType(Double.NaN));
    assertEquals(false, inst.isType(34545.0));
    assertEquals(false, inst.isType(JsNull.NULL));
    assertEquals(true, inst.nullable().isType(JsNull.NULL));
  }

  @Test
  void passesOptionsToChildren() {
    ObjectSchema inner = Yup.object(null).shape(optionsOf("name", Yup.string()), null);
    assertSameValue(
        JsArray.of(optionsOf("name", "john")),
        Yup.tuple(JsArray.of(inner))
            .cast(JsArray.of(optionsOf("id", 1.0, "name", "john")), optionsOf("stripUnknown", Boolean.TRUE)),
        "the cast");
  }

  @Test
  void basicValidationsFail() {
    assertEquals(
        Boolean.FALSE,
        await(Yup.tuple(JsArray.of(Yup.mixed())).required(null).isValid(null, null)));
    assertEquals(
        Boolean.FALSE,
        await(Yup.tuple(JsArray.of(Yup.mixed())).required(null).isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(Yup.tuple(JsArray.of(Yup.mixed())).isValid(JsNull.NULL, null)));
  }

  @Test
  void basicValidationsPass() {
    assertEquals(
        Boolean.TRUE,
        await(Yup.tuple(JsArray.of(Yup.mixed())).required(null).isValid(JsArray.of("any"), null)));
    assertEquals(
        Boolean.TRUE,
        await(Yup.tuple(JsArray.of(Yup.mixed())).nullable().isValid(JsNull.NULL, null)));
  }

  @Test
  void allowsUndefined() {
    assertEquals(
        Boolean.TRUE,
        await(Yup.tuple(JsArray.of(Yup.number().defined(null))).isValid(null, null)));
  }

  @Test
  void respectsSubTypeValidations() {
    TupleSchema inst = Yup.tuple(JsArray.of(Yup.number().max(5.0, null), Yup.string()));
    assertEquals(Boolean.FALSE, await(inst.isValid(JsArray.of("gg", "any"), null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(JsArray.of(7.0, 3.0), null)));
    assertSameValue(
        JsArray.of(4.0, "3"), await(inst.validate(JsArray.of("4", 3.0), null)), "the validated value");
  }

  @Test
  void usesLabels() {
    TupleSchema schema =
        Yup.tuple(
            JsArray.of(Yup.string().label("name"), Yup.number().positive(null).integer(null).label("age")));
    ValidationError err = awaitRejection(schema.validate(JsArray.of("James", -24.55), null));
    assertTrue(err.getMessage().contains("age must be a positive number"), err.getMessage());
  }

  @Test
  void throwsAUsefulTypeErrorForTheLength() {
    TupleSchema schema = Yup.tuple(JsArray.of(Yup.string().label("name"), Yup.number().label("age")));
    ValidationError tooFew = awaitRejection(schema.validate(JsArray.of("James"), null));
    assertTrue(
        tooFew
            .getMessage()
            .contains("this tuple value has too few items, expected a length of 2 but got 1 for value"),
        tooFew.getMessage());
    ValidationError tooMany = awaitRejection(schema.validate(JsArray.of("James", 2.0, 4.0), null));
    assertTrue(
        tooMany
            .getMessage()
            .contains("this tuple value has too many items, expected a length of 2 but got 3 for value"),
        tooMany.getMessage());
  }
}
