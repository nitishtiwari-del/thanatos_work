// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.branch;
import static com.jquense.yup.TestSupport.isOf;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Promise;
import org.junit.jupiter.api.Test;

/** The tests of the object schema, ported from test/object.ts. */
class ObjectTest {

  /** The shape of the tests that cast recursively, as the original's createInst builds it. */
  private static ObjectSchema createInst() {
    return Yup.object(null)
        .shape(
            optionsOf(
                "num", Yup.number(),
                "str", Yup.string(),
                "arr", Yup.array(null).of(Yup.number()),
                "dte", Yup.date(),
                "nested", Yup.object(null).shape(optionsOf("str", Yup.string()), null),
                "arrNested", Yup.array(null).of(Yup.object(null).shape(optionsOf("num", Yup.number()), null)),
                "stripped", Yup.string().strip()),
            null);
  }

  @Test
  void parsesJsonStrings() {
    assertSameValue(
        optionsOf("hello", 5.0),
        Yup.object(null).shape(optionsOf("hello", Yup.number()), null).json().cast("{ \"hello\": \"5\" }", null),
        "the cast");
  }

  @Test
  void returnsTheInputForFailedCasts() {
    assertEquals("dfhdfh", Yup.object(null).cast("dfhdfh", optionsOf("assert", Boolean.FALSE)));
  }

  @Test
  void recursivelyCastsFields() {
    ObjectSchema inst = createInst();
    JsObject obj =
        optionsOf(
            "num", "5",
            "str", "hello",
            "arr", JsArray.of("4", 5.0),
            "dte", "2014-09-23T19:25:25Z",
            "nested", optionsOf("str", 5.0),
            "arrNested", JsArray.of(optionsOf("num", 5.0), optionsOf("num", "5")));
    Object cast = inst.cast(obj, null);
    assertSameValue(
        optionsOf(
            "num", 5.0,
            "str", "hello",
            "arr", JsArray.of(4.0, 5.0),
            "dte", new com.jquense.yup.js.JsDate(1411500325000.0),
            "nested", optionsOf("str", "5"),
            "arrNested", JsArray.of(optionsOf("num", 5.0), optionsOf("num", 5.0))),
        cast,
        "the cast");
    // a nested object that needs no cast keeps its identity
    assertSameValue(optionsOf("num", 5.0), ((JsArray) ((JsObject) cast).get("arrNested")).get(0), "the first");
  }

  @Test
  void returnsTheSameObjectWhenAllPropsAreAlreadyCast() {
    ObjectSchema inst = createInst();
    JsObject obj =
        optionsOf(
            "num", 5.0,
            "str", "hello",
            "arr", JsArray.of(4.0, 5.0),
            "dte", new com.jquense.yup.js.JsDate(1411500325000.0),
            "nested", optionsOf("str", "5"),
            "arrNested", JsArray.of(optionsOf("num", 5.0), optionsOf("num", 5.0)));
    assertEquals(obj, inst.cast(obj, null));
  }

  @Test
  void runsValidationsRecursively() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "num", Yup.number(),
                    "str", Yup.string(),
                    "arr", Yup.array(null).of(Yup.number()),
                    "dte", Yup.date(),
                    "nested", Yup.object(null).shape(optionsOf("str", Yup.string().strict()), null),
                    "arrNested", Yup.array(null).of(Yup.object(null).shape(optionsOf("num", Yup.number()), null)),
                    "stripped", Yup.string().strip()),
                null);
    assertEquals(Boolean.TRUE, await(inst.isValid(null, null)));

    JsObject obj =
        optionsOf(
            "num", "4",
            "str", "hello",
            "arr", JsArray.of("4", 5.0, 6.0),
            "dte", "2014-09-23T19:25:25Z",
            "nested", optionsOf("str", 5.0),
            "arrNested", JsArray.of(optionsOf("num", 5.0), optionsOf("num", "2")));
    ValidationError first = awaitRejection(inst.validate(obj, null));
    assertTrue(TestSupport.messageOf(first).contains("nested.str"), TestSupport.messageOf(first));

    ((JsObject) obj.get("nested")).set("str", "hello");
    ((JsArray) obj.get("arrNested")).set(1, 8.0);
    ValidationError second = awaitRejection(inst.validate(obj, null));
    assertTrue(TestSupport.messageOf(second).contains("arrNested[1]"), TestSupport.messageOf(second));
  }

  @Test
  void respectsStrictForNestedValues() {
    Schema inst = Yup.object(null).shape(optionsOf("field", Yup.string()), null).strict();
    ValidationError err = awaitRejection(inst.validate(optionsOf("field", 5.0), null));
    assertTrue(err.getMessage().contains("must be a `string` type"), err.getMessage());
  }

  @Test
  void respectsStrictForNestedObjectValues() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("obj", Yup.object(null).shape(optionsOf("field", Yup.string().strict()), null)), null);
    ValidationError err = awaitRejection(inst.validate(optionsOf("obj", optionsOf("field", 5.0)), null));
    assertTrue(err.getMessage().contains("must be a `string` type"), err.getMessage());
  }

  @Test
  void respectsChildSchemasWithStrict() {
    ObjectSchema inst = Yup.object(null).shape(optionsOf("field", Yup.number().strict()), null);
    ValidationError err = awaitRejection(inst.validate(optionsOf("field", "5"), null));
    assertTrue(err.getMessage().contains("must be a `number` type"), err.getMessage());
    assertSameValue(optionsOf("field", 5.0), inst.cast(optionsOf("field", "5"), null), "the cast");

    Schema port = Yup.object(null).shape(optionsOf("port", Yup.number().integer(null).strict()), null);
    awaitRejection(port.validate(optionsOf("port", "asdad"), null));
  }

  @Test
  void handlesCustomValidation() {
    Schema inst =
        Yup.object(null)
            .shape(optionsOf("prop", Yup.mixed(), "other", Yup.mixed()), null)
            .test(
                new Object[] {
                  "test", "${path} oops",
                  (CreateValidation.TestFunction) (context, value) -> Boolean.FALSE
                });
    ValidationError err = awaitRejection(inst.validate(new JsObject(), null));
    assertEquals("this oops", err.getMessage());
  }

  @Test
  void passesOptionsToChildren() {
    ObjectSchema names = Yup.object(null).shape(optionsOf("first", Yup.string()), null);
    assertSameValue(
        optionsOf("names", optionsOf("first", "john")),
        Yup.object(null)
            .shape(optionsOf("names", names), null)
            .cast(
                optionsOf("extra", Boolean.TRUE, "names", optionsOf("first", "john", "extra", Boolean.TRUE)),
                optionsOf("stripUnknown", Boolean.TRUE)),
        "the cast");
  }

  @Test
  void callsShapeConstructedWithAnArg() {
    ObjectSchema inst = Yup.object(null).shape(optionsOf("prop", Yup.mixed()), null);
    assertNotEquals(null, inst.fields().get("prop"));
  }

  @Test
  void removesExtraFieldsWithStripUnknown() {
    ObjectSchema inst = Yup.object(null).shape(optionsOf("str", Yup.string()), null);
    assertSameValue(
        optionsOf("str", "hi"),
        inst.cast(optionsOf("str", "hi", "extra", Boolean.FALSE, "sneaky", null), optionsOf("stripUnknown", Boolean.TRUE)),
        "the cast");
  }

  @Test
  void removesUndefinedExtraFieldsWithStripUnknown() {
    ObjectSchema inst = Yup.object(null).shape(optionsOf("str", Yup.string()), null);
    assertSameValue(
        optionsOf("str", "hi"),
        inst.cast(optionsOf("str", "hi", "sneaky", null), optionsOf("stripUnknown", Boolean.TRUE)),
        "the cast");
  }

  @Test
  void expandsObjectsByDefault() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(optionsOf("nest", Yup.object(null).shape(optionsOf("str", Yup.string().default_(new Object[] {"hi"})), null)), null);
    assertSameValue(optionsOf("nest", optionsOf("str", "hi")), schema.getDefault(null), "the default");
  }

  @Test
  void acceptsAUserProvidedDefault() {
    Schema schema =
        (Schema)
            Yup.object(null)
                .shape(optionsOf("nest", Yup.object(null).shape(optionsOf("str", Yup.string().default_(new Object[] {"hi"})), null)), null)
                .default_(new Object[] {optionsOf("boom", "hi")});
    assertSameValue(optionsOf("boom", "hi"), schema.getDefault(null), "the default");
  }

  @Test
  void addsEmptyKeysWhenASubSchemaHasNoDefault() {
    assertSameValue(
        optionsOf("nest", optionsOf("str", null), "str", null),
        Yup.object(null)
            .shape(
                optionsOf("str", Yup.string(), "nest", Yup.object(null).shape(optionsOf("str", Yup.string()), null)),
                null)
            .getDefault(null),
        "the default");
  }

  @Test
  void createsDefaultsForMissingObjectFields() {
    assertSameValue(
        optionsOf("prop", "foo", "other", optionsOf("x", optionsOf("b", null))),
        Yup.object(null)
            .shape(
                optionsOf(
                    "prop", Yup.mixed(),
                    "other",
                        Yup.object(null)
                            .shape(
                                optionsOf("x", Yup.object(null).shape(optionsOf("b", Yup.string()), null)),
                                null)),
                null)
            .cast(optionsOf("prop", "foo"), null),
        "the cast");
  }

  /** object({ child: string().when('$variable', ...) }): the default follows the context. */
  private static ObjectSchema objectWithConditions() {
    return Yup.object(null)
        .shape(
            optionsOf(
                "child",
                Yup.string()
                    .when(
                        new Object[] {
                          "$variable",
                          optionsOf(
                              "is", "foo",
                              "then", branch(s -> ((Schema) s).default_(new Object[] {"hi"})),
                              "otherwise", branch(s -> ((Schema) s).default_(new Object[] {"not foo"})))
                        })),
            null);
  }

  @Test
  void propagatesContext() {
    ObjectSchema schema = objectWithConditions();
    assertSameValue(
        optionsOf("child", "is foo"),
        schema.getDefault(optionsOf("context", optionsOf("variable", "foo"))),
        "the default");
    assertSameValue(
        optionsOf("child", "not foo"),
        schema.getDefault(optionsOf("context", optionsOf("variable", "somethingElse"))),
        "the default");
    assertSameValue(optionsOf("child", "not foo"), schema.getDefault(null), "the default");
  }

  @Test
  void respectsOptionsWhenCastingToADefault() {
    ObjectSchema schema = objectWithConditions();
    assertSameValue(
        optionsOf("child", "is foo"),
        schema.cast(null, optionsOf("context", optionsOf("variable", "foo"))),
        "the cast");
    assertSameValue(
        optionsOf("child", "not foo"),
        schema.cast(null, optionsOf("context", optionsOf("variable", "somethingElse"))),
        "the cast");
    assertSameValue(optionsOf("child", "not foo"), schema.cast(null, null), "the cast");
  }

  @Test
  void handlesEmptyKeys() {
    ObjectSchema inst = Yup.object(null).shape(optionsOf("prop", Yup.mixed()), null);
    assertEquals(Boolean.TRUE, await(inst.isValid(new JsObject(), null)));
    assertEquals(
        Boolean.FALSE,
        await(inst.shape(optionsOf("prop", Yup.mixed().required(null)), null).isValid(new JsObject(), null)));
  }

  @Test
  void worksWithNoUnknown() {
    ObjectSchema inst =
        Yup.object(null).shape(optionsOf("prop", Yup.mixed(), "other", Yup.mixed()), null);
    ValidationError withMessage =
        awaitRejection(
            inst.noUnknown("hi", null).validate(optionsOf("extra", "field"), optionsOf("strict", Boolean.TRUE)));
    assertEquals("hi", withMessage.getMessage());
    ValidationError withoutMessage =
        awaitRejection(
            inst.noUnknown(null, null).validate(optionsOf("extra", "field"), optionsOf("strict", Boolean.TRUE)));
    assertTrue(withoutMessage.getMessage().contains("extra"), withoutMessage.getMessage());
  }

  @Test
  void worksWithNoUnknownOverride() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("prop", Yup.mixed()), null)
            .noUnknown(null, null)
            .noUnknown(Boolean.FALSE, null);
    assertSameValue(
        optionsOf("extra", "field"), await(inst.validate(optionsOf("extra", "field"), null)), "the value");
  }

  @Test
  void worksWithExact() {
    ObjectSchema inst = Yup.object(null).shape(optionsOf("prop", Yup.mixed()), null).exact(null);
    ValidationError err = awaitRejection(inst.validate(optionsOf("extra", "field"), null));
    assertEquals("this object contains unknown properties: extra", err.getMessage());
  }

  @Test
  void stripsSpecificFields() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("prop", Yup.mixed().strip(Boolean.FALSE), "other", Yup.mixed().strip()), null);
    assertSameValue(
        optionsOf("prop", "bar"),
        inst.cast(optionsOf("other", "boo", "prop", "bar"), null),
        "the cast");
  }

  @Test
  void handlesFieldStripingWithWhen() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "other", Yup.bool(),
                    "prop",
                        Yup.mixed()
                            .when(
                                new Object[] {
                                  "other",
                                  optionsOf("is", Boolean.TRUE, "then", branch(s -> ((Schema) s).strip()))
                                })),
                null);
    assertSameValue(
        optionsOf("other", Boolean.TRUE),
        inst.cast(optionsOf("other", Boolean.TRUE, "prop", "bar"), null),
        "the cast");
  }

  @Test
  void allowsRefs() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "quz", Yup.ref("baz", null),
                    "baz", Yup.ref("foo.bar", null),
                    "foo", Yup.object(null).shape(optionsOf("bar", Yup.string()), null),
                    "x", Yup.ref("$x", null)),
                null);
    Object value =
        await(
            schema.validate(
                optionsOf("foo", optionsOf("bar", "boom")), optionsOf("context", optionsOf("x", 5.0))));
    assertSameValue(
        optionsOf("foo", optionsOf("bar", "boom"), "baz", "boom", "quz", "boom", "x", 5.0), value, "the value");
  }

  @Test
  void allowsRefsWithAbortEarlyFalse() {
    ObjectSchema schema =
        Yup.object(null).shape(optionsOf("field", Yup.string(), "dupField", Yup.ref("field", null)), null);
    assertSameValue(
        optionsOf("field", "test", "dupField", "test"),
        await(schema.validate(optionsOf("field", "test"), optionsOf("abortEarly", Boolean.FALSE))),
        "the value");
  }

  @Test
  void castsLazySchemas() {
    Lazy inst =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                return Yup.number();
              }
            });
    assertEquals(4.0, inst.cast("4", null));
  }

  @Test
  void validatesLazySchemas() {
    Lazy inst =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                return Yup.string().trim("trim me!").strict();
              }
            });
    try {
      await(inst.validate("  john  ", null));
    } catch (ValidationError err) {
      assertEquals("trim me!", err.getMessage());
    }
  }

  @Test
  void resolvesLazySchemasToSchemas() {
    ObjectSchema[] inst = {null};
    inst[0] =
        Yup.object(null)
            .shape(
                optionsOf(
                    "nested", Yup.lazy(new JsFunction("builder") {
                      @Override
                      public Object call(Object thisArg, Object[] args) {
                        return inst[0];
                      }
                    }),
                    "x",
                        Yup.object(null)
                            .shape(
                                optionsOf(
                                    "y", Yup.lazy(new JsFunction("builder") {
                                      @Override
                                      public Object call(Object thisArg, Object[] args) {
                                        return inst[0];
                                      }
                                    })),
                                null)),
                null);
    Lazy nested = (Lazy) com.jquense.yup.util.Reach.reach(inst[0], "nested", null, null);
    assertEquals(inst[0], nested.resolve(new JsObject()));
    Lazy xy = (Lazy) com.jquense.yup.util.Reach.reach(inst[0], "x.y", null, null);
    assertEquals(inst[0], xy.resolve(new JsObject()));
  }

  @Test
  void passesTheValueToTheLazyBuilder() {
    Object[] seen = {null};
    Yup.object(null)
        .shape(
            optionsOf(
                "nested",
                Yup.lazy(
                    new JsFunction("builder") {
                      @Override
                      public Object call(Object thisArg, Object[] args) {
                        seen[0] = args.length > 0 ? args[0] : null;
                        return Yup.string();
                      }
                    })),
            null)
        .cast(optionsOf("nested", "foo"), null);
    assertEquals("foo", seen[0]);
  }

  @Test
  void passesTheOptionsToTheLazyBuilder() {
    JsObject opts = new JsObject();
    Object[] seen = {null};
    Lazy lazy =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                seen[0] = args.length > 1 ? args[1] : null;
                return Yup.object(null);
              }
            });
    lazy.cast(optionsOf("nested", "foo"), opts);
    assertEquals(opts, seen[0]);
  }

  @Test
  void alwaysReturnsASchemaFromALazyBuilder() {
    Lazy bad =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                return null;
              }
            });
    RuntimeException err = assertThrows(RuntimeException.class, () -> bad.cast(null, null));
    assertTrue(err.getMessage().contains("must return a valid schema"), err.getMessage());
  }

  @Test
  void setsTheCorrectPath() {
    ObjectSchema[] inst = {null};
    inst[0] =
        Yup.object(null)
            .shape(
                optionsOf(
                    "str", Yup.string().required(null).nullable(),
                    "nested",
                        Yup.lazy(
                            new JsFunction("builder") {
                              @Override
                              public Object call(Object thisArg, Object[] args) {
                                return ((Schema) inst[0].default_(new Object[] {null}));
                              }
                            })),
                null);
    Object value = optionsOf("nested", optionsOf("str", JsNull.NULL), "str", "foo");
    try {
      await(inst[0].validate(value, optionsOf("strict", Boolean.TRUE)));
    } catch (ValidationError err) {
      assertEquals("nested.str", err.path());
      assertTrue(err.getMessage().contains("required"), err.getMessage());
    }
  }

  @Test
  void setsTheCorrectPathWithDottedKeys() {
    ObjectSchema[] inst = {null};
    inst[0] =
        Yup.object(null)
            .shape(
                optionsOf(
                    "dotted.str", Yup.string().required(null).nullable(),
                    "nested",
                        Yup.lazy(
                            new JsFunction("builder") {
                              @Override
                              public Object call(Object thisArg, Object[] args) {
                                return ((Schema) inst[0].default_(new Object[] {null}));
                              }
                            })),
                null);
    Object value = optionsOf("nested", optionsOf("dotted.str", JsNull.NULL), "dotted.str", "foo");
    try {
      await(inst[0].validate(value, optionsOf("strict", Boolean.TRUE)));
    } catch (ValidationError err) {
      assertEquals("nested[\"dotted.str\"]", err.path());
      assertTrue(err.getMessage().contains("required"), err.getMessage());
    }
  }

  @Test
  void resolvesArraySubTypes() {
    ObjectSchema[] inst = {null};
    inst[0] =
        Yup.object(null)
            .shape(
                optionsOf(
                    "str", Yup.string().required(null).nullable(),
                    "nested",
                        Yup.array(null)
                            .of(
                                Yup.lazy(
                                    new JsFunction("builder") {
                                      @Override
                                      public Object call(Object thisArg, Object[] args) {
                                        return ((Schema) inst[0].default_(new Object[] {null}));
                                      }
                                    }))),
                null);
    Object value = optionsOf("nested", JsArray.of(optionsOf("str", JsNull.NULL)), "str", "foo");
    try {
      await(inst[0].validate(value, optionsOf("strict", Boolean.TRUE)));
    } catch (ValidationError err) {
      assertEquals("nested[0].str", err.path());
      assertTrue(err.getMessage().contains("required"), err.getMessage());
    }
  }

  @Test
  void resolvesForEachArrayItem() {
    Lazy lazy =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                Object value = args.length > 0 ? args[0] : null;
                if (value instanceof Double) return Yup.number();
                if (value instanceof String) return Yup.string();
                return Yup.mixed();
              }
            });
    assertSameValue(
        JsArray.of("john", 4.0),
        await(Yup.array(lazy).validate(JsArray.of("john", 4.0), optionsOf("strict", Boolean.TRUE))),
        "the value");
  }

  @Test
  void respectsAbortEarly() {
    Schema inst =
        Yup.object(null)
            .shape(optionsOf("nest", Yup.object(null).shape(optionsOf("str", Yup.string().required(null)), null)), null)
            .test(
                new Object[] {
                  "name", "oops",
                  (CreateValidation.TestFunction) (context, value) -> Boolean.FALSE
                });
    JsObject value = optionsOf("nest", optionsOf("str", ""));
    ValidationError early = awaitRejection(inst.validate(value, null));
    assertSameValue(value, early.value(), "the value");
    assertEquals(java.util.List.of("oops"), early.errors());

    ValidationError all = awaitRejection(inst.validate(value, optionsOf("abortEarly", Boolean.FALSE)));
    assertEquals(java.util.List.of("nest.str is a required field", "oops"), all.errors());
  }

  @Test
  void flattensValidationErrorsWithAbortEarlyFalse() {
    Schema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "str", Yup.string().required(null),
                    "nest",
                        Yup.object(null)
                            .shape(
                                optionsOf(
                                    "innerStr", Yup.string().required(null),
                                    "num", Yup.number().moreThan(5.0, null),
                                    "other",
                                        Yup.number()
                                            .test(
                                                new Object[] {
                                                  "nested", "invalid",
                                                  (CreateValidation.TestFunction)
                                                      (context, value) -> {
                                                        Yup.string()
                                                            .email(null)
                                                            .min(3.0, null)
                                                            .validateSync("f", optionsOf("abortEarly", Boolean.FALSE));
                                                        return Boolean.TRUE;
                                                      }
                                                })),
                                null)
                            .test(
                                new Object[] {
                                  "name", "oops",
                                  (CreateValidation.TestFunction) (context, value) -> Boolean.FALSE
                                })),
                null);
    ValidationError error =
        (ValidationError)
            TestSupport.awaitReason(
                inst.validate(
                    optionsOf("str", JsNull.NULL, "nest", optionsOf("num", 2.0, "str", null)),
                    optionsOf("abortEarly", Boolean.FALSE)));
    assertEquals(
        java.util.List.of(
            "str is a required field",
            "nest.innerStr is a required field",
            "nest.num must be greater than 5",
            "oops",
            "this must be a valid email",
            "this must be at least 3 characters"),
        error.errors());
    assertEquals(6, error.inner().size());
  }

  @Test
  void sortsErrorsByInsertionOrder() {
    Schema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "foo",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "bar",
                                  new JsFunction("builder") {
                                    @Override
                                    public Object call(Object thisArg, Object[] args) {
                                      return Yup.string().min(5.0, null);
                                    }
                                  }
                                }),
                    "bar", Yup.string().required(null)),
                null);
    ValidationError err =
        awaitRejection(inst.validate(optionsOf("foo", "foo"), optionsOf("abortEarly", Boolean.FALSE)));
    assertEquals(
        java.util.List.of("foo must be at least 5 characters", "bar is a required field"), err.errors());
  }

  @Test
  void respectsRecursive() {
    Schema inst =
        Yup.object(null)
            .shape(optionsOf("nest", Yup.object(null).shape(optionsOf("str", Yup.string().required(null)), null)), null)
            .test(
                new Object[] {
                  "name", "oops",
                  (CreateValidation.TestFunction) (context, value) -> Boolean.FALSE
                });
    JsObject val = optionsOf("nest", optionsOf("str", JsNull.NULL));
    ValidationError recursive = awaitRejection(inst.validate(val, optionsOf("abortEarly", Boolean.FALSE)));
    assertEquals(2, recursive.errors().size());
    ValidationError shallow =
        awaitRejection(inst.validate(val, optionsOf("abortEarly", Boolean.FALSE, "recursive", Boolean.FALSE)));
    assertEquals(java.util.List.of("oops"), shallow.errors());
  }

  @Test
  void partialWorks() {
    ObjectSchema inst =
        Yup.object(null).shape(optionsOf("age", Yup.number().required(null), "name", Yup.string().required(null)), null);
    assertEquals(Boolean.FALSE, await(inst.isValid(optionsOf("age", JsNull.NULL, "name", ""), null)));
    assertEquals(Boolean.TRUE, await(inst.partial().isValid(new JsObject(), null)));
    assertEquals(Boolean.FALSE, await(inst.partial().isValid(optionsOf("age", JsNull.NULL), null)));
    assertEquals(Boolean.FALSE, await(inst.partial().isValid(optionsOf("name", ""), null)));
  }

  @Test
  void deepPartialWorks() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "age", Yup.number().required(null),
                    "name", Yup.string().required(null),
                    "contacts",
                        Yup.array(
                                Yup.object(null)
                                    .shape(
                                        optionsOf(
                                            "name", Yup.string().required(null),
                                            "age", Yup.number().required(null),
                                            "lazy",
                                                Yup.lazy(
                                                    new JsFunction("builder") {
                                                      @Override
                                                      public Object call(Object thisArg, Object[] args) {
                                                        return Yup.number().required(null);
                                                      }
                                                    })),
                                        null))
                            .defined(null)),
                null);
    assertEquals(Boolean.FALSE, await(inst.isValid(optionsOf("age", 2.0, "name", "fs"), null)));
    assertEquals(
        Boolean.FALSE, await(inst.isValid(optionsOf("age", 2.0, "name", "fs", "contacts", JsArray.of(new JsObject())), null)));

    ObjectSchema partial = inst.deepPartial();
    ValidationError err =
        awaitRejection(
            inst.validate(
                optionsOf("age", 1.0, "name", "f", "contacts", JsArray.of(optionsOf("name", "f", "age", 1.0))),
                null));
    assertEquals("contacts[0].lazy is a required field", err.getMessage());

    assertEquals(Boolean.TRUE, await(partial.isValid(new JsObject(), null)));
    assertEquals(Boolean.TRUE, await(partial.isValid(optionsOf("contacts", JsArray.of(new JsObject())), null)));
    assertEquals(
        Boolean.FALSE, await(partial.isValid(optionsOf("contacts", JsArray.of(optionsOf("age", JsNull.NULL))), null)));
    assertEquals(
        Boolean.FALSE, await(partial.isValid(optionsOf("contacts", JsArray.of(optionsOf("lazy", JsNull.NULL))), null)));
  }

  @Test
  void aliasesOrMovesKeys() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("myProp", Yup.mixed(), "Other", Yup.mixed()), null)
            .from("prop", "myProp", null)
            .from("other", "Other", Boolean.TRUE);
    assertSameValue(
        optionsOf("myProp", 5.0, "other", 6.0, "Other", 6.0),
        inst.cast(optionsOf("prop", 5.0, "other", 6.0), null),
        "the cast");
  }

  @Test
  void aliasesNestedKeys() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("foo", Yup.object(null).shape(optionsOf("bar", Yup.string()), null)), null)
            .from("foo.bar", "foobar", Boolean.TRUE);
    assertSameValue(
        optionsOf("foobar", "quz", "foo", optionsOf("bar", "quz")),
        inst.cast(optionsOf("foo", optionsOf("bar", "quz")), null),
        "the cast");
  }

  @Test
  void doesNotMoveKeysWhenTheyDoNotExist() {
    ObjectSchema inst =
        Yup.object(null).shape(optionsOf("myProp", Yup.mixed()), null).from("prop", "myProp", null);
    assertSameValue(optionsOf("myProp", 5.0), inst.cast(optionsOf("myProp", 5.0), null), "the cast");
    assertSameValue(
        optionsOf("myProp", 7.0), inst.cast(optionsOf("myProp", 5.0, "prop", 7.0), null), "the cast");
  }

  @Test
  void handlesConditionals() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "noteDate",
                        Yup.number()
                            .when(
                                new Object[] {
                                  "stats.isBig",
                                  optionsOf("is", Boolean.TRUE, "then", branch(s -> ((NumberSchema) s).min(5.0, null)))
                                })
                            .when(
                                new Object[] {
                                  "other",
                                  optionsOf(
                                      "is",
                                      isOf(
                                          values ->
                                              values.length > 0
                                                  && values[0] != null
                                                  && values[0].equals(4.0)),
                                      "then", branch(s -> ((NumberSchema) s).max(6.0, null)))
                                }),
                    "stats", Yup.object(null).shape(optionsOf("isBig", Yup.bool()), null),
                    "other",
                        Yup.number()
                            .min(1.0, null)
                            .when(
                                new Object[] {
                                  "stats",
                                  optionsOf("is", 5.0, "then", branch(s -> ((Schema) s).optional()))
                                })),
                null);

    assertEquals(
        Boolean.FALSE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.TRUE), "rand", 5.0, "noteDate", 7.0, "other", 4.0), null)));
    assertEquals(
        Boolean.FALSE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.TRUE), "noteDate", 1.0, "other", 4.0), null)));
    assertEquals(
        Boolean.TRUE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.TRUE), "noteDate", 7.0, "other", 6.0), null)));
    assertEquals(
        Boolean.FALSE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.TRUE), "noteDate", 7.0, "other", 4.0), null)));
    assertEquals(
        Boolean.TRUE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.FALSE), "noteDate", 4.0, "other", 4.0), null)));
    assertEquals(
        Boolean.FALSE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.TRUE), "noteDate", 1.0, "other", 4.0), null)));
    assertEquals(
        Boolean.TRUE,
        await(inst.isValid(optionsOf("stats", optionsOf("isBig", Boolean.TRUE), "noteDate", 6.0, "other", 4.0), null)));
  }

  @Test
  void handlesConditionalsWithUnknownDependencies() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "value",
                    Yup.number()
                        .when(
                            new Object[] {
                              "isRequired",
                              optionsOf("is", Boolean.TRUE, "then", branch(s -> ((Schema) s).required(null)))
                            })),
                null);
    assertEquals(
        Boolean.TRUE,
        await(inst.isValid(optionsOf("isRequired", Boolean.TRUE, "value", 1234.0), null)));
    assertEquals(Boolean.FALSE, await(inst.isValid(optionsOf("isRequired", Boolean.TRUE), null)));
    assertEquals(
        Boolean.TRUE,
        await(inst.isValid(optionsOf("isRequired", Boolean.FALSE, "value", 1234.0), null)));
    assertEquals(Boolean.TRUE, await(inst.isValid(optionsOf("value", 1234.0), null)));
  }

  @Test
  void handlesConditionalsSynchronously() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "knownDependency", Yup.bool(),
                    "value",
                        Yup.number()
                            .when(
                                new Object[] {
                                  JsArray.of("unknownDependency", "knownDependency"),
                                  optionsOf("is", Boolean.TRUE, "then", branch(s -> ((Schema) s).required(null)))
                                })),
                null);
    ValidationError err =
        assertThrows(
            ValidationError.class,
            () ->
                inst.validateSync(
                    optionsOf("unknownDependency", Boolean.TRUE, "knownDependency", Boolean.TRUE), null));
    assertTrue(err.getMessage().contains("required"), err.getMessage());
  }

  @Test
  void allowsOptingOutOfTheTopoSortOnSpecificEdges() {
    RuntimeException cyclic =
        assertThrows(
            RuntimeException.class,
            () ->
                Yup.object(null)
                    .shape(
                        optionsOf(
                            "orgID",
                                Yup.number()
                                    .when(
                                        new Object[] {
                                          "location",
                                          optionsOf(
                                              "is",
                                              isOf(
                                                  values ->
                                                      values.length == 0 || values[0] == null),
                                              "then", branch(s -> ((Schema) s).required(null)))
                                        }),
                            "location",
                                Yup.string()
                                    .when(
                                        new Object[] {
                                          "orgID",
                                          optionsOf(
                                              "is",
                                              isOf(
                                                  values ->
                                                      values.length == 0 || values[0] == null),
                                              "then", branch(s -> ((Schema) s).required(null)))
                                        })),
                        null));
    assertTrue(cyclic.getMessage().contains("Cyclic dependency"), cyclic.getMessage());
    assertTrue(cyclic.getMessage().contains("location"), cyclic.getMessage());

    // with the edge excluded the shape builds
    Yup.object(null)
        .shape(
            optionsOf(
                "orgID",
                    Yup.number()
                        .when(
                            new Object[] {
                              "location",
                              optionsOf(
                                  "is",
                                  isOf(values -> values.length == 0 || values[0] == null),
                                  "then", branch(s -> ((Schema) s).required(null)))
                            }),
                "location",
                    Yup.string()
                        .when(
                            new Object[] {
                              "orgID",
                              optionsOf(
                                  "is",
                                  isOf(values -> values.length == 0 || values[0] == null),
                                  "then", branch(s -> ((Schema) s).required(null)))
                            }),
            null),
            JsArray.of(JsArray.of("location", "orgID")));
  }

  @Test
  void usesTheCorrectDefaultWhenConcating() {
    ObjectSchema inst =
        (ObjectSchema) Yup.object(null).shape(optionsOf("other", Yup.bool()), null).default_(new Object[] {null});
    assertNull(inst.concat(Yup.object(null)).getDefault(null));
    assertSameValue(
        new JsObject(), inst.concat(Yup.object(null).default_(new Object[] {new JsObject()})).getDefault(null), "the default");
  }

  @Test
  void maintainsExcludedEdgesWhenConcating() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "a1",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "a2",
                                  optionsOf("is", null, "then", branch(s -> ((Schema) s).required(null)))
                                }),
                    "a2",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "a1",
                                  optionsOf("is", null, "then", branch(s -> ((Schema) s).required(null)))
                                })),
                JsArray.of(JsArray.of("a1", "a2")));
    assertEquals(Boolean.FALSE, await(schema.concat(Yup.object(null)).isValid(optionsOf("a1", JsNull.NULL), null)));
    assertEquals(
        Boolean.FALSE, await(Yup.object(null).concat(schema).isValid(optionsOf("a1", JsNull.NULL), null)));
  }

  @Test
  void handlesNestedConditionals() {
    Schema countSchema =
        Yup.number()
            .when(
                new Object[] {
                  "isBig",
                  optionsOf("is", Boolean.TRUE, "then", branch(s -> ((NumberSchema) s).min(5.0, null)))
                });
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "other", Yup.bool(),
                    "stats",
                        (Schema)
                            ((Schema)
                                    Yup.object(null)
                                        .shape(
                                            optionsOf("isBig", Yup.bool(), "count", countSchema),
                                            null)
                                        .default_(new Object[] {null}))
                                .when(
                                    new Object[] {
                                      "other",
                                      optionsOf("is", Boolean.TRUE, "then", branch(s -> ((Schema) s).required(null)))
                                    })),
                null);
    ValidationError missing =
        awaitRejection(inst.validate(optionsOf("stats", null, "other", Boolean.TRUE), null));
    assertTrue(missing.getMessage().contains("required"), missing.getMessage());

    ValidationError small =
        awaitRejection(
            inst.validate(optionsOf("stats", optionsOf("isBig", Boolean.TRUE, "count", 3.0), "other", Boolean.TRUE), null));
    assertTrue(small.getMessage().contains("stats.count must be greater than or equal to 5"), small.getMessage());

    assertSameValue(
        optionsOf("stats", optionsOf("isBig", Boolean.TRUE, "count", 10.0), "other", Boolean.TRUE),
        await(inst.validate(optionsOf("stats", optionsOf("isBig", Boolean.TRUE, "count", 10.0), "other", Boolean.TRUE), null)),
        "the value");

    assertEquals(
        10.0, await(countSchema.validate(10.0, optionsOf("context", optionsOf("isBig", Boolean.TRUE)))));
  }

  @Test
  void camelCasesKeys() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("conStat", Yup.number(), "caseStatus", Yup.number(), "hiJohn", Yup.number()), null)
            .camelCase();
    assertSameValue(
        optionsOf("conStat", 5.0, "caseStatus", 6.0, "hiJohn", 4.0),
        inst.cast(optionsOf("CON_STAT", 5.0, "CaseStatus", 6.0, "hi john", 4.0), null),
        "the cast");
    assertEquals(JsNull.NULL, inst.nullable().cast(JsNull.NULL, null));
  }

  @Test
  void constantCasesKeys() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(optionsOf("CON_STAT", Yup.number(), "CASE_STATUS", Yup.number(), "HI_JOHN", Yup.number()), null)
            .constantCase();
    assertSameValue(
        optionsOf("CON_STAT", 5.0, "CASE_STATUS", 6.0, "HI_JOHN", 4.0),
        inst.cast(optionsOf("conStat", 5.0, "CaseStatus", 6.0, "hi john", 4.0), null),
        "the cast");
    assertEquals(JsNull.NULL, inst.nullable().cast(JsNull.NULL, null));
  }

  @Test
  void picks() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "age", ((Schema) Yup.number().default_(new Object[] {30.0})).required(null),
                    "name", ((Schema) Yup.string().default_(new Object[] {"pat"})).required(null),
                    "color", ((Schema) Yup.string().default_(new Object[] {"red"})).required(null)),
                null);
    assertSameValue(
        optionsOf("age", 30.0, "name", "pat"), inst.pick(JsArray.of("age", "name")).getDefault(null), "the default");
    assertSameValue(
        optionsOf("age", 24.0, "name", "Bill"),
        await(inst.pick(JsArray.of("age", "name")).validate(optionsOf("age", 24.0, "name", "Bill"), null)),
        "the value");
  }

  @Test
  void omits() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "age", ((Schema) Yup.number().default_(new Object[] {30.0})).required(null),
                    "name", ((Schema) Yup.string().default_(new Object[] {"pat"})).required(null),
                    "color", ((Schema) Yup.string().default_(new Object[] {"red"})).required(null)),
                null);
    assertSameValue(
        optionsOf("color", "red"), inst.omit(JsArray.of("age", "name")).getDefault(null), "the default");
    assertSameValue(
        optionsOf("color", "mauve"),
        await(inst.omit(JsArray.of("age", "name")).validate(optionsOf("color", "mauve"), null)),
        "the value");
  }

  @Test
  void picksAndOmitsWithExcludedEdges() {
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "a1",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "a2",
                                  optionsOf("is", null, "then", branch(s -> ((Schema) s).required(null)))
                                }),
                    "a2",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "a1",
                                  optionsOf("is", null, "then", branch(s -> ((Schema) s).required(null)))
                                }),
                    "a3", Yup.string().required(null)),
                JsArray.of(JsArray.of("a1", "a2")));
    assertEquals(
        Boolean.TRUE, await(inst.pick(JsArray.of("a1", "a2")).isValid(optionsOf("a1", null, "a2", "over9000"), null)));
    assertEquals(
        Boolean.TRUE,
        await(inst.pick(JsArray.of("a1", "a3")).isValid(optionsOf("a1", "required", "a3", "asfasf"), null)));
    assertEquals(Boolean.TRUE, await(inst.omit(JsArray.of("a1", "a2")).isValid(optionsOf("a3", "asfasf"), null)));
    assertEquals(
        Boolean.FALSE, await(inst.omit(JsArray.of("a1")).isValid(optionsOf("a1", null, "a3", "asfasf"), null)));
  }
}
