package org.formulajs;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import java.util.Map;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSException;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Json;
import org.formulajs.js.Undefined;
import org.junit.jupiter.api.Test;

/** The JavaScript semantics the library is built on. */
class RuntimeTest {
  @Test
  void numbersAreWrittenAsJavaScriptWritesThem() {
    assertEquals("0", JSNumber.toStr(0));
    assertEquals("0", JSNumber.toStr(-0.0));
    assertEquals("NaN", JSNumber.toStr(Double.NaN));
    assertEquals("Infinity", JSNumber.toStr(Double.POSITIVE_INFINITY));
    assertEquals("-Infinity", JSNumber.toStr(Double.NEGATIVE_INFINITY));
    assertEquals("100", JSNumber.toStr(100));
    assertEquals("0.1", JSNumber.toStr(0.1));
    assertEquals("0.3333333333333333", JSNumber.toStr(1.0 / 3));
    assertEquals("1e+21", JSNumber.toStr(1e21));
    assertEquals("1e-7", JSNumber.toStr(1e-7));
    assertEquals("0.000001", JSNumber.toStr(1e-6));
    assertEquals("5e-324", JSNumber.toStr(Double.MIN_VALUE));
    assertEquals("1.7976931348623157e+308", JSNumber.toStr(Double.MAX_VALUE));
    assertEquals("1.2345678901234568e+29", JSNumber.toStr(123456789012345678901234567890.0));
    assertEquals("2.5e-10", JSNumber.toStr(2.5e-10));
    assertEquals("0.30000000000000004", JSNumber.toStr(0.1 + 0.2));
  }

  @Test
  void numbersAreReadAsJavaScriptReadsThem() {
    assertEquals(0, JSNumber.fromString(""));
    assertEquals(0, JSNumber.fromString("  \t\n "));
    assertEquals(12, JSNumber.fromString(" 12 "));
    assertEquals(255, JSNumber.fromString("0xff"));
    assertEquals(5, JSNumber.fromString("0b101"));
    assertEquals(8, JSNumber.fromString("0o10"));
    assertEquals(Double.POSITIVE_INFINITY, JSNumber.fromString("Infinity"));
    assertEquals(Double.NEGATIVE_INFINITY, JSNumber.fromString("-Infinity"));
    assertTrue(Double.isNaN(JSNumber.fromString("-0xff")));
    assertTrue(Double.isNaN(JSNumber.fromString("-")));
    assertTrue(Double.isNaN(JSNumber.fromString("1 2")));
    assertEquals(1.5, JSNumber.fromString("1.5"));
    assertEquals(1500, JSNumber.fromString("1.5e3"));
    assertEquals(0.5, JSNumber.fromString(".5"));
    assertEquals(1, JSNumber.fromString("1."));
  }

  @Test
  void parseFloatAndParseIntFollowTheGlobalFunctions() {
    assertEquals(1.5, JSNumber.parseFloat("1.5abc"));
    assertEquals(0, JSNumber.parseFloat("0x10"));
    assertTrue(Double.isNaN(JSNumber.parseFloat("abc")));
    assertEquals(Double.POSITIVE_INFINITY, JSNumber.parseFloat("Infinity!"));
    assertEquals(16, JSNumber.parseInt("0x10", 0));
    assertEquals(0, JSNumber.parseInt("0x10", 10));
    assertEquals(255, JSNumber.parseInt("ff", 16));
    assertEquals(1, JSNumber.parseInt("1e21", 10));
    assertTrue(Double.isNaN(JSNumber.parseInt("", 10)));
    assertEquals(-5, JSNumber.parseInt("-5.9", 10));
  }

  @Test
  void toFixedAndRadixFollowTheNumberMethods() {
    assertEquals("1.00", JSNumber.toFixed(1.005, 2));
    assertEquals("1.3", JSNumber.toFixed(1.25, 1));
    assertEquals("-2", JSNumber.toFixed(-1.5, 0));
    assertEquals("1e+21", JSNumber.toFixed(1e21, 2));
    assertEquals("0.0000010", JSNumber.toFixed(0.000001, 7));
    assertThrows(JSException.class, () -> JSNumber.toFixed(1, 101));
    assertEquals("ff", JSNumber.toRadixString(255, 16));
    assertEquals("0.1", JSNumber.toRadixString(0.5, 2));
    assertEquals("-a", JSNumber.toRadixString(-10, 36));
    assertEquals("5v1j4f4ds7c000", JSNumber.toRadixString(1e21, 36));
    assertEquals("0.0022002200220022002200220022002201", JSNumber.toRadixString(0.1, 3));
    assertThrows(JSException.class, () -> JSNumber.toRadixString(1, 37));
  }

  @Test
  void datesAreParsedAsTheEngineParsesThem() {
    assertEquals(1577836800000.0, JSDate.parse("2020-01-01"));
    assertEquals(1577836800000.0, JSDate.parse("Jan 1 2020"));
    assertEquals(1577836800000.0, JSDate.parse("2020"));
    assertEquals(1577923200000.0, JSDate.parse("01/02/2020"));
    assertEquals(1577881800000.0, JSDate.parse("2020-01-01 12:30"));
    assertEquals(1426432830000.0, JSDate.parse("Mar 15 2015 10:20:30 GMT-0500"));
    assertEquals(1041465600000.0, JSDate.parse("1 2 3"));
    assertEquals(978307200000.0, JSDate.parse("1/1/1"));
    assertEquals(981331200000.0, JSDate.parse("2.5"));
    assertEquals(1426377600000.0, JSDate.parse("2015-03-15 (comment)"));
    assertTrue(Double.isNaN(JSDate.parse("20")));
    assertTrue(Double.isNaN(JSDate.parse("Jan")));
    assertTrue(Double.isNaN(JSDate.parse("2020-13-01")));
    assertTrue(Double.isNaN(JSDate.parse("12:30")));
    assertTrue(Double.isNaN(JSDate.parse("2020 invalid")));
  }

  @Test
  void datesAnswerTheirComponentsInUtc() {
    JSDate date = JSDate.of("2020-02-29T12:30:45.500Z");
    assertEquals(2020, date.getFullYear());
    assertEquals(1, date.getMonth());
    assertEquals(29, date.getDate());
    assertEquals(6, date.getDay());
    assertEquals(12, date.getHours());
    assertEquals(30, date.getMinutes());
    assertEquals(45, date.getSeconds());
    assertEquals(500, date.getMilliseconds());
    assertEquals("2020-02-29T12:30:45.500Z", date.toISOString());
    assertEquals("Sat Feb 29 2020 12:30:45 GMT+0000 (Coordinated Universal Time)", date.toString());
    assertEquals("Invalid Date", JSDate.of("nonsense").toString());
    assertEquals(null, JSDate.of("nonsense").toJSON());
    assertEquals("1899-12-31T00:00:00.000Z", JSDate.ofComponents(1899, 11, 31).toISOString());
  }

  @Test
  void theOperatorsCoerceAsJavaScriptDoes() {
    assertEquals("12", JS.add("1", Double.valueOf(2)));
    assertEquals(Double.valueOf(3), JS.add(Double.valueOf(1), Double.valueOf(2)));
    assertEquals("1,2", JS.toStr(JSArray.of(Double.valueOf(1), Double.valueOf(2))));
    assertEquals(0, JS.toNumber(null));
    assertTrue(Double.isNaN(JS.toNumber(Undefined.VALUE)));
    assertEquals(5, JS.toNumber(JSArray.of(Double.valueOf(5))));
    assertTrue(JS.looseEquals("1", Double.valueOf(1)));
    assertFalse(JS.strictEquals("1", Double.valueOf(1)));
    assertTrue(JS.lt("a", "b"));
    assertFalse(JS.lt(Undefined.VALUE, Double.valueOf(1)));
    assertFalse(JS.ge(Undefined.VALUE, Double.valueOf(1)));
    assertTrue(JS.truthy("0"));
    assertFalse(JS.truthy(""));
    assertFalse(JS.truthy(Double.valueOf(Double.NaN)));
    assertEquals(0.0, JS.round(0.49999999999999994));
    assertEquals(-1.0, JS.round(-1.5));
    assertEquals(3.0, JS.round(2.5));
  }

  @Test
  void stringMethodsFollowTheirSpecification() {
    assertEquals("bc", JS.substring("abcd", 1, 3));
    assertEquals("ab", JS.substring("abcd", 2, 0));
    assertEquals("cd", JS.substr("abcd", -2));
    assertEquals(3.0, JS.indexOf("abc", "", 5));
    assertEquals(-1.0, JS.indexOf("abc", "d"));
    assertEquals("a b", JS.trim("\u00a0 a b \ufeff"));
    assertEquals(List.of("a", "b"), JS.split("a-b", "-").list());
    assertEquals(2, JS.split("ab", "").length());
    assertEquals("SS", JS.toUpperCase("\u00df"));
    assertEquals("", JS.joinNewArray(1, "x"));
    assertEquals("xx", JS.joinNewArray(3, "x"));
    assertThrows(JSException.class, () -> JS.joinNewArray(-1, "x"));
  }

  @Test
  void sortingOrdersAsTheEngineDoes() {
    JSArray values = JSArray.of(3.0, Double.NaN, 1.0, 2.0);
    values.sort((a, b) -> JS.toNumber(a) - JS.toNumber(b));
    assertEquals("3,NaN,1,2", values.join(","));
    JSArray more = JSArray.of(5.0, 4.0, 3.0, 2.0, 1.0, Double.NaN, 6.0, 7.0);
    more.sort((a, b) -> JS.toNumber(a) - JS.toNumber(b));
    assertEquals("1,2,3,4,5,NaN,6,7", more.join(","));
    JSArray holes = JSArray.of(3.0, Undefined.VALUE, 1.0, 2.0);
    holes.sort((a, b) -> JS.toNumber(a) - JS.toNumber(b));
    assertEquals(4, holes.length());
    assertSame(Undefined.VALUE, holes.get(3));
  }

  @Test
  void collationOrdersPunctuationBeforeLetters() {
    assertTrue(JS.localeCompare("a", "B") < 0);
    assertTrue(JS.localeCompare("A", "a") > 0);
    assertEquals(0, JS.localeCompare("a", "a"));
    assertTrue(JS.localeCompare("a b", "ab") < 0);
    assertTrue(JS.localeCompare("co-op", "coop") < 0);
    assertTrue(JS.localeCompare("1", "a") < 0);
    assertTrue(JS.localeCompare("\u00e9", "f") < 0);
    assertTrue(JS.localeCompare("\u00e9", "e") > 0);
  }

  @Test
  void jsonIsReadWithTheEnginesErrors() {
    assertEquals(Double.valueOf(1), Json.parse("1"));
    assertEquals(Map.of(), Json.parse("{}"));
    assertEquals(List.of(), Json.parse("[]"));
    assertEquals(Double.valueOf(Double.POSITIVE_INFINITY), Json.parse("1e400"));
    assertEquals("Unexpected end of JSON input", message(() -> Json.parse("")));
    assertEquals("Unexpected token 'x', \"x\" is not valid JSON", message(() -> Json.parse("x")));
    assertEquals("\"NaN\" is not valid JSON", message(() -> Json.parse("NaN")));
    assertEquals("Expected property name or '}' in JSON at position 1 (line 1 column 2)",
        message(() -> Json.parse("{")));
    assertEquals("Unexpected number in JSON at position 1 (line 1 column 2)", message(() -> Json.parse("01")));
    assertEquals("Unterminated fractional number in JSON at position 2 (line 1 column 3)",
        message(() -> Json.parse("1.")));
    assertEquals("Unexpected non-whitespace character after JSON at position 2 (line 1 column 3)",
        message(() -> Json.parse("{}}")));
    assertEquals("Unexpected token 'x', ...\"1,1,1,1,1,x]\" is not valid JSON",
        message(() -> Json.parse("[1,1,1,1,1,1,1,1,1,x]")));
  }

  @Test
  void jsonIsWrittenAsTheEngineWritesIt() {
    assertEquals("{\"a\":[1,null,\"x\"]}",
        Json.stringify(Map.of("a", java.util.Arrays.asList(Double.valueOf(1), null, "x"))));
    String lineSeparator = String.valueOf((char) 0x2028);
    assertEquals("\"\\u0000\\u001f" + lineSeparator + "\\ud800\\\\\\\"/\\b\\f\\n\\r\\t\"",
        Json.stringify("\u0000\u001f" + lineSeparator + "\ud800\\\"/\b\f\n\r\t"));
    assertEquals("1e+21", Json.stringify(Double.valueOf(1e21)));
    assertEquals("null", Json.stringify(Double.valueOf(Double.NaN)));
  }

  private static String message(Runnable action) {
    return assertThrows(JSException.class, action::run).getMessage();
  }
}
