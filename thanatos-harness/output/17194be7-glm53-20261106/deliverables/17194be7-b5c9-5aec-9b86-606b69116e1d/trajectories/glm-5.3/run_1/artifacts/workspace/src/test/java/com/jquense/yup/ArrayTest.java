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

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of the array schema, ported from test/array.ts. */
class ArrayTest {

  @Test
  void parsesJsonStrings() {
    assertSameValue(JsArray.of(2.0, 3.0, 5.0, 6.0), Yup.array(null).json().cast("[2,3,5,6]", null), "the cast");
  }

  @Test
  void failedCastsReturnTheInput() {
    assertEquals("asfasf", Yup.array(null).cast("asfasf", optionsOf("assert", Boolean.FALSE)));
    assertEquals("{}", Yup.array(null).cast("{}", optionsOf("assert", Boolean.FALSE)));
  }

  @Test
  void recursivelyCastsFields() {
    assertSameValue(
        JsArray.of(4.0, 5.0), Yup.array(null).of(Yup.number()).cast(JsArray.of("4", "5"), null), "the cast");
    assertSameValue(
        JsArray.of("4", "5", "false"),
        Yup.array(null).of(Yup.string()).cast(JsArray.of("4", 5.0, Boolean.FALSE), null),
        "the cast");
  }

  @Test
  void handlesDefault() {
    assertEquals(null, Yup.array(null).getDefault(null));
    Schema withDefault =
        (Schema) Yup.array(null).default_(new Object[] {defaultsToThree()});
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
    ArraySchema inst = Yup.array(null);
    assertEquals(true, inst.isType(new JsArray()));
    assertEquals(false, inst.isType(new JsObject()));
    assertEquals(false, inst.isType("true"));
    assertEquals(false, inst.isType(Double.NaN));
    assertEquals(false, inst.isType(34545.0));
    assertEquals(false, inst.isType(JsNull.NULL));
    assertEquals(true, inst.nullable().isType(JsNull.NULL));
  }

  @Test
  void castsChildren() {
    assertSameValue(
        JsArray.of(1.0, 3.0), Yup.array(null).of(Yup.number()).cast(JsArray.of("1", "3"), null), "the cast");
  }

  @Test
  void concatsSubTypeCorrectly() {
    ArraySchema merged =
        (ArraySchema) Yup.array(Yup.number()).concat(Yup.array(Yup.number().required(null)));
    assertNotEquals(null, merged.innerType());
    assertEquals("number", ((Schema) merged.innerType()).type);
    awaitRejection(merged.validateAt("[0]", null, null));
  }

  @Test
  void passesOptionsToChildren() {
    ObjectSchema inner = Yup.object(null).shape(optionsOf("name", Yup.string()), null);
    assertSameValue(
        JsArray.of(optionsOf("name", "john")),
        Yup.array(inner).cast(JsArray.of(optionsOf("id", 1.0, "name", "john")), optionsOf("stripUnknown", Boolean.TRUE)),
        "the cast");
  }

  @Test
  void basicValidationsFail() {
    assertEquals(Boolean.FALSE, await(Yup.array(null).required(null).isValid(null, null)));
    assertEquals(Boolean.FALSE, await(Yup.array(null).required(null).isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(Yup.array(null).isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.FALSE,
        await(Yup.array(null).length(2.0, null).isValid(JsArray.of(1.0, 2.0, 3.0), null)));
  }

  @Test
  void basicValidationsPass() {
    assertEquals(Boolean.TRUE, await(Yup.array(null).required(null).isValid(new JsArray(), null)));
    assertEquals(Boolean.TRUE, await(Yup.array(null).nullable().isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.TRUE,
        await(Yup.array(null).length(3.0, null).isValid(JsArray.of(1.0, 2.0, 3.0), null)));
  }

  @Test
  void allowsUndefined() {
    assertEquals(
        Boolean.TRUE,
        await(Yup.array(null).of(Yup.number().max(5.0, null)).isValid(null, null)));
  }

  @Test
  void maxReplacesEarlierTests() {
    JsArray five = new JsArray();
    for (int i = 0; i < 5; i++) five.push(0.0);
    assertEquals(
        Boolean.TRUE, await(Yup.array(null).max(4.0, null).max(10.0, null).isValid(five, null)));
  }

  @Test
  void minReplacesEarlierTests() {
    JsArray five = new JsArray();
    for (int i = 0; i < 5; i++) five.push(0.0);
    assertEquals(
        Boolean.TRUE, await(Yup.array(null).min(10.0, null).min(4.0, null).isValid(five, null)));
  }

  @Test
  void respectsSubTypeValidations() {
    ArraySchema inst = Yup.array(null).of(Yup.number().max(5.0, null));
    assertEquals(Boolean.FALSE, await(inst.isValid(JsArray.of("gg", 3.0), null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(JsArray.of(7.0, 3.0), null)));
    Object value = await(inst.validate(JsArray.of("4", 3.0), null));
    assertSameValue(JsArray.of(4.0, 3.0), value, "the validated value");
  }

  @Test
  void respectsAbortEarly() {
    ObjectSchema inner = Yup.object(null).shape(optionsOf("str", Yup.string().required(null)), null);
    ArraySchema inst =
        (ArraySchema)
            Yup.array(inner)
                .test(
                    new Object[] {
                      "name", "oops",
                      (CreateValidation.TestFunction) (context, value) -> Boolean.FALSE
                    });
    ValidationError early = awaitRejection(inst.validate(JsArray.of(optionsOf("str", "")), null));
    assertSameValue(JsArray.of(optionsOf("str", "")), early.value(), "the value");
    assertEquals(java.util.List.of("oops"), early.errors());

    ValidationError all =
        awaitRejection(
            inst.validate(JsArray.of(optionsOf("str", "")), optionsOf("abortEarly", Boolean.FALSE)));
    assertEquals(
        java.util.List.of("[0].str is a required field", "oops"), all.errors());
  }

  @Test
  void compactsArrays() {
    JsArray arr = JsArray.of("", 1.0, 0.0, 4.0, Boolean.FALSE, JsNull.NULL);
    ArraySchema inst = Yup.array(null);
    assertSameValue(JsArray.of(1.0, 4.0), inst.compact(null).cast(arr, null), "the compact cast");
  }

  @Test
  void ensuresArrays() {
    ArraySchema inst = Yup.array(null).ensure();
    JsArray a = JsArray.of(1.0, 4.0);
    assertEquals(a, inst.cast(a, null));
    assertSameValue(new JsArray(), inst.cast(null, null), "the empty array");
    assertSameValue(
        new JsArray(), ((ArraySchema) inst.nullable()).ensure().cast(null, null), "the empty array");
    assertSameValue(JsArray.of(1.0), inst.cast(1.0, null), "the single-element array");
  }

  @Test
  void passesResolvedPathsToDescendants() {
    java.util.List<String> seen = new java.util.ArrayList<>();
    com.jquense.yup.js.JsFunction branch =
        new com.jquense.yup.js.JsFunction("when") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            // the builder receives (values, schema, options)
            Object options = args.length > 2 ? args[2] : null;
            seen.add(String.valueOf(((JsObject) options).get("path")));
            return Yup.string().required(null);
          }
        };
    Schema itemSchema = Yup.string().when(new Object[] {new JsArray(), branch});
    await(Yup.array(itemSchema).validate(JsArray.of("2", "3"), null));
    assertTrue(seen.contains("[0]"), String.valueOf(seen));
    assertTrue(seen.contains("[1]"), String.valueOf(seen));
  }

  @Test
  void maintainsArraySparsenessThroughValidation() {
    JsArray sparse = JsArray.withLength(2);
    sparse.set(1, 1.0);
    Object value = await(Yup.array(null).of(Yup.number()).validate(sparse, null));
    JsArray out = (JsArray) value;
    assertFalse(out.has(0));
    assertEquals(1.0, out.get(1));
  }

  @Test
  void validatesEmptySlotsInSparseArrays() {
    JsArray sparse = JsArray.withLength(2);
    sparse.set(1, 1.0);
    assertEquals(
        Boolean.FALSE,
        await(Yup.array(null).of(Yup.number().required(null)).isValid(sparse, null)));
  }
}
