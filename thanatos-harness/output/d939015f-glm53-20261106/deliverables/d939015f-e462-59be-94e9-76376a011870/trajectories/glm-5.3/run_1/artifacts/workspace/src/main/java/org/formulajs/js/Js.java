package org.formulajs.js;

import java.util.List;

/**
 * The JavaScript value model the library relies on: types, coercions, comparisons and the
 * operators, with V8's semantics.
 */
public final class Js {
  private Js() {}

  /** A NaN payload that marks "the argument was undefined" inside internal helpers. */
  public static final double NONE = Double.longBitsToDouble(0x7ff8000000000001L);

  /** Whether {@code d} is the internal "undefined argument" marker. */
  public static boolean isNone(double d) {
    return Double.doubleToRawLongBits(d) == 0x7ff8000000000001L;
  }

  // ---------------------------------------------------------------------------------------------
  // Types
  // ---------------------------------------------------------------------------------------------

  public static boolean isUndefined(Object v) {
    return v == Undefined.VALUE;
  }

  public static boolean isNull(Object v) {
    return v == null;
  }

  public static boolean isNumber(Object v) {
    return v instanceof Number;
  }

  public static boolean isString(Object v) {
    return v instanceof String;
  }

  public static boolean isBoolean(Object v) {
    return v instanceof Boolean;
  }

  public static boolean isArray(Object v) {
    return v instanceof JsArray;
  }

  public static boolean isDate(Object v) {
    return v instanceof JsDate;
  }

  public static boolean isError(Object v) {
    return v instanceof JsError;
  }

  public static boolean isFunction(Object v) {
    return v instanceof JsFunction;
  }

  /** typeof. */
  public static String typeOf(Object v) {
    if (v == Undefined.VALUE) {
      return "undefined";
    }
    if (v == null) {
      return "object";
    }
    if (v instanceof Number) {
      return "number";
    }
    if (v instanceof String) {
      return "string";
    }
    if (v instanceof Boolean) {
      return "boolean";
    }
    if (v instanceof JsFunction) {
      return "function";
    }
    return "object";
  }

  // ---------------------------------------------------------------------------------------------
  // ToPrimitive, ToNumber, ToString, ToBoolean
  // ---------------------------------------------------------------------------------------------

  /** ToPrimitive with the default (string) hint. */
  public static Object toPrimitive(Object v) {
    return toPrimitive(v, false);
  }

  /**
   * ToPrimitive with a hint. A Date gives its time value under the number hint (the hint the
   * relational operators and ToNumber use) and its string under the default hint (the one the
   * {@code +} operator uses).
   */
  public static Object toPrimitive(Object v, boolean numberHint) {
    if (v instanceof JsDate) {
      return numberHint ? (Object) ((JsDate) v).time : ((JsDate) v).toStringValue();
    }
    if (v instanceof JsArray) {
      return ((JsArray) v).join(",");
    }
    if (v instanceof List) {
      return JsArray.of(((List<?>) v).toArray()).join(",");
    }
    if (v instanceof JsError) {
      return ((JsError) v).toStringValue();
    }
    if (v instanceof JsFunction) {
      return ((JsFunction) v).source;
    }
    if (v instanceof JsObject) {
      return "[object Object]";
    }
    return v;
  }

  /** ToNumber. */
  public static double toNumber(Object v) {
    if (v == Undefined.VALUE) {
      return Double.NaN;
    }
    if (v == null) {
      return 0;
    }
    if (v instanceof Number) {
      return ((Number) v).doubleValue();
    }
    if (v instanceof String) {
      return Num.stringToNumber((String) v);
    }
    if (v instanceof Boolean) {
      return (Boolean) v ? 1 : 0;
    }
    if (v instanceof JsDate) {
      return ((JsDate) v).time;
    }
    return Num.stringToNumber(Js.toString(toPrimitive(v, true)));
  }

  /** The Number(value) coercion with V8's behavior for objects and arrays. */
  public static double toNumberCoerce(Object v) {
    return toNumber(v);
  }

  /** ToString (for primitives). */
  public static String toString(Object v) {
    if (v == Undefined.VALUE) {
      return "undefined";
    }
    if (v == null) {
      return "null";
    }
    if (v instanceof Number) {
      return Num.toJsString(((Number) v).doubleValue());
    }
    if (v instanceof String) {
      return (String) v;
    }
    if (v instanceof Boolean) {
      return (Boolean) v ? "true" : "false";
    }
    return Js.toStringValue(toPrimitive(v));
  }

  /** ToString of any value (objects included). */
  public static String toStringValue(Object v) {
    return toString(v);
  }

  /**
   * The receiver of a method call on a value that must be a string: V8's TypeError when it is not
   * one, with the source text of the callee expression as V8 writes it.
   */
  public static String requireString(Object value, String name, String property) {
    if (value == Undefined.VALUE || value == null) {
      throw JsException.type("Cannot read properties of "
          + (value == null ? "null" : "undefined") + " (reading '" + property + "')");
    }
    if (value instanceof String) {
      return (String) value;
    }
    throw JsException.type(name + "." + property + " is not a function");
  }

  /**
   * The receiver of a method call on a value that must be an array: V8's TypeError when it is not
   * one, with the source text of the callee expression as V8 writes it.
   */
  public static List<Object> requireArray(Object value, String name, String property) {
    if (value == Undefined.VALUE || value == null) {
      throw JsException.type("Cannot read properties of "
          + (value == null ? "null" : "undefined") + " (reading '" + property + "')");
    }
    if (value instanceof List) {
      @SuppressWarnings("unchecked")
      List<Object> list = (List<Object>) value;
      return list;
    }
    throw JsException.type(name + "." + property + " is not a function");
  }

  /**
   * The member {@code value.name} read, with V8's TypeError on undefined and null, and undefined
   * for the values without the member.
   */
  public static Object readMember(Object value, String name) {
    if (value == Undefined.VALUE) {
      throw JsException.type("Cannot read properties of undefined (reading '" + name + "')");
    }
    if (value == null) {
      throw JsException.type("Cannot read properties of null (reading '" + name + "')");
    }
    if (value instanceof String) {
      return "length".equals(name) ? (Object) (double) ((String) value).length() : Undefined.VALUE;
    }
    if (value instanceof List) {
      return "length".equals(name) ? (Object) (double) ((List<?>) value).size() : Undefined.VALUE;
    }
    if (value instanceof Object[]) {
      return "length".equals(name) ? (Object) (double) ((Object[]) value).length : Undefined.VALUE;
    }
    if (value instanceof JsObject) {
      Object member = ((JsObject) value).get(name);
      return member != null ? member : Undefined.VALUE;
    }
    return Undefined.VALUE;
  }

  /** The element {@code value[index]} of a value, with V8's TypeError on undefined and null. */
  public static Object readIndex(Object value, double index) {
    if (value == Undefined.VALUE || value == null) {
      throw JsException.type("Cannot read properties of "
          + (value == null ? "null" : "undefined") + " (reading '" + Num.toJsString(index) + "')");
    }
    // value[index] reads the property the number names, so NaN and fractions find nothing.
    return elementOf(value, index);
  }

  /**
   * The element {@code value[key]} of a value, with the key converted to a property name as
   * JavaScript converts it, and V8's TypeError on undefined and null.
   */
  public static Object elementOf(Object value, Object key) {
    if (value == Undefined.VALUE || value == null) {
      throw JsException.type("Cannot read properties of "
          + (value == null ? "null" : "undefined") + " (reading '" + toString(key) + "')");
    }
    String name = toString(key);
    if (isIndexName(name)) {
      return element(value, Integer.parseInt(name));
    }
    if (value instanceof String) {
      // A string has only indexed properties.
      return Undefined.VALUE;
    }
    if (value instanceof JsObject) {
      Object member = ((JsObject) value).get(name);
      return member != null ? member : Undefined.VALUE;
    }
    return Undefined.VALUE;
  }

  /** Whether a property name is a canonical array index. */
  private static boolean isIndexName(String name) {
    if (name.isEmpty() || name.length() > 9) {
      return false;
    }
    for (int i = 0; i < name.length(); i++) {
      char c = name.charAt(i);
      if (c < '0' || c > '9') {
        return false;
      }
    }
    return name.length() == 1 || name.charAt(0) != '0';
  }

  /** {@code new Array(length)}: V8's RangeError when the length is not a valid array length. */
  public static JsArray newArray(double length) {
    int size = checkArrayLength(length);
    JsArray array = new JsArray(size);
    for (int i = 0; i < size; i++) {
      array.add(Undefined.VALUE);
    }
    return array;
  }

  /** The length {@code new Array(length)} accepts, with V8's RangeError when it is not one. */
  public static int checkArrayLength(double length) {
    if (Double.isNaN(length) || length != Math.floor(length) || length < 0
        || length > 4294967295.0) {
      throw JsException.range("Invalid array length");
    }
    return (int) length;
  }

  /** {@code new Array(length).join(separator)}, whose holes render as empty strings. */
  public static String arrayJoin(double length, String separator) {
    int size = checkArrayLength(length);
    if (size <= 1) {
      return "";
    }
    StringBuilder out = new StringBuilder((size - 1) * separator.length());
    for (int i = 1; i < size; i++) {
      out.append(separator);
    }
    return out.toString();
  }

  /** ToBoolean. */
  public static boolean toBoolean(Object v) {
    if (v == Undefined.VALUE || v == null) {
      return false;
    }
    if (v instanceof Number) {
      double d = ((Number) v).doubleValue();
      return d != 0 && !Double.isNaN(d);
    }
    if (v instanceof String) {
      return !((String) v).isEmpty();
    }
    if (v instanceof Boolean) {
      return (Boolean) v;
    }
    return true;
  }

  /** String(number), the decimal representation JavaScript writes for a number. */
  public static String toJsString(double d) {
    return Num.toJsString(d);
  }

  /** ToIntegerOrInfinity. */
  public static double toIntegerOrInfinity(double d) {
    if (Double.isNaN(d)) {
      return 0;
    }
    if (Double.isInfinite(d)) {
      return d;
    }
    double t = Math.signum(d) * Math.floor(Math.abs(d));
    if (t == 0) {
      return d < 0 ? -0.0 : 0.0;
    }
    return t;
  }

  /** ToLength. */
  public static double toLength(double d) {
    double len = toIntegerOrInfinity(d);
    if (len <= 0) {
      return 0;
    }
    return len > 9007199254740991.0 ? 9007199254740991.0 : len;
  }

  /** ToInt32. */
  public static int toInt32(double d) {
    if (Double.isNaN(d) || Double.isInfinite(d)) {
      return 0;
    }
    if (Math.abs(d) >= 4294967296.0) {
      // Such a double is an integer multiple of 2^32, whose remainder is zero.
      return 0;
    }
    return (int) (long) d;
  }

  /** ToUint32. */
  public static long toUint32(double d) {
    if (Double.isNaN(d) || Double.isInfinite(d)) {
      return 0;
    }
    if (Math.abs(d) >= 4294967296.0) {
      return 0;
    }
    return ((long) d) & 0xffffffffL;
  }

  /** ToUint16. */
  public static int toUint16(double d) {
    if (Double.isNaN(d) || Double.isInfinite(d)) {
      return 0;
    }
    if (Math.abs(d) >= 65536.0) {
      return 0;
    }
    return ((int) (long) d) & 0xffff;
  }

  // ---------------------------------------------------------------------------------------------
  // Comparisons
  // ---------------------------------------------------------------------------------------------

  /** The strict equality ===. */
  public static boolean strictEquals(Object a, Object b) {
    if (a instanceof Number && b instanceof Number) {
      return ((Number) a).doubleValue() == ((Number) b).doubleValue();
    }
    if (a instanceof String && b instanceof String) {
      return a.equals(b);
    }
    if (a instanceof Boolean && b instanceof Boolean) {
      return a.equals(b);
    }
    if (isUndefined(a) && isUndefined(b)) {
      return true;
    }
    if (isNull(a) && isNull(b)) {
      return true;
    }
    if ((a instanceof Number) != (b instanceof Number)) {
      return false;
    }
    if (isUndefined(a) || isNull(a)) {
      return false;
    }
    // Objects: identity.
    return a == b;
  }

  /**
   * Loose equality ==, as V8 computes it.
   */
  public static boolean looseEquals(Object a, Object b) {
    if (a instanceof Number && b instanceof Number) {
      return ((Number) a).doubleValue() == ((Number) b).doubleValue();
    }
    if (a instanceof String && b instanceof String) {
      return a.equals(b);
    }
    if (a instanceof Boolean && b instanceof Boolean) {
      return a.equals(b);
    }
    if (isUndefined(a) && isUndefined(b)) {
      return true;
    }
    if (isNull(a) && isNull(b)) {
      return true;
    }
    if ((isNull(a) && isUndefined(b)) || (isUndefined(a) && isNull(b))) {
      return true;
    }
    // Number/string, boolean/anything.
    if (a instanceof Number) {
      if (b instanceof String) {
        return ((Number) a).doubleValue() == Num.stringToNumber((String) b);
      }
      if (b instanceof Boolean) {
        return ((Number) a).doubleValue() == ((Boolean) b ? 1 : 0);
      }
      if (b == null) {
        return false;
      }
      if (isUndefined(b)) {
        return false;
      }
      return looseEquals(a, toPrimitive(b));
    }
    if (a instanceof String) {
      if (b instanceof Number) {
        return Num.stringToNumber((String) a) == ((Number) b).doubleValue();
      }
      if (b instanceof Boolean) {
        return Num.stringToNumber((String) a) == ((Boolean) b ? 1 : 0);
      }
      if (b == null) {
        return false;
      }
      if (isUndefined(b)) {
        return false;
      }
      return looseEquals(a, toPrimitive(b));
    }
    if (a instanceof Boolean) {
      if (b instanceof Number) {
        return ((Boolean) a ? 1 : 0) == ((Number) b).doubleValue();
      }
      if (b instanceof String) {
        return ((Boolean) a ? 1 : 0) == Num.stringToNumber((String) b);
      }
      return looseEquals(toNumber(a), b);
    }
    if (b instanceof Number || b instanceof String || b instanceof Boolean) {
      Object pa = toPrimitive(a);
      // undefined and null equal no primitive value.
      if (isUndefined(pa) || isNull(pa)) {
        return false;
      }
      return looseEquals(pa, b);
    }
    return a == b;
  }

  /**
   * The abstract relational comparison, returning NaN when the two values are not comparable
   * (the {@code undefined} result of the ECMAScript comparison).
   */
  public static double abstractRelational(Object a, Object b, boolean leftFirst) {
    // LeftFirst only fixes the order of the two ToPrimitive calls, which have no side effects
    // here; both are the number hint, under which a Date compares as its time value.
    Object x = toPrimitive(a, true);
    Object y = toPrimitive(b, true);
    if (x instanceof String && y instanceof String) {
      return ((String) x).compareTo((String) y) < 0 ? 1 : 0;
    }
    double nx = toNumber(x);
    double ny = toNumber(y);
    if (Double.isNaN(nx) || Double.isNaN(ny)) {
      return Double.NaN;
    }
    if (nx < ny) {
      return 1;
    }
    return 0;
  }

  /** The &lt; operator. */
  public static boolean lessThan(Object a, Object b) {
    return abstractRelational(a, b, true) == 1;
  }

  /** The &gt; operator. */
  public static boolean greaterThan(Object a, Object b) {
    return abstractRelational(b, a, false) == 1;
  }

  /** The &lt;= operator. */
  public static boolean lessThanOrEqual(Object a, Object b) {
    double r = abstractRelational(b, a, false);
    return Double.isNaN(r) ? false : r != 1;
  }

  /** The &gt;= operator. */
  public static boolean greaterThanOrEqual(Object a, Object b) {
    double r = abstractRelational(a, b, true);
    return Double.isNaN(r) ? false : r != 1;
  }

  // ---------------------------------------------------------------------------------------------
  // Arithmetic
  // ---------------------------------------------------------------------------------------------

  public static double plus(double a, double b) {
    return a + b;
  }

  public static double minus(double a, double b) {
    return a - b;
  }

  public static double times(double a, double b) {
    return a * b;
  }

  public static double divide(double a, double b) {
    return a / b;
  }

  public static double mod(double a, double b) {
    return a % b;
  }

  /** The {@code +} operator (string concatenation or numeric addition). */
  public static Object plus(Object a, Object b) {
    Object pa = toPrimitive(a);
    Object pb = toPrimitive(b);
    if (pa instanceof String || pb instanceof String) {
      return toString(pa) + toString(pb);
    }
    return toNumber(pa) + toNumber(pb);
  }

  public static double min(double a, double b) {
    if (Double.isNaN(a) || Double.isNaN(b)) {
      return Double.NaN;
    }
    if (a == 0 && b == 0) {
      // -0 is less than +0: the result is -0 when either is -0.
      return (Double.doubleToRawLongBits(a) | Double.doubleToRawLongBits(b)) < 0 ? -0.0 : 0.0;
    }
    return a < b ? a : b;
  }

  public static double max(double a, double b) {
    if (Double.isNaN(a) || Double.isNaN(b)) {
      return Double.NaN;
    }
    if (a == 0 && b == 0) {
      // +0 is greater than -0: the result is +0 unless both are -0.
      return (Double.doubleToRawLongBits(a) & Double.doubleToRawLongBits(b)) < 0 ? -0.0 : 0.0;
    }
    return a > b ? a : b;
  }

  /** Math.round as V8 computes it. */
  public static double round(double x) {
    if (Double.isNaN(x) || Double.isInfinite(x) || x == 0) {
      return x;
    }
    double r = Math.floor(x + 0.5);
    if (r == 0 && x < 0) {
      return -0.0;
    }
    if (Math.abs(x) < 0.5) {
      return x < 0 ? -0.0 : 0.0;
    }
    return r;
  }

  /** Math.sign. */
  public static double sign(double x) {
    if (Double.isNaN(x)) {
      return Double.NaN;
    }
    if (x == 0) {
      return x;
    }
    return x < 0 ? -1 : 1;
  }

  public static double abs(double x) {
    return Math.abs(x);
  }

  public static double floor(double x) {
    return Math.floor(x);
  }

  public static double ceil(double x) {
    return Math.ceil(x);
  }

  /** Math.trunc. */
  public static double trunc(double x) {
    if (Double.isNaN(x) || Double.isInfinite(x) || x == 0) {
      return x;
    }
    return x < 0 ? Math.ceil(x) : Math.floor(x);
  }

  // ---------------------------------------------------------------------------------------------
  // Helpers for the library
  // ---------------------------------------------------------------------------------------------

  /**
   * The JavaScript {@code value[index]} for an integer index: an array's element, a string's code
   * unit, an object's member named by the index, and undefined anywhere else.
   */
  public static Object element(Object value, int index) {
    if (value instanceof List) {
      List<?> list = (List<?>) value;
      return index >= 0 && index < list.size() ? list.get(index) : Undefined.VALUE;
    }
    if (value instanceof Object[]) {
      Object[] array = (Object[]) value;
      return index >= 0 && index < array.length ? array[index] : Undefined.VALUE;
    }
    if (value instanceof String) {
      String s = (String) value;
      return index >= 0 && index < s.length() ? String.valueOf(s.charAt(index)) : Undefined.VALUE;
    }
    if (value instanceof JsObject) {
      Object member = ((JsObject) value).get(String.valueOf(index));
      return member != null ? member : Undefined.VALUE;
    }
    return Undefined.VALUE;
  }

  /** The value of {@code args[i]} or undefined when out of range. */
  public static Object arg(Object[] args, int i) {
    return i < args.length ? args[i] : Undefined.VALUE;
  }

  public static boolean hasArg(Object[] args, int i) {
    return i < args.length;
  }

  public static List<Object> asList(Object[] args) {
    return java.util.Arrays.asList(args);
  }
}
