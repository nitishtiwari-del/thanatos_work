// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.branch;
import static com.jquense.yup.TestSupport.isOf;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.Reach;
import org.junit.jupiter.api.Test;

/** The tests of the library's own entry points, ported from test/yup.js. */
class YupTest {

  private static final JsFunction HERE =
      new JsFunction("foo") {
        @Override
        public Object call(Object thisArg, Object[] args) {
          return "here";
        }
      };

  @Test
  void castDoesNotAssertOnUndefined() {
    assertDoesNotThrow(() -> Yup.string().cast(null, null));
  }

  @Test
  void castAssertsOnUndefinedCastResults() {
    Schema inst =
        Yup.string()
            .defined(null)
            .transform(
                (Schema.Transform)
                    (schema, value, originalValue) -> null);
    RuntimeException err = assertThrows(RuntimeException.class, () -> inst.cast("foo", null));
    assertTrue(
        err.getMessage()
            .startsWith(
                "The value of field could not be cast to a value that satisfies the schema type:"
                    + " \"string\"."),
        err.getMessage());
  }

  @Test
  void castRespectsTheAssertOption() {
    assertThrows(RuntimeException.class, () -> Yup.string().cast(JsNull.NULL, null));
    assertDoesNotThrow(() -> Yup.string().cast(JsNull.NULL, optionsOf("assert", Boolean.FALSE)));
  }

  @Test
  void getsInCorrectly() {
    NumberSchema num = Yup.number();
    ObjectSchema shape = Yup.object(null).shape(optionsOf("num-1", num), null);
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "num", Yup.number().max(4.0, null),
                    "nested", Yup.object(null).shape(optionsOf("arr", Yup.array(shape)), null)),
                null);

    JsObject value =
        optionsOf("nested", optionsOf("arr", JsArray.of(new JsObject(), optionsOf("num-1", 2.0))));
    Reach.Result result = Reach.getIn(inst, "nested.arr[1].num-1", value, value);

    assertEquals(num, result.schema);
    assertEquals("num-1", result.parentPath);
    assertEquals(((JsArray) ((JsObject) value.get("nested")).get("arr")).get(1), result.parent);
  }

  @Test
  void getsInArraysCorrectly() {
    NumberSchema num = Yup.number();
    ObjectSchema shape = Yup.object(null).shape(optionsOf("num-1", num), null);
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "num", Yup.number().max(4.0, null),
                    "nested", Yup.object(null).shape(optionsOf("arr", Yup.array(shape)), null)),
                null);

    JsObject value =
        optionsOf("nested", optionsOf("arr", JsArray.of(new JsObject(), optionsOf("num-1", 2.0))));
    Reach.Result result = Reach.getIn(inst, "nested.arr[1]", value, value);

    assertEquals(shape, result.schema);
    assertEquals("1", result.parentPath);
    assertEquals(((JsObject) value.get("nested")).get("arr"), result.parent);
  }

  @Test
  void reachesCorrectly() {
    NumberSchema num = Yup.number();
    ObjectSchema shape = Yup.object(null).shape(optionsOf("num", num), null);

    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "num", Yup.number().max(4.0, null),
                    "nested",
                        Yup.tuple(
                            JsArray.of(
                                Yup.string(),
                                Yup.object(null)
                                    .shape(optionsOf("arr", Yup.array(shape)), null)))),
                null);

    assertEquals(inst, Reach.reach(inst, "", null, null));
    assertEquals(num, Reach.reach(inst, "nested[1].arr[0].num", null, null));
    assertEquals(num, Reach.reach(inst, "nested[1].arr[].num", null, null));
    assertEquals(num, Reach.reach(inst, "nested[1].arr.num", null, null));
    assertEquals(num, Reach.reach(inst, "nested[1].arr[1].num", null, null));
    assertEquals(shape, Reach.reach(inst, "nested[1].arr[1]", null, null));

    RuntimeException err =
        assertThrows(RuntimeException.class, () -> Reach.reach(inst, "nested.arr[1].num", null, null));
    assertTrue(
        err.getMessage()
            .contains(
                "Yup.reach cannot implicitly index into a tuple type. the path part \".nested\" must"
                    + " contain an index to the tuple element, e.g. \".nested[0]\""),
        err.getMessage());

    assertEquals(Boolean.TRUE, await(((Schema) Reach.reach(inst, "nested[1].arr[0].num", null, null)).isValid(5.0, null)));
  }

  @Test
  void reachesConditionallyCorrectly() {
    Schema num = Yup.number().oneOf(JsArray.of(4.0), null);
    // num: number().when('foo', ([foo]) => (foo === 5 ? num : undefined))
    Schema innerNum =
        Yup.number()
            .when(
                new Object[] {
                  "foo",
                  // the builder receives the referenced values and returns the schema to use
                  branch(
                      values ->
                          com.jquense.yup.js.Js.strictEquals(
                                  ((JsArray) values).size() > 0 ? ((JsArray) values).get(0) : null,
                                  5.0)
                              ? num
                              : null)
                });
    ObjectSchema objShape =
        Yup.object(null).shape(optionsOf("foo", Yup.number(), "num", innerNum), null);
    // arr: array().when('$bar', ([bar]) => (bar !== 3 ? array().of(number()) : array().of(objShape)))
    Schema arr =
        Yup.array((Object) null)
            .when(
                new Object[] {
                  "$bar",
                  branch(
                      values ->
                          !com.jquense.yup.js.Js.strictEquals(
                                  ((JsArray) values).size() > 0 ? ((JsArray) values).get(0) : null,
                                  3.0)
                              ? Yup.array(Yup.number())
                              : Yup.array(objShape))
                })
            .required(null);
    ObjectSchema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "num", Yup.number().max(4.0, null),
                    "nested", Yup.object(null).shape(optionsOf("arr", arr), null)),
                null);

    JsObject context = optionsOf("bar", 3.0);
    JsObject value =
        optionsOf(
            "bar", 3.0,
            "nested", optionsOf("arr", JsArray.of(optionsOf("foo", 5.0), optionsOf("foo", 3.0))));

    JsObject options = new JsObject();
    options.set("parent", ((JsArray) ((JsObject) value.get("nested")).get("arr")).get(0));
    options.set("value", com.jquense.yup.js.Js.get(options.get("parent"), "num"));
    assertEquals(num, ((Schema) Reach.reach(inst, "nested.arr.num", value, null)).resolve(options));
    assertEquals(
        num, ((Schema) Reach.reach(inst, "nested.arr[].num", value, null)).resolve(options));

    options.set("context", context);
    assertEquals(
        num, ((Schema) Reach.reach(inst, "nested.arr.num", value, context)).resolve(options));
    assertEquals(
        num, ((Schema) Reach.reach(inst, "nested.arr[].num", value, context)).resolve(options));
    assertEquals(
        num, ((Schema) Reach.reach(inst, "nested.arr[0].num", value, context)).resolve(options));

    // the schema of the second item resolves the plain number, not the oneOf one
    options.set("parent", ((JsArray) ((JsObject) value.get("nested")).get("arr")).get(1));
    options.set("value", com.jquense.yup.js.Js.get(options.get("parent"), "num"));
    Object other =
        ((Schema) Reach.reach(inst, "nested[\"arr\"][1].num", value, context)).resolve(options);
    assertTrue(
        !com.jquense.yup.js.Js.strictEquals(other, num), "the second item's schema is not the oneOf one");

    Schema reached = (Schema) Reach.reach(inst, "nested.arr[].num", value, context);
    assertDoesNotThrow(
        () ->
            await(
                reached.validate(
                    5.0, optionsOf("context", context, "parent", optionsOf("foo", 4.0)))));
    ValidationError err =
        awaitRejection(
            reached.validate(5.0, optionsOf("context", context, "parent", optionsOf("foo", 5.0))));
    assertTrue(err.getMessage().contains("one of the following"), err.getMessage());
  }

  @Test
  void reachesThroughLazy() {
    final JsObject types =
        optionsOf(
            "1", Yup.object(null).shape(optionsOf("foo", Yup.string()), null),
            "2", Yup.object(null).shape(optionsOf("foo", Yup.number()), null));

    Schema inst =
        Yup.object(null)
            .shape(
                optionsOf(
                    "x",
                    Yup.array(
                        (Object)
                            Yup.lazy(
                                new JsFunction("builder") {
                                  @Override
                                  public Object call(Object thisArg, Object[] args) {
                                    Object type = args.length > 0 ? args[0] : null;
                                    return com.jquense.yup.js.Js.get(
                                        types,
                                        com.jquense.yup.js.JsString.toStringJs(
                                            com.jquense.yup.js.Js.get(type, "type")));
                                  }
                                }))),
                null)
            .strict();

    ValidationError err =
        awaitRejection(
            inst.validate(
                optionsOf(
                    "x",
                    JsArray.of(
                        optionsOf("type", 1.0, "foo", "4"),
                        optionsOf("type", 2.0, "foo", "5"))),
                null));
    assertTrue(err.getMessage().contains("must be a `number` type"), err.getMessage());
  }

  @Test
  void addMethodExtendsTheBaseSchema() {
    Yup.addMethod(Schema.class, "foo", HERE);
    assertEquals("here", Yup.string().callMethod("foo", new Object[0]));
  }

  @Test
  void addMethodWorksOnEveryFactory() {
    Object[] factories = {
      Yup.mixed(), Yup.object(null), Yup.array(null), Yup.string(), Yup.number(), Yup.bool(),
      Yup.date()
    };
    for (Object factory : factories) {
      Yup.addMethod(factory.getClass(), "foo", HERE);
      assertEquals("here", ((Schema) factory).callMethod("foo", new Object[0]));
    }
  }
}
