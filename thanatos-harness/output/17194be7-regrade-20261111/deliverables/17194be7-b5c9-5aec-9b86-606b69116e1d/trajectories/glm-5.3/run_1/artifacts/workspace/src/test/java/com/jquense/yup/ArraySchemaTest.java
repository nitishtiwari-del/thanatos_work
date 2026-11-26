// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/array.ts: the array schema's casts, its inner type and its element tests.
package com.jquense.yup;

import static com.jquense.yup.TestValues.arr;
import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.assertSameValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.messages;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.validate;
import static com.jquense.yup.TestValues.validateInvalid;
import static com.jquense.yup.TestValues.valid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.Undefined;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the array schema: the json casts, the inner type, the length tests and the sparse arrays. */
class ArraySchemaTest {
  @Test
  void parsesJsonStrings() {
    assertSameValue(arr(num(2), num(3), num(5), num(6)), cast(new ArraySchema(null).json(), "[2,3,5,6]"));
  }

  @Test
  void failedCastsReturnTheInput() {
    assertSameValue("asfasf", cast(new ArraySchema(null), "asfasf", noAssert()));
    assertSameValue("{}", cast(new ArraySchema(null), "{}", noAssert()));
  }

  @Test
  void recursivelyCastsTheElements() {
    assertSameValue(arr(num(4), num(5)), cast(new ArraySchema(null).of(new NumberSchema()),
        arr("4", "5")));
    assertSameValue(arr("4", "5", "false"), cast(new ArraySchema(null).of(new StringSchema()),
        arr("4", num(5), Boolean.FALSE)));
  }

  @Test
  void handlesTheDefault() {
    ArraySchema inst = new ArraySchema(null);
    assertValue(Undefined.VALUE, inst.getDefault(null));
    assertSameValue(arr(num(1), num(2), num(3)),
        inst.default$((JsFunction) (self, args) -> arr(num(1), num(2), num(3))).getDefault(null));
  }

  @Test
  void typeChecks() {
    ArraySchema inst = new ArraySchema(null);
    assertTrue(inst.isType(arr()));
    assertFalse(inst.isType(obj()));
    assertFalse(inst.isType("true"));
    assertFalse(inst.isType(num(Double.NaN)));
    assertFalse(inst.isType(num(34545)));
    assertFalse(inst.isType(null));
    assertTrue(inst.nullable(Undefined.VALUE).isType(null));
  }

  @Test
  void castsTheChildren() {
    assertSameValue(arr(num(1), num(3)),
        cast(new ArraySchema(null).of(new NumberSchema()), arr("1", "3")));
  }

  @Test
  void concatsTheSubType() {
    assertTrue(Js.truthy(((ArraySchema) new ArraySchema(new NumberSchema())
        .concat(new ArraySchema(null))).innerType));
    ArraySchema merged = (ArraySchema) new ArraySchema(new NumberSchema())
        .concat(new ArraySchema(new NumberSchema().required(Undefined.VALUE)));
    // a validation error's Object.prototype.toString tag is the error's own
    assertEquals("[object Error]", Js.objectTag(ValidationError.of("", null, null, null, null)));
    assertEquals("number", ((Schema) merged.innerType).schemaType());
    Object thrown = org.junit.jupiter.api.Assertions.assertThrows(RuntimeException.class,
        () -> TestValues.await(merged.validateAt("[0]", Undefined.VALUE, new Types.InternalOptions())));
    assertTrue(thrown instanceof com.jquense.yup.js.JsThrow, "the validation threw " + thrown);
  }

  @Test
  void passesOptionsToTheChildren() {
    Types.InternalOptions strip = new Types.InternalOptions();
    strip.stripUnknown = Boolean.TRUE;
    assertSameValue(arr(obj("name", "john")),
        cast(new ArraySchema(null).of(new ObjectSchema(obj("name", new StringSchema()))),
            arr(obj("id", num(1), "name", "john")), strip));
  }

  @Test
  void basicValidationsFail() {
    assertFalse(valid(new ArraySchema(null).required(Undefined.VALUE), Undefined.VALUE));
    assertFalse(valid(new ArraySchema(null).required(Undefined.VALUE), null));
    assertFalse(valid(new ArraySchema(null), null));
    assertFalse(valid(new ArraySchema(null).length(num(2), Undefined.VALUE), arr(num(1), num(2), num(3))));
  }

  @Test
  void basicValidationsPass() {
    assertTrue(valid(new ArraySchema(null).required(Undefined.VALUE), arr()));
    assertTrue(valid(new ArraySchema(null).nullable(Undefined.VALUE), null));
    assertTrue(valid(new ArraySchema(null).length(num(3), Undefined.VALUE), arr(num(1), num(2), num(3))));
  }

  @Test
  void allowsUndefined() {
    assertTrue(valid(new ArraySchema(null).of(new NumberSchema().max(num(5), Undefined.VALUE)),
        Undefined.VALUE));
  }

  @Test
  void maxReplacesEarlierTests() {
    assertTrue(valid(new ArraySchema(null).max(num(4), Undefined.VALUE)
        .max(num(10), Undefined.VALUE), filledArray(5)));
  }

  @Test
  void minReplacesEarlierTests() {
    assertTrue(valid(new ArraySchema(null).min(num(10), Undefined.VALUE)
        .min(num(4), Undefined.VALUE), filledArray(5)));
  }

  @Test
  void respectsTheSubTypeValidations() {
    ArraySchema inst = new ArraySchema(null).of(new NumberSchema().max(num(5), Undefined.VALUE));
    assertFalse(valid(inst, arr("gg", num(3))));
    assertFalse(valid(inst, arr(num(7), num(3))));
    assertSameValue(arr(num(4), num(3)), validate(inst, arr("4", num(3))));
  }

  @Test
  void definedValidationCastsTheElements() {
    // the original spies on the string schema's cast and sees it called once: the array casts its element
    Object value = validate(new ArraySchema(new StringSchema()).defined(Undefined.VALUE), arr(num(5)));
    assertEquals("5", ((JsArray) value).get(0));
  }

  @Test
  void respectsAbortEarly() {
    ArraySchema inst = new ArraySchema(null)
        .of(new ObjectSchema(obj("str", new StringSchema().required(Undefined.VALUE))))
        .test(failingTest("name", "oops"));
    Object first = arr(obj("str", ""));
    ValidationError error = validateInvalid(inst, first);
    assertSameValue(first, error.value());
    assertEquals(List.of("oops"), messages(error));

    Types.InternalOptions noAbort = new Types.InternalOptions();
    noAbort.abortEarly = Boolean.FALSE;
    error = validateInvalid(inst, first, noAbort);
    assertSameValue(first, error.value());
    assertEquals(List.of("[0].str is a required field", "oops"), messages(error));
  }

  @Test
  void respectsDisableStackTrace() {
    ArraySchema inst = new ArraySchema(null)
        .of(new ObjectSchema(obj("str", new StringSchema().required(Undefined.VALUE))));
    JsArray data = arr(obj("str", Undefined.VALUE), obj("str", Undefined.VALUE));
    assertFalse(validateInvalid(inst.strict(Undefined.VALUE), data).isStackless());
    Types.InternalOptions noStack = new Types.InternalOptions();
    noStack.disableStackTrace = Boolean.TRUE;
    assertTrue(validateInvalid(inst.strict(Undefined.VALUE), data, noStack).isStackless());
  }

  @Test
  void compactsTheArrays() {
    JsArray values = arr("", num(1), num(0), num(4), Boolean.FALSE, null);
    ArraySchema inst = new ArraySchema(null);
    assertSameValue(arr(num(1), num(4)), cast(inst.compact(Undefined.VALUE), values));
    assertSameValue(arr("", num(1), num(0), num(4), Boolean.FALSE),
        cast(inst.compact((JsFunction) (self, args) -> args.get(0) == null
            || args.get(0) == Undefined.VALUE), values));
  }

  @Test
  void ensuresArrays() {
    ArraySchema inst = new ArraySchema(null).ensure();
    JsArray a = arr(num(1), num(4));
    assertSame(a, cast(inst, a));
    assertSameValue(arr(), cast(inst, null));
    // nullable is redundant since this should always produce an array, but null must still become one
    assertSameValue(arr(), cast(inst.nullable(Undefined.VALUE), null));
    assertSameValue(arr(num(1)), cast(inst, num(1)));
    assertSameValue(arr(num(1)), cast(inst.nullable(Undefined.VALUE), num(1)));
  }

  @Test
  void passesTheResolvedPathToTheDescendants() {
    // the original's builder asserts the path it is called with; the paths are the elements' ones
    List<Object> seenPaths = new java.util.ArrayList<>();
    StringSchema itemSchema = new StringSchema().when(new JsArray(), (JsFunction) (self, args) -> {
      seenPaths.add(Js.getMember(args.get(2), "path"));
      return new StringSchema().required(Undefined.VALUE);
    });
    validate(new ArraySchema(null).of(itemSchema), arr("2", "3"));
    // the original checks every path it is called with is one of the elements' paths
    for (Object seen : seenPaths) {
      assertTrue("[0]".equals(seen) || "[1]".equals(seen), "the path " + seen);
    }
  }

  @Test
  void maintainsSparsenessThroughValidation() {
    JsArray sparseArray = new JsArray(2);
    sparseArray.set(1, num(1));
    Object value = validate(new ArraySchema(null).of(new NumberSchema()), sparseArray);
    assertFalse(sparseArray.hasIndex(0));
    assertFalse(((JsArray) value).hasIndex(0));
    assertEquals(num(1), ((JsArray) value).get(1));
  }

  @Test
  void validatesEmptySlotsInSparseArrays() {
    JsArray sparseArray = new JsArray(2);
    sparseArray.set(1, num(1));
    assertFalse(valid(new ArraySchema(null)
        .of(new NumberSchema().required(Undefined.VALUE)), sparseArray));
  }

  /** An array of the given length, every slot filled with 0. */
  private static JsArray filledArray(int length) {
    JsArray out = new JsArray(length);
    for (int i = 0; i < length; i++) {
      out.set(i, num(0));
    }
    return out;
  }

  /** The test configuration of a test that always fails, with its name and message. */
  private static Validation.TestConfig failingTest(Object name, Object message) {
    Validation.TestConfig config = new Validation.TestConfig();
    config.name = name;
    config.message = message;
    config.test = (self, args) -> Boolean.FALSE;
    return config;
  }

  /** Options with assert: false, the cast that answers what it could not cast. */
  private static Types.InternalOptions noAssert() {
    Types.InternalOptions options = new Types.InternalOptions();
    options.assertValue = Boolean.FALSE;
    return options;
  }
}
