// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/mixed.ts: the methods every schema kind shares.
package com.jquense.yup;

import static com.jquense.yup.TestValues.arr;
import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.context;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.valid;
import static com.jquense.yup.TestValues.validate;
import static com.jquense.yup.TestValues.validateInvalid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the shared schema members: optionality, defaults, tests, conditions, concat and describe. */
class MixedSchemaTest {
  private static Schema mixed() {
    return new MixedSchema(Undefined.VALUE);
  }

  @Test
  void isNotNullableByDefault() {
    Schema inst = mixed();
    assertFalse((Boolean) TestValues.await(inst.isValid(null, new Types.InternalOptions())));
    assertTrue((Boolean) TestValues.await(inst.nullable(Undefined.VALUE)
        .isValid(null, new Types.InternalOptions())));
  }

  @Test
  void castReturnsTheDefaultWhenUndefined() {
    Schema inst = mixed().default$("hello");
    assertEquals("hello", cast(inst, Undefined.VALUE));
  }

  @Test
  void getDefaultReturnsTheDefaultValue() {
    StringSchema inst = (StringSchema) new StringSchema().default$("hi");
    assertEquals("hi", inst.getDefault(new Types.InternalOptions()));
    assertEquals("hi", inst.getDefault(null));
  }

  @Test
  void getDefaultUsesTheContextThroughACondition() {
    Schema inst = new StringSchema().when("$foo", obj(
        "is", "greet",
        "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).default$("hi")));
    Types.InternalOptions options = context(obj("foo", "greet"));
    assertEquals("hi", inst.getDefault(options));
  }

  @Test
  void validatesTheConfiguredTypeCheck() {
    Schema schema = new MixedSchema((JsFunction) (self, args) -> args.get(0) instanceof String);
    schema.default$(num(1));
    assertFalse(schema.isType(num(1)));
    assertTrue(schema.isType("foo"));

    ValidationError error = validateInvalid(schema, num(1));
    assertTrue(message(error).contains("this must match the configured type"), message(error));

    Schema typed = new MixedSchema(obj(
        "type", "string",
        "check", (JsFunction) (self, args) -> args.get(0) instanceof String));
    assertFalse(typed.isType(num(1)));
    assertTrue(typed.isType("foo"));
    error = validateInvalid(typed, num(1));
    assertEquals("this must be a `string` type, but the final value was: `1`.", message(error));
  }

  @Test
  void ignoreOptionalitySkipsTheMissingValueChecks() {
    Types.InternalOptions options = new Types.InternalOptions();
    options.assertValue = "ignore-optionality";
    assertEquals(null, new StringSchema().required(Undefined.VALUE).cast(null, options));
    assertValue(Undefined.VALUE, new StringSchema().required(Undefined.VALUE).cast(Undefined.VALUE, options));
  }

  @Test
  void warnsAboutNullValues() {
    ValidationError error = validateInvalid(new StringSchema().strict(Undefined.VALUE), null);
    assertEquals("this cannot be null", message(error));
  }

  @Test
  void validatesAtThePathItIsGiven() {
    ArraySchema inner = new ArraySchema(null)
        .of(new ObjectSchema(obj(
            "loose", new BooleanSchema(),
            "bar", new StringSchema().when("loose", obj(
                "is", Boolean.TRUE,
                "otherwise", (JsFunction) (self, args) -> ((Schema) args.get(0)).strict(Undefined.VALUE))))));
    ObjectSchema schema = new ObjectSchema(obj("foo", inner));
    JsObject value = obj("foo", arr(obj("bar", num(1)), obj("bar", num(1), "loose", Boolean.TRUE)));

    Object first = TestValues.await(schema.validateAt("foo[1].bar", value, new Types.InternalOptions()));
    assertEquals("1", first);

    ValidationError error = TestValues.awaitInvalid(
        schema.validateAt("foo[0].bar", value, new Types.InternalOptions()));
    assertTrue(message(error).contains("bar must be a `string` type"), message(error));
  }

  @Test
  void printsTheOriginalValueInTheCastError() {
    ValidationError error = validateInvalid(new NumberSchema(), "john");
    assertTrue(message(error).contains("the final value was: `NaN`"), message(error));
    assertTrue(message(error).contains("cast from the value `\"john\"`"), message(error));
  }

  @Test
  void allowsFunctionMessages() {
    Schema inst = new StringSchema().label("My string").required(
        (JsFunction) (self, args) -> {
          Object label = Js.getMember(args.get(0), "label");
          return Strings.jsToString(label) + " is required";
        });
    ValidationError error = validateInvalid(inst, Undefined.VALUE);
    assertEquals("My string is required", message(error));
  }

  @Test
  void checksTypesWithTheCustomMessage() {
    Schema inst = new StringSchema().strict(Undefined.VALUE).typeError("must be a ${type}!");
    ValidationError error = validateInvalid(inst, num(5));
    assertEquals("typeError", Strings.jsToString(error.type()));
    assertEquals("must be a string!", message(error));
    assertEquals(0, error.inner().size());

    Types.InternalOptions options = new Types.InternalOptions();
    options.abortEarly = Boolean.FALSE;
    error = validateInvalid(inst, num(5), options);
    assertValue(Undefined.VALUE, error.type());
    assertEquals("must be a string!", message(error));
    assertEquals(1, error.inner().size());
  }

  @Test
  void limitsValuesToOneOf() {
    Schema inst = mixed().oneOf(JsArray.of(num(5), "hello"), Undefined.VALUE);
    assertTrue((Boolean) TestValues.await(inst.isValid(num(5), new Types.InternalOptions())));
    assertTrue((Boolean) TestValues.await(inst.isValid("hello", new Types.InternalOptions())));
    ValidationError error = validateInvalid(inst, num(6));
    assertEquals("this must be one of the following values: 5, hello", message(error));
  }

  @Test
  void limitsValuesToOneOfThroughRefs() {
    JsArray someValues = JsArray.of(num(1), num(2), num(3));
    Object contextValue = obj("someValues", someValues);
    Schema inst = mixed().oneOf(JsArray.of(
        new Reference("$someValues[0]", Undefined.VALUE),
        new Reference("$someValues[1]", Undefined.VALUE),
        new Reference("$someValues[2]", Undefined.VALUE)), Undefined.VALUE);
    Types.InternalOptions options = context(contextValue);
    assertEquals(num(1), validate(inst, num(1), options));

    ValidationError error = validateInvalid(inst, num(4), options);
    assertEquals("oneOf", Strings.jsToString(error.type()));
    Object resolved = Js.getMember(error.params(), "resolved");
    TestValues.assertSameValue(someValues, resolved);
  }

  @Test
  void notRequiredAcceptsTheMissingValues() {
    Schema inst = mixed().required(Undefined.VALUE);
    assertTrue((Boolean) TestValues.await(inst.isValid("test", new Types.InternalOptions())));
    assertTrue((Boolean) TestValues.await(inst.isValid(num(1), new Types.InternalOptions())));
    ValidationError error = validateInvalid(inst, Undefined.VALUE);
    assertEquals("this is a required field", message(error));
    Schema next = inst.notRequired();
    assertTrue((Boolean) TestValues.await(next.isValid(Undefined.VALUE, new Types.InternalOptions())));
  }

  @Test
  void oneOfWorksWithRefs() {
    ObjectSchema inst = new ObjectSchema(obj(
        "foo", new StringSchema(),
        "bar", new StringSchema().oneOf(JsArray.of(new Reference("foo", Undefined.VALUE), "b"), Undefined.VALUE)));
    TestValues.await(inst.validate(obj("foo", "a", "bar", "a"), new Types.InternalOptions()));
    ValidationError error = TestValues.awaitInvalid(
        inst.validate(obj("foo", "foo", "bar", "bar"), new Types.InternalOptions()));
    assertTrue(error instanceof ValidationError);
  }

  @Test
  void excludesTheNotOneOfValues() {
    Schema inst = mixed().nullable(Undefined.VALUE)
        .notOneOf(JsArray.of(num(5), "hello"), Undefined.VALUE);
    assertTrue(valid(inst, num(6)));
    assertTrue(valid(inst, "hfhfh"));
    assertTrue(valid(inst.oneOf(JsArray.of(num(5)), Undefined.VALUE), num(5)));
    assertFalse(valid(inst, num(5)));
    assertFalse(valid(inst.required(Undefined.VALUE), null));
    ValidationError error = validateInvalid(inst, num(5));
    assertEquals("this must not be one of the following values: 5, hello", message(error));
  }

  @Test
  void runsTheTypeSubsetOfValidationsFirst() {
    boolean[] called = {false};
    Schema inst = new StringSchema().strict(Undefined.VALUE).test(testConfig(
        (JsFunction) (self, args) -> {
          called[0] = true;
          return Boolean.TRUE;
        }, "test", "boom", false, Undefined.VALUE, false));
    assertThrows(RuntimeException.class, () -> validate(inst, num(25)));
    assertFalse(called[0], "the test ran although the type check failed first");
  }

  @Test
  void respectsStrict() {
    Schema inst = new StringSchema().oneOf(JsArray.of("hello", "5"), Undefined.VALUE);
    assertTrue((Boolean) TestValues.await(inst.isValid(num(5), new Types.InternalOptions())));
    assertFalse((Boolean) TestValues.await(inst.strict(Undefined.VALUE)
        .isValid(num(5), new Types.InternalOptions())));
  }

  @Test
  void respectsAbortEarly() {
    Schema inst = new StringSchema().trim(Undefined.VALUE).min(num(10), Undefined.VALUE);
    Types.InternalOptions options = new Types.InternalOptions();
    options.abortEarly = Boolean.FALSE;

    ValidationError strict = TestValues.awaitInvalid(
        inst.strict(Undefined.VALUE).validate(" hi ", new Types.InternalOptions()));
    assertTrue(message(strict).contains("must be a trimmed string"), message(strict));

    ValidationError all = TestValues.awaitInvalid(inst.strict(Undefined.VALUE).validate(" hi ", options));
    assertTrue(message(all).contains("2 errors"), message(all));
  }

  @Test
  void overloadsTest() {
    JsFunction noop = (JsFunction) (self, args) -> Undefined.VALUE;
    Schema inst = mixed().test(testConfig(noop, "test", Undefined.VALUE, false, Undefined.VALUE, false));
    assertEquals(1, inst.tests.size());
    assertEquals(noop, inst.tests.get(0).options.test);
    assertEquals("${path} is invalid", inst.tests.get(0).options.message);
  }

  @Test
  void fallsBackToTheDefaultMessage() {
    Schema inst = mixed().test(testConfig(
        (JsFunction) (self, args) -> Boolean.FALSE, Undefined.VALUE, Undefined.VALUE, false, Undefined.VALUE,
        false));
    ValidationError error = validateInvalid(inst, "foo");
    assertEquals("this is invalid", message(error));
  }

  @Test
  void allowsNonStringMessages() {
    JsObject message = JsObject.of("key", "foo");
    Schema inst = mixed().test(testConfig(
        (JsFunction) (self, args) -> Boolean.FALSE, "test", message, false, Undefined.VALUE, false));
    assertEquals(1, inst.tests.size());
    assertEquals(message, inst.tests.get(0).options.message);
    ValidationError error = validateInvalid(inst, "foo");
    TestValues.assertSameValue(message, error.message());
  }

  @Test
  void dedupesTestsWithTheSameFunction() {
    JsFunction noop = (JsFunction) (self, args) -> Undefined.VALUE;
    Schema inst = mixed().test(testConfig(noop, "test", " ", false, Undefined.VALUE, false))
        .test(testConfig(noop, "test", "asdasd", false, Undefined.VALUE, false));
    assertEquals(1, inst.tests.size());
    assertEquals("asdasd", inst.tests.get(0).options.message);
  }

  @Test
  void keepsTestsWithDifferentNames() {
    JsFunction noop = (JsFunction) (self, args) -> Undefined.VALUE;
    JsFunction anotherNoop = (JsFunction) (self, args) -> Undefined.VALUE;
    Schema inst = mixed().test(testConfig(noop, "test", " ", false, Undefined.VALUE, false))
        .test(testConfig(anotherNoop, "test-two", "asdasd", false, Undefined.VALUE, false));
    assertEquals(2, inst.tests.size());
  }

  @Test
  void respectsExclusiveValidation() {
    JsFunction noop = (JsFunction) (self, args) -> Undefined.VALUE;
    Schema exclusive = mixed().test(testConfig(noop, "test", "invalid", true, Undefined.VALUE, false));
    assertEquals(1, exclusive.tests.size());

    JsFunction anotherNoop = (JsFunction) (self, args) -> Undefined.VALUE;
    Schema stacked = mixed().test(testConfig(noop, "test", "invalid", false, Undefined.VALUE, false))
        .test(testConfig(anotherNoop, "test", "also invalid", false, Undefined.VALUE, false));
    assertEquals(2, stacked.tests.size());
  }

  @Test
  void replacesExistingTestsWithAnExclusiveOne() {
    JsFunction noop = (JsFunction) (self, args) -> Undefined.VALUE;
    assertEquals(1, mixed().test(testConfig(noop, "test", " ", false, Undefined.VALUE, false))
        .test(testConfig(noop, "test", " ", true, Undefined.VALUE, false)).tests.size());
  }

  @Test
  void replacesAnExclusiveTestWithStackedOnes() {
    JsFunction noop = (JsFunction) (self, args) -> Undefined.VALUE;
    JsFunction secondNoop = (JsFunction) (self, args) -> Undefined.VALUE;
    JsFunction thirdNoop = (JsFunction) (self, args) -> Undefined.VALUE;
    Schema inst = mixed().test(testConfig(noop, "test", " ", true, Undefined.VALUE, false))
        .test(testConfig(secondNoop, "test", " ", false, Undefined.VALUE, false))
        .test(testConfig(thirdNoop, "test", " ", false, Undefined.VALUE, false));
    assertEquals(2, inst.tests.size());
  }

  @Test
  void exclusiveTestsNeedAName() {
    assertThrows(RuntimeException.class, () -> mixed().test(testConfig(
        (JsFunction) (self, args) -> Undefined.VALUE, Undefined.VALUE, "invalid", true, Undefined.VALUE, false)));
  }

  @Test
  void exclusiveTestsReplaceThePreviousOnes() {
    Schema inst = mixed().test(testConfig(
        (JsFunction) (self, args) -> ((Double) args.get(0)) < 5,
        "max", "invalid", true, Undefined.VALUE, false));
    assertFalse((Boolean) TestValues.await(inst.isValid(num(8), new Types.InternalOptions())));

    Schema replaced = inst.test(testConfig(
        (JsFunction) (self, args) -> ((Double) args.get(0)) < 10,
        "max", "invalid", true, Undefined.VALUE, false));
    assertTrue((Boolean) TestValues.await(replaced.isValid(num(8), new Types.InternalOptions())));
  }

  @Test
  void callsTestsWithTheCorrectThis() {
    boolean[] called = {false};
    ObjectSchema inst = new ObjectSchema(obj(
        "other", mixed(),
        "test", mixed().test(testConfig((JsFunction) (self, args) -> {
          Types.TestContext ctx = (Types.TestContext) self;
          assertEquals("test", Strings.jsToString(ctx.path));
          TestValues.assertSameValue(obj("other", num(5), "test", "hi"), ctx.parent);
          TestValues.assertSameValue(obj("user", "jason"), ctx.options.context);
          called[0] = true;
          return Boolean.TRUE;
        }, "max", "invalid", true, Undefined.VALUE, false))));
    Types.InternalOptions options = context(obj("user", "jason"));
    TestValues.await(inst.validate(obj("other", num(5), "test", "hi"), options));
    assertTrue(called[0]);
  }

  @Test
  void testsCanReturnAnError() {
    Schema inst = mixed().test(testConfig(
        (JsFunction) (self, args) -> ((Types.TestContext) self).createError(JsObject.of("path", "my.path")),
        "max", "invalid ${path}", false, Undefined.VALUE, false));
    ValidationError error = validateInvalid(inst, "");
    assertEquals("my.path", Strings.jsToString(error.path()));
    assertEquals(List.of("invalid my.path"), error.errors());
  }

  @Test
  void usesTheReturnedErrorPathAndMessage() {
    Schema inst = mixed().test(testConfig(
        (JsFunction) (self, args) -> ((Types.TestContext) self)
            .createError(JsObject.of("message", "${path} nope!", "path", "my.path")),
        "max", "invalid ${path}", false, Undefined.VALUE, false));
    ValidationError error = validateInvalid(inst, obj("other", num(5), "test", "hi"));
    assertEquals("my.path", Strings.jsToString(error.path()));
    assertEquals(List.of("my.path nope!"), error.errors());
  }

  @Test
  void handlesConditionals() {
    Schema inst = mixed().when("prop", obj(
        "is", num(5),
        "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).required("from parent")));
    Types.InternalOptions withProp = new Types.InternalOptions();
    withProp.parent = obj("prop", num(5));
    Types.InternalOptions withoutProp = new Types.InternalOptions();
    withoutProp.parent = obj("prop", num(1));
    assertThrows(RuntimeException.class, () -> validate(inst, Undefined.VALUE, withProp));
    assertValue(Undefined.VALUE, validate(inst, Undefined.VALUE, withoutProp));
    assertValue("hello", validate(inst, "hello", withProp));

    Schema strInst = new StringSchema().when("prop", obj(
        "is", num(5),
        "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).required(Undefined.VALUE),
        "otherwise", (JsFunction) (self, args) -> ((StringSchema) args.get(0)).min(num(4), Undefined.VALUE)));
    assertThrows(RuntimeException.class, () -> validate(strInst, Undefined.VALUE, withProp));
    assertValue("hello", validate(strInst, "hello", withoutProp));
    assertThrows(RuntimeException.class, () -> validate(strInst, "hel", withoutProp));
  }

  @Test
  void handlesMultipleConditionals() {
    boolean[] called = {false};
    Schema inst = mixed().when(arr("$prop", "$other"), (JsFunction) (self, args) -> {
      List<Object> values = com.jquense.yup.util.JsValues.toArray(args.get(0));
      assertEquals(Boolean.TRUE, values.get(1));
      assertEquals(num(1), values.get(0));
      called[0] = true;
      return args.get(1);
    });
    inst.cast(obj(), context(obj("prop", num(1), "other", Boolean.TRUE)));
    assertTrue(called[0]);

    Schema isFive = mixed().when(arr("$prop", "$other"), obj(
        "is", num(5),
        "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).required(Undefined.VALUE)));
    assertFalse((Boolean) TestValues.await(
        isFive.isValid(Undefined.VALUE, context(obj("prop", num(5), "other", num(5))))));
  }

  @Test
  void requiresTheContextItNeeds() {
    Schema inst = mixed().when("$prop", obj(
        "is", num(5),
        "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).required("from context")));
    assertThrows(RuntimeException.class, () -> validate(inst, Undefined.VALUE, context(obj("prop", num(5)))));
    assertValue(Undefined.VALUE, validate(inst, Undefined.VALUE, context(obj("prop", num(1)))));
    assertValue("hello", validate(inst, "hello", context(obj("prop", num(5)))));

    Schema strInst = new StringSchema().when("$prop", obj(
        "is", (JsFunction) (self, args) -> Js.strictEquals(args.get(0), num(5)),
        "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).required(Undefined.VALUE),
        "otherwise", (JsFunction) (self, args) -> ((StringSchema) args.get(0)).min(num(4), Undefined.VALUE)));
    assertThrows(RuntimeException.class, () -> validate(strInst, Undefined.VALUE, context(obj("prop", num(5)))));
    assertValue("hello", validate(strInst, "hello", context(obj("prop", num(1)))));
    assertThrows(RuntimeException.class, () -> validate(strInst, "hel", context(obj("prop", num(1)))));
  }

  @Test
  void doesNotUseTheContextRefsInObjectCalculations() {
    ObjectSchema inst = new ObjectSchema(obj(
        "prop", new StringSchema().when("$prop", obj(
            "is", num(5),
            "then", (JsFunction) (self, args) -> ((Schema) args.get(0)).required("from context")))));
    TestValues.assertSameValue(obj("prop", Undefined.VALUE), inst.getDefault(null));
  }

  @Test
  void supportsSelfReferencesInConditions() {
    Schema inst = new NumberSchema().when(".", obj(
        "is", (JsFunction) (self, args) -> ((Double) args.get(0)) > 0,
        "then", (JsFunction) (self, args) -> ((NumberSchema) args.get(0)).min(num(5), Undefined.VALUE)));
    ValidationError error = validateInvalid(inst, num(4));
    assertTrue(message(error).contains("must be greater"), message(error));
    assertEquals(num(5), validate(inst, num(5)));
    assertEquals(num(-1), validate(inst, num(-1)));
  }

  @Test
  void supportsTheOptionsShortcutOfWhen() {
    Schema inst = new NumberSchema().when(obj(
        "is", (JsFunction) (self, args) -> ((Double) args.get(0)) > 0,
        "then", (JsFunction) (self, args) -> ((NumberSchema) args.get(0)).min(num(5), Undefined.VALUE)),
        Undefined.VALUE);
    ValidationError error = validateInvalid(inst, num(4));
    assertTrue(message(error).contains("must be greater"), message(error));
    assertEquals(num(5), validate(inst, num(5)));
    assertEquals(num(-1), validate(inst, num(-1)));
  }

  @Test
  void allowsNestedConditionsAndLazies() {
    Schema inst = new StringSchema().when("$check", obj(
        "is", (JsFunction) (self, args) -> args.get(0) instanceof String,
        "then", (JsFunction) (outerSelf, outerArgs) -> ((StringSchema) outerArgs.get(0)).when("$check", obj(
            "is", (JsFunction) (isSelf, isArgs) -> isArgs.get(0) instanceof String
                && com.jquense.yup.js.JsRegExp.create("hello", null).test(Strings.jsToString(isArgs.get(0))),
            "then", (JsFunction) (thenSelf, thenArgs) -> new LazySchema(
                (JsFunction) (lazySelf, lazyArgs) -> new StringSchema().min(num(6), Undefined.VALUE))))));
    assertValue("pass", validate(inst, "pass", context(obj("check", Boolean.FALSE))));
    ValidationError error = validateInvalid(inst, "pass", context(obj("check", "hello")));
    assertTrue(message(error).contains("must be at least"), message(error));
    assertValue("passes", validate(inst, "passes", context(obj("check", "hello"))));
  }

  @Test
  void usesTheLabelInTheErrorMessage() {
    String label = "Label";
    ObjectSchema inst = new ObjectSchema(obj(
        "prop", new StringSchema().required(Undefined.VALUE).label(label)));
    ValidationError error = validateInvalid(inst, obj());
    assertEquals(label + " is a required field", message(error));
  }

  @Test
  void addsMetaData() {
    Schema inst = new StringSchema().meta(obj("input", "foo")).meta(obj("foo", "bar"));
    TestValues.assertSameValue(obj("input", "foo", "foo", "bar"), inst.meta());
  }

  @Test
  void withMutationPassesTheSameInstance() {
    Schema[] seen = new Schema[1];
    Schema inst = mixed();
    inst.withMutation(schema -> {
      seen[0] = (Schema) schema;
      return null;
    });
    assertEquals(inst, seen[0]);
  }

  @Test
  void withMutationTemporarilyMakesTheSchemaMutable() {
    Schema inst = mixed();
    Schema[] result = new Schema[1];
    inst.withMutation(schema -> {
      // a mutation's clone is the schema itself, so the call returns the same instance.
      result[0] = (Schema) ((Schema) schema).label("inside");
      return null;
    });
    assertEquals(inst, result[0]);
    assertEquals("inside", result[0].spec.get("label"));
  }

  @Test
  void withMutationReturnsTheImmutabilityAfterwards() {
    Schema inst = mixed();
    inst.withMutation(schema -> null);
    Schema outside = inst.label("outside");
    assertNotEquals(inst, outside, "a clone outside a mutation is a new schema");
    assertEquals("outside", outside.spec.get("label"));
  }

  @Test
  void concatCarriesTheTestsOver() {
    Schema a = new StringSchema().required(Undefined.VALUE);
    Schema b = new StringSchema().min(num(10), Undefined.VALUE);
    Schema concatenated = (Schema) a.concat(b);
    assertEquals(2, concatenated.tests.size());
  }

  @Test
  void concatFailsOnDifferentTypes() {
    Schema a = new StringSchema();
    Schema b = new NumberSchema();
    Object thrown = assertThrows(RuntimeException.class, () -> a.concat(b));
    assertTrue(JsThrow.of(thrown).errorValue().name().equals("TypeError"),
        "concat threw " + thrown + ", not a TypeError");
  }

  @Test
  void concatDoesNotOverwriteLabelAndMetaWithUndefined() {
    Schema a = new StringSchema().label("a").meta(obj("a", num(1)));
    Schema b = new StringSchema();
    Schema concatenated = (Schema) a.concat(b);
    assertEquals("a", concatenated.spec.get("label"));
    TestValues.assertSameValue(obj("a", num(1)), concatenated.spec.get("meta"));
  }

  @Test
  void concatAllowsMixedAndAnyOtherType() {
    Schema a = mixed();
    Schema b = new StringSchema().required(Undefined.VALUE);
    Schema concatenated = (Schema) a.concat(b);
    // concat clones the second schema, so its type and spec win where they are set.
    assertEquals("string", concatenated.type);
    assertFalse(concatenated.spec.flag("optional"));
  }

  @Test
  void concatMaintainsUndefinedDefaults() {
    Schema a = new StringSchema().default$(Undefined.VALUE);
    Schema b = new StringSchema();
    assertTrue(a.concat(b).spec.has("default"));
  }

  @Test
  void concatPreservesOneOf() {
    Schema a = new StringSchema().oneOf(JsArray.of("hello"), Undefined.VALUE);
    Schema b = new StringSchema();
    Schema concatenated = (Schema) a.concat(b);
    ValidationError error = validateInvalid(concatenated, "nope");
    assertTrue(message(error).contains("must be one of"), message(error));
  }

  @Test
  void givesTheWhitelistPrecedenceToTheSecondInConcat() {
    Schema inst = (Schema) new StringSchema().oneOf(JsArray.of("a", "b", "c"), Undefined.VALUE)
        .concat(new StringSchema().notOneOf(JsArray.of("b"), Undefined.VALUE));
    assertTrue(valid(inst, "a"));
    assertFalse(valid(inst, "b"));
    assertTrue(valid(inst, "c"));
  }

  @Test
  void givesTheBlacklistPrecedenceToTheSecondInConcat() {
    Schema inst = (Schema) new StringSchema().notOneOf(JsArray.of("a", "b", "c"), Undefined.VALUE)
        .concat(new StringSchema().oneOf(JsArray.of("b", "c"), Undefined.VALUE));
    assertFalse(valid(inst, "a"));
    assertTrue(valid(inst, "b"));
    assertTrue(valid(inst, "c"));
  }

  @Test
  void defaultsAreValidatedButNotTransformed() {
    Schema inst = new StringSchema().trim(Undefined.VALUE).default$("  hi  ");
    ValidationError error = validateInvalid(inst, Undefined.VALUE);
    assertEquals("this must be a trimmed string", message(error));
  }

  @Test
  void definedFailsWhenTheValueIsUndefined() {
    ObjectSchema inst = new ObjectSchema(obj(
        "prop", new StringSchema().defined(Undefined.VALUE)));
    ValidationError error = validateInvalid(inst, obj());
    assertEquals("prop must be defined", message(error));
  }

  @Test
  void definedPassesWhenTheValueIsNullAndTheSchemaIsNullable() {
    ObjectSchema inst = new ObjectSchema(obj(
        "prop", ((StringSchema) new StringSchema().nullable(Undefined.VALUE)).defined(Undefined.VALUE)));
    assertTrue(valid(inst, obj("prop", null)));
  }

  @Test
  void definedPassesWhenTheValueIsNotUndefined() {
    ObjectSchema inst = new ObjectSchema(obj(
        "prop", new StringSchema().defined(Undefined.VALUE)));
    assertTrue(valid(inst, obj("prop", "prop value")));
  }

  private static Validation.TestConfig testConfig(JsFunction test, Object name, Object message,
      boolean exclusive, Object params, boolean skipAbsent) {
    return Validation.TestConfig.of(name, message, test, params, exclusive, skipAbsent);
  }
}
