/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSInspect;
import fxp.js.JSJson;
import fxp.js.JSNumber;
import fxp.js.JSObject;
import fxp.js.Utf8;
import fxp.js.regexp.JSRegExp;
import fxp.js.regexp.MatchResult;
import fxp.js.regexp.RegExpPattern;
import fxp.js.regexp.StringMatching;
import org.junit.jupiter.api.Test;

/**
 * Tests of the JavaScript runtime pieces the port needs: numbers, JSON, regular expressions,
 * UTF-8 and the part of {@code util.inspect} the deprecated command uses.
 */
class JsRuntimeTest {

  @Test
  void writesNumbersAsJavaScriptWritesThem() {
    assertEquals("0", JSNumber.toString(0));
    assertEquals("0", JSNumber.toString(-0.0));
    assertEquals("NaN", JSNumber.toString(Double.NaN));
    assertEquals("Infinity", JSNumber.toString(Double.POSITIVE_INFINITY));
    assertEquals("-Infinity", JSNumber.toString(Double.NEGATIVE_INFINITY));
    assertEquals("1e+21", JSNumber.toString(1e21));
    assertEquals("100000000000000000000", JSNumber.toString(1e20));
    assertEquals("1e-7", JSNumber.toString(1e-7));
    assertEquals("0.000001", JSNumber.toString(1e-6));
    assertEquals("5e-324", JSNumber.toString(Double.MIN_VALUE));
    assertEquals("1e-323", JSNumber.toString(2 * Double.MIN_VALUE));
    assertEquals("0.30000000000000004", JSNumber.toString(0.1 + 0.2));
    assertEquals("0.3333333333333333", JSNumber.toString(1.0 / 3));
    assertEquals("1.2345678901234569e+23", JSNumber.toString(123456789012345678901234.0));
    assertEquals("9007199254740992", JSNumber.toString(9007199254740993.0));
    assertEquals("1.7976931348623157e+308", JSNumber.toString(Double.MAX_VALUE));
  }

  @Test
  void readsNumbersAsJavaScriptReadsThem() {
    assertEquals(31, JSNumber.parse("0x1f"));
    assertEquals(12, JSNumber.parse("  12  "));
    assertEquals(0, JSNumber.parse(""));
    assertEquals(1000, JSNumber.parse("1e3"));
    assertEquals(Double.POSITIVE_INFINITY, JSNumber.parse("Infinity"));
    assertEquals(3, JSNumber.parse("0b11"));
    assertEquals(15, JSNumber.parse("0o17"));
    assertEquals(0.5, JSNumber.parse(".5"));
    assertEquals(5, JSNumber.parse("+.5e1"));
    assertTrue(Double.isNaN(JSNumber.parse("12px")));
    assertTrue(Double.isNaN(JSNumber.parse("1_0")));
    assertTrue(Double.isNaN(JSNumber.parse("0x")));
    assertEquals(1295, JSNumber.parseInt("zz", 36));
    assertEquals(12, JSNumber.parseInt("12abc", 10));
    assertEquals(-16, JSNumber.parseInt("  -0x10", 16));
    assertTrue(Double.isNaN(JSNumber.parseInt("", 10)));
  }

  @Test
  void parsesJsonAsJavaScriptParsesIt() {
    assertEquals("{\"a\":[1,true,null,\"x\"]}",
        JSJson.stringify(JSJson.parse("{\"a\":[1,true,null,\"x\"]}"), null, 0));
    assertEquals("{\"0\":2,\"1\":1,\"a\":3}",
        JSJson.stringify(JSJson.parse("{\"a\":3,\"1\":1,\"0\":2}"), null, 0));
    assertEquals("\"\\ud800\"", JSJson.stringify(JSJson.parse("\"\\ud800\""), null, 0));
    assertEquals("{\n    \"a\": 1\n}", JSJson.stringify(JSJson.parse("{\"a\":1}"), null, 4));
  }

  @Test
  void reportsTheJsonSyntaxErrorsOfV8() {
    assertEquals("Unexpected end of JSON input", syntaxError(""));
    assertEquals("Expected property name or '}' in JSON at position 1 (line 1 column 2)",
        syntaxError("{"));
    assertEquals("Unexpected token '}', \"{\"a\":}\" is not valid JSON", syntaxError("{\"a\":}"));
    assertEquals("Expected ',' or ']' after array element in JSON at position 4 "
        + "(line 1 column 5)", syntaxError("[\"a\""));
    assertEquals("Bad escaped character in JSON at position 3 (line 1 column 4)",
        syntaxError("\"a\\q\""));
    assertEquals("Bad Unicode escape in JSON at position 4 (line 1 column 5)",
        syntaxError("\"a\\uZZZZ\""));
    assertEquals("Unexpected number in JSON at position 2 (line 1 column 3)", syntaxError("[01]"));
    assertEquals("No number after minus sign in JSON at position 2 (line 1 column 3)",
        syntaxError("[-]"));
    assertEquals("Unterminated fractional number in JSON at position 3 (line 1 column 4)",
        syntaxError("[1.]"));
    assertEquals("Exponent part is missing a number in JSON at position 3 (line 1 column 4)",
        syntaxError("[1e]"));
    assertEquals("Bad control character in string literal in JSON at position 2 "
        + "(line 1 column 3)", syntaxError("[\"\u0001\"]"));
    assertEquals("\"NaN\" is not valid JSON", syntaxError("NaN"));
    assertEquals("Unexpected non-whitespace character after JSON at position 7 "
        + "(line 1 column 8)", syntaxError("{\"a\":1}x"));
    assertEquals("Unexpected token 'z', \"zzzzzzzzzz\"... is not valid JSON",
        syntaxError("z".repeat(88)));
  }

  private static String syntaxError(String text) {
    JSError error = assertThrows(JSError.class, () -> JSJson.parse(text));
    assertEquals("SyntaxError", error.name());
    return error.getMessage();
  }

  @Test
  void refusesToWriteAStructureThatHoldsItself() {
    JSObject object = new JSObject();
    object.put("x", object);
    JSError error = assertThrows(JSError.class, () -> JSJson.stringify(object, null, 0));
    assertEquals("TypeError", error.name());
    assertEquals("Converting circular structure to JSON\n    --> starting at object with "
        + "constructor 'Object'\n    --- property 'x' closes the circle", error.getMessage());
  }

  @Test
  void matchesPatternsAsJavaScriptMatchesThem() {
    assertTrue(RegExpPattern.compile("^[-+]?0x[a-fA-F0-9]+$", "").test("0x1F"));
    assertFalse(RegExpPattern.compile("^[-+]?0x[a-fA-F0-9]+$", "").test("0x"));
    MatchResult match = RegExpPattern.compile("([^\\s=]+)\\s*(=\\s*(['\"])([\\s\\S]*?)\\3)?", "gm")
        .firstMatch(" a = \"1\" ", 0);
    assertEquals("a = \"1\"", match.matched());
    assertEquals("a", match.group(1));
    assertEquals("1", match.group(4));
    assertEquals(3, RegExpPattern.compile("\\s", "").firstMatch("abc def", 0).index());
    assertTrue(RegExpPattern.compile("<script[\\s>/]", "i").test("<SCRIPT src=x"));
    assertTrue(RegExpPattern.compile("(?:&\\w{1,20};){3,}", "").test("&a;&b;&c;"));
    assertFalse(RegExpPattern.compile("(?:&\\w{1,20};){3,}", "").test("&a;&b;"));
    assertEquals("A", RegExpPattern.compile("\\u0041", "").firstMatch("A", 0).matched());
    assertEquals("\u0001", RegExpPattern.compile("\\1", "").firstMatch("\u0001", 0).matched());
    assertNull(RegExpPattern.compile("[]", "").firstMatch("a", 0));
    assertEquals("a", RegExpPattern.compile("[^]", "").firstMatch("a", 0).matched());
  }

  @Test
  void reportsThePatternSyntaxErrorsOfV8() {
    assertEquals("Invalid regular expression: /a(/: Unterminated group", patternError("a(", ""));
    assertEquals("Invalid regular expression: /a)/: Unmatched ')'", patternError("a)", ""));
    assertEquals("Invalid regular expression: /[z-a]/: Range out of order in character class",
        patternError("[z-a]", ""));
    assertEquals("Invalid regular expression: /[a/: Unterminated character class",
        patternError("[a", ""));
    assertEquals("Invalid regular expression: /*a/: Nothing to repeat", patternError("*a", ""));
    assertEquals("Invalid regular expression: /a{2,1}/: numbers out of order in {} quantifier",
        patternError("a{2,1}", ""));
    assertEquals("Invalid regular expression: /(?<a>x)\\k<b>/: Invalid named capture referenced",
        patternError("(?<a>x)\\k<b>", ""));
    assertEquals("Invalid regular expression: /(?<a>x)(?<a>y)/: Duplicate capture group name",
        patternError("(?<a>x)(?<a>y)", ""));
    assertEquals("Invalid regular expression: /(?<=a)*/: Invalid quantifier",
        patternError("(?<=a)*", ""));
    assertEquals("Invalid regular expression: /\\/: \\ at end of pattern",
        patternError("\\", ""));
    assertEquals("Invalid flags supplied to RegExp constructor 'xyz'", patternError("a", "xyz"));
    assertEquals("Invalid flags supplied to RegExp constructor 'gg'", patternError("a", "gg"));
  }

  private static String patternError(String source, String flags) {
    JSError error = assertThrows(JSError.class, () -> RegExpPattern.compile(source, flags));
    assertEquals("SyntaxError", error.name());
    return error.getMessage();
  }

  @Test
  void walksThroughAGlobalPatternWithLastIndex() {
    JSRegExp regexp = JSRegExp.create("a", "g");
    assertTrue(regexp.test("aa"));
    assertEquals(1, regexp.lastIndex());
    assertTrue(regexp.test("aa"));
    assertEquals(2, regexp.lastIndex());
    assertFalse(regexp.test("aa"));
    assertEquals(0, regexp.lastIndex());
  }

  @Test
  void replacesWithTheDollarPatternsOfJavaScript() {
    JSRegExp regexp = JSRegExp.create("(a)(b)", "g");
    assertEquals("[ab|a|$]x", StringMatching.replace("abx", regexp, "[$&|$1|$$]"));
    assertEquals("-b-", StringMatching.replaceAll("aba",
        RegExpPattern.compile("a", "g"), "-"));
    assertEquals("a-a", StringMatching.replaceFirst("aba",
        RegExpPattern.compile("b", ""), "-"));
    assertEquals("x$9y", StringMatching.replaceLiteral("xaby", "ab", "$9"));
  }

  @Test
  void decodesUtf8AsTheWebPlatformDoes() {
    assertEquals("\ufffd\ufffd\ufffd", Utf8.decode(new byte[] {(byte) 0xed, (byte) 0xa0,
        (byte) 0x80}));
    assertEquals("\ufffd\ufffdA", Utf8.decode(new byte[] {(byte) 0xe0, (byte) 0x80, 'A'}));
    assertEquals("\ufffd", Utf8.decode(new byte[] {(byte) 0xc2}));
    assertEquals("\ud7ff", Utf8.decode(new byte[] {(byte) 0xed, (byte) 0x9f, (byte) 0xbf}));
    assertEquals("\ufeff<a/>", Utf8.decode(new byte[] {(byte) 0xef, (byte) 0xbb, (byte) 0xbf,
        '<', 'a', '/', '>'}));
    assertEquals("\ud83d\ude00", Utf8.decode(new byte[] {(byte) 0xf0, (byte) 0x9f, (byte) 0x98,
        (byte) 0x80}));
    assertEquals(3, Utf8.encode("\ud800").length);
  }

  @Test
  void inspectsValuesAsNodeDoes() {
    assertEquals("true", JSInspect.format(Boolean.TRUE));
    assertEquals("text", JSInspect.format("text"));
    JSObject inner = new JSObject();
    inner.put("code", "InvalidTag");
    inner.put("msg", "Unclosed tag 'a'.");
    inner.put("line", 1.0);
    inner.put("col", 1.0);
    JSObject outer = new JSObject();
    outer.put("err", inner);
    assertEquals("{\n  err: { code: 'InvalidTag', msg: \"Unclosed tag 'a'.\", line: 1, col: 1 }\n}",
        JSInspect.format(outer));
    inner.put("msg", "Attribute 'attr' is repeated.");
    inner.put("col", 13.0);
    assertEquals("{\n  err: {\n    code: 'InvalidTag',\n    msg: \"Attribute 'attr' is repeated.\","
        + "\n    line: 1,\n    col: 13\n  }\n}", JSInspect.format(outer));
  }

  @Test
  void ordersPropertiesAsJavaScriptOrdersThem() {
    JSObject object = new JSObject();
    object.put("b", 1.0);
    object.put("2", 2.0);
    object.put("a", 3.0);
    object.put("1", 4.0);
    assertEquals("[1, 2, b, a]", object.keys().toString());
    JSArray array = JSArray.of("x", "y");
    assertEquals("x,y", array.toString());
  }
}
