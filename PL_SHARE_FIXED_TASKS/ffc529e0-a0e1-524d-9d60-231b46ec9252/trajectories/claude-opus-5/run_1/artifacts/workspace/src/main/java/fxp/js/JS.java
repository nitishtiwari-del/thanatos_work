/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.List;

/**
 * JavaScript's operators and conversions on the port's value model.
 *
 * <p>Values are Java objects: {@code null} for {@code undefined}, {@link JSNull#NULL} for
 * {@code null}, {@link Boolean}, {@link Double}, {@link String}, {@link JSObject},
 * {@link JSArray}, {@link JSFunction} and the host objects of the ported dependencies.</p>
 */
public final class JS {

  private JS() {
  }

  /**
   * Tells whether a value is truthy.
   *
   * @param value the value
   * @return true when JavaScript treats it as true in a condition
   */
  public static boolean truthy(Object value) {
    if (value == null || value == JSNull.NULL || Boolean.FALSE.equals(value)) {
      return false;
    }
    if (value instanceof Boolean flag) {
      return flag;
    }
    if (value instanceof Double number) {
      return number != 0 && !Double.isNaN(number);
    }
    if (value instanceof String text) {
      return !text.isEmpty();
    }
    return true;
  }

  /**
   * The {@code typeof} operator.
   *
   * @param value the value
   * @return one of {@code "undefined"}, {@code "object"}, {@code "boolean"}, {@code "number"},
   *     {@code "string"} or {@code "function"}
   */
  public static String typeOf(Object value) {
    if (value == null) {
      return "undefined";
    }
    if (value instanceof Boolean) {
      return "boolean";
    }
    if (value instanceof Double) {
      return "number";
    }
    if (value instanceof String) {
      return "string";
    }
    if (value instanceof JSFunction) {
      return "function";
    }
    return "object";
  }

  /**
   * Tells whether a value is an object other than {@code null}, as
   * {@code typeof v === 'object' && v !== null} tests.
   *
   * @param value the value
   * @return true for objects and arrays, false for {@code null} and primitives
   */
  public static boolean isObject(Object value) {
    return value != null && value != JSNull.NULL && "object".equals(typeOf(value));
  }

  /**
   * Tells whether a value is an array, as {@code Array.isArray} does.
   *
   * @param value the value
   * @return true for an array
   */
  public static boolean isArray(Object value) {
    return value instanceof JSArray;
  }

  /**
   * Tells whether a value is a string.
   *
   * @param value the value
   * @return true for a string
   */
  public static boolean isString(Object value) {
    return value instanceof String;
  }

  /**
   * The {@code ===} operator.
   *
   * @param left the left value
   * @param right the right value
   * @return true when both are the same value
   */
  public static boolean strictEquals(Object left, Object right) {
    if (left == null || right == null) {
      return left == right;
    }
    if (left instanceof Double a && right instanceof Double b) {
      return a.doubleValue() == b.doubleValue();
    }
    if (left instanceof String a && right instanceof String b) {
      return a.equals(b);
    }
    if (left instanceof Boolean a && right instanceof Boolean b) {
      return a.equals(b);
    }
    return left == right;
  }

  /**
   * The {@code String(value)} conversion.
   *
   * @param value the value
   * @return the string form
   */
  public static String toStr(Object value) {
    if (value == null) {
      return "undefined";
    }
    if (value instanceof String text) {
      return text;
    }
    if (value instanceof Double number) {
      return JSNumber.toString(number);
    }
    if (value instanceof Boolean flag) {
      return flag ? "true" : "false";
    }
    return value.toString();
  }

  /**
   * The {@code ToNumber} conversion.
   *
   * @param value the value
   * @return the number, {@code NaN} when the value is not numeric
   */
  public static double toNumber(Object value) {
    if (value == null) {
      return Double.NaN;
    }
    if (value == JSNull.NULL) {
      return 0;
    }
    if (value instanceof Double number) {
      return number;
    }
    if (value instanceof Boolean flag) {
      return flag ? 1 : 0;
    }
    if (value instanceof String text) {
      return JSNumber.parse(text);
    }
    if (value instanceof JSFunction) {
      return Double.NaN;
    }
    return JSNumber.parse(toStr(value));
  }

  /**
   * The {@code +} operator.
   *
   * @param left the left value
   * @param right the right value
   * @return a string when either side is a string, otherwise the numeric sum
   */
  public static Object add(Object left, Object right) {
    Object a = toPrimitive(left);
    Object b = toPrimitive(right);
    if (a instanceof String || b instanceof String) {
      return toStr(a) + toStr(b);
    }
    return toNumber(a) + toNumber(b);
  }

  /**
   * The {@code +} operator where the result is known to be a string.
   *
   * @param left the left value
   * @param right the right value
   * @return the concatenation
   */
  public static String concat(Object left, Object right) {
    return toStr(add(left, right));
  }

  /**
   * The {@code ToPrimitive} conversion with no hint.
   *
   * @param value the value
   * @return the value itself for primitives, its string form for objects
   */
  private static Object toPrimitive(Object value) {
    if (value == null || value == JSNull.NULL || value instanceof String
        || value instanceof Double || value instanceof Boolean) {
      return value;
    }
    return toStr(value);
  }

  /**
   * The {@code <} operator.
   *
   * @param left the left value
   * @param right the right value
   * @return true when the left value is smaller
   */
  public static boolean lessThan(Object left, Object right) {
    Object a = toPrimitive(left);
    Object b = toPrimitive(right);
    if (a instanceof String x && b instanceof String y) {
      return x.compareTo(y) < 0;
    }
    return toNumber(a) < toNumber(b);
  }

  /**
   * The {@code >} operator.
   *
   * @param left the left value
   * @param right the right value
   * @return true when the left value is greater
   */
  public static boolean greaterThan(Object left, Object right) {
    Object a = toPrimitive(left);
    Object b = toPrimitive(right);
    if (a instanceof String x && b instanceof String y) {
      return x.compareTo(y) > 0;
    }
    return toNumber(a) > toNumber(b);
  }

  /**
   * The {@code >=} operator.
   *
   * @param left the left value
   * @param right the right value
   * @return true when the left value is greater or equal
   */
  public static boolean greaterOrEqual(Object left, Object right) {
    Object a = toPrimitive(left);
    Object b = toPrimitive(right);
    if (a instanceof String x && b instanceof String y) {
      return x.compareTo(y) >= 0;
    }
    return toNumber(a) >= toNumber(b);
  }

  /**
   * {@code Math.max} of two values.
   *
   * @param left the first value
   * @param right the second value
   * @return the larger number, {@code NaN} when either is not numeric
   */
  public static double mathMax(Object left, Object right) {
    double a = toNumber(left);
    double b = toNumber(right);
    if (Double.isNaN(a) || Double.isNaN(b)) {
      return Double.NaN;
    }
    return Math.max(a, b);
  }

  /**
   * Calls a function value.
   *
   * @param callee the value being called
   * @param expression the source text of the callee, used in the error message
   * @param args the arguments
   * @return the returned value
   */
  public static Object call(Object callee, String expression, Object... args) {
    if (!(callee instanceof JSFunction function)) {
      throw JSError.typeError(expression + " is not a function");
    }
    return function.call(args);
  }

  /**
   * The {@code TypeError} of calling something that is not a function.
   *
   * @param expression the source text of the callee
   * @return the error
   */
  public static JSError notAFunction(String expression) {
    return JSError.typeError(expression + " is not a function");
  }

  /**
   * The {@code TypeError} of reading a property of {@code undefined} or {@code null}.
   *
   * @param base the value whose property was read
   * @param property the property name
   * @return the error
   */
  public static JSError cannotRead(Object base, String property) {
    String what = base == null ? "undefined" : "null";
    return JSError.typeError("Cannot read properties of " + what + " (reading '" + property + "')");
  }

  /**
   * Copies own enumerable properties, as {@code Object.assign} does.
   *
   * @param target the object to write into
   * @param sources the values to copy from, skipping {@code null} and {@code undefined}
   * @return the target
   */
  public static JSObject assign(JSObject target, Object... sources) {
    for (Object source : sources) {
      if (source == null || source == JSNull.NULL) {
        continue;
      }
      if (source instanceof JSObject object) {
        for (String key : object.keys()) {
          target.put(key, object.get(key));
        }
      } else if (source instanceof JSArray array) {
        for (int i = 0; i < array.length(); i++) {
          target.put(Integer.toString(i), array.get(i));
        }
      } else if (source instanceof String text) {
        for (int i = 0; i < text.length(); i++) {
          target.put(Integer.toString(i), text.substring(i, i + 1));
        }
      }
    }
    return target;
  }

  /**
   * Reads a property of any value, as the {@code .} and {@code []} operators do.
   *
   * @param target the value
   * @param key the property name
   * @return the value of the property, {@code null} for {@code undefined}
   */
  public static Object getProperty(Object target, String key) {
    if (target == null || target == JSNull.NULL) {
      throw cannotRead(target == JSNull.NULL ? JSNull.NULL : null, key);
    }
    if (target instanceof JSObject object) {
      return object.get(key);
    }
    if (target instanceof JSArray array) {
      if ("length".equals(key)) {
        return (double) array.length();
      }
      if (JSObject.isArrayIndex(key)) {
        return array.get(Integer.parseInt(key));
      }
      return null;
    }
    if (target instanceof String text) {
      if ("length".equals(key)) {
        return (double) text.length();
      }
      if (JSObject.isArrayIndex(key)) {
        return JSString.charAt(text, Integer.parseInt(key));
      }
      return null;
    }
    return null;
  }

  /**
   * The {@code indexOf} of an array or a string, which the library calls on option values.
   *
   * @param target the value the method is called on
   * @param search what to look for
   * @param expression the source text of the call, used in the error message
   * @return the index, or -1 when the value is not found
   */
  public static int indexOf(Object target, Object search, String expression) {
    if (target == null || target == JSNull.NULL) {
      throw cannotRead(target, "indexOf");
    }
    if (target instanceof JSArray array) {
      for (int i = 0; i < array.length(); i++) {
        if (strictEquals(array.get(i), search)) {
          return i;
        }
      }
      return -1;
    }
    if (target instanceof String text) {
      return text.indexOf(toStr(search));
    }
    throw notAFunction(expression + ".indexOf");
  }

  /**
   * The own enumerable keys of a value, as {@code Object.keys} returns them.
   *
   * @param value the value
   * @return the keys, empty for primitives other than strings
   * @throws JSError a {@code TypeError} when the value is {@code undefined} or {@code null}
   */
  public static List<String> keys(Object value) {
    if (value == null || value == JSNull.NULL) {
      throw JSError.typeError("Cannot convert undefined or null to object");
    }
    if (value instanceof JSObject object) {
      return object.keys();
    }
    if (value instanceof JSArray array) {
      List<String> result = new java.util.ArrayList<>(array.length());
      for (int i = 0; i < array.length(); i++) {
        result.add(Integer.toString(i));
      }
      return result;
    }
    if (value instanceof String text) {
      List<String> result = new java.util.ArrayList<>(text.length());
      for (int i = 0; i < text.length(); i++) {
        result.add(Integer.toString(i));
      }
      return result;
    }
    return List.of();
  }
}
