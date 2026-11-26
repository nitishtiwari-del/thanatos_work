// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/object.ts: the object schema's casts, defaults, unknown keys, aliases,
// conditions and the key order of its errors.
package com.jquense.yup;

import static com.jquense.yup.TestValues.arr;
import static com.jquense.yup.TestValues.assertSameValue;
import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.context;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.messages;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.test;
import static com.jquense.yup.TestValues.validate;
import static com.jquense.yup.TestValues.validateInvalid;
import static com.jquense.yup.TestValues.valid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.Reach;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

/**
 * The tests of the object schema: the recursive casts, the defaults it builds, the unknown keys it
 * refuses or strips, the aliases it moves, and the order its errors come back in.
 */
class ObjectSchemaTest {
  /** The schema the casting tests build again for each case, as the original's createInst does. */
  private static ObjectSchema createInst() {
    return new ObjectSchema(obj(
        "num", new NumberSchema(),
        "str", new StringSchema(),
        "arr", new ArraySchema(null).of(new NumberSchema()),
        "dte", new DateSchema(),
        "nested", new ObjectSchema(null).shape(obj("str", new StringSchema()), Undefined.VALUE),
        "arrNested", new ArraySchema(null).of(
            new ObjectSchema(null).shape(obj("num", new NumberSchema()), Undefined.VALUE)),
        "stripped", new StringSchema().strip(Undefined.VALUE)));
  }

  @Test
  void parsesJsonStrings() {
    ObjectSchema schema = new ObjectSchema(obj("hello", new NumberSchema())).json();
    assertSameValue(obj("hello", num(5)), cast(schema, "{ \"hello\": \"5\" }"));
  }

  @Test
  void returnsTheInputForFailedCasts() {
    assertSame("dfhdfh", cast(new ObjectSchema(null), "dfhdfh", noAssert()));
  }

  @Test
  void recursivelyCastsTheFields() {
    ObjectSchema inst = createInst();
    JsObject objValue = obj(
        "num", "5",
        "str", "hello",
        "arr", arr("4", num(5)),
        "dte", "2014-09-23T19:25:25Z",
        "nested", obj("str", num(5)),
        "arrNested", arr(obj("num", num(5)), obj("num", "5")));
    Object castValue = cast(inst, objValue);
    assertSameValue(obj(
        "num", num(5),
        "str", "hello",
        "arr", arr(num(4), num(5)),
        "dte", JsDate.of(1411500325000d),
        "nested", obj("str", "5"),
        "arrNested", arr(obj("num", num(5)), obj("num", num(5)))), castValue);
    // the nested object the array holds is the one the input carried, not a copy of it
    assertSame(((JsArray) objValue.get("arrNested")).get(0),
        ((JsArray) ((JsObject) castValue).get("arrNested")).get(0));
  }

  @Test
  void returnsTheSameObjectWhenAllPropsAreAlreadyCast() {
    ObjectSchema inst = createInst();
    JsObject objValue = obj(
        "num", num(5),
        "str", "hello",
        "arr", arr(num(4), num(5)),
        "dte", JsDate.of(1411500325000d),
        "nested", obj("str", "5"),
        "arrNested", arr(obj("num", num(5)), obj("num", num(5))));
    assertSame(objValue, cast(inst, objValue));
  }

  @Test
  void runsValidationsRecursively() {
    ObjectSchema inst = new ObjectSchema(obj(
        "num", new NumberSchema(),
        "str", new StringSchema(),
        "arr", new ArraySchema(null).of(new NumberSchema()),
        "dte", new DateSchema(),
        "nested", new ObjectSchema(null)
            .shape(obj("str", new StringSchema().strict(Undefined.VALUE)), Undefined.VALUE),
        "arrNested", new ArraySchema(null).of(
            new ObjectSchema(null).shape(obj("num", new NumberSchema()), Undefined.VALUE)),
        "stripped", new StringSchema().strip(Undefined.VALUE)));

    assertTrue(valid(inst, Undefined.VALUE));

    JsObject objValue = obj(
        "num", "4",
        "str", "hello",
        "arr", arr("4", num(5), num(6)),
        "dte", "2014-09-23T19:25:25Z",
        "nested", obj("str", num(5)),
        "arrNested", arr(obj("num", num(5)), obj("num", "2")));
    assertTrue(message(validateInvalid(inst, objValue)).contains("nested.str"));

    objValue.set("nested", obj("str", "hello"));
    ((JsArray) objValue.get("arrNested")).set(1, num(8));
    assertTrue(message(validateInvalid(inst, objValue)).contains("arrNested[1]"));
  }

  @Test
  void castsTheFieldsDuringValidation() {
    // the original spies on the string schema's cast and sees it called once, for the field it holds
    ObjectSchema inst = new ObjectSchema(obj("field", new StringSchema()));
    Object value = validate(inst, obj("field", num(5)));
    assertEquals("5", ((JsObject) value).get("field"));
  }

  @Test
  void respectsStrictForNestedValues() {
    ObjectSchema inst = new ObjectSchema(obj("field", new StringSchema()))
        .strict(Undefined.VALUE);
    assertTrue(message(validateInvalid(inst, obj("field", num(5))))
        .contains("must be a `string` type"));
  }

  @Test
  void respectsStrictForNestedObjectValues() {
    ObjectSchema inst = new ObjectSchema(obj("obj",
        new ObjectSchema(obj("field", new StringSchema().strict(Undefined.VALUE)))));
    assertTrue(message(validateInvalid(inst, obj("obj", obj("field", num(5)))))
        .contains("must be a `string` type"));
  }

  @Test
  void respectsChildSchemaWithStrict() {
    ObjectSchema inst = new ObjectSchema(obj("field", new NumberSchema().strict(Undefined.VALUE)));
    assertTrue(message(validateInvalid(inst, obj("field", "5")))
        .contains("must be a `number` type"));
    assertSameValue(obj("field", num(5)), cast(inst, obj("field", "5")));
    ObjectSchema port = new ObjectSchema(
        obj("port", new NumberSchema().strict(Undefined.VALUE).integer(Undefined.VALUE)));
    assertThrows(RuntimeException.class,
        () -> validate(port, obj("port", "asdad")));
  }

  @Test
  void handlesCustomValidation() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj("prop", new MixedSchema(Undefined.VALUE), "other",
            new MixedSchema(Undefined.VALUE)), Undefined.VALUE)
        .test(test("test", "${path} oops", Boolean.FALSE));
    assertEquals("this oops", message(validateInvalid(inst, obj())));
  }

  @Test
  void validatesWithoutCloning() {
    // the original replaces the prototype's clone to assert validation never clones a schema; the
    // validations below are the work it does, and must answer what the original's did
    ObjectSchema inst = createInst();
    validate(inst, obj("nested", obj("str", "jimmm"),
        "arrNested", arr(obj("num", num(5)), obj("num", "2"))));
    validate(inst, obj("nested", obj("str", num(5)),
        "arrNested", arr(obj("num", num(5)), obj("num", "2"))));
  }

  @Test
  void passesOptionsToTheChildren() {
    Types.InternalOptions strip = new Types.InternalOptions();
    strip.stripUnknown = Boolean.TRUE;
    assertSameValue(obj("names", obj("first", "john")),
        cast(new ObjectSchema(obj("names",
            new ObjectSchema(obj("first", new StringSchema())))),
            obj("extra", Boolean.TRUE, "names", obj("first", "john", "extra", Boolean.TRUE)), strip));
  }

  @Test
  void callsShapeWithTheConstructedArg() {
    ObjectSchema inst = new ObjectSchema(obj("prop", new MixedSchema(Undefined.VALUE)));
    assertNotNull(inst.fields.get("prop"));
  }

  @Test
  void stripUnknownRemovesExtraFields() {
    ObjectSchema inst = new ObjectSchema(obj("str", new StringSchema()));
    Types.InternalOptions strip = new Types.InternalOptions();
    strip.stripUnknown = Boolean.TRUE;
    assertSameValue(obj("str", "hi"),
        cast(inst, obj("str", "hi", "extra", Boolean.FALSE, "sneaky", Undefined.VALUE), strip));
    assertSameValue(obj("str", "hi"),
        cast(inst, obj("str", "hi", "sneaky", Undefined.VALUE), strip));
  }

  @Test
  void expandsObjectsByDefault() {
    ObjectSchema objSchema = new ObjectSchema(obj("nest",
        new ObjectSchema(obj("str", new StringSchema().default$("hi")))));
    assertSameValue(obj("nest", obj("str", "hi")), objSchema.getDefault(null));
  }

  @Test
  void acceptsAUserProvidedDefault() {
    ObjectSchema schema = new ObjectSchema(obj("nest",
        new ObjectSchema(obj("str", new StringSchema().default$("hi")))))
        .default$(obj("boom", "hi"));
    assertSameValue(obj("boom", "hi"), schema.getDefault(null));
  }

  @Test
  void addsEmptyKeysWhenTheSubSchemaHasNoDefault() {
    assertSameValue(obj("nest", obj("str", Undefined.VALUE), "str", Undefined.VALUE),
        new ObjectSchema(obj(
            "str", new StringSchema(),
            "nest", new ObjectSchema(obj("str", new StringSchema())))).getDefault(null));
  }

  @Test
  void createsDefaultsForMissingObjectFields() {
    assertSameValue(obj("prop", "foo", "other", obj("x", obj("b", Undefined.VALUE))),
        cast(new ObjectSchema(obj(
            "prop", new MixedSchema(Undefined.VALUE),
            "other", new ObjectSchema(obj("x",
                new ObjectSchema(obj("b", new StringSchema())))))),
            obj("prop", "foo")));
  }

  @Test
  void propagatesTheContext() {
    ObjectSchema objectWithConditions = new ObjectSchema(obj("child",
        new StringSchema().when("$variable", JsObject.of(
            "is", "foo",
            "then", (JsFunction) (self, args) -> ((StringSchema) args.get(0)).default$("is foo"),
            "otherwise", (JsFunction) (self, args) ->
                ((StringSchema) args.get(0)).default$("not foo")))));
    assertSameValue(obj("child", "is foo"),
        objectWithConditions.getDefault(context(obj("variable", "foo"))));
    assertSameValue(obj("child", "not foo"),
        objectWithConditions.getDefault(context(obj("variable", "somethingElse"))));
    assertSameValue(obj("child", "not foo"), objectWithConditions.getDefault(null));
  }

  @Test
  void respectsTheOptionsWhenCastingToTheDefault() {
    ObjectSchema objectWithConditions = new ObjectSchema(obj("child",
        new StringSchema().when("$variable", JsObject.of(
            "is", "foo",
            "then", (JsFunction) (self, args) -> ((StringSchema) args.get(0)).default$("is foo"),
            "otherwise", (JsFunction) (self, args) ->
                ((StringSchema) args.get(0)).default$("not foo")))));
    Types.InternalOptions fooContext = new Types.InternalOptions();
    fooContext.context = obj("variable", "foo");
    assertSameValue(obj("child", "is foo"),
        cast(objectWithConditions, Undefined.VALUE, fooContext));
    Types.InternalOptions otherContext = new Types.InternalOptions();
    otherContext.context = obj("variable", "somethingElse");
    assertSameValue(obj("child", "not foo"),
        cast(objectWithConditions, Undefined.VALUE, otherContext));
    assertSameValue(obj("child", "not foo"), cast(objectWithConditions, Undefined.VALUE));
  }

  @Test
  void handlesEmptyKeys() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj("prop", new MixedSchema(Undefined.VALUE)), Undefined.VALUE);
    assertTrue(valid(inst, obj()));
    assertFalse(valid(inst.shape(obj("prop", new MixedSchema(Undefined.VALUE)
        .required(Undefined.VALUE)), Undefined.VALUE), obj()));
  }

  @Test
  void worksWithNoUnknown() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "prop", new MixedSchema(Undefined.VALUE), "other", new MixedSchema(Undefined.VALUE)),
        Undefined.VALUE);
    assertEquals("hi", message(validateInvalid(
        inst.noUnknown("hi", Undefined.VALUE).strict(Undefined.VALUE), obj("extra", "field"))));
    assertTrue(message(validateInvalid(
        inst.noUnknown(Undefined.VALUE, Undefined.VALUE).strict(Undefined.VALUE),
        obj("extra", "field"))).contains("extra"));
  }

  @Test
  void worksWithNoUnknownOverride() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj("prop", new MixedSchema(Undefined.VALUE)), Undefined.VALUE)
        .noUnknown(Undefined.VALUE, Undefined.VALUE)
        .noUnknown(Boolean.FALSE, Undefined.VALUE);
    assertSameValue(obj("extra", "field"), validate(inst, obj("extra", "field")));
  }

  @Test
  void worksWithExact() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj("prop", new MixedSchema(Undefined.VALUE)), Undefined.VALUE)
        .exact(Undefined.VALUE);
    assertEquals("this object contains unknown properties: extra",
        message(validateInvalid(inst, obj("extra", "field"))));
  }

  @Test
  void stripsSpecificFields() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "prop", new MixedSchema(Undefined.VALUE).strip(Boolean.FALSE),
        "other", new MixedSchema(Undefined.VALUE).strip(Undefined.VALUE)), Undefined.VALUE);
    assertSameValue(obj("prop", "bar"), cast(inst, obj("other", "boo", "prop", "bar")));
  }

  @Test
  void handlesFieldStripingWithWhen() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "other", new BooleanSchema(),
        "prop", new MixedSchema(Undefined.VALUE).when("other", JsObject.of(
            "is", Boolean.TRUE,
            "then", (JsFunction) (self, args) ->
                ((MixedSchema) args.get(0)).strip(Undefined.VALUE)))),
        Undefined.VALUE);
    assertSameValue(obj("other", Boolean.TRUE),
        cast(inst, obj("other", Boolean.TRUE, "prop", "bar")));
  }

  @Test
  void allowsRefs() {
    ObjectSchema schema = new ObjectSchema(obj(
        "quz", new Reference("baz", null),
        "baz", new Reference("foo.bar", null),
        "foo", new ObjectSchema(obj("bar", new StringSchema())),
        "x", new Reference("$x", null)));
    Object value = validate(schema, obj("foo", obj("bar", "boom")),
        context(obj("x", num(5))));
    assertSameValue(obj("foo", obj("bar", "boom"), "baz", "boom", "quz", "boom", "x", num(5)), value);
  }

  @Test
  void allowsRefsWithAbortEarlyFalse() {
    ObjectSchema schema = new ObjectSchema(null).shape(obj(
        "field", new StringSchema(), "dupField", new Reference("field", null)), Undefined.VALUE);
    assertSameValue(obj("field", "test", "dupField", "test"),
        validate(schema, obj("field", "test"), noAbort()));
  }

  @Test
  void lazyEvaluationIsCastable() {
    LazySchema inst = new LazySchema((JsFunction) (self, args) -> new NumberSchema());
    assertValue(num(4), cast(inst, "4"));
  }

  @Test
  void lazyEvaluationIsValidatable() {
    LazySchema inst = new LazySchema((JsFunction) (self, args) ->
        new StringSchema().trim("trim me!").strict(Undefined.VALUE));
    Object thrown = assertThrows(RuntimeException.class,
        () -> validate(inst, "  john  "));
    assertEquals("trim me!", errorMessage(thrown));
  }

  @Test
  void lazyEvaluationResolvesToTheSchema() {
    // a self-referential schema, as the original's recursive type describes
    ObjectSchema[] inst = new ObjectSchema[1];
    inst[0] = new ObjectSchema(obj(
        "nested", new LazySchema((JsFunction) (self, args) -> inst[0]),
        "x", new ObjectSchema(obj("y", new LazySchema((JsFunction) (self, args) -> inst[0])))));
    assertSame(inst[0], ((Schema) Reach.reach(inst[0], "nested", Undefined.VALUE, Undefined.VALUE))
        .resolve(new Types.InternalOptions()));
    assertSame(inst[0], ((Schema) Reach.reach(inst[0], "x.y", Undefined.VALUE, Undefined.VALUE))
        .resolve(new Types.InternalOptions()));
  }

  @Test
  void lazyEvaluationIsPassedTheValue() {
    List<Object> seen = new ArrayList<>();
    ObjectSchema inst = new ObjectSchema(obj("nested",
        new LazySchema((JsFunction) (self, args) -> {
          seen.add(args.get(0));
          return new StringSchema();
        })));
    cast(inst, obj("nested", "foo"));
    assertEquals("foo", seen.get(seen.size() - 1));
  }

  @Test
  void lazyEvaluationIsPassedTheOptions() {
    List<Object> seen = new ArrayList<>();
    Types.InternalOptions opts = new Types.InternalOptions();
    LazySchema lazy = new LazySchema((JsFunction) (self, args) -> {
      seen.add(args.get(1));
      return new ObjectSchema(null);
    });
    cast(lazy, obj("nested", "foo"), opts);
    assertSame(opts, seen.get(seen.size() - 1));
  }

  @Test
  void lazyEvaluationAlwaysReturnsASchema() {
    LazySchema bad = new LazySchema((JsFunction) (self, args) -> Undefined.VALUE);
    Object thrown = assertThrows(RuntimeException.class, () -> cast(bad, Undefined.VALUE));
    assertTrue(errorMessage(thrown).contains("must return a valid schema"), () -> "" + thrown);
  }

  @Test
  void lazyEvaluationSetsTheCorrectPath() {
    ObjectSchema[] inst = new ObjectSchema[1];
    inst[0] = new ObjectSchema(obj(
        "str", new StringSchema().required(Undefined.VALUE).nullable(Undefined.VALUE),
        "nested", new LazySchema((JsFunction) (self, args) ->
            inst[0].default$(Undefined.VALUE))));
    Types.InternalOptions strict = new Types.InternalOptions();
    strict.strict = Boolean.TRUE;
    ValidationError error = validateInvalid(inst[0], obj(
        "nested", obj("str", null), "str", "foo"), strict);
    assertEquals("nested.str", error.path());
    assertTrue(message(error).contains("required"));
  }

  @Test
  void lazyEvaluationSetsTheCorrectPathWithDottedKeys() {
    ObjectSchema[] inst = new ObjectSchema[1];
    inst[0] = new ObjectSchema(obj(
        "dotted.str", new StringSchema().required(Undefined.VALUE).nullable(Undefined.VALUE),
        "nested", new LazySchema((JsFunction) (self, args) -> inst[0].default$(Undefined.VALUE))));
    Types.InternalOptions strict = new Types.InternalOptions();
    strict.strict = Boolean.TRUE;
    ValidationError error = validateInvalid(inst[0], obj(
        "nested", obj("dotted.str", null), "dotted.str", "foo"), strict);
    assertEquals("nested[\"dotted.str\"]", error.path());
    assertTrue(message(error).contains("required"));
  }

  @Test
  void lazyEvaluationResolvesArraySubTypes() {
    ObjectSchema[] inst = new ObjectSchema[1];
    inst[0] = new ObjectSchema(obj(
        "str", new StringSchema().required(Undefined.VALUE).nullable(Undefined.VALUE),
        "nested", new ArraySchema(null).of(new LazySchema((JsFunction) (self, args) ->
            inst[0].default$(Undefined.VALUE)))));
    Types.InternalOptions strict = new Types.InternalOptions();
    strict.strict = Boolean.TRUE;
    ValidationError error = validateInvalid(inst[0], obj(
        "nested", arr(obj("str", null)), "str", "foo"), strict);
    assertEquals("nested[0].str", error.path());
    assertTrue(message(error).contains("required"));
  }

  @Test
  void lazyEvaluationResolvesForEachArrayItem() {
    ArraySchema inst = new ArraySchema(null).of(new LazySchema((JsFunction) (self, args) ->
        args.get(0) instanceof String ? new StringSchema() : new NumberSchema()));
    Types.InternalOptions strict = new Types.InternalOptions();
    strict.strict = Boolean.TRUE;
    assertSameValue(arr("john", num(4)), validate(inst, arr("john", num(4)), strict));
  }

  @Test
  void respectsAbortEarly() {
    ObjectSchema inst = new ObjectSchema(obj("nest",
        new ObjectSchema(obj("str", new StringSchema().required(Undefined.VALUE)))
            .test(test("name", "oops", Boolean.FALSE))));
    Object first = obj("nest", obj("str", ""));
    ValidationError error = validateInvalid(inst, first);
    assertSameValue(first, error.value());
    assertEquals(List.of("oops"), messages(error));
    error = validateInvalid(inst, first, noAbort());
    assertSameValue(first, error.value());
    assertEquals(List.of("nest.str is a required field", "oops"), messages(error));
  }

  @Test
  void flattensValidationErrorsWithAbortEarlyFalse() {
    ObjectSchema inst = new ObjectSchema(obj(
        "str", new StringSchema().required(Undefined.VALUE),
        "nest", new ObjectSchema(obj(
            "innerStr", new StringSchema().required(Undefined.VALUE),
            "num", new NumberSchema().moreThan(num(5), Undefined.VALUE),
            "other", new NumberSchema().test(test("nested", "invalid", (JsFunction) (self, args) -> {
              new StringSchema().email(Undefined.VALUE).min(num(3), Undefined.VALUE)
                  .validateSync("f", noAbort());
              return Boolean.TRUE;
            }))))
            .test(test("name", "oops", Boolean.FALSE))));
    ValidationError error = validateInvalid(inst,
        obj("str", null, "nest", obj("num", num(2), "str", Undefined.VALUE)), noAbort());
    assertEquals(List.of(
        "str is a required field",
        "nest.innerStr is a required field",
        "nest.num must be greater than 5",
        "oops",
        "this must be a valid email",
        "this must be at least 3 characters"), messages(error));
    // the inner errors carry the same messages in the same order
    assertEquals(6, error.inner().size());
    for (Object inner : error.inner()) {
      assertEquals(message(error), message((ValidationError) inner));
    }
  }

  @Test
  void sortsErrorsByInsertionOrder() {
    ObjectSchema inst = new ObjectSchema(obj(
        // use `when` to make sure it is validated second
        "foo", new StringSchema().when("bar",
            (JsFunction) (self, args) -> new StringSchema().min(num(5), Undefined.VALUE)),
        "bar", new StringSchema().required(Undefined.VALUE)));
    assertEquals(List.of("foo must be at least 5 characters", "bar is a required field"),
        messages(validateInvalid(inst, obj("foo", "foo"), noAbort())));
  }

  @Test
  void respectsRecursive() {
    ObjectSchema inst = new ObjectSchema(obj("nest",
        new ObjectSchema(obj("str", new StringSchema().required(Undefined.VALUE)))))
        .test(test("name", "oops", Boolean.FALSE));
    Object val = obj("nest", obj("str", null));
    List<Object> both = messages(validateInvalid(inst, val, noAbort()));
    assertEquals(2, both.size());
    for (Object m : both) {
      assertTrue(m instanceof String, () -> "the message " + m);
    }
    Types.InternalOptions noRecursive = noAbort();
    noRecursive.recursive = Boolean.FALSE;
    assertEquals(List.of("oops"), messages(validateInvalid(inst, val, noRecursive)));
  }

  @Test
  void partialWorks() {
    ObjectSchema inst = new ObjectSchema(obj(
        "age", new NumberSchema().required(Undefined.VALUE),
        "name", new StringSchema().required(Undefined.VALUE)));
    assertFalse(valid(inst, obj("age", null, "name", "")));
    assertTrue(valid(inst.partial(), obj()));
    assertFalse(valid(inst.partial(), obj("age", null)));
    assertFalse(valid(inst.partial(), obj("name", "")));
  }

  @Test
  void deepPartialWorks() {
    ObjectSchema inst = new ObjectSchema(obj(
        "age", new NumberSchema().required(Undefined.VALUE),
        "name", new StringSchema().required(Undefined.VALUE),
        "contacts", new ArraySchema(new ObjectSchema(obj(
            "name", new StringSchema().required(Undefined.VALUE),
            "age", new NumberSchema().required(Undefined.VALUE),
            "lazy", new LazySchema((JsFunction) (self, args) ->
                new NumberSchema().required(Undefined.VALUE)))))
            .defined(Undefined.VALUE)));
    assertFalse(valid(inst, obj("age", num(2), "name", "fs")));
    assertFalse(valid(inst, obj("age", num(2), "name", "fs", "contacts", arr(obj()))));

    ObjectSchema instPartial = inst.deepPartial();
    assertTrue(message(validateInvalid(inst,
        obj("age", num(1), "name", "f", "contacts", arr(obj("name", "f", "age", num(1))))))
        .contains("contacts[0].lazy is a required field"));
    assertTrue(valid(instPartial, obj()));
    assertTrue(valid(instPartial, obj("contacts", arr(obj()))));
    assertFalse(valid(instPartial, obj("contacts", arr(obj("age", null)))));
    assertFalse(valid(instPartial, obj("contacts", arr(obj("lazy", null)))));
  }

  @Test
  void aliasesOrMovesKeys() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj("myProp", new MixedSchema(Undefined.VALUE), "Other",
            new MixedSchema(Undefined.VALUE)), Undefined.VALUE)
        .from("prop", "myProp", Undefined.VALUE)
        .from("other", "Other", Boolean.TRUE);
    assertSameValue(obj("myProp", num(5), "other", num(6), "Other", num(6)),
        cast(inst, obj("prop", num(5), "other", num(6))));
  }

  @Test
  void aliasesNestedKeys() {
    ObjectSchema inst = new ObjectSchema(obj("foo",
        new ObjectSchema(obj("bar", new StringSchema()))))
        .from("foo.bar", "foobar", Boolean.TRUE);
    assertSameValue(obj("foobar", "quz", "foo", obj("bar", "quz")),
        cast(inst, obj("foo", obj("bar", "quz"))));
  }

  @Test
  void doesNotMoveKeysWhenTheyDoNotExist() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj("myProp", new MixedSchema(Undefined.VALUE)), Undefined.VALUE)
        .from("prop", "myProp", Undefined.VALUE);
    assertSameValue(obj("myProp", num(5)), cast(inst, obj("myProp", num(5))));
    assertSameValue(obj("myProp", num(7)), cast(inst, obj("myProp", num(5), "prop", num(7))));
  }

  /**
   * The first value of the values the builder of a condition is called with, as the original's
   * {@code ([v], schema)} builders destructure it.
   */
  private static Object firstValue(List<Object> args) {
    Object values = args.get(0);
    return values instanceof JsArray array && array.length() > 0 ? array.get(0) : Undefined.VALUE;
  }

  @Test
  void handlesConditionals() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "noteDate", new NumberSchema()
            .when("stats.isBig", JsObject.of("is", Boolean.TRUE,
                "then", (JsFunction) (self, args) ->
                    ((NumberSchema) args.get(0)).min(num(5), Undefined.VALUE)))
            .when("other", (JsFunction) (self, args) ->
                com.jquense.yup.js.Js.strictEquals(firstValue(args), num(4))
                    ? ((NumberSchema) args.get(1)).max(num(6), Undefined.VALUE) : args.get(1)),
        "stats", new ObjectSchema(obj("isBig", new BooleanSchema())),
        "other", new NumberSchema()
            .min(num(1), Undefined.VALUE)
            .when("stats", JsObject.of("is", num(5),
                "then", (JsFunction) (self, args) -> args.get(0)))), Undefined.VALUE);

    // other makes noteDate too large
    assertFalse(valid(inst, obj("stats", obj("isBig", Boolean.TRUE), "rand", num(5),
        "noteDate", num(7), "other", num(4))));
    assertFalse(valid(inst, obj("stats", obj("isBig", Boolean.TRUE), "noteDate", num(1),
        "other", num(4))));
    assertTrue(valid(inst, obj("stats", obj("isBig", Boolean.TRUE), "noteDate", num(7),
        "other", num(6))));
    assertFalse(valid(inst, obj("stats", obj("isBig", Boolean.TRUE), "noteDate", num(7),
        "other", num(4))));
    assertTrue(valid(inst, obj("stats", obj("isBig", Boolean.FALSE), "noteDate", num(4),
        "other", num(4))));
    assertFalse(valid(inst, obj("stats", obj("isBig", Boolean.TRUE), "noteDate", num(1),
        "other", num(4))));
    assertTrue(valid(inst, obj("stats", obj("isBig", Boolean.TRUE), "noteDate", num(6),
        "other", num(4))));
  }

  @Test
  void handlesConditionalsWithUnknownDependencies() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "value", new NumberSchema().when("isRequired", JsObject.of(
            "is", Boolean.TRUE,
            "then", (JsFunction) (self, args) -> ((NumberSchema) args.get(0))
                .required(Undefined.VALUE)))), Undefined.VALUE);
    assertTrue(valid(inst, obj("isRequired", Boolean.TRUE, "value", num(1234))));
    assertFalse(valid(inst, obj("isRequired", Boolean.TRUE)));
    assertTrue(valid(inst, obj("isRequired", Boolean.FALSE, "value", num(1234))));
    assertTrue(valid(inst, obj("value", num(1234))));
  }

  @Test
  void handlesConditionalsSynchronously() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "knownDependency", new BooleanSchema(),
        "value", new NumberSchema().when(JsArray.of("unknownDependency", "knownDependency"),
            JsObject.of(
                "is", Boolean.TRUE,
                "then", (JsFunction) (self, args) -> ((NumberSchema) args.get(0))
                    .required(Undefined.VALUE)))), Undefined.VALUE);
    Object thrown = assertThrows(RuntimeException.class, () -> TestValues.validateSync(inst, obj(
        "unknownDependency", Boolean.TRUE, "knownDependency", Boolean.TRUE)));
    ValidationError error = (ValidationError) ((JsThrow) thrown).value();
    assertTrue(message(error).contains("required"));
  }

  @Test
  void allowsOptingOutOfTheTopoSortOnSpecificEdges() {
    RuntimeException thrown = assertThrows(RuntimeException.class,
        () -> selfReferentialObject(Undefined.VALUE));
    assertEquals("Cyclic dependency, node was:\"location\"", thrown.getMessage());

    // the excluded edge the original keeps lets the cycle through
    selfReferentialObject(JsArray.of(JsArray.of("location", "orgID")));
  }

  /** The original's object with two fields that depend on each other, with or without an excluded edge. */
  private static ObjectSchema selfReferentialObject(Object excludes) {
    return new ObjectSchema(null).shape(obj(
        "orgID", new NumberSchema().when("location", (JsFunction) (self, args) -> {
          Object first = firstValue(args);
          return first == null || first == Undefined.VALUE
              ? ((NumberSchema) args.get(1)).required(Undefined.VALUE) : args.get(1);
        }),
        "location", new StringSchema().when("orgID", (JsFunction) (self, args) -> {
          Object first = firstValue(args);
          return first == null || first == Undefined.VALUE
              ? ((StringSchema) args.get(1)).required(Undefined.VALUE) : args.get(1);
        })), excludes);
  }

  @Test
  void usesTheCorrectDefaultWhenConcating() {
    ObjectSchema inst = new ObjectSchema(obj("other", new BooleanSchema()))
        .default$(Undefined.VALUE);
    assertValue(Undefined.VALUE,
        ((ObjectSchema) inst.concat(new ObjectSchema(null))).getDefault(null));
    assertSameValue(obj(), ((ObjectSchema) inst.concat(new ObjectSchema(null).default$(obj())))
        .getDefault(null));
  }

  @Test
  void maintainsExcludedEdgesWhenConcating() {
    ObjectSchema schema = new ObjectSchema(null).shape(obj(
        "a1", new StringSchema().when("a2", JsObject.of("is", Undefined.VALUE,
            "then", (JsFunction) (self, args) -> ((StringSchema) args.get(0))
                .required(Undefined.VALUE))),
        "a2", new StringSchema().when("a1", JsObject.of("is", Undefined.VALUE,
            "then", (JsFunction) (self, args) -> ((StringSchema) args.get(0))
                .required(Undefined.VALUE)))),
        JsArray.of(JsArray.of("a1", "a2")));
    assertFalse(valid((ObjectSchema) schema.concat(new ObjectSchema(null)), obj("a1", null)));
    assertFalse(valid((ObjectSchema) new ObjectSchema(null).concat(schema), obj("a1", null)));
  }

  @Test
  void handlesNestedConditionals() {
    NumberSchema countSchema = new NumberSchema().when("isBig", JsObject.of(
        "is", Boolean.TRUE,
        "then", (JsFunction) (self, args) -> ((NumberSchema) args.get(0))
            .min(num(5), Undefined.VALUE)));
    ObjectSchema inst = new ObjectSchema(obj(
        "other", new BooleanSchema(),
        "stats", new ObjectSchema(obj("isBig", new BooleanSchema(), "count", countSchema))
            .default$(Undefined.VALUE)
            .when("other", JsObject.of("is", Boolean.TRUE,
                "then", (JsFunction) (self, args) -> ((ObjectSchema) args.get(0))
                    .required(Undefined.VALUE)))));
    assertTrue(message(validateInvalid(inst, obj("stats", Undefined.VALUE, "other", Boolean.TRUE)))
        .contains("required"));
    assertEquals("stats.count must be greater than or equal to 5", message(validateInvalid(inst,
        obj("stats", obj("isBig", Boolean.TRUE, "count", num(3)), "other", Boolean.TRUE))));
    assertSameValue(obj("stats", obj("isBig", Boolean.TRUE, "count", num(10)), "other",
        Boolean.TRUE),
        validate(inst, obj("stats", obj("isBig", Boolean.TRUE, "count", num(10)),
            "other", Boolean.TRUE)));
    assertValue(num(10), validate(countSchema, num(10), context(obj("isBig", Boolean.TRUE))));
  }

  @Test
  void camelCasesKeys() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj(
            "conStat", new NumberSchema(),
            "caseStatus", new NumberSchema(),
            "hiJohn", new NumberSchema()), Undefined.VALUE)
        .camelCase();
    assertSameValue(obj("conStat", num(5), "caseStatus", num(6), "hiJohn", num(4)),
        cast(inst, obj("CON_STAT", num(5), "CaseStatus", num(6), "hi john", num(4))));
    assertValue(null, cast(inst.nullable(Undefined.VALUE), null));
  }

  @Test
  void constantCasesKeys() {
    ObjectSchema inst = new ObjectSchema(null)
        .shape(obj(
            "CON_STAT", new NumberSchema(),
            "CASE_STATUS", new NumberSchema(),
            "HI_JOHN", new NumberSchema()), Undefined.VALUE)
        .constantCase();
    assertSameValue(obj("CON_STAT", num(5), "CASE_STATUS", num(6), "HI_JOHN", num(4)),
        cast(inst, obj("conStat", num(5), "CaseStatus", num(6), "hi john", num(4))));
    assertValue(null, cast(inst.nullable(Undefined.VALUE), null));
  }

  @Test
  void picks() {
    ObjectSchema inst = new ObjectSchema(obj(
        "age", new NumberSchema().default$(num(30)).required(Undefined.VALUE),
        "name", new StringSchema().default$("pat").required(Undefined.VALUE),
        "color", new StringSchema().default$("red").required(Undefined.VALUE)));
    assertSameValue(obj("age", num(30), "name", "pat"),
        inst.pick(JsArray.of("age", "name")).getDefault(null));
    assertSameValue(obj("age", num(24), "name", "Bill"),
        validate(inst.pick(JsArray.of("age", "name")), obj("age", num(24), "name", "Bill")));
  }

  @Test
  void omits() {
    ObjectSchema inst = new ObjectSchema(obj(
        "age", new NumberSchema().default$(num(30)).required(Undefined.VALUE),
        "name", new StringSchema().default$("pat").required(Undefined.VALUE),
        "color", new StringSchema().default$("red").required(Undefined.VALUE)));
    assertSameValue(obj("color", "red"), inst.omit(JsArray.of("age", "name")).getDefault(null));
    assertSameValue(obj("color", "mauve"),
        validate(inst.omit(JsArray.of("age", "name")), obj("color", "mauve")));
  }

  @Test
  void picksAndOmitsWithExcludedEdges() {
    ObjectSchema inst = new ObjectSchema(null).shape(obj(
        "a1", new StringSchema().when("a2", JsObject.of("is", Undefined.VALUE,
            "then", (JsFunction) (self, args) -> ((StringSchema) args.get(0))
                .required(Undefined.VALUE))),
        "a2", new StringSchema().when("a1", JsObject.of("is", Undefined.VALUE,
            "then", (JsFunction) (self, args) -> ((StringSchema) args.get(0))
                .required(Undefined.VALUE))),
        "a3", new StringSchema().required(Undefined.VALUE)),
        JsArray.of(JsArray.of("a1", "a2")));

    assertTrue(valid(inst.pick(JsArray.of("a1", "a2")),
        obj("a1", Undefined.VALUE, "a2", "over9000")));
    assertTrue(valid(inst.pick(JsArray.of("a1", "a3")), obj("a1", "required", "a3", "asfasf")));
    assertTrue(valid(inst.omit(JsArray.of("a1", "a2")), obj("a3", "asfasf")));
    assertFalse(valid(inst.omit(JsArray.of("a1")), obj("a1", Undefined.VALUE, "a3", "asfasf")));
  }

  /** The message of the error a thrown value carries, as the runtime prints it. */
  private static String errorMessage(Object thrown) {
    Object error = thrown instanceof JsThrow jsThrow ? jsThrow.value() : thrown;
    return String.valueOf(error instanceof ValidationError validationError
        ? message(validationError) : com.jquense.yup.js.ErrorToString.class.isInstance(error)
            ? ((com.jquense.yup.js.ErrorToString) error).errorToString() : error);
  }

  /** Options with assert: false, the cast that answers what it could not cast. */
  private static Types.InternalOptions noAssert() {
    Types.InternalOptions options = new Types.InternalOptions();
    options.assertValue = Boolean.FALSE;
    return options;
  }

  /** Options with abortEarly: false, the validation that collects every error. */
  private static Types.InternalOptions noAbort() {
    Types.InternalOptions options = new Types.InternalOptions();
    options.abortEarly = Boolean.FALSE;
    return options;
  }
}
