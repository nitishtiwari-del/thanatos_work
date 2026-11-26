// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.regex.Matcher;
import java.util.regex.Pattern;
import org.formulajs.js.CurrencyFormat;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSError;
import org.formulajs.js.JSException;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Undefined;

/** The text functions. */
public final class Text {
  /** The characters JavaScript regular expressions treat as white space. */
  private static final String JS_SPACE = " \\t\\n\\x0B\\f\\r\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029"
      + "\\u202f\\u205f\\u3000\\ufeff";
  private static final Pattern CONTROL = Pattern.compile("[\\x00-\\x1F]");
  private static final Pattern WORD = Pattern.compile("[a-zA-Z0-9_][^" + JS_SPACE + "]*");
  private static final Pattern SPACES = Pattern.compile("[" + JS_SPACE + "]+");
  private static final Pattern THOUSANDS = Pattern.compile("\\B(?=(\\d{3})+$)");
  private static final Pattern LEADING_NON_NUMBER = Pattern.compile("^[^0-9-]{0,3}");
  private static final Pattern TRAILING_NON_DIGITS = Pattern.compile("[^0-9]{0,3}$");
  private static final Pattern SPACE_OR_COMMA = Pattern.compile("[ ,]");

  private Text() {}

  public static Object CHAR(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.strictEquals(number, Double.valueOf(0))) {
      return Errors.VALUE;
    }
    if (JS.isError(number)) {
      return number;
    }
    return JS.fromCharCode(JS.d(number));
  }

  public static Object CLEAN(Object textArg) {
    if (Common.anyIsError(textArg)) {
      return textArg;
    }
    Object text = JS.truthy(textArg) ? textArg : "";
    String value = JS.stringReceiver(text, "text.replace", "replace");
    return CONTROL.matcher(value).replaceAll("");
  }

  public static Object CODE(Object textArg) {
    if (Common.anyIsError(textArg)) {
      return textArg;
    }
    Object text = JS.truthy(textArg) ? textArg : "";
    String value = JS.stringReceiver(text, "text.charCodeAt", "charCodeAt");
    double result = JS.charCodeAt(value, 0);
    if (Double.isNaN(result)) {
      return Errors.VALUE;
    }
    return Double.valueOf(result);
  }

  public static Object CONCATENATE(Object... arguments) {
    JSArray args = Common.flattenArgs(arguments);
    Object someError = Common.anyError(args.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    int trueFound;
    while ((trueFound = args.indexOf(Boolean.TRUE)) > -1) {
      args.set(trueFound, "TRUE");
    }
    int falseFound;
    while ((falseFound = args.indexOf(Boolean.FALSE)) > -1) {
      args.set(falseFound, "FALSE");
    }
    return args.join("");
  }

  public static Object DOLLAR(Object numberArg, Object decimalsArg) {
    Object decimals = JS.isUndefined(decimalsArg) ? Double.valueOf(2) : decimalsArg;
    Object number = Common.parseNumber(numberArg);
    if (JS.isNaNLoose(number)) {
      return Errors.VALUE;
    }
    number = MathTrig.ROUND(number, decimals);
    double digits = JS.ge(decimals, 0.0) ? JS.toNumber(decimals) : 0;
    if (number instanceof JSError error) {
      // Error objects answer Object.prototype.toLocaleString, which is their toString.
      return error.toString();
    }
    String formattedNumber = CurrencyFormat.dollars(JS.toNumber(number), digits, digits);
    if (JS.lt(number, 0.0)) {
      return "$(" + JS.slice(formattedNumber, 2) + ")";
    }
    return formattedNumber;
  }

  public static Object EXACT(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object someError = Common.anyError(arguments[0], arguments[1]);
    if (JS.truthy(someError)) {
      return someError;
    }
    Object text1 = Common.parseString(arguments[0]);
    Object text2 = Common.parseString(arguments[1]);
    return JS.strictEquals(text1, text2);
  }

  public static Object FIND(Object... arguments) {
    if (arguments.length < 2) {
      return Errors.NA;
    }
    Object findText = Common.parseString(arguments[0]);
    Object withinText = Common.parseString(arguments[1]);
    Object startNum = arguments.length > 2 ? arguments[2] : Undefined.VALUE;
    startNum = JS.isUndefined(startNum) ? Double.valueOf(0) : startNum;
    double from = JS.toNumber(startNum) - 1;
    String haystack = JS.stringReceiver(withinText, "within_text.indexOf", "indexOf");
    double foundIndex = JS.indexOf(haystack, JS.toStr(findText), from);
    if (foundIndex == -1) {
      return Errors.VALUE;
    }
    return Double.valueOf(foundIndex + 1);
  }

  public static Object FIXED(Object numberArg, Object decimalsArg, Object noCommasArg) {
    Object decimalsRaw = JS.isUndefined(decimalsArg) ? Double.valueOf(2) : decimalsArg;
    Object noCommas = JS.isUndefined(noCommasArg) ? Boolean.FALSE : noCommasArg;
    Object number = Common.parseNumber(numberArg);
    if (JS.isNaNLoose(number)) {
      return Errors.VALUE;
    }
    Object decimals = Common.parseNumber(decimalsRaw);
    if (JS.isNaNLoose(decimals)) {
      return Errors.VALUE;
    }
    Object value;
    if (JS.lt(decimals, 0.0)) {
      double factor = StrictMath.pow(10, -JS.d(decimals));
      value = Double.valueOf(JS.round(JS.d(number) / factor) * factor);
    } else {
      value = JSNumber.toFixed(JS.d(number), JS.d(decimals));
    }
    if (JS.truthy(noCommas)) {
      return JS.toStr(value).replace(",", "");
    }
    JSArray parts = JS.split(JS.toStr(value), ".");
    parts.set(0, THOUSANDS.matcher(JS.toStr(parts.get(0))).replaceAll(","));
    return parts.join(".");
  }

  public static Object LEFT(Object textArg, Object numCharsArg) {
    Object someError = Common.anyError(textArg, numCharsArg);
    if (JS.truthy(someError)) {
      return someError;
    }
    Object text = Common.parseString(textArg);
    Object numChars = JS.isUndefined(numCharsArg) ? Double.valueOf(1) : numCharsArg;
    numChars = Common.parseNumber(numChars);
    if (JS.isError(numChars) || !JS.isString(text)) {
      return Errors.VALUE;
    }
    return JS.substring((String) text, 0, JS.d(numChars));
  }

  public static Object LEN(Object... arguments) {
    if (arguments.length == 0) {
      return Errors.ERROR;
    }
    Object text = arguments[0];
    if (JS.isError(text)) {
      return text;
    }
    if (JS.isArray(text)) {
      return Errors.VALUE;
    }
    Object textAsString = Common.parseString(text);
    return JS.lengthOf(textAsString);
  }

  public static Object LOWER(Object... arguments) {
    if (arguments.length != 1) {
      return Errors.VALUE;
    }
    Object text = Common.parseString(arguments[0]);
    if (Common.anyIsError(text)) {
      return text;
    }
    return JS.toLowerCase(JS.toStr(text));
  }

  public static Object MID(Object textArg, Object startNumArg, Object numCharsArg) {
    if (Common.anyIsError(textArg, startNumArg, numCharsArg)) {
      return Common.anyError(textArg, startNumArg, numCharsArg);
    }
    Object startNum = Common.parseNumber(startNumArg);
    Object numChars = Common.parseNumber(numCharsArg);
    boolean validNumArgs = !JS.isError(startNum) && JS.gt(startNum, 0.0)
        && !JS.isError(numChars) && JS.gt(numChars, 0.0);
    if (!validNumArgs) {
      return Errors.VALUE;
    }
    String text;
    if (!Common.isDefined(textArg)) {
      text = "";
    } else if (!JS.isString(textArg)) {
      text = JS.toStr(textArg);
    } else {
      text = (String) textArg;
    }
    double begin = JS.d(startNum) - 1;
    double end = begin + JS.d(numChars);
    return JS.substring(text, begin, end);
  }

  public static Object NUMBERVALUE(Object textArg, Object decimalSeparatorArg, Object groupSeparatorArg) {
    Object text = Common.isDefined(textArg) ? textArg : "";
    if (JS.isNumber(text)) {
      return text;
    }
    if (!JS.isString(text)) {
      return Errors.NA;
    }
    Object decimalSeparator = JS.isUndefined(decimalSeparatorArg) ? "." : decimalSeparatorArg;
    Object groupSeparator = JS.isUndefined(groupSeparatorArg) ? "," : groupSeparatorArg;
    String replaced = JS.replaceFirst((String) text, JS.toStr(decimalSeparator), ".");
    replaced = JS.replaceFirst(replaced, JS.toStr(groupSeparator), "");
    return Double.valueOf(JS.toNumber(replaced));
  }

  public static Object PROPER(Object textArg) {
    if (Common.anyIsError(textArg)) {
      return textArg;
    }
    if (JS.isNaNLoose(textArg) && JS.isNumber(textArg)) {
      return Errors.VALUE;
    }
    Object text = Common.parseString(textArg);
    String value = JS.stringReceiver(text, "text.replace", "replace");
    Matcher matcher = WORD.matcher(value);
    StringBuilder out = new StringBuilder();
    int last = 0;
    while (matcher.find()) {
      out.append(value, last, matcher.start());
      String word = matcher.group();
      out.append(JS.toUpperCase(word.substring(0, 1))).append(JS.toLowerCase(word.substring(1)));
      last = matcher.end();
    }
    out.append(value, last, value.length());
    return out.toString();
  }

  public static Object REPLACE(Object oldText, Object numCharsArg, Object lengthArg, Object newText) {
    Object numChars = Common.parseNumber(numCharsArg);
    Object length = Common.parseNumber(lengthArg);
    if (Common.anyIsError(numChars, length) || !JS.isString(oldText) || !JS.isString(newText)) {
      return Errors.VALUE;
    }
    String text = (String) oldText;
    return JS.substr(text, 0, JS.d(numChars) - 1) + newText
        + JS.substr(text, JS.d(numChars) - 1 + JS.d(length));
  }

  public static Object REPT(Object textArg, Object numberTimesArg) {
    Object someError = Common.anyError(textArg, numberTimesArg);
    if (JS.truthy(someError)) {
      return someError;
    }
    Object text = Common.parseString(textArg);
    Object numberTimes = Common.parseNumber(numberTimesArg);
    if (JS.isError(numberTimes)) {
      return numberTimes;
    }
    return JS.joinNewArray(JS.d(numberTimes) + 1, JS.toStr(text));
  }

  public static Object RIGHT(Object textArg, Object numCharsArg) {
    Object someError = Common.anyError(textArg, numCharsArg);
    if (JS.truthy(someError)) {
      return someError;
    }
    Object text = Common.parseString(textArg);
    Object numChars = JS.isUndefined(numCharsArg) ? Double.valueOf(1) : numCharsArg;
    numChars = Common.parseNumber(numChars);
    if (JS.isError(numChars)) {
      return numChars;
    }
    String value = JS.toStr(text);
    return JS.substring(value, value.length() - JS.d(numChars));
  }

  public static Object SEARCH(Object findText, Object withinText, Object startNumArg) {
    if (!JS.isString(findText) || !JS.isString(withinText)) {
      return Errors.VALUE;
    }
    Object startNum = JS.isUndefined(startNumArg) ? Double.valueOf(0) : startNumArg;
    double foundAt = JS.indexOf(JS.toLowerCase((String) withinText), JS.toLowerCase((String) findText),
        JS.toNumber(startNum) - 1) + 1;
    return foundAt == 0 ? Errors.VALUE : (Object) Double.valueOf(foundAt);
  }

  public static Object SUBSTITUTE(Object... arguments) {
    if (arguments.length < 3) {
      return Errors.NA;
    }
    Object text = arguments[0];
    Object oldText = arguments[1];
    Object newText = arguments[2];
    Object instanceNum = arguments.length > 3 ? arguments[3] : Undefined.VALUE;
    if (!JS.truthy(text) || !JS.truthy(oldText)) {
      return text;
    }
    if (JS.isUndefined(instanceNum)) {
      String whole = JS.stringReceiver(text, "text.split", "split");
      String separator = JS.isUndefined(newText) ? "," : JS.toStr(newText);
      return JS.split(whole, JS.toStr(oldText)).join(separator);
    }
    double count = Math.floor(JS.toNumber(instanceNum));
    if (Double.isNaN(count) || count <= 0) {
      return Errors.VALUE;
    }
    String value = JS.stringReceiver(text, "text.indexOf", "indexOf");
    double index = 0;
    double i = 0;
    String old = JS.toStr(oldText);
    while (index > -1 && JS.indexOf(value, old, index) > -1) {
      index = JS.indexOf(value, old, index + 1);
      i++;
      if (index > -1 && i == count) {
        return JS.substring(value, 0, index) + JS.toStr(newText)
            + JS.substring(value, index + old.length());
      }
    }
    return value;
  }

  public static Object T(Object value) {
    if (JS.isError(value)) {
      return value;
    }
    return JS.isString(value) ? value : "";
  }

  public static Object TEXT(Object valueArg, Object formatTextArg) {
    Object value = valueArg;
    Object formatText = formatTextArg;
    if (JS.isUndefined(value) || JS.isError(value) || JS.isError(formatText)) {
      return Errors.NA;
    }
    if (value instanceof JSDate date) {
      return JS.slice(date.toISOString(), 0, 10);
    }
    if (JS.isNullish(formatText)) {
      return "";
    }
    if (JS.isNumber(formatText)) {
      return JSNumber.toStr(JS.d(formatText));
    }
    if (!JS.isString(formatText)) {
      return Errors.VALUE;
    }
    String format = (String) formatText;
    String currencySymbol = format.startsWith("$") ? "$" : "";
    boolean isPercent = format.endsWith("%");
    format = format.replace("%", "").replace("$", "");
    double decimalPlaces = 0;
    if (format.contains(".")) {
      String afterPoint = JS.toStr(JS.split(format, ".").get(1));
      int zeros = 0;
      for (int i = 0; i < afterPoint.length(); i++) {
        if (afterPoint.charAt(i) == '0') {
          zeros++;
        }
      }
      if (zeros == 0) {
        throw JSException.typeError("Cannot read properties of null (reading 'length')");
      }
      decimalPlaces = zeros;
    }
    boolean noCommas = !format.contains(",");
    if (isPercent) {
      value = Double.valueOf(JS.toNumber(value) * 100);
    }
    Object fixed = FIXED(value, Double.valueOf(decimalPlaces), noCommas);
    String result = JS.stringReceiver(fixed, "value.startsWith", "startsWith");
    if (result.startsWith("-")) {
      result = JS.replaceFirst(result, "-", "");
      result = "-" + currencySymbol + result;
    } else {
      result = currencySymbol + result;
    }
    if (isPercent) {
      result = result + "%";
    }
    return result;
  }

  public static Object TEXTJOIN(Object... arguments) {
    Object delimiter = arguments.length > 0 ? arguments[0] : Undefined.VALUE;
    Object ignoreEmpty = arguments.length > 1 ? arguments[1] : Undefined.VALUE;
    Object[] rest = new Object[Math.max(0, arguments.length - 2)];
    System.arraycopy(arguments, Math.min(2, arguments.length), rest, 0, rest.length);
    if (!JS.isBoolean(ignoreEmpty)) {
      ignoreEmpty = Common.parseBool(ignoreEmpty);
    }
    if (arguments.length < 3) {
      return Errors.NA;
    }
    delimiter = !JS.isNullish(delimiter) ? delimiter : "";
    JSArray flatArgs = Common.flatten(JSArray.of(rest));
    JSArray textToJoin = JS.truthy(ignoreEmpty) ? flatArgs.filter(JS::truthy) : flatArgs;
    if (JS.isArray(delimiter)) {
      JSArray delimiters = Common.flatten(delimiter);
      JSArray chunks = textToJoin.map(JSArray::of);
      int index = 0;
      for (int i = 0; i < chunks.length() - 1; i++) {
        ((JSArray) chunks.get(i)).push(delimiters.get(index));
        index++;
        if (index == delimiters.length()) {
          index = 0;
        }
      }
      return Common.flatten(chunks).join("");
    }
    return textToJoin.join(JS.toStr(delimiter));
  }

  public static Object TRIM(Object textArg) {
    Object text = Common.parseString(textArg);
    if (JS.isError(text)) {
      return text;
    }
    String value = JS.stringReceiver(text, "text.replace", "replace");
    return JS.trim(SPACES.matcher(value).replaceAll(" "));
  }

  public static Object UPPER(Object textArg) {
    Object text = Common.parseString(textArg);
    if (JS.isError(text)) {
      return text;
    }
    return JS.toUpperCase(JS.toStr(text));
  }

  public static Object VALUE(Object textArg) {
    Object anyError = Common.anyError(textArg);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    if (JS.isNumber(textArg)) {
      return textArg;
    }
    Object text = Common.isDefined(textArg) ? textArg : "";
    if (!JS.isString(text)) {
      return Errors.VALUE;
    }
    String value = (String) text;
    boolean isPercent = value.endsWith("%") || value.startsWith("%");
    value = LEADING_NON_NUMBER.matcher(value).replaceFirst("");
    value = TRAILING_NON_DIGITS.matcher(value).replaceFirst("");
    value = SPACE_OR_COMMA.matcher(value).replaceAll("");
    if (value.isEmpty()) {
      return Double.valueOf(0);
    }
    double output = JS.toNumber(value);
    if (Double.isNaN(output)) {
      return Errors.VALUE;
    }
    if (output == 0) {
      output = 0;
    }
    if (isPercent) {
      output = output * 0.01;
    }
    return Double.valueOf(output);
  }
}
