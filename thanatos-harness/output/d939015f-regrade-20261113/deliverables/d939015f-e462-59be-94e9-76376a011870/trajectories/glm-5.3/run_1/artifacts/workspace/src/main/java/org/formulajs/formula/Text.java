/*
  The text functions of text.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.Currency;
import java.util.List;
import java.util.Locale;
import java.text.NumberFormat;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsError;
import org.formulajs.js.JsException;
import org.formulajs.js.Num;
import org.formulajs.js.Str;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/** The text functions of text.js. */
public final class Text {
  private Text() {}

  /** CHAR. */
  public static Object CHAR(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (Js.strictEquals(number, 0.0)) {
      return Errors.VALUE;
    }
    if (number instanceof JsError) {
      return number;
    }
    // String.fromCharCode(number): ToUint16 of the number
    return Str.fromCharCode(Js.toUint16(asDouble(number)));
  }

  /** CLEAN. */
  public static Object CLEAN(Object[] args) {
    Object textValue = arg(args, 0);
    if (Common.anyIsError(textValue)) {
      return textValue;
    }
    // text = text || ''
    Object text = Js.toBoolean(textValue) ? textValue : "";
    String value = Js.requireString(text, "text", "replace");
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < value.length(); i++) {
      char c = value.charAt(i);
      if (c > 0x1F) {
        out.append(c);
      }
    }
    return out.toString();
  }

  /** CODE. */
  public static Object CODE(Object[] args) {
    Object textValue = arg(args, 0);
    if (Common.anyIsError(textValue)) {
      return textValue;
    }
    // text = text || ''
    Object text = Js.toBoolean(textValue) ? textValue : "";
    String value = Js.requireString(text, "text", "charCodeAt");
    double result = value.isEmpty() ? Js.NONE : value.charAt(0);
    if (Double.isNaN(result)) {
      return Errors.VALUE;
    }
    return result;
  }

  /** CONCATENATE, which CONCAT is. */
  public static Object CONCATENATE(Object[] args) {
    List<Object> list = Common.flatten(args);
    Object someError = Common.anyError(list.toArray());
    if (someError != null) {
      return someError;
    }
    JsArray copy = new JsArray(list.size());
    for (Object value : list) {
      Object element = value;
      if (Boolean.TRUE.equals(element)) {
        element = "TRUE";
      }
      if (Boolean.FALSE.equals(element)) {
        element = "FALSE";
      }
      copy.add(element);
    }
    return copy.join("");
  }

  /** DOLLAR. */
  public static Object DOLLAR(Object[] args) {
    Object numberValue = Common.parseNumber(arg(args, 0));
    // isNaN(number): an error value read as text is not a number
    if (Double.isNaN(Js.toNumber(numberValue))) {
      return Errors.VALUE;
    }
    double number = asDouble(numberValue);
    Object decimals = args.length > 1 && !(args[1] instanceof Undefined) ? args[1] : 2.0;
    Object rounded = MathTrig.ROUND(new Object[] {number, decimals});
    // number.toLocaleString('en-US', options): an error value has Object's, which is its toString
    String formatted = rounded instanceof JsError
        ? ((JsError) rounded).toStringValue()
        : currency(Js.toNumber(rounded),
            (int) (Js.greaterThanOrEqual(decimals, 0) ? Js.toNumber(decimals) : 0));
    if (Js.lessThan(Js.toNumber(rounded), 0)) {
      return "$(" + formatted.substring(2) + ")";
    }
    return formatted;
  }

  /** Number.prototype.toLocaleString with the en-US currency options DOLLAR uses. */
  private static String currency(double number, int digits) {
    if (Double.isNaN(number)) {
      return "$NaN";
    }
    NumberFormat format = NumberFormat.getCurrencyInstance(Locale.US);
    format.setCurrency(Currency.getInstance("USD"));
    format.setMinimumFractionDigits(digits);
    format.setMaximumFractionDigits(digits);
    return format.format(number);
  }

  /** EXACT. */
  public static Object EXACT(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object text1Value = arg(args, 0);
    Object text2Value = arg(args, 1);
    Object someError = Common.anyError(text1Value, text2Value);
    if (someError != null) {
      return someError;
    }
    Object text1 = Common.parseString(text1Value);
    Object text2 = Common.parseString(text2Value);
    return Js.strictEquals(text1, text2);
  }

  /** FIND. */
  public static Object FIND(Object[] args) {
    if (args.length < 2) {
      return Errors.NA;
    }
    Object findText = Common.parseString(arg(args, 0));
    Object withinText = Common.parseString(arg(args, 1));
    Object startNum = args.length > 2 ? args[2] : Undefined.VALUE;
    double start =
        startNum instanceof Undefined ? 0 : Js.toNumber(startNum);
    if (!(withinText instanceof String)) {
      // within_text.indexOf is not a function
      throw JsException.type("within_text.indexOf is not a function");
    }
    int foundIndex =
        Str.indexOf((String) withinText, Js.toStringValue(findText), Js.minus(start, 1));
    if (foundIndex == -1) {
      return Errors.VALUE;
    }
    return (double) (foundIndex + 1);
  }

  /** FIXED. */
  public static Object FIXED(Object[] args) {
    Object numberValue = Common.parseNumber(arg(args, 0));
    // isNaN(number): an error value or a date read as text is not a number
    if (Double.isNaN(Js.toNumber(numberValue))) {
      return Errors.VALUE;
    }
    double number = asDouble(numberValue);
    // decimals = 2, no_commas = false: the default parameters of an undefined argument
    Object decimalsValue = args.length > 1 && !(args[1] instanceof Undefined)
        ? args[1]
        : (Object) 2.0;
    Object decimalsParsed = Common.parseNumber(decimalsValue);
    if (Double.isNaN(Js.toNumber(decimalsParsed))) {
      return Errors.VALUE;
    }
    double decimals = asDouble(decimalsParsed);
    String numberString;
    if (Js.lessThan(decimals, 0)) {
      double factor = V8Math.pow(10, -decimals);
      numberString = Num.toJsString(Js.times(Js.round(Js.divide(number, factor)), factor));
    } else {
      numberString = Num.toFixed(number, (int) decimals);
    }
    Object noCommasValue = args.length > 2 && !(args[2] instanceof Undefined)
        ? args[2]
        : (Object) Boolean.FALSE;
    boolean noCommas = Js.toBoolean(noCommasValue);
    if (noCommas) {
      return Str.replaceAll(numberString, ",", "");
    }
    int dot = numberString.indexOf('.');
    String integerPart = dot == -1 ? numberString : numberString.substring(0, dot);
    String fractionPart = dot == -1 ? "" : numberString.substring(dot);
    return groupThousands(integerPart) + fractionPart;
  }

  /** The \B(?=(\d{3})+$) comma grouping FIXED adds to the integer part. */
  private static String groupThousands(String value) {
    StringBuilder out = new StringBuilder();
    int length = value.length();
    for (int i = 0; i <= length; i++) {
      if (i > 0 && isNotWordBoundary(value, i) && restIsDigitGroups(value, i)) {
        out.append(',');
      }
      if (i < length) {
        out.append(value.charAt(i));
      }
    }
    return out.toString();
  }

  /** \B: neither side of the position starts or ends a run of word characters. */
  private static boolean isNotWordBoundary(String value, int index) {
    boolean before = index > 0 && isWordChar(value.charAt(index - 1));
    boolean after = index < value.length() && isWordChar(value.charAt(index));
    return before == after;
  }

  /** (?=(\d{3})+$): the rest of the value is groups of three digits. */
  private static boolean restIsDigitGroups(String value, int index) {
    int rest = value.length() - index;
    if (rest <= 0 || rest % 3 != 0) {
      return false;
    }
    for (int i = index; i < value.length(); i++) {
      if (value.charAt(i) < '0' || value.charAt(i) > '9') {
        return false;
      }
    }
    return true;
  }

  /** LEFT. */
  public static Object LEFT(Object[] args) {
    Object textValue = arg(args, 0);
    Object numCharsValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object someError = Common.anyError(textValue, numCharsValue);
    if (someError != null) {
      return someError;
    }
    Object text = Common.parseString(textValue);
    Object numChars =
        numCharsValue instanceof Undefined ? 1.0 : Common.parseNumber(numCharsValue);
    if (numChars instanceof JsError || !(text instanceof String)) {
      return Errors.VALUE;
    }
    return Str.substring((String) text, 0, asDouble(numChars));
  }

  /** LEN. */
  public static Object LEN(Object[] args) {
    if (args.length == 0) {
      return Errors.ERROR;
    }
    Object text = arg(args, 0);
    if (text instanceof JsError) {
      return text;
    }
    if (text instanceof List) {
      return Errors.VALUE;
    }
    String textAsString = (String) Common.parseString(text);
    return (double) textAsString.length();
  }

  /** LOWER. */
  public static Object LOWER(Object[] args) {
    if (args.length != 1) {
      return Errors.VALUE;
    }
    Object text = Common.parseString(arg(args, 0));
    if (Common.anyIsError(text)) {
      return text;
    }
    return Str.toLowerCase((String) text);
  }

  /** MID. */
  public static Object MID(Object[] args) {
    Object text = arg(args, 0);
    Object startNumValue = arg(args, 1);
    Object numCharsValue = arg(args, 2);
    if (Common.anyIsError(text, startNumValue, numCharsValue)) {
      return Common.anyError(text, startNumValue, numCharsValue);
    }
    Object startNum = Common.parseNumber(startNumValue);
    Object numChars = Common.parseNumber(numCharsValue);
    boolean valid =
        !(startNum instanceof JsError) && !(numChars instanceof JsError)
            && Js.greaterThan(startNum, 0) && Js.greaterThan(numChars, 0);
    if (!valid) {
      return Errors.VALUE;
    }
    String value;
    if (!Common.isDefined(text)) {
      value = "";
    } else if (text instanceof String) {
      value = (String) text;
    } else {
      value = Js.toString(text);
    }
    double begin = Js.minus(asDouble(startNum), 1);
    double end = Js.plus(begin, asDouble(numChars));
    return Str.substring(value, begin, end);
  }

  /** NUMBERVALUE. */
  public static Object NUMBERVALUE(Object[] args) {
    Object textValue = arg(args, 0);
    Object text = Common.isDefined(textValue) ? textValue : "";
    if (Js.isNumber(text)) {
      return text;
    }
    if (!(text instanceof String)) {
      return Errors.NA;
    }
    Object decimalSeparatorValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object groupSeparatorValue = args.length > 2 ? args[2] : Undefined.VALUE;
    // A separator that is not undefined becomes the string JavaScript makes of it, even null.
    String decimalSeparator =
        decimalSeparatorValue instanceof Undefined ? "." : Js.toStringValue(decimalSeparatorValue);
    String groupSeparator =
        groupSeparatorValue instanceof Undefined ? "," : Js.toStringValue(groupSeparatorValue);
    String value = Str.replaceFirst((String) text, decimalSeparator, ".");
    value = Str.replaceFirst(value, groupSeparator, "");
    return Js.toNumber(value);
  }

  /** PROPER. */
  public static Object PROPER(Object[] args) {
    Object textValue = arg(args, 0);
    if (Common.anyIsError(textValue)) {
      return textValue;
    }
    if (Double.isNaN(asDouble(textValue)) && Js.isNumber(textValue)) {
      return Errors.VALUE;
    }
    String text = (String) Common.parseString(textValue);
    // text.replace(/\w\S*/g, txt => txt.charAt(0).toUpperCase() + txt.substr(1).toLowerCase())
    StringBuilder out = new StringBuilder();
    int i = 0;
    while (i < text.length()) {
      if (isWordChar(text.charAt(i))) {
        int start = i;
        i++;
        // \S* : everything that is not whitespace, greedily
        while (i < text.length() && !isJsWhitespace(text.charAt(i))) {
          i++;
        }
        out.append(properWord(text.substring(start, i)));
      } else {
        out.append(text.charAt(i));
        i++;
      }
    }
    return out.toString();
  }

  /** The \s of JavaScript: the whitespace characters a regular expression matches. */
  private static boolean isJsWhitespace(char c) {
    return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\u000b'
        || c == '\u00a0' || c == '\u1680' || c == '\u2000' || c == '\u2001' || c == '\u2002'
        || c == '\u2003' || c == '\u2004' || c == '\u2005' || c == '\u2006' || c == '\u2007'
        || c == '\u2008' || c == '\u2009' || c == '\u200a' || c == '\u2028' || c == '\u2029'
        || c == '\u202f' || c == '\u205f' || c == '\u3000' || c == '\ufeff';
  }

  /** A word of PROPER, with its first character upper case. */
  private static String properWord(String word) {
    if (word.isEmpty()) {
      return word;
    }
    return Str.toUpperCase(word.substring(0, 1)) + Str.toLowerCase(word.substring(1));
  }

  /** The \w of PROPER's regular expression. */
  private static boolean isWordChar(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_';
  }

  /** REPLACE. */
  public static Object REPLACE(Object[] args) {
    Object oldText = arg(args, 0);
    Object numChars = Common.parseNumber(arg(args, 1));
    Object length = Common.parseNumber(arg(args, 2));
    Object newText = arg(args, 3);
    if (Common.anyIsError(numChars, length) || !(oldText instanceof String)
        || !(newText instanceof String)) {
      return Errors.VALUE;
    }
    String value = (String) oldText;
    String prefix = Str.substr(value, 0, Js.minus(asDouble(numChars), 1));
    String suffix = Str.substr(value,
        Js.plus(Js.minus(asDouble(numChars), 1), asDouble(length)), Js.NONE);
    return prefix + newText + suffix;
  }

  /** REPT. */
  public static Object REPT(Object[] args) {
    Object textValue = arg(args, 0);
    Object numberTimesValue = arg(args, 1);
    Object someError = Common.anyError(textValue, numberTimesValue);
    if (someError != null) {
      return someError;
    }
    Object text = Common.parseString(textValue);
    Object numberTimes = Common.parseNumber(numberTimesValue);
    if (numberTimes instanceof JsError) {
      return numberTimes;
    }
    double count = Js.plus(asDouble(numberTimes), 1);
    // new Array(number_times + 1).join(text)
    if (Double.isNaN(count) || count < 0 || count != Math.floor(count) || count > 4294967295.0) {
      throw org.formulajs.js.JsException.range("Invalid array length");
    }
    StringBuilder out = new StringBuilder();
    for (int i = 1; i < (int) count; i++) {
      out.append(text);
    }
    return out.toString();
  }

  /** RIGHT. */
  public static Object RIGHT(Object[] args) {
    Object textValue = arg(args, 0);
    Object numCharsValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object someError = Common.anyError(textValue, numCharsValue);
    if (someError != null) {
      return someError;
    }
    Object text = Common.parseString(textValue);
    Object numChars =
        numCharsValue instanceof Undefined ? 1.0 : Common.parseNumber(numCharsValue);
    if (numChars instanceof JsError) {
      return numChars;
    }
    String value = (String) text;
    return Str.substring(value, Js.minus(value.length(), asDouble(numChars)), Js.NONE);
  }

  /** SEARCH. */
  public static Object SEARCH(Object[] args) {
    Object findText = arg(args, 0);
    Object withinText = arg(args, 1);
    Object startNum = args.length > 2 ? args[2] : Undefined.VALUE;
    if (!(findText instanceof String) || !(withinText instanceof String)) {
      return Errors.VALUE;
    }
    double start = startNum instanceof Undefined ? 0 : Js.toNumber(startNum);
    double foundAt = Str.indexOf(Str.toLowerCase((String) withinText),
        Str.toLowerCase((String) findText), Js.minus(start, 1)) + 1;
    return foundAt == 0 ? Errors.VALUE : foundAt;
  }

  /** SUBSTITUTE. */
  public static Object SUBSTITUTE(Object[] args) {
    Object textValue = arg(args, 0);
    Object oldTextValue = arg(args, 1);
    Object newTextValue = arg(args, 2);
    Object instanceNumValue = args.length > 3 ? args[3] : Undefined.VALUE;
    if (args.length < 3) {
      return Errors.NA;
    }
    if (!Js.toBoolean(textValue) || !Js.toBoolean(oldTextValue)) {
      return textValue;
    }
    String newText = Js.toString(newTextValue);
    if (instanceNumValue instanceof Undefined) {
      // text.split(old_text).join(new_text)
      String text = Js.requireString(textValue, "text", "split");
      List<String> parts = Str.split(text, Js.toString(oldTextValue));
      return String.join(newText, parts);
    }
    double instanceNum = Math.floor(Js.toNumber(instanceNumValue));
    if (Double.isNaN(instanceNum) || Js.lessThanOrEqual(instanceNum, 0)) {
      return Errors.VALUE;
    }
    // while (index > -1 && text.indexOf(old_text, index) > -1)
    String text = Js.requireString(textValue, "text", "indexOf");
    String oldText = Js.toString(oldTextValue);
    double oldTextLength = Js.toNumber(Js.readMember(oldTextValue, "length"));
    double index = 0;
    double i = 0;
    while (index > -1 && Str.indexOf(text, oldText, index) > -1) {
      index = Str.indexOf(text, oldText, Js.plus(index, 1));
      i = Js.plus(i, 1);
      if (index > -1 && i == instanceNum) {
        return Str.substring(text, 0, index) + newText
            + Str.substring(text, Js.plus(index, oldTextLength), Js.NONE);
      }
    }
    return text;
  }

  /** T. */
  public static Object T(Object[] args) {
    Object value = arg(args, 0);
    if (value instanceof JsError) {
      return value;
    }
    return value instanceof String ? value : "";
  }

  /** TEXT. */
  public static Object TEXT(Object[] args) {
    Object value = arg(args, 0);
    Object formatText = arg(args, 1);
    if (value instanceof Undefined || value instanceof JsError
        || formatText instanceof JsError) {
      return Errors.NA;
    }
    if (value instanceof org.formulajs.js.JsDate) {
      String iso = ((org.formulajs.js.JsDate) value).toJson();
      return iso == null ? null : Str.slice(iso, 0, 10);
    }
    if (formatText instanceof Undefined || formatText == null) {
      return "";
    }
    if (Js.isNumber(formatText)) {
      return Js.toJsString(asDouble(formatText));
    }
    if (!(formatText instanceof String)) {
      return Errors.VALUE;
    }
    String format = (String) formatText;
    String currencySymbol = format.startsWith("$") ? "$" : "";
    boolean isPercent = format.endsWith("%");
    format = Str.replaceAll(format, "%", "");
    format = Str.replaceAll(format, "$", "");
    int dot = format.indexOf('.');
    int decimalPlaces = 0;
    if (dot != -1) {
      String fraction = format.substring(dot + 1);
      for (int i = 0; i < fraction.length(); i++) {
        if (fraction.charAt(i) == '0') {
          decimalPlaces++;
        }
      }
      if (decimalPlaces == 0) {
        // format_text.split('.')[1].match(/0/g) is null
        throw org.formulajs.js.JsException.type(
            "Cannot read properties of null (reading 'length')");
      }
    }
    boolean noCommas = format.indexOf(',') == -1;
    Object numberValue = value;
    if (isPercent) {
      numberValue = Js.times(Js.toNumber(value), 100);
    }
    Object fixed = FIXED(new Object[] {numberValue, (double) decimalPlaces, noCommas});
    // value = FIXED(...); value.startsWith('-')
    if (!(fixed instanceof String)) {
      throw org.formulajs.js.JsException.type("value.startsWith is not a function");
    }
    String result = (String) fixed;
    if (result.startsWith("-")) {
      result = Str.replaceFirst(result, "-", "");
      result = "-" + currencySymbol + result;
    } else {
      result = currencySymbol + result;
    }
    if (isPercent) {
      result = result + "%";
    }
    return result;
  }

  /** TEXTJOIN. */
  public static Object TEXTJOIN(Object[] args) {
    Object delimiterValue = arg(args, 0);
    Object ignoreEmptyValue = arg(args, 1);
    Object ignoreEmpty = ignoreEmptyValue;
    if (!(ignoreEmpty instanceof Boolean)) {
      ignoreEmpty = Common.parseBool(ignoreEmptyValue);
    }
    if (args.length < 3) {
      return Errors.NA;
    }
    Object delimiter =
        delimiterValue != null && !(delimiterValue instanceof Undefined)
            ? delimiterValue
            : "";
    List<Object> joinArgs = new ArrayList<>();
    for (int i = 2; i < args.length; i++) {
      joinArgs.add(args[i]);
    }
    List<Object> flatArgs = Common.flatten(joinArgs.toArray());
    boolean ignore = Js.toBoolean(ignoreEmpty);
    List<Object> textToJoin = new ArrayList<>();
    for (Object text : flatArgs) {
      if (!ignore || Js.toBoolean(text)) {
        textToJoin.add(text);
      }
    }
    if (delimiter instanceof List) {
      List<Object> flatDelimiter = Common.flatten(new Object[] {delimiter});
      List<List<Object>> chunks = new ArrayList<>();
      for (Object item : textToJoin) {
        List<Object> chunk = new ArrayList<>();
        chunk.add(item);
        chunks.add(chunk);
      }
      double index = 0;
      for (int i = 0; i < chunks.size() - 1; i++) {
        chunks.get(i).add(Js.element(flatDelimiter, (int) index));
        index = Js.plus(index, 1);
        if (index == flatDelimiter.size()) {
          index = 0;
        }
      }
      List<Object> all = new ArrayList<>();
      for (List<Object> chunk : chunks) {
        all.addAll(chunk);
      }
      return JsArray.of(all.toArray()).join("");
    }
    return JsArray.of(textToJoin.toArray()).join(Js.toString(delimiter));
  }

  /** TRIM. */
  public static Object TRIM(Object[] args) {
    Object text = Common.parseString(arg(args, 0));
    if (text instanceof JsError) {
      return text;
    }
    // text.replace(/\s+/g, ' ').trim()
    String value = (String) text;
    StringBuilder out = new StringBuilder();
    boolean previousWhitespace = false;
    for (int i = 0; i < value.length(); i++) {
      char c = value.charAt(i);
      if (Character.isWhitespace(c) || c == '\u000b' || c == '\u000c' || c == '\u00a0'
          || c == '\ufeff' || c == ' ' || c == '\t' || c == '\n' || c == '\r'
          || c == '\u1680' || c == '\u2028' || c == '\u2029' || c == '\u202f' || c == '\u205f'
          || c == '\u3000') {
        if (!previousWhitespace) {
          out.append(' ');
        }
        previousWhitespace = true;
      } else {
        out.append(c);
        previousWhitespace = false;
      }
    }
    return Str.trim(out.toString());
  }

  /** UNICHAR, which is CHAR. */
  public static Object UNICHAR(Object[] args) {
    return CHAR(args);
  }

  /** UNICODE, which is CODE. */
  public static Object UNICODE(Object[] args) {
    return CODE(args);
  }

  /** UPPER. */
  public static Object UPPER(Object[] args) {
    Object text = Common.parseString(arg(args, 0));
    if (text instanceof JsError) {
      return text;
    }
    return Str.toUpperCase((String) text);
  }

  /** VALUE. */
  public static Object VALUE(Object[] args) {
    Object text = arg(args, 0);
    Object anyError = Common.anyError(text);
    if (anyError != null) {
      return anyError;
    }
    if (Js.isNumber(text)) {
      return text;
    }
    if (!Common.isDefined(text)) {
      text = "";
    }
    if (!(text instanceof String)) {
      return Errors.VALUE;
    }
    String value = (String) text;
    boolean isPercent = value.endsWith("%") || value.startsWith("%");
    value = value.replaceFirst("^[^0-9-]{0,3}", "");
    value = value.replaceFirst("[^0-9]{0,3}$", "");
    value = Str.replaceAll(value, "[ ,]", "");
    if (value.isEmpty()) {
      return 0.0;
    }
    double output = Js.toNumber(value);
    if (Double.isNaN(output)) {
      return Errors.VALUE;
    }
    output = Js.toBoolean(output) ? output : 0;
    if (isPercent) {
      output = Js.times(output, 0.01);
    }
    return output;
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }

  private static double asDouble(Object value) {
    return Js.toNumber(value);
  }
}
