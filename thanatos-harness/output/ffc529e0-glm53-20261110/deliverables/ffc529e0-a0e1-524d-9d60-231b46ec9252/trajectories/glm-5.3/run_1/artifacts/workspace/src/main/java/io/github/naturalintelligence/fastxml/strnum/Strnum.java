// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from strnum (github.com/NaturalIntelligence/strnum), MIT licensed.

package io.github.naturalintelligence.fastxml.strnum;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsNumbers;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;

/**
 * Converts a string to a number the way the strnum library does: with the options the
 * library considers, including hexadecimal, binary and octal prefixes, leading zeros,
 * e notation, infinities and a regular expression that leaves matching strings alone.
 */
public final class Strnum {

  /** The options the library considers, with their defaults. */
  public static final class Consider {
    /** Whether hexadecimal strings are parsed as numbers. */
    public boolean hex = true;
    /** Whether binary strings are parsed as numbers. */
    public boolean binary = false;
    /** Whether octal strings are parsed as numbers. */
    public boolean octal = false;
    /** Whether leading zeros are accepted. */
    public boolean leadingZeros = true;
    /** Whether e notation is accepted. */
    public boolean eNotation = true;
    /** How an infinity is handled: original, null, infinity or string. */
    public JsValue infinity = JsValue.of("original");
    /** Whether Unicode digits are normalized before parsing. */
    public boolean unicode = false;
    /** The value whose test method leaves matching strings alone. */
    public JsValue skipLike = JsValue.UNDEFINED;

    Consider() {
    }
  }

  private static final JsRegExp HEX_REGEX = JsRegExp.create("^[-+]?0x[a-fA-F0-9]+$", "");
  private static final JsRegExp BIN_REGEX = JsRegExp.create("^0b[01]+$", "");
  private static final JsRegExp OCT_REGEX = JsRegExp.create("^0o[0-7]+$", "");

  private Strnum() {
  }

  /** Reads the options the library considers from the given object. */
  public static Consider consider(JsObject options) {
    Consider consider = new Consider();
    if (options == null) {
      return consider;
    }
    consider.hex = option(options, "hex", consider.hex);
    consider.binary = option(options, "binary", consider.binary);
    consider.octal = option(options, "octal", consider.octal);
    consider.leadingZeros = option(options, "leadingZeros", consider.leadingZeros);
    consider.eNotation = option(options, "eNotation", consider.eNotation);
    consider.unicode = option(options, "unicode", consider.unicode);
    if (options.containsKey("infinity")) {
      consider.infinity = options.value("infinity");
    }
    if (options.containsKey("skipLike")) {
      consider.skipLike = options.value("skipLike");
    }
    return consider;
  }

  /** Returns the option's truthiness, or the default when the option is absent. */
  private static boolean option(JsObject options, String name, boolean fallback) {
    if (!options.containsKey(name)) {
      return fallback;
    }
    return options.value(name).truthy();
  }

  /** Returns the value the library's toNumber(str, options) returns. */
  public static JsValue toNumber(JsValue value, Consider options) {
    if (!value.isString()) {
      return value;
    }
    String str = value.asString();
    if (str.isEmpty()) {
      return value;
    }
    String trimmedStr = JsStrings.trim(str);
    if (trimmedStr.isEmpty()) {
      return value;
    }
    if (!options.skipLike.isUndefined() && test(options.skipLike, trimmedStr)) {
      return value;
    }
    if ("0".equals(trimmedStr)) {
      return JsValue.of(0);
    }
    if (options.unicode) {
      trimmedStr = AnyNum.normalize(trimmedStr);
      if ("0".equals(trimmedStr)) {
        return JsValue.of(0);
      }
    }
    if (options.hex && HEX_REGEX.test(trimmedStr)) {
      return JsValue.of(JsNumbers.parseInteger(trimmedStr, 16));
    }
    if (options.binary && BIN_REGEX.test(trimmedStr)) {
      return JsValue.of(JsNumbers.parseInteger(trimmedStr.substring(2), 2));
    }
    if (options.octal && OCT_REGEX.test(trimmedStr)) {
      return JsValue.of(JsNumbers.parseInteger(trimmedStr.substring(2), 8));
    }
    double number = JsNumbers.stringToNumber(trimmedStr);
    if (!Double.isFinite(number)) {
      return handleInfinity(value, number, options);
    }
    if (trimmedStr.indexOf('e') >= 0 || trimmedStr.indexOf('E') >= 0) {
      return resolveEnotation(value, str, trimmedStr, options);
    }
    return resolveDecimal(value, str, trimmedStr, options);
  }

  /** Resolves a decimal string to a number, honouring the leadingZeros option. */
  private static JsValue resolveDecimal(JsValue original, String str, String trimmedStr,
      Consider options) {
    String[] match = matchNumber(trimmedStr);
    if (match == null) {
      return original;
    }
    String sign = match[0] == null ? "" : match[0];
    String leadingZeros = match[1];
    String numTrimmedByZeros = trimZeros(match[2]);
    boolean decimalAdjacentToLeadingZeros = sign.length() > 0
        ? unitAt(str, leadingZeros.length() + 1) == '.'
        : unitAt(str, leadingZeros.length()) == '.';
    if (!options.leadingZeros
        && (leadingZeros.length() > 1
            || (leadingZeros.length() == 1 && !decimalAdjacentToLeadingZeros))) {
      return original;
    }
    double num = JsNumbers.stringToNumber(trimmedStr);
    String parsedStr = JsNumbers.numberToString(num);
    if (num == 0) {
      return JsValue.of(num);
    }
    if (parsedStr.indexOf('e') >= 0 || parsedStr.indexOf('E') >= 0) {
      return options.eNotation ? JsValue.of(num) : original;
    }
    if (trimmedStr.indexOf('.') >= 0) {
      if ("0".equals(parsedStr) || parsedStr.equals(numTrimmedByZeros)
          || parsedStr.equals(sign + numTrimmedByZeros)) {
        return JsValue.of(num);
      }
      return original;
    }
    String n = leadingZeros.length() > 0 ? numTrimmedByZeros : trimmedStr;
    if (leadingZeros.length() > 0) {
      return (n.equals(parsedStr) || (sign + n).equals(parsedStr)) ? JsValue.of(num) : original;
    }
    return (n.equals(parsedStr) || n.equals(sign + parsedStr)) ? JsValue.of(num) : original;
  }

  /**
   * Matches the library's decimal pattern, returning the sign, the leading zeros and the
   * remaining digits, or null when the pattern does not match.
   */
  private static String[] matchNumber(String text) {
    int index = 0;
    String sign = null;
    if (index < text.length() && (text.charAt(index) == '-' || text.charAt(index) == '+')) {
      sign = String.valueOf(text.charAt(index));
      index++;
    }
    int zerosStart = index;
    while (index < text.length() && text.charAt(index) == '0') {
      index++;
    }
    String leadingZeros = text.substring(zerosStart, index);
    int digitsStart = index;
    while (index < text.length() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
      index++;
    }
    if (index < text.length() && text.charAt(index) == '.') {
      index++;
      while (index < text.length() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
        index++;
      }
    }
    if (index != text.length()) {
      return null;
    }
    return new String[] {sign, leadingZeros, text.substring(digitsStart)};
  }

  /** Resolves an e notation string to a number, honouring the eNotation option. */
  private static JsValue resolveEnotation(JsValue original, String str, String trimmedStr,
      Consider options) {
    if (!options.eNotation) {
      return original;
    }
    String[] notation = matchEnotation(trimmedStr);
    if (notation == null) {
      return original;
    }
    String sign = notation[0] == null ? "" : notation[0];
    String leadingZeros = notation[1];
    String rest = notation[2];
    char eChar = rest.indexOf('e') == -1 ? 'E' : 'e';
    boolean eAdjacentToLeadingZeros = sign.length() > 0
        ? unitAt(str, leadingZeros.length() + 1) == eChar
        : unitAt(str, leadingZeros.length()) == eChar;
    if (leadingZeros.length() > 1 && eAdjacentToLeadingZeros) {
      return original;
    }
    if (leadingZeros.length() == 1
        && (rest.startsWith("." + eChar) || (rest.length() > 0 && rest.charAt(0) == eChar))) {
      return JsValue.of(JsNumbers.stringToNumber(trimmedStr));
    }
    if (leadingZeros.length() > 0) {
      if (options.leadingZeros && !eAdjacentToLeadingZeros) {
        return JsValue.of(JsNumbers.stringToNumber(sign + rest));
      }
      return original;
    }
    return JsValue.of(JsNumbers.stringToNumber(trimmedStr));
  }

  /**
   * Matches the library's e notation pattern, returning the sign, the leading zeros and
   * the remaining digits with the exponent, or null when the pattern does not match.
   */
  private static String[] matchEnotation(String text) {
    int index = 0;
    String sign = null;
    if (index < text.length() && (text.charAt(index) == '-' || text.charAt(index) == '+')) {
      sign = String.valueOf(text.charAt(index));
      index++;
    }
    int zerosStart = index;
    while (index < text.length() && text.charAt(index) == '0') {
      index++;
    }
    String leadingZeros = text.substring(zerosStart, index);
    int restStart = index;
    while (index < text.length() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
      index++;
    }
    if (index < text.length() && text.charAt(index) == '.') {
      index++;
      while (index < text.length() && text.charAt(index) >= '0'
          && text.charAt(index) <= '9') {
        index++;
      }
    }
    if (index >= text.length()
        || (text.charAt(index) != 'e' && text.charAt(index) != 'E')) {
      return null;
    }
    index++;
    if (index < text.length() && (text.charAt(index) == '-' || text.charAt(index) == '+')) {
      index++;
    }
    int exponentStart = index;
    while (index < text.length() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
      index++;
    }
    if (index == exponentStart || index != text.length()) {
      return null;
    }
    return new String[] {sign, leadingZeros, text.substring(restStart)};
  }

  /** Returns the code unit of the text at the position, or -1 when it is out of range. */
  private static int unitAt(String text, int position) {
    return position >= 0 && position < text.length() ? text.charAt(position) : -1;
  }

  /** Trims the trailing zeros of a floating point number. */
  private static String trimZeros(String numStr) {
    if (numStr == null || numStr.indexOf('.') == -1) {
      return numStr;
    }
    int end = numStr.length();
    while (end > 0 && numStr.charAt(end - 1) == '0') {
      end--;
    }
    numStr = numStr.substring(0, end);
    if (".".equals(numStr)) {
      return "0";
    }
    if (!numStr.isEmpty() && numStr.charAt(0) == '.') {
      return "0" + numStr;
    }
    if (numStr.length() > 0 && numStr.charAt(numStr.length() - 1) == '.') {
      return numStr.substring(0, numStr.length() - 1);
    }
    return numStr;
  }

  /** Handles an infinity according to the infinity option. */
  private static JsValue handleInfinity(JsValue original, double number, Consider options) {
    if (options.infinity.isUndefined() || options.infinity.isNull()) {
      throw JsError.cannotRead(options.infinity, "toLowerCase");
    }
    if (!options.infinity.isString()) {
      throw JsError.typeError("options.infinity.toLowerCase is not a function");
    }
    boolean isPositive = number == Double.POSITIVE_INFINITY;
    switch (JsStrings.toLowerCase(options.infinity.asString())) {
      case "null":
        return JsValue.NULL;
      case "infinity":
        return JsValue.of(number);
      case "string":
        return JsValue.of(isPositive ? "Infinity" : "-Infinity");
      case "original":
      default:
        return original;
    }
  }

  /**
   * Calls the value's test method as the runtime calls it, throwing the error it reports
   * when the value carries no such method.
   */
  private static boolean test(JsValue skipLike, String trimmedStr) {
    if (skipLike.isRegExp()) {
      return ((JsRegExp) skipLike).test(trimmedStr);
    }
    if (skipLike.isFunction()) {
      return skipLike.asFunction().call(JsValue.of(trimmedStr)).truthy();
    }
    throw JsError.typeError("options.skipLike.test is not a function");
  }
}
