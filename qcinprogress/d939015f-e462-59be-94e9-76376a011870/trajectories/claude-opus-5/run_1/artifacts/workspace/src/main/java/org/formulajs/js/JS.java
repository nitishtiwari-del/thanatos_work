package org.formulajs.js;

import java.util.ArrayList;
import java.util.List;

/**
 * The JavaScript semantics the library relies on: types, coercions, operators and the methods it calls on values whose
 * type is only known at run time. Values are Java objects: {@code null} is JavaScript's null, {@link Undefined#VALUE}
 * its undefined, {@link Double} a number, {@link String} a string, {@link Boolean} a boolean, {@link JSArray} an
 * array, {@link JSDate} a date and {@link JSError} an error object.
 */
public final class JS {
  public static final Object UNDEFINED = Undefined.VALUE;

  /** The hints of the ToPrimitive operation. */
  public enum Hint { DEFAULT, NUMBER, STRING }

  private JS() {}

  // ---------------------------------------------------------------- types

  public static boolean isUndefined(Object v) {
    return v == Undefined.VALUE;
  }

  public static boolean isNullish(Object v) {
    return v == null || v == Undefined.VALUE;
  }

  public static boolean isNumber(Object v) {
    return v instanceof Double;
  }

  public static boolean isString(Object v) {
    return v instanceof String;
  }

  public static boolean isBoolean(Object v) {
    return v instanceof Boolean;
  }

  public static boolean isArray(Object v) {
    return v instanceof JSArray;
  }

  public static boolean isDate(Object v) {
    return v instanceof JSDate;
  }

  /** {@code value instanceof Error}. */
  public static boolean isError(Object v) {
    return v instanceof JSError;
  }

  public static String typeOf(Object v) {
    if (v == Undefined.VALUE) {
      return "undefined";
    }
    if (v instanceof Double) {
      return "number";
    }
    if (v instanceof String) {
      return "string";
    }
    if (v instanceof Boolean) {
      return "boolean";
    }
    return "object";
  }

  public static Double n(double value) {
    return value;
  }

  /** The numeric value of a value already known to be a number. */
  public static double d(Object v) {
    return ((Double) v).doubleValue();
  }

  // ---------------------------------------------------------------- coercions

  public static boolean truthy(Object v) {
    if (v == null || v == Undefined.VALUE || Boolean.FALSE.equals(v)) {
      return false;
    }
    if (v instanceof Double number) {
      return number != 0 && !number.isNaN();
    }
    if (v instanceof String text) {
      return !text.isEmpty();
    }
    return true;
  }

  public static Object toPrimitive(Object v, Hint hint) {
    if (v instanceof JSArray array) {
      return array.join(",");
    }
    if (v instanceof JSDate date) {
      return hint == Hint.NUMBER ? (Object) Double.valueOf(date.time()) : date.toString();
    }
    if (v instanceof JSError error) {
      return error.toString();
    }
    return v;
  }

  /** {@code ToPrimitive} with the number hint, kept for the common case. */
  public static Object toPrimitive(Object v, boolean numberHint) {
    return toPrimitive(v, numberHint ? Hint.NUMBER : Hint.DEFAULT);
  }

  public static double toNumber(Object v) {
    if (v instanceof Double number) {
      return number;
    }
    if (v == null) {
      return 0;
    }
    if (v == Undefined.VALUE) {
      return Double.NaN;
    }
    if (v instanceof Boolean flag) {
      return flag ? 1 : 0;
    }
    if (v instanceof String text) {
      return JSNumber.fromString(text);
    }
    Object primitive = toPrimitive(v, Hint.NUMBER);
    return primitive == v ? Double.NaN : toNumber(primitive);
  }

  public static String toStr(Object v) {
    if (v instanceof String text) {
      return text;
    }
    if (v == null) {
      return "null";
    }
    if (v == Undefined.VALUE) {
      return "undefined";
    }
    if (v instanceof Double number) {
      return JSNumber.toStr(number);
    }
    if (v instanceof Boolean flag) {
      return flag ? "true" : "false";
    }
    Object primitive = toPrimitive(v, Hint.STRING);
    return primitive == v ? String.valueOf(v) : toStr(primitive);
  }

  /** {@code ToIntegerOrInfinity}: NaN becomes zero, other values are truncated towards zero. */
  public static double toIntegerOrInfinity(double value) {
    if (Double.isNaN(value)) {
      return 0;
    }
    if (Double.isInfinite(value)) {
      return value;
    }
    double truncated = value < 0 ? Math.ceil(value) : Math.floor(value);
    return truncated == 0 ? 0 : truncated;
  }

  public static double toIntegerOrInfinity(Object value) {
    return toIntegerOrInfinity(toNumber(value));
  }

  public static int toInt32(double value) {
    if (Double.isNaN(value) || Double.isInfinite(value)) {
      return 0;
    }
    return (int) modulo32(value);
  }

  private static double modulo32(double value) {
    double truncated = value < 0 ? Math.ceil(value) : Math.floor(value);
    double remainder = truncated % 4294967296.0;
    if (remainder < 0) {
      remainder += 4294967296.0;
    }
    if (remainder >= 2147483648.0) {
      remainder -= 4294967296.0;
    }
    return remainder;
  }

  public static char toUint16(double value) {
    if (Double.isNaN(value) || Double.isInfinite(value)) {
      return 0;
    }
    double truncated = value < 0 ? Math.ceil(value) : Math.floor(value);
    double remainder = truncated % 65536.0;
    if (remainder < 0) {
      remainder += 65536.0;
    }
    return (char) (int) remainder;
  }

  public static int toInt32(Object value) {
    return toInt32(toNumber(value));
  }

  /** The global {@code isNaN} function. */
  public static boolean isNaNLoose(Object v) {
    return Double.isNaN(toNumber(v));
  }

  /** The global {@code isFinite} function. */
  public static boolean isFiniteLoose(Object v) {
    double value = toNumber(v);
    return !Double.isNaN(value) && !Double.isInfinite(value);
  }

  // ---------------------------------------------------------------- operators

  public static boolean strictEquals(Object a, Object b) {
    if (a instanceof Double x && b instanceof Double y) {
      return x.doubleValue() == y.doubleValue();
    }
    if (a instanceof String x && b instanceof String y) {
      return x.equals(y);
    }
    if (a instanceof Boolean x && b instanceof Boolean y) {
      return x.booleanValue() == y.booleanValue();
    }
    return a == b;
  }

  /** SameValueZero, which {@code includes} uses: like strict equality but NaN equals NaN. */
  public static boolean sameValueZero(Object a, Object b) {
    if (a instanceof Double x && b instanceof Double y) {
      return x.doubleValue() == y.doubleValue() || (x.isNaN() && y.isNaN());
    }
    return strictEquals(a, b);
  }

  public static boolean looseEquals(Object a, Object b) {
    if (isNullish(a) || isNullish(b)) {
      return isNullish(a) && isNullish(b);
    }
    String typeA = typeOf(a);
    String typeB = typeOf(b);
    if (typeA.equals(typeB) && !typeA.equals("object")) {
      return strictEquals(a, b);
    }
    if (a instanceof Boolean flag) {
      return looseEquals(Double.valueOf(flag ? 1 : 0), b);
    }
    if (b instanceof Boolean flag) {
      return looseEquals(a, Double.valueOf(flag ? 1 : 0));
    }
    boolean objectA = typeA.equals("object");
    boolean objectB = typeB.equals("object");
    if (objectA && objectB) {
      return a == b;
    }
    if (objectA) {
      return looseEquals(toPrimitive(a, Hint.DEFAULT), b);
    }
    if (objectB) {
      return looseEquals(a, toPrimitive(b, Hint.DEFAULT));
    }
    // One is a number and the other a string.
    return toNumber(a) == toNumber(b);
  }

  /** The abstract relational comparison, which answers null for the undefined result. */
  private static Boolean relational(Object a, Object b) {
    Object pa = toPrimitive(a, Hint.NUMBER);
    Object pb = toPrimitive(b, Hint.NUMBER);
    if (pa instanceof String x && pb instanceof String y) {
      return x.compareTo(y) < 0;
    }
    double na = toNumber(pa);
    double nb = toNumber(pb);
    if (Double.isNaN(na) || Double.isNaN(nb)) {
      return null;
    }
    return na < nb;
  }

  public static boolean lt(Object a, Object b) {
    return Boolean.TRUE.equals(relational(a, b));
  }

  public static boolean gt(Object a, Object b) {
    return Boolean.TRUE.equals(relational(b, a));
  }

  public static boolean le(Object a, Object b) {
    return Boolean.FALSE.equals(relational(b, a));
  }

  public static boolean ge(Object a, Object b) {
    return Boolean.FALSE.equals(relational(a, b));
  }

  /** The {@code +} operator. */
  public static Object add(Object a, Object b) {
    Object pa = toPrimitive(a, Hint.DEFAULT);
    Object pb = toPrimitive(b, Hint.DEFAULT);
    if (pa instanceof String || pb instanceof String) {
      return toStr(pa) + toStr(pb);
    }
    return Double.valueOf(toNumber(pa) + toNumber(pb));
  }

  // ---------------------------------------------------------------- Math

  /** {@code Math.round}: half up, but never crossing a representable value. */
  public static double round(double x) {
    if (Double.isNaN(x) || Double.isInfinite(x) || x == 0) {
      return x;
    }
    if (x > 0 && x < 0.5) {
      return 0.0;
    }
    if (x < 0 && x >= -0.5) {
      return -0.0;
    }
    double floor = Math.floor(x);
    return x - floor >= 0.5 ? floor + 1 : floor;
  }

  public static double sign(double x) {
    if (Double.isNaN(x) || x == 0) {
      return x;
    }
    return x > 0 ? 1 : -1;
  }

  public static double trunc(double x) {
    if (Double.isNaN(x) || Double.isInfinite(x) || x == 0) {
      return x;
    }
    return x < 0 ? Math.ceil(x) : Math.floor(x);
  }

  // ---------------------------------------------------------------- strings

  public static String substring(String s, double start, double end) {
    int length = s.length();
    int from = clampIndex(start, length);
    int to = clampIndex(end, length);
    return s.substring(Math.min(from, to), Math.max(from, to));
  }

  public static String substring(String s, double start) {
    return substring(s, start, s.length());
  }

  private static int clampIndex(double value, int length) {
    double index = toIntegerOrInfinity(value);
    if (index < 0) {
      return 0;
    }
    if (index > length) {
      return length;
    }
    return (int) index;
  }

  /** {@code String.prototype.substr}. */
  public static String substr(String s, double start, double length) {
    int size = s.length();
    double intStart = toIntegerOrInfinity(start);
    if (intStart == Double.NEGATIVE_INFINITY) {
      intStart = 0;
    } else if (intStart < 0) {
      intStart = Math.max(size + intStart, 0);
    } else if (intStart > size) {
      return "";
    }
    double intLength = Double.isNaN(length) ? 0 : toIntegerOrInfinity(length);
    intLength = Math.min(Math.max(intLength, 0), size - intStart);
    if (intLength <= 0) {
      return "";
    }
    return s.substring((int) intStart, (int) (intStart + intLength));
  }

  public static String substr(String s, double start) {
    return substr(s, start, Double.POSITIVE_INFINITY);
  }

  public static String slice(String s, double start, double end) {
    int length = s.length();
    int from = relative(start, length);
    int to = relative(end, length);
    return from >= to ? "" : s.substring(from, to);
  }

  public static String slice(String s, double start) {
    return slice(s, start, s.length());
  }

  private static int relative(double value, int length) {
    double index = toIntegerOrInfinity(value);
    if (index < 0) {
      index += length;
    }
    return (int) Math.max(0, Math.min(length, index));
  }

  public static double indexOf(String s, String search, double position) {
    int length = s.length();
    int start = (int) Math.max(0, Math.min(length, toIntegerOrInfinity(position)));
    int found = s.indexOf(search, start);
    if (search.isEmpty()) {
      return Math.min(start, length);
    }
    return found;
  }

  public static double indexOf(String s, String search) {
    return indexOf(s, search, 0);
  }

  public static double charCodeAt(String s, double index) {
    double i = toIntegerOrInfinity(index);
    if (i < 0 || i >= s.length()) {
      return Double.NaN;
    }
    return s.charAt((int) i);
  }

  /** {@code String.fromCharCode}. */
  public static String fromCharCode(double code) {
    return String.valueOf(toUint16(code));
  }

  public static String trim(String s) {
    int from = 0;
    int to = s.length();
    while (from < to && JSNumber.isStrWhiteSpace(s.charAt(from))) {
      from++;
    }
    while (to > from && JSNumber.isStrWhiteSpace(s.charAt(to - 1))) {
      to--;
    }
    return s.substring(from, to);
  }

  /** {@code String.prototype.split} with a string separator. */
  public static JSArray split(String s, String separator) {
    List<Object> parts = new ArrayList<>();
    if (separator.isEmpty()) {
      for (int i = 0; i < s.length(); i++) {
        parts.add(String.valueOf(s.charAt(i)));
      }
      return JSArray.wrap(parts);
    }
    int from = 0;
    while (true) {
      int found = s.indexOf(separator, from);
      if (found < 0) {
        parts.add(s.substring(from));
        break;
      }
      parts.add(s.substring(from, found));
      from = found + separator.length();
    }
    return JSArray.wrap(parts);
  }

  /** {@code String.prototype.repeat}. */
  public static String repeat(String s, double count) {
    double n = toIntegerOrInfinity(count);
    if (n < 0 || Double.isInfinite(n)) {
      throw JSException.rangeError("Invalid count value: " + JSNumber.toStr(count));
    }
    checkStringLength((double) s.length() * n);
    StringBuilder out = new StringBuilder();
    for (long i = 0; i < (long) n; i++) {
      out.append(s);
    }
    return out.toString();
  }

  /** The limit V8 puts on string lengths. */
  public static void checkStringLength(double length) {
    if (length > 536870888.0) {
      throw JSException.rangeError("Invalid string length");
    }
  }

  /**
   * {@code new Array(count).join(separator)}, the idiom the library uses to repeat text, without building the array.
   */
  public static String joinNewArray(double count, String separator) {
    long n = (long) count;
    if (n != count || n < 0 || n > 4294967295L) {
      throw JSException.rangeError("Invalid array length");
    }
    if (n <= 1) {
      return "";
    }
    checkStringLength((double) separator.length() * (n - 1));
    StringBuilder out = new StringBuilder();
    for (long i = 1; i < n; i++) {
      out.append(separator);
    }
    return out.toString();
  }

  public static String toUpperCase(String s) {
    return s.toUpperCase(java.util.Locale.ROOT);
  }

  public static String toLowerCase(String s) {
    return s.toLowerCase(java.util.Locale.ROOT);
  }

  public static double localeCompare(String a, String b) {
    return Collate.compare(a, b);
  }

  /** {@code String.prototype.replace} with a string pattern, which replaces the first occurrence only. */
  public static String replaceFirst(String s, String pattern, String replacement) {
    int found = s.indexOf(pattern);
    if (found < 0) {
      return s;
    }
    return s.substring(0, found) + replacement + s.substring(found + pattern.length());
  }

  // ---------------------------------------------------------------- dynamic property access

  /** The receiver of a method that only strings have, reporting the error JavaScript reports. */
  public static String stringReceiver(Object value, String expression, String method) {
    if (isNullish(value)) {
      throw JSException.cannotRead(value, method);
    }
    if (value instanceof String text) {
      return text;
    }
    throw JSException.notAFunction(expression);
  }

  /** The receiver of a method that only arrays have. */
  public static JSArray arrayReceiver(Object value, String expression, String method) {
    if (isNullish(value)) {
      throw JSException.cannotRead(value, method);
    }
    if (value instanceof JSArray array) {
      return array;
    }
    throw JSException.notAFunction(expression);
  }

  /** The receiver of a method that only dates have. */
  public static JSDate dateReceiver(Object value, String expression, String method) {
    if (isNullish(value)) {
      throw JSException.cannotRead(value, method);
    }
    if (value instanceof JSDate date) {
      return date;
    }
    throw JSException.notAFunction(expression);
  }

  /** The elements a spread of a value gives, which only works for iterables. */
  public static Object[] spread(Object value, String expression) {
    if (value instanceof JSArray array) {
      return array.list().toArray();
    }
    if (value instanceof String text) {
      List<Object> characters = new ArrayList<>();
      int i = 0;
      while (i < text.length()) {
        int codePoint = text.codePointAt(i);
        int size = Character.charCount(codePoint);
        characters.add(text.substring(i, i + size));
        i += size;
      }
      return characters.toArray();
    }
    throw JSException.typeError(expression + " is not iterable");
  }

  /** Reading a property of a value, which throws for null and undefined. */
  public static void requireObject(Object value, String property) {
    if (isNullish(value)) {
      throw JSException.cannotRead(value, property);
    }
  }

  /** {@code value.length} for strings and arrays, undefined for anything else. */
  public static Object lengthOf(Object value) {
    requireObject(value, "length");
    if (value instanceof String text) {
      return Double.valueOf(text.length());
    }
    if (value instanceof JSArray array) {
      return Double.valueOf(array.length());
    }
    return Undefined.VALUE;
  }

  /** {@code value.toString()}, which every value but null and undefined answers. */
  public static String callToString(Object value, String expression) {
    if (isNullish(value)) {
      throw JSException.cannotRead(value, "toString");
    }
    return toStr(value);
  }

  /** Assigning to an index of an arbitrary value, as {@code value[index] = x} does in strict mode. */
  public static void setIndex(Object target, int index, Object value) {
    if (target instanceof JSArray array) {
      array.set(index, value);
      return;
    }
    if (target instanceof String text) {
      throw JSException.typeError(
          "Cannot assign to read only property '" + index + "' of string '" + text + "'");
    }
    requireObject(target, JSNumber.toStr(index));
  }

  /**
   * Indexing with an arbitrary key, as {@code value[key]} does: only a canonical numeric string is an array index.
   */
  public static Object property(Object container, Object key) {
    requireObject(container, toStr(key));
    String name = toStr(key);
    if (isCanonicalIndex(name)) {
      return index(container, Double.parseDouble(name));
    }
    return Undefined.VALUE;
  }

  private static boolean isCanonicalIndex(String name) {
    if (name.isEmpty() || name.length() > 10) {
      return false;
    }
    if (name.equals("0")) {
      return true;
    }
    if (name.charAt(0) < '1' || name.charAt(0) > '9') {
      return false;
    }
    for (int i = 1; i < name.length(); i++) {
      if (name.charAt(i) < '0' || name.charAt(i) > '9') {
        return false;
      }
    }
    return true;
  }

  /** Indexing an arbitrary value, as {@code value[index]} does. */
  public static Object index(Object value, double i) {
    if (value instanceof JSArray array) {
      return array.getAt(i);
    }
    if (value instanceof String text) {
      int k = (int) i;
      return k == i && k >= 0 && k < text.length() ? String.valueOf(text.charAt(k)) : Undefined.VALUE;
    }
    requireObject(value, JSNumber.toStr(i));
    return Undefined.VALUE;
  }
}
