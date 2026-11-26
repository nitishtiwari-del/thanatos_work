/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.yup.TestSupport.UNDEFINED;
import static org.yup.TestSupport.arr;
import static org.yup.TestSupport.assertValue;
import static org.yup.TestSupport.obj;
import static org.yup.TestSupport.settle;

import org.junit.jupiter.api.Test;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.util.Reach;

/** References, conditions and the paths of reach and getIn, from test/mixed.ts. */
class ReferenceAndReachTest {
  @Test
  void aReferenceTellsWhereItPoints() {
    Reference sibling = new Reference("a.b");
    assertTrue(sibling.isSibling());
    assertFalse(sibling.isContext());
    assertEquals("a.b", sibling.path());

    Reference context = new Reference("$a");
    assertTrue(context.isContext());
    assertEquals("a", context.path());

    Reference self = new Reference(".");
    assertTrue(self.isValue());
    assertEquals("", self.path());
    assertEquals("Ref(.)", self.jsToString());
  }

  @Test
  void aReferenceRefusesWhatIsNotAKey() {
    assertEquals("ref must be a string, got: 5",
        assertThrows(JSError.class, () -> new Reference(5.0)).jsMessage());
    assertEquals("ref must be a non-empty string",
        assertThrows(JSError.class, () -> new Reference("")).jsMessage());
  }

  @Test
  void aReferenceReadsTheValueItPointsAt() {
    assertEquals("p", new Reference("a").getValue("v", obj("a", "p"), obj("a", "c")));
    assertEquals("v", new Reference(".").getValue("v", obj("a", "p"), obj("a", "c")));
    assertEquals("c", new Reference("$a").getValue("v", obj("a", "p"), obj("a", "c")));
    assertEquals(2.0, new Reference("a[1]").getValue(UNDEFINED, obj("a", arr(1.0, 2.0)),
        UNDEFINED));
    assertEquals(UNDEFINED, new Reference("a.b").getValue(UNDEFINED, obj(), UNDEFINED));
  }

  @Test
  void aReferenceCanMapWhatItReads() {
    JSObject options = obj("map", JSFunction.of("", (self, args) ->
        JS.toNumber(JSFunction.arg(args, 0)) * 2));
    assertEquals(4.0, new Reference("a", options).getValue(UNDEFINED, obj("a", 2.0), UNDEFINED));
  }

  @Test
  void referencesDescribeThemselves() {
    assertValue(obj("type", "ref", "key", "$a"), new Reference("$a").describe());
  }

  @Test
  void conditionsChooseASchemaFromTheValues() {
    Schema schema = Yup.string().when("$mode", obj(
        "is", "long",
        "then", JSFunction.of("", (self, args) ->
            ((StringSchema) JSFunction.arg(args, 0)).min(5.0)),
        "otherwise", JSFunction.of("", (self, args) ->
            ((StringSchema) JSFunction.arg(args, 0)).max(2.0))));
    assertEquals(Boolean.FALSE,
        settle(schema.isValid("abc", TestSupport.options("context", obj("mode", "long")))));
    assertEquals(Boolean.TRUE,
        settle(schema.isValid("abcde", TestSupport.options("context", obj("mode", "long")))));
    assertEquals(Boolean.TRUE, settle(schema.isValid("ab", null)));
    assertEquals(Boolean.FALSE, settle(schema.isValid("abc", null)));
  }

  @Test
  void conditionsMustReturnASchema() {
    Schema schema = Yup.string().when("$mode", obj(
        "is", "x",
        "then", JSFunction.of("", (self, args) -> 5.0)));
    JSError error = assertThrows(JSError.class,
        () -> schema.cast("a", TestSupport.options("context", obj("mode", "x"))));
    assertEquals("conditions must return a schema object", error.jsMessage());
  }

  @Test
  void resolveAnswersTheSchemaOfTheConditions() {
    Schema schema = Yup.string().when("$mode", obj(
        "is", "x",
        "then", JSFunction.of("", (self, args) ->
            ((Schema) JSFunction.arg(args, 0)).required())));
    Schema plain = schema.resolve(TestSupport.options("context", obj("mode", "y")));
    Schema required = schema.resolve(TestSupport.options("context", obj("mode", "x")));
    assertEquals(Boolean.TRUE, settle(plain.isValid(UNDEFINED, null)));
    assertEquals(Boolean.FALSE, settle(required.isValid(UNDEFINED, null)));
  }

  private static ObjectSchema tree() {
    return Yup.object(obj(
        "a", Yup.string(),
        "nested", Yup.object(obj("b", Yup.number(), "list", Yup.array(Yup.string()))),
        "tup", Yup.tuple(arr(Yup.string(), Yup.number())),
        "ref", new Reference("a")));
  }

  @Test
  void reachFindsTheSchemaAtAPath() {
    assertEquals("string", JS.get(Reach.reach(tree(), "a", UNDEFINED, UNDEFINED), "type"));
    assertEquals("number",
        JS.get(Reach.reach(tree(), "nested.b", UNDEFINED, UNDEFINED), "type"));
    assertEquals("string",
        JS.get(Reach.reach(tree(), "nested.list[0]", UNDEFINED, UNDEFINED), "type"));
    assertEquals("string", JS.get(Reach.reach(tree(), "tup[0]", UNDEFINED, UNDEFINED), "type"));
    assertSame(tree().fields().get("a").getClass(),
        Reach.reach(tree(), "a", UNDEFINED, UNDEFINED).getClass());
  }

  @Test
  void reachAnswersAReferenceWhenThePathPointsAtOne() {
    Object found = Reach.reach(tree(), "ref", UNDEFINED, UNDEFINED);
    assertTrue(Reference.isRef(found));
  }

  @Test
  void reachRefusesPathsTheSchemaDoesNotHave() {
    assertEquals("The schema does not contain the path: missing. (failed at: undefined which is"
        + " a type: \"object\")",
        assertThrows(JSError.class,
            () -> Reach.reach(tree(), "missing", UNDEFINED, UNDEFINED)).jsMessage());
    // A numeric part is an index, so only a name asks the tuple for an implicit one.
    assertEquals("Yup.reach cannot implicitly index into a tuple type. the path part \".tup\""
        + " must contain an index to the tuple element, e.g. \".tup[0]\"",
        assertThrows(JSError.class,
            () -> Reach.reach(tree(), "tup.name", UNDEFINED, UNDEFINED)).jsMessage());
    assertEquals("string", JS.get(Reach.reach(tree(), "tup.0", UNDEFINED, UNDEFINED), "type"));
  }

  @Test
  void getInAlsoAnswersTheParentOfThePath() {
    JSObject value = obj("nested", obj("b", 1.0));
    Reach.Found found = Reach.getIn(tree(), "nested.b", value, UNDEFINED);
    assertEquals("b", found.parentPath);
    assertValue(obj("b", 1.0), found.parent);
    assertEquals("number", JS.get(found.schema, "type"));

    Reach.Found root = Reach.getIn(tree(), "", value, UNDEFINED);
    assertEquals("", root.parentPath);
    assertEquals(UNDEFINED, root.parent);
  }
}
