/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.Test;
import org.yup.util.PrintValue;

/** The JavaScript semantics the library and the command stand on. */
class RuntimeTest {
  @AfterEach
  void clearJobs() {
    Jobs.reset();
  }

  @Test
  void numbersArePrintedAsJavaScriptPrintsThem() {
    assertEquals("0", JSNumber.toString(0));
    assertEquals("1", JSNumber.toString(1));
    assertEquals("-1.5", JSNumber.toString(-1.5));
    assertEquals("0.1", JSNumber.toString(0.1));
    assertEquals("1e+21", JSNumber.toString(1e21));
    assertEquals("100000000000000000000", JSNumber.toString(1e20));
    assertEquals("1e-7", JSNumber.toString(1e-7));
    assertEquals("0.000001", JSNumber.toString(1e-6));
    assertEquals("5e-324", JSNumber.toString(Double.MIN_VALUE));
    assertEquals("1.7976931348623157e+308", JSNumber.toString(Double.MAX_VALUE));
    assertEquals("0.30000000000000004", JSNumber.toString(0.1 + 0.2));
    assertEquals("NaN", JSNumber.toString(Double.NaN));
    assertEquals("Infinity", JSNumber.toString(Double.POSITIVE_INFINITY));
    assertEquals("-Infinity", JSNumber.toString(Double.NEGATIVE_INFINITY));
  }

  @Test
  void numbersAreParsedAsJavaScriptParsesThem() {
    assertEquals(0.0, JSNumber.fromString(""));
    assertEquals(0.0, JSNumber.fromString("  "));
    assertEquals(12.0, JSNumber.fromString(" 12 "));
    assertEquals(16.0, JSNumber.fromString("0x10"));
    assertEquals(5.0, JSNumber.fromString("0b101"));
    assertEquals(15.0, JSNumber.fromString("0o17"));
    assertEquals(1000.0, JSNumber.fromString("1e3"));
    assertEquals(0.5, JSNumber.fromString(".5"));
    assertEquals(1.0, JSNumber.fromString("1."));
    assertTrue(Double.isNaN(JSNumber.fromString("12px")));
    assertTrue(Double.isNaN(JSNumber.fromString("1_0")));
    assertEquals(Double.POSITIVE_INFINITY, JSNumber.fromString("Infinity"));
    assertEquals(12.0, JSNumber.parseFloat("12px"));
    assertTrue(Double.isNaN(JSNumber.parseFloat("px")));
  }

  @Test
  void jsonParsesWithTheMessagesOfTheRuntime() {
    assertEquals(1.0, Json.parse("1"));
    assertEquals("Unexpected end of JSON input",
        assertThrows(JSError.class, () -> Json.parse("")).jsMessage());
    assertEquals("Unexpected token 'x', \"x\" is not valid JSON",
        assertThrows(JSError.class, () -> Json.parse("x")).jsMessage());
    assertEquals("\"undefined\" is not valid JSON",
        assertThrows(JSError.class, () -> Json.parse("undefined")).jsMessage());
    assertEquals("Expected property name or '}' in JSON at position 1 (line 1 column 2)",
        assertThrows(JSError.class, () -> Json.parse("{")).jsMessage());
    assertEquals("Unexpected non-whitespace character after JSON at position 2 (line 1 column 3)",
        assertThrows(JSError.class, () -> Json.parse("1 2")).jsMessage());
    assertEquals("Bad escaped character in JSON at position 2 (line 1 column 3)",
        assertThrows(JSError.class, () -> Json.parse("\"\\x\"")).jsMessage());
  }

  @Test
  void jsonWritesWhatJavaScriptWrites() {
    assertEquals("{\"a\":[1,null,true]}",
        Json.stringify(JSObject.of("a", JSArray.of(1.0, null, Boolean.TRUE))));
    assertEquals("\"\\ud800\"", Json.stringify("\ud800"));
    assertEquals("\"a\\u0000b\"", Json.stringify("a\u0000b"));
    assertNull(Json.stringify(JSUndefined.VALUE));
    assertEquals("{\n  \"a\": 1\n}", Json.stringify(JSObject.of("a", 1.0), null, 2));
    assertEquals("1e+21", Json.stringify(1e21));
  }

  @Test
  void propertyOrderPutsIntegerKeysFirst() {
    JSObject object = new JSObject();
    object.put("b", 1.0);
    object.put("2", 2.0);
    object.put("1", 3.0);
    object.put("a", 4.0);
    object.put("01", 5.0);
    object.put("4294967295", 6.0);
    assertEquals(Arrays.asList("1", "2", "b", "a", "01", "4294967295"), object.keys());
  }

  @Test
  void datesAreParsedAsTheRuntimeParsesThem() {
    assertEquals(0.0, JSDate.parse("1970-01-01T00:00:00.000Z").time());
    assertEquals(1451606400000.0, JSDate.parse("2016-01-01").time());
    assertEquals(819849600000.0, JSDate.parse("Dec 25 1995").time());
    assertEquals(978307200000.0, JSDate.parse("1").time());
    assertTrue(Double.isNaN(JSDate.parse("10:20:30").time()));
    assertTrue(Double.isNaN(JSDate.parse("2016-13-01").time()));
    assertEquals(1451692800000.0, JSDate.parse("2016-01-01T24:00:00Z").time());
  }

  @Test
  void datesArePrintedAsTheRuntimePrintsThem() {
    assertEquals("1970-01-01T00:00:00.000Z", JSDate.ofTime(0).toISOString());
    assertEquals("Thu Jan 01 1970 00:00:00 GMT+0000 (Coordinated Universal Time)",
        JSDate.ofTime(0).dateToString());
    assertEquals("Invalid Date", JSDate.parse("nope").dateToString());
    assertEquals("+275760-09-13T00:00:00.000Z", JSDate.ofTime(8.64e15).toISOString());
    assertTrue(Double.isNaN(JSDate.ofTime(8.64e15 + 1).time()));
  }

  @Test
  void regularExpressionsFollowTheJavaScriptDialect() {
    assertTrue(JSRegExp.of("^a+$", "").test("aaa"));
    assertFalse(JSRegExp.of("^a+$", "").test("aab"));
    assertTrue(JSRegExp.of("a", "i").test("A"));
    // The non-unicode case folding leaves the Kelvin sign and the sharp s alone.
    assertFalse(JSRegExp.of("k", "i").test("\u212a"));
    assertFalse(JSRegExp.of("\u00df", "i").test("ss"));
    assertTrue(JSRegExp.of("\\s", "").test("\ufeff"));
    assertFalse(JSRegExp.of("\\s", "").test("\u180e"));
    assertTrue(JSRegExp.of("(?<=a)b", "").test("ab"));
    assertEquals("\\/", JSRegExp.of("/", "").source());
    assertEquals("(?:)", JSRegExp.of("", "").source());
    assertEquals("dgimsy", JSRegExp.of("a", "gimsyd").flags());
  }

  @Test
  void regularExpressionsKeepTheirLastIndexWhenGlobal() {
    JSRegExp global = JSRegExp.of("a", "g");
    assertTrue(global.test("aa"));
    assertTrue(global.test("aa"));
    assertFalse(global.test("aa"));
  }

  @Test
  void badPatternsAreSyntaxErrors() {
    assertEquals("Invalid regular expression: /(/: Unterminated group",
        assertThrows(JSError.class, () -> JSRegExp.of("(", "")).jsMessage());
    assertEquals("Invalid regular expression: /[b-a]/: Range out of order in character class",
        assertThrows(JSError.class, () -> JSRegExp.of("[b-a]", "")).jsMessage());
    assertEquals("Invalid flags supplied to RegExp constructor 'gg'",
        assertThrows(JSError.class, () -> JSRegExp.of("a", "gg")).jsMessage());
  }

  @Test
  void legacyEscapesOfAnnexB() {
    // A decimal escape with no group to point at is an octal escape.
    assertTrue(JSRegExp.of("\\2", "").test("\u0002"));
    assertTrue(JSRegExp.of("\\8", "").test("8"));
    assertTrue(JSRegExp.of("{", "").test("{"));
    assertTrue(JSRegExp.of("a{1", "").test("a{1"));
  }

  @Test
  void promisesSettleInJobOrder() {
    List<String> order = new ArrayList<>();
    JSPromise.resolved(1.0).then(value -> {
      order.add("first");
      return value;
    });
    JSPromise.resolved(2.0).then(value -> {
      order.add("second");
      return value;
    }).then(value -> {
      order.add("third");
      return value;
    });
    Jobs.run();
    assertEquals(Arrays.asList("first", "second", "third"), order);
  }

  @Test
  void promisesFollowThenables() {
    JSObject thenable = new JSObject();
    thenable.put("then", JSFunction.of("", (self, args) -> {
      JSFunction resolve = (JSFunction) JSFunction.arg(args, 0);
      return resolve.call(JSUndefined.VALUE, "done");
    }));
    JSPromise promise = JSPromise.pending();
    promise.resolve(thenable);
    Jobs.run();
    assertEquals(JSPromise.FULFILLED, promise.state());
    assertEquals("done", promise.value());
  }

  @Test
  void printValueShowsValuesTheWayTheMessagesDo() {
    assertEquals("undefined", PrintValue.printValue(JSUndefined.VALUE, false));
    assertEquals("null", PrintValue.printValue(null, false));
    assertEquals("-0", PrintValue.printValue(-0.0, false));
    assertEquals("NaN", PrintValue.printValue(Double.NaN, false));
    assertEquals("a", PrintValue.printValue("a", false));
    assertEquals("\"a\"", PrintValue.printValue("a", true));
    assertEquals("1970-01-01T00:00:00.000Z", PrintValue.printValue(JSDate.ofTime(0), false));
    assertEquals("Invalid Date", PrintValue.printValue(JSDate.parse("x"), false));
    assertEquals("/a/g", PrintValue.printValue(JSRegExp.of("a", "g"), false));
    assertEquals("[Error: boom]", PrintValue.printValue(JSError.error("boom"), false));
    assertEquals("Symbol(s)", PrintValue.printValue(new JSSymbol("s"), false));
    assertEquals("{\n  \"a\": \"1\"\n}", PrintValue.printValue(JSObject.of("a", 1.0), false));
    assertEquals("Do not know how to serialize a BigInt",
        assertThrows(JSError.class,
            () -> PrintValue.printValue(java.math.BigInteger.ONE, false)).jsMessage());
  }

  @Test
  void theOperatorsOfTheLanguage() {
    assertTrue(JS.looseEq(1.0, "1"));
    assertFalse(JS.strictEq(1.0, "1"));
    assertTrue(JS.strictEq(Double.valueOf(1), Double.valueOf(1)));
    assertFalse(JS.strictEq(Double.NaN, Double.NaN));
    assertTrue(JS.lt("a", "b"));
    assertFalse(JS.lt(Double.NaN, 1.0));
    assertTrue(JS.le(1.0, 1.0));
    assertEquals("12", JS.add("1", 2.0));
    assertEquals(3.0, JS.add(1.0, 2.0));
    assertEquals("number", JS.typeOf(1.0));
    assertEquals("object", JS.typeOf(null));
    assertEquals("undefined", JS.typeOf(JSUndefined.VALUE));
    assertFalse(JS.truthy(""));
    assertTrue(JS.truthy("0"));
  }

  @Test
  void utf8DecodingReplacesBadBytes() {
    assertEquals("a\ufffd", decode(new byte[] {'a', (byte) 0xc3}));
    assertEquals("\ufffd\ufffd\ufffd",
        decode(new byte[] {(byte) 0xe0, (byte) 0x80, (byte) 0x80}));
    assertEquals("\ud83d\ude00",
        decode(new byte[] {(byte) 0xf0, (byte) 0x9f, (byte) 0x98, (byte) 0x80}));
  }

  private static String decode(byte[] bytes) {
    return org.yup.cli.CommandTest.decodeInput(bytes);
  }
}
