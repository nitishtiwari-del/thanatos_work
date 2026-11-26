/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the strnum package (https://www.npmjs.com/package/strnum), a runtime dependency of
 * fast-xml-parser.
 */
package fxp.deps.strnum;

import fxp.deps.anynum.AnyNum;
import fxp.js.JS;
import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSNull;
import fxp.js.JSNumber;
import fxp.js.JSObject;
import fxp.js.JSString;
import fxp.js.regexp.JSRegExp;
import fxp.js.regexp.MatchResult;
import fxp.js.regexp.RegExpPattern;
import fxp.js.regexp.StringMatching;

/**
 * Turns a string into a number when it looks like one, as the strnum package does.
 *
 * <p>A string that does not look like a number comes back unchanged, which is how the parser
 * decides whether a tag or attribute value is numeric.</p>
 */
public final class StrNum {

  private static final RegExpPattern HEX = RegExpPattern.compile("^[-+]?0x[a-fA-F0-9]+$", "");
  private static final RegExpPattern BINARY = RegExpPattern.compile("^0b[01]+$", "");
  private static final RegExpPattern OCTAL = RegExpPattern.compile("^0o[0-7]+$", "");
  private static final RegExpPattern NUMBER =
      RegExpPattern.compile("^([\\-\\+])?(0*)([0-9]*(\\.[0-9]*)?)$", "");
  private static final RegExpPattern E_NOTATION =
      RegExpPattern.compile("^([-+])?(0*)(\\d*(\\.\\d*)?[eE][-\\+]?\\d+)$", "");
  private static final RegExpPattern E_CHARS = RegExpPattern.compile("[eE]", "");

  private StrNum() {
  }

  /**
   * The options the package considers by default.
   *
   * @return a new object holding the defaults
   */
  private static JSObject defaults() {
    JSObject consider = new JSObject();
    consider.put("hex", Boolean.TRUE);
    consider.put("binary", Boolean.FALSE);
    consider.put("octal", Boolean.FALSE);
    consider.put("leadingZeros", Boolean.TRUE);
    consider.put("decimalPoint", ".");
    consider.put("eNotation", Boolean.TRUE);
    consider.put("infinity", "original");
    consider.put("unicode", Boolean.FALSE);
    return consider;
  }

  /**
   * Converts a string to a number when it looks like one.
   *
   * @param value the value, normally a string
   * @param userOptions the options of the caller, merged over the defaults
   * @return the number, or the value unchanged when it is not numeric
   */
  public static Object toNumber(Object value, Object userOptions) {
    JSObject options = JS.assign(defaults(), userOptions);
    if (!JS.truthy(value) || !(value instanceof String)) {
      return value;
    }
    String text = (String) value;
    String trimmed = JSString.trim(text);
    if (trimmed.isEmpty()) {
      return text;
    }
    Object skipLike = options.get("skipLike");
    if (skipLike != null && JS.truthy(test(skipLike, trimmed))) {
      return text;
    }
    if (trimmed.equals("0")) {
      return 0.0;
    }
    if (JS.truthy(options.get("unicode"))) {
      trimmed = AnyNum.normalize(trimmed);
      if (trimmed.equals("0")) {
        return 0.0;
      }
    }
    if (JS.truthy(options.get("hex")) && HEX.test(trimmed)) {
      return parseRadix(trimmed, 16);
    }
    if (JS.truthy(options.get("binary")) && BINARY.test(trimmed)) {
      return parseRadix(trimmed, 2);
    }
    if (JS.truthy(options.get("octal")) && OCTAL.test(trimmed)) {
      return parseRadix(trimmed, 8);
    }
    double parsed = JSNumber.parse(trimmed);
    if (Double.isNaN(parsed) || Double.isInfinite(parsed)) {
      return handleInfinity(text, parsed, options);
    }
    if (trimmed.indexOf('e') >= 0 || trimmed.indexOf('E') >= 0) {
      return resolveENotation(text, trimmed, options);
    }
    return resolveDecimal(text, trimmed, options);
  }

  private static Object resolveDecimal(String text, String trimmed, JSObject options) {
    MatchResult match = NUMBER.firstMatch(trimmed, 0);
    if (match == null) {
      return text;
    }
    String sign = match.group(1) == null || match.group(1).isEmpty() ? "" : match.group(1);
    String leadingZeros = match.group(2);
    String numTrimmedByZeros = trimZeros(match.group(3));
    boolean decimalAdjacentToLeadingZeros = sign.isEmpty()
        ? JSString.charIs(text, leadingZeros.length(), '.')
        : JSString.charIs(text, leadingZeros.length() + 1, '.');
    if (!JS.truthy(options.get("leadingZeros"))
        && (leadingZeros.length() > 1
            || (leadingZeros.length() == 1 && !decimalAdjacentToLeadingZeros))) {
      return text;
    }
    double number = JSNumber.parse(trimmed);
    String printed = JSNumber.toString(number);
    if (number == 0) {
      return number;
    }
    if (StringMatching.search(printed, E_CHARS) != -1) {
      return JS.truthy(options.get("eNotation")) ? (Object) number : text;
    }
    if (trimmed.indexOf('.') >= 0) {
      if (printed.equals("0")) {
        return number;
      }
      if (printed.equals(numTrimmedByZeros)) {
        return number;
      }
      if (printed.equals(sign + numTrimmedByZeros)) {
        return number;
      }
      return text;
    }
    String candidate = leadingZeros.isEmpty() ? trimmed : numTrimmedByZeros;
    if (!leadingZeros.isEmpty()) {
      return candidate.equals(printed) || (sign + candidate).equals(printed)
          ? (Object) number : text;
    }
    return candidate.equals(printed) || candidate.equals(sign + printed)
        ? (Object) number : text;
  }

  private static Object resolveENotation(String text, String trimmed, JSObject options) {
    if (!JS.truthy(options.get("eNotation"))) {
      return text;
    }
    MatchResult notation = E_NOTATION.firstMatch(trimmed, 0);
    if (notation == null) {
      return text;
    }
    String sign = notation.group(1) == null || notation.group(1).isEmpty() ? "" : notation.group(1);
    String third = notation.group(3);
    char eChar = third.indexOf('e') == -1 ? 'E' : 'e';
    String leadingZeros = notation.group(2);
    boolean eAdjacentToLeadingZeros = sign.isEmpty()
        ? JSString.charIs(text, leadingZeros.length(), eChar)
        : JSString.charIs(text, leadingZeros.length() + 1, eChar);
    if (leadingZeros.length() > 1 && eAdjacentToLeadingZeros) {
      return text;
    }
    if (leadingZeros.length() == 1
        && (third.startsWith("." + eChar) || (!third.isEmpty() && third.charAt(0) == eChar))) {
      return JSNumber.parse(trimmed);
    }
    if (leadingZeros.length() > 0) {
      if (JS.truthy(options.get("leadingZeros")) && !eAdjacentToLeadingZeros) {
        return JSNumber.parse(sign + third);
      }
      return text;
    }
    return JSNumber.parse(trimmed);
  }

  /**
   * Trims the trailing zeros of a floating point string.
   *
   * @param number the digits of the number without its leading zeros
   * @return the trimmed digits
   */
  private static String trimZeros(String number) {
    if (number == null || number.isEmpty() || number.indexOf('.') < 0) {
      return number;
    }
    int end = number.length();
    while (end > 0 && number.charAt(end - 1) == '0') {
      end--;
    }
    String trimmed = number.substring(0, end);
    if (trimmed.equals(".")) {
      return "0";
    }
    if (trimmed.startsWith(".")) {
      return "0" + trimmed;
    }
    if (trimmed.endsWith(".")) {
      return trimmed.substring(0, trimmed.length() - 1);
    }
    return trimmed;
  }

  private static double parseRadix(String number, int base) {
    String text = JSString.trim(number);
    String digits = base == 2 || base == 8 ? JSString.substring(text, 2) : number;
    return JSNumber.parseInt(digits, base);
  }

  /**
   * Resolves a value that is not finite, which includes every string that is not numeric.
   *
   * @param text the original string
   * @param number the number the string converts to
   * @param options the options
   * @return the string, the number, a string literal or null, as the {@code infinity} option asks
   */
  private static Object handleInfinity(String text, double number, JSObject options) {
    boolean positive = number == Double.POSITIVE_INFINITY;
    Object infinity = options.get("infinity");
    if (!(infinity instanceof String setting)) {
      throw JSError.typeError("options.infinity.toLowerCase is not a function");
    }
    switch (JSString.toLowerCase(setting)) {
      case "null":
        return JSNull.NULL;
      case "infinity":
        return number;
      case "string":
        return positive ? "Infinity" : "-Infinity";
      default:
        return text;
    }
  }

  /**
   * Calls the {@code test} method of the {@code skipLike} option.
   *
   * @param value the option value
   * @param text the string to test
   * @return what {@code test} returned
   */
  private static Object test(Object value, String text) {
    if (value instanceof JSRegExp regexp) {
      return regexp.test(text);
    }
    if (value instanceof JSObject object && object.get("test") instanceof JSFunction call) {
      return call.call(text);
    }
    throw JS.notAFunction("options.skipLike.test");
  }
}
