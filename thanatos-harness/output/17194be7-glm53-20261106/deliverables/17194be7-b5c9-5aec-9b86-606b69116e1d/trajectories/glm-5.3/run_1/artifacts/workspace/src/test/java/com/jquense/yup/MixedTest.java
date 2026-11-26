// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.branch;
import static com.jquense.yup.TestSupport.isOf;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.Reach;
import org.junit.jupiter.api.Test;

/** The tests of the schema every other schema builds on, ported from test/mixed.ts. */
class MixedTest {

  @Test
  void isNotNullableByDefault() {
    Schema inst = Yup.mixed();
    assertEquals(Boolean.FALSE, await(inst.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(inst.nullable().isValid(JsNull.NULL, null)));
  }

  @Test
  void castReturnsTheDefaultWhenUndefined() {
    Schema inst = (Schema) Yup.mixed().default_(new Object[] {"hello"});
    assertEquals("hello", inst.cast(null, null));
  }

  @Test
  void getDefaultReturnsTheDefaultValue() {
    Schema inst = (Schema) Yup.string().default_(new Object[] {"hi"});
    assertEquals("hi", inst.getDefault(new JsObject()));
    assertEquals("hi", inst.getDefault(null));
  }

  @Test
  void getDefaultUsesTheContext() {
    Schema inst =
        Yup.string()
                .when(new Object[] {"$foo", optionsOf("is", "greet",
                      "then", branch(schema -> ((Schema) schema).default_(new Object[] {"hi"})))});
    assertEquals("hi", inst.getDefault(optionsOf("context", optionsOf("foo", "greet"))));
  }

  @Test
  void ignoresOptionalityWhereTheCastAllowsMissingValues() {
    assertEquals(null, Yup.string().required(null).cast(null, optionsOf("assert", "ignore-optionality")));
  }

  @Test
  void warnsAboutNullTypes() {
    ValidationError err = awaitRejection(Yup.string().strict().validate(JsNull.NULL, null));
    assertTrue(err.getMessage().contains("cannot be null"), err.getMessage());
  }

  @Test
  void checksTypes() {
    Schema inst = Yup.string().strict().typeError("must be a ${type}!");
    ValidationError err = awaitRejection(inst.validate(5.0, null));
    assertEquals("typeError", err.type());
    assertEquals("must be a string!", err.getMessage());
    assertEquals(0, err.inner().size());

    ValidationError many = awaitRejection(inst.validate(5.0, optionsOf("abortEarly", Boolean.FALSE)));
    assertEquals("must be a string!", many.getMessage());
    assertEquals(1, many.inner().size());
  }

  @Test
  void limitsValues() {
    Schema inst = Yup.mixed().oneOf(JsArray.of(5.0, "hello"), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(5.0, null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("hello", null)));

    ValidationError err = awaitRejection(inst.validate(6.0, null));
    assertEquals("this must be one of the following values: 5, hello", err.getMessage());
  }

  @Test
  void limitsValuesWithARef() {
    JsArray someValues = JsArray.of(1.0, 2.0, 3.0);
    JsObject context = optionsOf("someValues", someValues);
    Schema inst =
        Yup.mixed()
            .oneOf(
                JsArray.of(
                    Yup.ref("$someValues[0]", null),
                    Yup.ref("$someValues[1]", null),
                    Yup.ref("$someValues[2]", null)),
                null);
    assertEquals(1.0, await(inst.validate(1.0, optionsOf("context", context))));

    ValidationError err = awaitRejection(inst.validate(4.0, optionsOf("context", context)));
    assertEquals("oneOf", err.type());
    assertSameValue(someValues, ((JsObject) err.params()).get("resolved"), "the resolved values");
  }

  @Test
  void doesNotRequireTheFieldWhenNotRequiredWasSet() {
    Schema inst = Yup.mixed().required(null);
    assertEquals(Boolean.TRUE, await(inst.isValid("test", null)));
    assertEquals(Boolean.TRUE, await(inst.isValid(1.0, null)));
    awaitRejection(inst.validate(JsNull.NULL, null));
    Schema next = inst.notRequired();
    assertEquals(Boolean.TRUE, await(next.isValid(JsNull.NULL, null)));
  }

  @Test
  void oneOfValidatesItsValues() {
    Schema inst = Yup.mixed().oneOf(JsArray.of("hello"), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(null, null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("hello", null)));
    assertEquals(Boolean.TRUE, await(inst.nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(inst.isValid("YOLO", null)));
    assertEquals(Boolean.FALSE, await(inst.required(null).isValid(null, null)));
    assertEquals(Boolean.FALSE, await(inst.nullable().required(null).isValid(JsNull.NULL, null)));
  }

  @Test
  void oneOfWorksWithRefs() {
    Schema inst =
        Yup.object(null)
            .shape(
                optionsOf("foo", Yup.string(), "bar", Yup.string().oneOf(JsArray.of(Yup.ref("foo", null), "b"), null)),
                null);
    assertNotEquals(null, await(inst.validate(optionsOf("foo", "a", "bar", "a"), null)));
    awaitRejection(inst.validate(optionsOf("foo", "foo", "bar", "bar"), null));
  }

  @Test
  void excludesValues() {
    Schema inst = Yup.mixed().nullable().notOneOf(JsArray.of(5.0, "hello"), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(6.0, null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("hfhfh", null)));
    assertEquals(Boolean.TRUE, await(inst.oneOf(JsArray.of(5.0), null).isValid(5.0, null)));
    assertEquals(Boolean.TRUE, await(inst.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(5.0, null)));
    assertEquals(Boolean.FALSE, await(inst.required(null).isValid(null, null)));

    ValidationError err = awaitRejection(inst.validate(5.0, null));
    assertEquals("this must not be one of the following values: 5, hello", err.getMessage());
  }

  @Test
  void runsTheTypeSubsetOfValidationsFirst() {
    boolean[] called = {false};
    Schema inst =
        Yup.string()
            .strict()
            .test(
                new Object[] {
                  "test", "boom",
                  (CreateValidation.TestFunction)
                      (context, value) -> {
                        called[0] = true;
                        return Boolean.FALSE;
                      }
                });
    awaitRejection(inst.validate(25.0, null));
    assertFalse(called[0]);
  }

  @Test
  void respectsStrict() {
    Schema inst = Yup.string().oneOf(JsArray.of("hello", "5"), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(5.0, null)));
    assertEquals(Boolean.FALSE, await(inst.strict().isValid(5.0, null)));
  }

  @Test
  void respectsAbortEarly() {
    Schema inst = Yup.string().trim(null).min(10.0, null);
    ValidationError err = awaitRejection(inst.strict().validate(" hi ", null));
    assertTrue(err.getMessage().contains("must be a trimmed string"), err.getMessage());
    ValidationError many =
        awaitRejection(inst.strict().validate(" hi ", optionsOf("abortEarly", Boolean.FALSE)));
    assertTrue(many.getMessage().contains("2 errors"), many.getMessage());
  }

  @Test
  void fallsBackToTheDefaultMessage() {
    Schema inst = Yup.mixed().test(new Object[] {fails()});
    ValidationError err = awaitRejection(inst.validate("foo", null));
    assertEquals("this is invalid", err.getMessage());
  }

  @Test
  void dedupesTestsOfTheSameNameAndFunction() {
    JsFunction noop = noop();
    Schema inst = Yup.mixed().test(new Object[] {"test", " ", noop});
    assertEquals(1, inst.tests.size());
    Schema again = inst.test(new Object[] {"test", "asdasd", noop});
    assertEquals(1, again.tests.size());
  }

  @Test
  void doesNotDedupeDifferentTestNames() {
    Schema inst =
        Yup.mixed().test(new Object[] {"test", " ", noop()}).test(new Object[] {"test-two", "asdasd", noop()});
    assertEquals(2, inst.tests.size());
  }

  @Test
  void respectsExclusiveValidation() {
    Schema inst =
        Yup.mixed()
            .test(
                new Object[] {
                  optionsOf(
                      "message",
                      "invalid",
                      "exclusive",
                      Boolean.TRUE,
                      "name",
                      "test",
                      "test",
                      noop())
                });
    assertEquals(1, inst.tests.size());

    Schema stacked =
        Yup.mixed()
            .test(new Object[] {optionsOf("message", "invalid", "name", "test", "test", noop())})
            .test(new Object[] {optionsOf("message", "also invalid", "name", "test", "test", noop())});
    assertEquals(2, stacked.tests.size());
  }

  @Test
  void replacesExistingTestsWithAnExclusiveTest() {
    Schema inst =
        Yup.mixed()
            .test(new Object[] {optionsOf("name", "test", "message", " ", "test", noop())})
            .test(new Object[] {optionsOf("name", "test", "exclusive", Boolean.TRUE, "message", " ", "test", noop())});
    assertEquals(1, inst.tests.size());
  }

  @Test
  void replacesExistingExclusiveTestsWithNonExclusiveOnes() {
    Schema inst =
        Yup.mixed()
            .test(new Object[] {optionsOf("name", "test", "exclusive", Boolean.TRUE, "message", " ", "test", noop())})
            .test(new Object[] {optionsOf("name", "test", "message", " ", "test", noop())})
            .test(new Object[] {optionsOf("name", "test", "message", " ", "test", noop())});
    assertEquals(2, inst.tests.size());
  }

  @Test
  void exclusiveTestsNeedAName() {
    assertThrows(
        RuntimeException.class,
        () ->
            Yup.mixed().test(new Object[] {optionsOf("message", "invalid", "exclusive", Boolean.TRUE, "test", noop())}));
  }

  @Test
  void exclusiveTestsReplaceEarlierOnes() {
    Schema inst =
        Yup.mixed()
            .test(
                new Object[] {
                  optionsOf(
                      "message",
                      "invalid",
                      "exclusive",
                      Boolean.TRUE,
                      "name",
                      "max",
                      "test",
                      lessThan(5.0))
                });
    assertEquals(Boolean.FALSE, await(inst.isValid(8.0, null)));

    Schema replaced =
        inst.test(
            new Object[] {
              optionsOf(
                  "message",
                  "invalid",
                  "exclusive",
                  Boolean.TRUE,
                  "name",
                  "max",
                  "test",
                  lessThan(10.0))
            });
    assertEquals(Boolean.TRUE, await(replaced.isValid(8.0, null)));
  }

  @Test
  void testsSeeTheirPathParentAndContext() {
    boolean[] called = {false};
    CreateValidation.TestFunction observer =
        (context, value) -> {
          assertEquals("test", context.path);
          assertSameValue(optionsOf("other", 5.0, "test", "hi"), context.parent, "the parent");
          assertSameValue(
              optionsOf("user", "jason"), ((JsObject) context.options).get("context"), "the context");
          called[0] = true;
          return Boolean.TRUE;
        };
    Schema test =
        Yup.mixed()
            .test(
                new Object[] {
                  optionsOf(
                      "message", "invalid", "exclusive", Boolean.TRUE, "name", "max", "test", observer)
                });
    ObjectSchema inst = Yup.object(null).shape(optionsOf("other", Yup.mixed(), "test", test), null);
    assertNotEquals(
        null,
        await(
            inst.validate(
                optionsOf("other", 5.0, "test", "hi"),
                optionsOf("context", optionsOf("user", "jason")))));
    assertTrue(called[0]);
  }

  @Test
  void testsReachTheirNestedParent() {
    Object[] finalFrom = {null};
    Object[] finalOptions = {null};
    JsObject testFixture =
        optionsOf(
            "firstField",
            "test",
            "second",
            JsArray.of(optionsOf("thirdField", "test3"), optionsOf("thirdField", "test4")));

    ObjectSchema third =
        Yup.object(null)
            .shape(
                optionsOf(
                    "thirdField",
                    Yup.mixed()
                        .test(
                            new Object[] {
                              "test",
                              (CreateValidation.TestFunction)
                                  (context, value) -> {
                                    finalFrom[0] = context.from;
                                    finalOptions[0] = context.options;
                                    return Boolean.TRUE;
                                  }
                            })),
                null);

    ArraySchema second = Yup.array(third);
    ObjectSchema first =
        Yup.object(null).shape(optionsOf("firstField", Yup.mixed(), "second", second), null);

    assertNotEquals(null, await(first.validate(testFixture, null)));

    JsArray from = (JsArray) finalFrom[0];
    JsObject firstOptions = (JsObject) finalOptions[0];
    int index = (int) Math.round(((Number) firstOptions.get("index")).doubleValue());
    assertSameValue(
        ((JsArray) testFixture.get("second")).get(index),
        ((JsObject) from.get(0)).get("value"),
        "the inner parent");
    assertEquals(third, ((JsObject) from.get(0)).get("schema"));
    assertSameValue(testFixture, ((JsObject) from.get(1)).get("value"), "the outer parent");
    assertEquals(first, ((JsObject) from.get(1)).get("schema"));
  }

  @Test
  void testsCanReturnAnError() {
    Schema inst =
        Yup.mixed()
            .test(
                new Object[] {
                  optionsOf(
                      "message",
                      "invalid ${path}",
                      "name",
                      "max",
                      "test",
                      (CreateValidation.TestFunction)
                          (context, value) -> context.createError(optionsOf("path", "my.path")))
                });
    ValidationError err = awaitRejection(inst.validate("", null));
    assertEquals("my.path", err.path());
    assertEquals(java.util.List.of("invalid my.path"), err.errors());
  }

  @Test
  void usesTheReturnedErrorPathAndMessage() {
    Schema inst =
        Yup.mixed()
            .test(
                new Object[] {
                  optionsOf(
                      "message",
                      "invalid ${path}",
                      "name",
                      "max",
                      "test",
                      (CreateValidation.TestFunction)
                          (context, value) ->
                              context.createError(
                                  optionsOf("message", "${path} nope!", "path", "my.path")))
                });
    ValidationError err = awaitRejection(inst.validate(optionsOf("other", 5.0, "test", "hi"), null));
    assertEquals("my.path", err.path());
    assertEquals(java.util.List.of("my.path nope!"), err.errors());
  }

  @Test
  void allowsCustomValidation() {
    Schema inst =
        Yup.string().test(new Object[] {"name", "test a", (CreateValidation.TestFunction) (c, v) -> "jim".equals(v)});
    ValidationError err = awaitRejection(inst.validate("joe", null));
    assertEquals("test a", err.getMessage());
  }

  @Test
  void withMutationPassesTheSameInstance() {
    Schema inst = Yup.mixed();
    Object[] passed = {null};
    inst.withMutation(
        schema -> {
          passed[0] = schema;
          return null;
        });
    assertEquals(inst, passed[0]);
  }

  @Test
  void withMutationTemporarilyMakesMutable() {
    Schema inst = Yup.mixed();
    assertEquals(0, inst.tests.size());
    inst.withMutation(
        schema -> {
          schema.test(new Object[] {"a", (CreateValidation.TestFunction) (c, v) -> Boolean.TRUE});
          return null;
        });
    assertEquals(1, inst.tests.size());
  }

  @Test
  void withMutationReturnsImmutability() {
    Schema inst = Yup.mixed();
    inst.withMutation(schema -> null);
    assertEquals(0, inst.tests.size());
    inst.test(new Object[] {"a", (CreateValidation.TestFunction) (c, v) -> Boolean.TRUE});
    assertEquals(0, inst.tests.size());
  }

  @Test
  void withMutationNests() {
    Schema inst = Yup.mixed();
    assertEquals(0, inst.tests.size());
    inst.withMutation(
        schema -> {
          schema.withMutation(
              inner -> {
                inner.test(new Object[] {"a", (CreateValidation.TestFunction) (c, v) -> Boolean.TRUE});
                return null;
              });
          schema.test(new Object[] {"b", (CreateValidation.TestFunction) (c, v) -> Boolean.TRUE});
          return null;
        });
    assertEquals(2, inst.tests.size());
  }

  private ObjectSchema concatFixture() {
    return Yup.object(null)
        .shape(
            optionsOf("str", Yup.string().required(null), "obj", Yup.object(null).shape(optionsOf("str", Yup.string()), null)),
            null);
  }

  private Schema concatted() {
    return concatFixture()
            .concat(
                Yup.object(null)
                    .shape(
                        optionsOf(
                            "str",
                            Yup.string().required(null).trim(null),
                            "str2",
                            Yup.string().required(null),
                            "obj",
                            Yup.object(null).shape(optionsOf("str", Yup.string().required(null)), null)),
                        null));
  }

  @Test
  void concatCarriesTheRightNumberOfTests() {
    Schema str = (Schema) Reach.reach(concatted(), "str", null, null);
    assertEquals(2, str.tests.size());
  }

  @Test
  void concatValidatesCorrectly() {
    Schema inst = concatFixture();
    Schema next = concatted();

    assertEquals(
        Boolean.TRUE,
        await(inst.isValid(optionsOf("str", "hi", "str2", "hi", "obj", new JsObject()), null)));
    assertSameValue(
        optionsOf("str", "hi", "str2", "hi", "obj", optionsOf("str", "hi")),
        await(next.validate(optionsOf("str", " hi  ", "str2", "hi", "obj", optionsOf("str", "hi")), null)),
        "the concat result");

    ValidationError missingInner =
        awaitRejection(next.validate(optionsOf("str", "hi", "str2", "hi", "obj", new JsObject()), null));
    assertEquals("obj.str is a required field", missingInner.getMessage());
    ValidationError missingOuter =
        awaitRejection(next.validate(optionsOf("str2", "hi", "obj", optionsOf("str", "hi")), null));
    assertEquals("str is a required field", missingOuter.getMessage());
  }

  @Test
  void concatCarriesOverTransforms() {
    Schema inst = Yup.string().trim(null);
    assertEquals("hello", inst.concat(Yup.string().min(4.0, null)).cast(" hello  ", null));
    assertEquals(Boolean.FALSE, await(inst.concat(Yup.string().min(4.0, null)).isValid(" he  ", null)));
  }

  @Test
  void concatFailsOnDifferentTypes() {
    Schema inst = (Schema) Yup.string().default_(new Object[] {"hi"});
    assertThrows(RuntimeException.class, () -> inst.concat(Yup.object(null)));
  }

  @Test
  void concatDoesNotOverwriteLabelAndMetaWithUndefined() {
    Schema base = Yup.mixed().label("Test Label").meta(optionsOf("testField", "test field"));
    Schema next = base.concat(Yup.mixed());
    assertEquals("Test Label", next.spec.get("label"));
    assertEquals("test field", ((JsObject) next.spec.get("meta")).get("testField"));
  }

  @Test
  void concatAllowsMixedAndAnotherType() {
    Schema next = (Schema) ((Schema) Yup.mixed().default_(new Object[] {"hi"})).concat(Yup.string());
    assertEquals("string", next.type);
  }

  @Test
  void concatValidatesWithMixedAndAnotherType() {
    Schema inst = Yup.mixed().concat(Yup.number());
    ValidationError err = awaitRejection(inst.validate(new JsArray(), null));
    assertTrue(err.getMessage().contains("must be a `number` type"), err.getMessage());
  }

  @Test
  void concatMaintainsUndefinedDefaults() {
    Schema inst = (Schema) Yup.string().default_(new Object[] {"hi"});
    assertEquals(null, ((Schema) inst.concat(Yup.string().default_(new Object[] {null}))).getDefault(null));
  }

  @Test
  void concatPreservesOneOf() {
    Schema inst = Yup.string().oneOf(JsArray.of("a"), null).concat(Yup.string().default_(new Object[] {"hi"}));
    assertEquals(Boolean.TRUE, await(inst.isValid("a", null)));
  }

  @Test
  void concatOverridesPresence() {
    Schema inst = Yup.string().required(null).concat(Yup.string().nullable());
    assertEquals(Boolean.TRUE, await(inst.isValid(JsNull.NULL, null)));
  }

  @Test
  void concatGivesTheWhitelistPrecedenceToTheSecond() {
    Schema inst =
        Yup.string()
            .oneOf(JsArray.of("a", "b", "c"), null)
            .concat(Yup.string().notOneOf(JsArray.of("b"), null));
    assertEquals(Boolean.TRUE, await(inst.isValid("a", null)));
    assertEquals(Boolean.FALSE, await(inst.isValid("b", null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("c", null)));
  }

  @Test
  void concatGivesTheBlacklistPrecedenceToTheSecond() {
    Schema inst =
        Yup.string()
            .notOneOf(JsArray.of("a", "b", "c"), null)
            .concat(Yup.string().oneOf(JsArray.of("b", "c"), null));
    assertEquals(Boolean.FALSE, await(inst.isValid("a", null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("b", null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("c", null)));
  }

  @Test
  void concatsWhitelistsWithRefs() {
    Schema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "x",
                    Yup.string().required(null),
                    "y",
                    Yup.string()
                        .oneOf(JsArray.of(Yup.ref("$x", null), "b", "c"), null)
                        .concat(Yup.string().notOneOf(JsArray.of("c", Yup.ref("$x", null)), null))),
                null);
    assertEquals(Boolean.FALSE, await(inst.isValid(optionsOf("x", "a", "y", "a"), null)));
    assertEquals(Boolean.TRUE, await(inst.isValid(optionsOf("x", "a", "y", "b"), null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(optionsOf("x", "a", "y", "c"), null)));
  }

  @Test
  void defaultsAreValidatedButNotTransformed() {
    Schema inst = (Schema) Yup.string().trim(null).default_(new Object[] {"  hi  "});
    ValidationError err = awaitRejection(inst.validate(null, null));
    assertEquals("this must be a trimmed string", err.getMessage());
  }

  @Test
  void handlesConditionals() {
    Schema inst =
        Yup.mixed()
            .when(new Object[] {"prop", optionsOf("is", 5.0, "then", branch(schema -> ((Schema) schema).required("from parent")))});
    awaitRejection(inst.validate(JsNull.NULL, optionsOf("parent", optionsOf("prop", 5.0))));
    assertEquals(null, await(inst.validate(null, optionsOf("parent", optionsOf("prop", 1.0)))));
    assertNotEquals(null, await(inst.validate("hello", optionsOf("parent", optionsOf("prop", 5.0)))));

    Schema strInst =
        Yup.string()
            .when(
                new Object[] {
                  "prop",
                  optionsOf(
                      "is",
                      5.0,
                      "then",
                      branch(schema -> ((Schema) schema).required(null)),
                      "otherwise",
                      branch(schema -> ((StringSchema) schema).min(4.0, null)))
                });
    awaitRejection(strInst.validate(null, optionsOf("parent", optionsOf("prop", 5.0))));
    assertNotEquals(null, await(strInst.validate("hello", optionsOf("parent", optionsOf("prop", 1.0)))));
    awaitRejection(strInst.validate("hel", optionsOf("parent", optionsOf("prop", 1.0))));
  }

  @Test
  void requiresContextWhenNeeded() {
    Schema inst =
        Yup.mixed()
            .when(new Object[] {"$prop", optionsOf("is", 5.0, "then", branch(schema -> ((Schema) schema).required("from context")))});
    awaitRejection(inst.validate(JsNull.NULL, optionsOf("context", optionsOf("prop", 5.0))));
    assertEquals(null, await(inst.validate(null, optionsOf("context", optionsOf("prop", 1.0)))));
    assertNotEquals(null, await(inst.validate("hello", optionsOf("context", optionsOf("prop", 5.0)))));
  }

  @Test
  void doesNotUseContextRefsInObjectCalculations() {
    Schema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "prop",
                    Yup.string()
                        .when(new Object[] {"$prop", optionsOf("is", 5.0, "then", branch(schema -> ((Schema) schema).required("from context")))})),
                null);
    assertSameValue(optionsOf("prop", null), inst.getDefault(null), "the default");
  }

  @Test
  void supportsSelfReferencesInConditions() {
    Schema inst =
        Yup.number()
            .when(
                new Object[] {
                  ".",
                  optionsOf(
                      "is",
                      isOf(values -> ((Number) values[0]).doubleValue() > 0),
                      "then",
                      branch(schema -> ((NumberSchema) schema).min(5.0, null)))
                });
    ValidationError err = awaitRejection(inst.validate(4.0, null));
    assertTrue(err.getMessage().contains("must be greater"), err.getMessage());
    assertNotEquals(null, await(inst.validate(5.0, null)));
    assertNotEquals(null, await(inst.validate(-1.0, null)));
  }

  @Test
  void supportsAConditionalSingleArgumentAsAShortcut() {
    Schema inst =
        Yup.number()
            .when(
                new Object[] {
                  optionsOf(
                      "is",
                      isOf(values -> ((Number) values[0]).doubleValue() > 0),
                      "then",
                      branch(schema -> ((NumberSchema) schema).min(5.0, null)))
                });
    ValidationError err = awaitRejection(inst.validate(4.0, null));
    assertTrue(err.getMessage().contains("must be greater"), err.getMessage());
    assertNotEquals(null, await(inst.validate(5.0, null)));
    assertNotEquals(null, await(inst.validate(-1.0, null)));
  }

  @Test
  void usesTheLabelInTheErrorMessage() {
    Schema inst =
        Yup.object(null).shape(optionsOf("prop", Yup.string().required(null).label("Label")), null);
    ValidationError err = awaitRejection(inst.validate(new JsObject(), null));
    assertEquals("Label is a required field", err.getMessage());
  }

  @Test
  void addsMetaData() {
    Schema inst = Yup.string().meta(optionsOf("input", "foo")).meta(optionsOf("foo", "bar"));
    assertSameValue(optionsOf("input", "foo", "foo", "bar"), inst.meta(), "the meta");
  }

  @Test
  void definedFailsWhenTheValueIsUndefined() {
    Schema inst = Yup.object(null).shape(optionsOf("prop", Yup.string().defined(null)), null);
    ValidationError err = awaitRejection(inst.validate(new JsObject(), null));
    assertEquals("prop must be defined", err.getMessage());
  }

  @Test
  void definedPassesWhenTheValueIsNull() {
    Schema inst =
        Yup.object(null).shape(optionsOf("prop", Yup.string().nullable().defined(null)), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(optionsOf("prop", JsNull.NULL), null)));
  }

  @Test
  void definedPassesWhenTheValueIsNotUndefined() {
    Schema inst = Yup.object(null).shape(optionsOf("prop", Yup.string().defined(null)), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(optionsOf("prop", "prop value"), null)));
  }

  /** A test that always fails, as the original's `test(() => false)`. */
  private static JsFunction fails() {
    return new JsFunction("test") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return Boolean.FALSE;
      }
    };
  }

  /** A test that accepts every value below the bound, as the original's `test: (v) => v < max`. */
  private static CreateValidation.TestFunction lessThan(double bound) {
    return (context, value) -> ((Number) value).doubleValue() < bound;
  }

  private static JsFunction noop() {
    return new JsFunction("noop") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return null;
      }
    };
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The remaining tests of test/mixed.ts

  @Test
  void validatesAt() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "foo",
                    Yup.array(
                            Yup.object(null)
                                .shape(
                                    optionsOf(
                                        "loose", Yup.bool(),
                                        "bar",
                                            Yup.string()
                                                .when(
                                                    new Object[] {
                                                      "loose",
                                                      optionsOf(
                                                          "is", Boolean.TRUE,
                                                          "otherwise",
                                                              branch(s -> ((Schema) s).strict()))
                                                    })),
                                    null)),
                    null),
                null);
    JsObject value = optionsOf("foo", JsArray.of(optionsOf("bar", 1.0), optionsOf("bar", 1.0, "loose", Boolean.TRUE)));

    assertNotEquals(null, await(schema.validateAt("foo[1].bar", value, null)));

    ValidationError err = awaitRejection(schema.validateAt("foo[0].bar", value, null));
    assertTrue(err.getMessage().contains("bar must be a `string` type"), err.getMessage());
  }

  @Test
  void printsTheOriginalValue() {
    ValidationError err = awaitRejection(Yup.number().validate("john", null));
    assertTrue(
        err.getMessage().contains("the final value was: `NaN`")
            && err.getMessage().contains("cast from the value `\"john\"`"),
        err.getMessage());
  }

  @Test
  void allowsFunctionMessages() {
    Schema inst =
        (Schema)
            Yup.string()
                .label("My string")
                .required(
                    new JsFunction("message") {
                      @Override
                      public Object call(Object thisArg, Object[] args) {
                        return String.valueOf(
                                com.jquense.yup.js.Js.get(
                                    args.length > 0 ? args[0] : null, "label"))
                            + " is required";
                      }
                    });
    ValidationError err = awaitRejection(inst.validate(null, null));
    assertTrue(err.getMessage().contains("My string is required"), err.getMessage());
  }

  @Test
  void validatesSynchronously() {
    Schema schema = Yup.number();
    assertEquals(false, schema.isValidSync("john", null));
    ValidationError err = assertThrows(ValidationError.class, () -> schema.validateSync("john", null));
    assertTrue(
        err.getMessage().contains("the final value was: `NaN`")
            && err.getMessage().contains("cast from the value `\"john\"`"),
        err.getMessage());
  }

  @Test
  void isValidSynchronously() {
    assertEquals(false, Yup.number().isValidSync("john", null));
  }

  @Test
  void throwsOnAnAsyncTest() {
    Schema schema =
        Yup.mixed()
            .test(
                new Object[] {
                  "test", "foo",
                  (CreateValidation.TestFunction)
                      (context, value) ->
                          com.jquense.yup.js.Promise.resolve(Boolean.TRUE)
                });
    RuntimeException err = assertThrows(RuntimeException.class, () -> schema.validateSync("john", null));
    assertTrue(
        err.getMessage().contains("Validation test of type: \"test\""), err.getMessage());
  }

  @Test
  void allowsNestedConditionsAndLazies() {
    com.jquense.yup.js.regexp.JsRegExp hello = new com.jquense.yup.js.regexp.JsRegExp("hello", "");
    // then: () => lazy(() => string().min(6))
    JsFunction lazyMin =
        new JsFunction("then") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            return Yup.lazy(
                new JsFunction("builder") {
                  @Override
                  public Object call(Object thisArg, Object[] args) {
                    return Yup.string().min(6.0, null);
                  }
                });
          }
        };
    // the inner condition the outer one's then adds: s => s.when("$check", { is: /hello/, then })
    JsFunction innerCondition =
        branch(
            s ->
                ((Schema) s)
                    .when(
                        new Object[] {
                          "$check",
                          optionsOf(
                              "is",
                              isOf(
                                  values ->
                                      hello.test(
                                          String.valueOf(
                                              values.length > 0 ? values[0] : null))),
                              "then", lazyMin)
                        }));
    Schema inst =
        Yup.string()
            .when(
                new Object[] {
                  "$check",
                  optionsOf(
                      "is", isOf(values -> values.length > 0 && values[0] instanceof String),
                      "then", innerCondition)
                });

    assertNotEquals(
        null, await(inst.validate("pass", optionsOf("context", optionsOf("check", Boolean.FALSE)))));
    ValidationError err =
        awaitRejection(inst.validate("pass", optionsOf("context", optionsOf("check", "hello"))));
    assertTrue(err.getMessage().contains("must be at least"), err.getMessage());
    assertNotEquals(
        null, await(inst.validate("passes", optionsOf("context", optionsOf("check", "hello")))));
  }

  /** The schema of the describe tests, as the original's beforeEach builds it. */
  private static Schema describeSchema() {
    JsFunction lazyBuilder =
        new JsFunction("builder") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            return Yup.string().nullable();
          }
        };
    // the default of the bar field: a function that returns 'a', as the original's own builder sets
    com.jquense.yup.js.JsFunction defaultA =
        new com.jquense.yup.js.JsFunction("default") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            return "a";
          }
        };
    Schema bar =
        ((Schema) Yup.string().max(2.0, null).default_(new Object[] {defaultA}))
            .meta(optionsOf("input", "foo"))
            .label("str!")
            .oneOf(JsArray.of("a", "b"), null)
            .notOneOf(JsArray.of(Yup.ref("foo", null)), null);
    Schema shapedBar =
        bar.when(
            new Object[] {
              "lazy",
              optionsOf("is", "entered", "then", branch(s -> ((Schema) s).defined(null)))
            });
    Schema shape =
        Yup.object(null)
            .shape(
                optionsOf(
                    "lazy", Yup.lazy(lazyBuilder),
                    "foo", Yup.array(Yup.number().integer(null)).required(null),
                    "bar", shapedBar,
                    "baz", Yup.tuple(JsArray.of(Yup.string(), Yup.number()))),
                null);
    // when(["dummy"], (_, s) => s.shape({ when: string() })): the shape the condition adds
    return shape.when(
        new Object[] {
          JsArray.of("dummy"),
          new JsFunction("builder") {
            @Override
            public Object call(Object thisArg, Object[] args) {
              return Yup.object(null)
                  .shape(
                      optionsOf(
                          "lazy", Yup.lazy(lazyBuilder),
                          "foo", Yup.array(Yup.number().integer(null)).required(null),
                          "bar", shapedBar,
                          "baz", Yup.tuple(JsArray.of(Yup.string(), Yup.number())),
                          "when", Yup.string()),
                      null);
            }
          }
        });
  }

  @Test
  void describes() {
    JsObject described = describeSchema().describe(null);
    assertEquals("object", described.get("type"));
    assertEquals(Boolean.FALSE, described.get("nullable"));
    assertEquals(Boolean.TRUE, described.get("optional"));

    JsObject bar = (JsObject) ((JsObject) described.get("fields")).get("bar");
    assertEquals("string", bar.get("type"));
    assertEquals("str!", bar.get("label"));
    assertEquals("a", bar.get("default"));
    assertSameValue(optionsOf("input", "foo"), bar.get("meta"), "the meta");
    assertEquals(java.util.List.of("a", "b"), java.util.Arrays.asList(((com.jquense.yup.js.JsArray) bar.get("oneOf")).elements().toArray()));
    JsObject notOneOf = (JsObject) ((com.jquense.yup.js.JsArray) bar.get("notOneOf")).get(0);
    assertEquals("ref", notOneOf.get("type"));
    assertEquals("foo", notOneOf.get("key"));
    JsObject maxTest = (JsObject) ((com.jquense.yup.js.JsArray) bar.get("tests")).get(0);
    assertEquals("max", maxTest.get("name"));
    assertEquals(2.0, ((JsObject) maxTest.get("params")).get("max"));

    JsObject foo = (JsObject) ((JsObject) described.get("fields")).get("foo");
    assertEquals("array", foo.get("type"));
    assertEquals(Boolean.FALSE, foo.get("optional"));
    JsObject inner = (JsObject) foo.get("innerType");
    assertEquals("number", inner.get("type"));
    JsObject integerTest = (JsObject) ((com.jquense.yup.js.JsArray) inner.get("tests")).get(0);
    assertEquals("integer", integerTest.get("name"));

    JsObject lazy = (JsObject) ((JsObject) described.get("fields")).get("lazy");
    assertEquals("lazy", lazy.get("type"));

    JsObject baz = (JsObject) ((JsObject) described.get("fields")).get("baz");
    assertEquals("tuple", baz.get("type"));
    assertEquals(2, ((com.jquense.yup.js.JsArray) baz.get("innerType")).size());

    JsObject def = (JsObject) described.get("default");
    assertEquals("a", def.get("bar"));
    assertEquals(null, def.get("foo"));
    assertEquals(null, def.get("lazy"));
    assertEquals(null, def.get("baz"));
  }

  @Test
  void describesWithOptions() {
    JsObject described =
        describeSchema().describe(optionsOf("value", optionsOf("lazy", "entered")));
    JsObject fields = (JsObject) described.get("fields");
    assertEquals(null, fields.get("lazy") instanceof Schema ? fields.get("lazy") : null);
    JsObject lazy = (JsObject) fields.get("lazy");
    assertEquals("string", lazy.get("type"));
    assertEquals(Boolean.TRUE, lazy.get("nullable"));

    JsObject bar = (JsObject) fields.get("bar");
    assertEquals(Boolean.FALSE, bar.get("optional"));

    JsObject when = (JsObject) fields.get("when");
    assertEquals("string", when.get("type"));
    assertEquals(Boolean.TRUE, when.get("optional"));
  }

  @Test
  void describesWithParentOptions() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "name", Yup.string(),
                    "type", Yup.bool(),
                    "fancy",
                        Yup.string()
                            .label("bad label")
                            .when(
                                new Object[] {
                                  "type",
                                  optionsOf(
                                      "is", Boolean.TRUE,
                                      "then", branch(s -> ((Schema) s).required(null).label("good label")),
                                      "otherwise", branch(s -> ((Schema) s).label("default label")))
                                })),
                null);

    Schema fancy = (Schema) schema.fields().get("fancy");
    JsObject good = fancy.describe(optionsOf("parent", optionsOf("type", Boolean.TRUE)));
    assertEquals("good label", good.get("label"));
    assertEquals(Boolean.FALSE, good.get("optional"));

    JsObject bad = fancy.describe(optionsOf("parent", optionsOf("type", Boolean.FALSE)));
    assertEquals("default label", bad.get("label"));
    assertEquals(Boolean.TRUE, bad.get("optional"));
  }
}
