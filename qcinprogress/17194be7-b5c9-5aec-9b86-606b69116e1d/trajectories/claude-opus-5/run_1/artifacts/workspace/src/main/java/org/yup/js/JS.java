/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.util.ArrayList;
import java.util.List;

/** The operators and conversions of JavaScript, over the runtime's value model. */
public final class JS {
  private JS() {}

  public static final Object UNDEFINED = JSUndefined.VALUE;

  /** {@code typeof value}. */
  public static String typeOf(Object value) {
    if (value == JSUndefined.VALUE) return "undefined";
    if (value == null) return "object";
    if (value instanceof Boolean) return "boolean";
    if (value instanceof Double) return "number";
    if (value instanceof String) return "string";
    if (value instanceof JSSymbol) return "symbol";
    if (value instanceof BigInteger) return "bigint";
    if (value instanceof JSFunction) return "function";
    return "object";
  }

  /** {@code value == null}: JavaScript's {@code null} or {@code undefined}. */
  public static boolean nullish(Object value) {
    return value == null || value == JSUndefined.VALUE;
  }

  /** {@code !!value}. */
  public static boolean truthy(Object value) {
    if (value == null || value == JSUndefined.VALUE || Boolean.FALSE.equals(value)) return false;
    if (Boolean.TRUE.equals(value)) return true;
    if (value instanceof Double) {
      double number = (Double) value;
      return number != 0 && !Double.isNaN(number);
    }
    if (value instanceof String) return !((String) value).isEmpty();
    if (value instanceof BigInteger) return ((BigInteger) value).signum() != 0;
    return true;
  }

  public static boolean isCallable(Object value) {
    return value instanceof JSFunction;
  }

  /** {@code Array.isArray(value)}. */
  public static boolean isArray(Object value) {
    return value instanceof JSArray;
  }

  /** {@code typeof value === 'object' && value !== null}. */
  public static boolean isObjectValue(Object value) {
    return !nullish(value) && typeOf(value).equals("object");
  }

  /** {@code Object.prototype.toString.call(value) === '[object Object]'}. */
  public static boolean isPlainObject(Object value) {
    return classTag(value).equals("Object");
  }

  /** The name {@code Object.prototype.toString} puts between brackets. */
  public static String classTag(Object value) {
    if (value == JSUndefined.VALUE) return "Undefined";
    if (value == null) return "Null";
    if (value instanceof JSArray) return "Array";
    if (value instanceof JSFunction) return "Function";
    if (value instanceof JSError) return "Error";
    if (value instanceof JSDate) return "Date";
    if (value instanceof JSRegExp) return "RegExp";
    if (value instanceof String) return "String";
    if (value instanceof Double) return "Number";
    if (value instanceof Boolean) return "Boolean";
    if (value instanceof JSSymbol) return "Symbol";
    if (value instanceof BigInteger) return "BigInt";
    return "Object";
  }

  // -------------------------------------------------------------------------------------------
  // Conversions

  /** {@code ToPrimitive(value, hint)}; the hint matters only for dates. */
  public static Object toPrimitive(Object value, String hint) {
    if (!isObjectValue(value) && !(value instanceof JSFunction)) return value;
    if (value instanceof JSDate) {
      JSDate date = (JSDate) value;
      return hint.equals("number") ? (Object) date.time() : (Object) date.dateToString();
    }
    if (value instanceof JSArray) return joinArray((JSArray) value, ",");
    if (value instanceof JSError) return ((JSError) value).errorToString();
    if (value instanceof JSRegExp) return ((JSRegExp) value).regExpToString();
    if (value instanceof JSFunction) return "function " + ((JSFunction) value).name() + "() { }";
    if (value instanceof Stringly) return ((Stringly) value).jsToString();
    return "[object Object]";
  }

  /** Implemented by runtime values that have their own {@code toString}. */
  public interface Stringly {
    String jsToString();
  }

  /** {@code String(value)}: the function, which describes a symbol instead of refusing it. */
  public static String stringValue(Object value) {
    if (value instanceof JSSymbol) return value.toString();
    return toStr(value);
  }

  /** {@code value.toString()}, which a symbol answers rather than refuses. */
  public static String invokeToString(Object value) {
    if (value instanceof JSSymbol) return value.toString();
    return toStr(toPrimitive(value, "string"));
  }

  /** {@code String(value)}. */
  public static String toStr(Object value) {
    if (value == JSUndefined.VALUE) return "undefined";
    if (value == null) return "null";
    if (value instanceof String) return (String) value;
    if (value instanceof Boolean) return value.toString();
    if (value instanceof Double) return JSNumber.toString((Double) value);
    if (value instanceof BigInteger) return value.toString();
    if (value instanceof JSSymbol) {
      throw JSError.typeError("Cannot convert a Symbol value to a string");
    }
    return toStr(toPrimitive(value, "string"));
  }

  /** {@code Number(value)}. */
  public static double toNumber(Object value) {
    if (value == JSUndefined.VALUE) return Double.NaN;
    if (value == null) return 0;
    if (value instanceof Double) return (Double) value;
    if (value instanceof Boolean) return ((Boolean) value) ? 1 : 0;
    if (value instanceof String) return JSNumber.fromString((String) value);
    if (value instanceof JSSymbol) {
      throw JSError.typeError("Cannot convert a Symbol value to a number");
    }
    if (value instanceof BigInteger) {
      throw JSError.typeError("Cannot convert a BigInt value to a number");
    }
    return toNumber(toPrimitive(value, "number"));
  }

  /** The number a value compares as, with no conversion error for bigints. */
  private static BigDecimal toNumeric(Object primitive) {
    if (primitive instanceof BigInteger) return new BigDecimal((BigInteger) primitive);
    double number = toNumber(primitive);
    if (Double.isNaN(number)) return null;
    if (Double.isInfinite(number)) return null;
    return new BigDecimal(number);
  }

  /** {@code Array.prototype.join}. */
  public static String joinArray(JSArray array, String separator) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < array.length(); i++) {
      if (i > 0) out.append(separator);
      Object item = array.get(i);
      if (!nullish(item)) out.append(toStr(item));
    }
    return out.toString();
  }

  // -------------------------------------------------------------------------------------------
  // Comparison

  /** {@code a === b}. */
  public static boolean strictEq(Object a, Object b) {
    if (a instanceof Double && b instanceof Double) {
      return ((Double) a).doubleValue() == ((Double) b).doubleValue();
    }
    if (a instanceof String && b instanceof String) return a.equals(b);
    if (a instanceof Boolean && b instanceof Boolean) return a.equals(b);
    if (a instanceof BigInteger && b instanceof BigInteger) return a.equals(b);
    return a == b;
  }

  /** {@code a == b}. */
  public static boolean looseEq(Object a, Object b) {
    if (nullish(a) || nullish(b)) return nullish(a) && nullish(b);
    String ta = typeOf(a);
    String tb = typeOf(b);
    if (ta.equals(tb)) return strictEq(a, b);
    boolean aObject = isObjectValue(a) || a instanceof JSFunction;
    boolean bObject = isObjectValue(b) || b instanceof JSFunction;
    if (aObject && !bObject) return looseEq(toPrimitive(a, "default"), b);
    if (bObject && !aObject) return looseEq(a, toPrimitive(b, "default"));
    if (a instanceof JSSymbol || b instanceof JSSymbol) return false;
    if (a instanceof BigInteger || b instanceof BigInteger) {
      BigDecimal left = toNumeric(a);
      BigDecimal right = toNumeric(b);
      return left != null && right != null && left.compareTo(right) == 0;
    }
    return toNumber(a) == toNumber(b);
  }

  /** {@code a < b}, {@code null} when the comparison is undefined. */
  public static Boolean lessThanRaw(Object a, Object b) {
    Object pa = toPrimitive(a, "number");
    Object pb = toPrimitive(b, "number");
    if (pa instanceof String && pb instanceof String) {
      return ((String) pa).compareTo((String) pb) < 0;
    }
    BigDecimal left = toNumeric(pa);
    BigDecimal right = toNumeric(pb);
    if (left == null || right == null) {
      double na = pa instanceof BigInteger ? Double.NaN : toNumber(pa);
      double nb = pb instanceof BigInteger ? Double.NaN : toNumber(pb);
      if (Double.isNaN(na) || Double.isNaN(nb)) return null;
      return na < nb;
    }
    return left.compareTo(right) < 0;
  }

  public static boolean lt(Object a, Object b) {
    return Boolean.TRUE.equals(lessThanRaw(a, b));
  }

  public static boolean gt(Object a, Object b) {
    return Boolean.TRUE.equals(lessThanRaw(b, a));
  }

  public static boolean le(Object a, Object b) {
    Boolean result = lessThanRaw(b, a);
    return result != null && !result;
  }

  public static boolean ge(Object a, Object b) {
    Boolean result = lessThanRaw(a, b);
    return result != null && !result;
  }

  /** {@code a + b}. */
  public static Object add(Object a, Object b) {
    Object pa = toPrimitive(a, "default");
    Object pb = toPrimitive(b, "default");
    if (pa instanceof String || pb instanceof String) return toStr(pa) + toStr(pb);
    if (pa instanceof BigInteger && pb instanceof BigInteger) {
      return ((BigInteger) pa).add((BigInteger) pb);
    }
    if (pa instanceof BigInteger || pb instanceof BigInteger) {
      throw JSError.typeError("Cannot mix BigInt and other types, use explicit conversions");
    }
    return toNumber(pa) + toNumber(pb);
  }

  // -------------------------------------------------------------------------------------------
  // Properties

  /** {@code base[key]}. */
  public static Object get(Object base, String key) {
    if (base == null) {
      throw JSError.typeError("Cannot read properties of null (reading '" + key + "')");
    }
    if (base == JSUndefined.VALUE) {
      throw JSError.typeError("Cannot read properties of undefined (reading '" + key + "')");
    }
    if (base instanceof JSObject) return ((JSObject) base).get(key);
    if (base instanceof JSArray) {
      JSArray array = (JSArray) base;
      if (key.equals("length")) return (double) array.length();
      int index = asIndex(key);
      return index < 0 ? JSUndefined.VALUE : array.get(index);
    }
    if (base instanceof String) {
      String text = (String) base;
      if (key.equals("length")) return (double) text.length();
      int index = asIndex(key);
      return index < 0 || index >= text.length() ? JSUndefined.VALUE
          : String.valueOf(text.charAt(index));
    }
    if (base instanceof JSMembers) return ((JSMembers) base).getMember(key);
    if (base instanceof JSFunction) {
      if (key.equals("name")) return ((JSFunction) base).name();
      return JSUndefined.VALUE;
    }
    return JSUndefined.VALUE;
  }

  /** {@code base?.[key]}: undefined when the base is null or undefined. */
  public static Object optionalGet(Object base, String key) {
    return nullish(base) ? JSUndefined.VALUE : get(base, key);
  }

  /** {@code base[key] = value} for the containers the runtime supports. */
  public static void set(Object base, String key, Object value) {
    if (base instanceof JSObject) {
      ((JSObject) base).put(key, value);
      return;
    }
    if (base instanceof JSArray) {
      int index = asIndex(key);
      if (index >= 0) {
        ((JSArray) base).set(index, value);
        return;
      }
      if (key.equals("length")) {
        ((JSArray) base).setLength((int) toNumber(value));
        return;
      }
    }
    if (base instanceof JSMembers) {
      ((JSMembers) base).setMember(key, value);
      return;
    }
    if (nullish(base)) {
      throw JSError.typeError(
          "Cannot set properties of " + toStr(base) + " (setting '" + key + "')");
    }
    if (!(base instanceof JSFunction)) {
      // Assigning to a property of a primitive throws in strict mode.
      throw JSError.typeError("Cannot create property '" + key + "' on " + typeOf(base) + " '"
          + toStr(base) + "'");
    }
  }

  /** {@code Object.hasOwn(base, key)}. */
  public static boolean hasOwn(Object base, String key) {
    if (base instanceof JSObject) return ((JSObject) base).has(key);
    if (base instanceof JSArray) {
      int index = asIndex(key);
      if (index >= 0) return ((JSArray) base).hasIndex(index);
      return key.equals("length");
    }
    if (base instanceof String) {
      int index = asIndex(key);
      if (index >= 0) return index < ((String) base).length();
      return key.equals("length");
    }
    if (base instanceof JSMembers) return ((JSMembers) base).hasMember(key);
    if (base instanceof JSFunction) return key.equals("name") || key.equals("length");
    return false;
  }

  /** {@code key in base}: own and inherited properties. */
  public static boolean propertyIn(Object base, String key) {
    if (!isObjectValue(base) && !(base instanceof JSFunction)) {
      throw JSError.typeError(
          "Cannot use 'in' operator to search for '" + key + "' in " + toStr(base));
    }
    if (base instanceof JSMembers) return ((JSMembers) base).hasMember(key);
    return hasOwn(base, key);
  }

  /** {@code Object.keys(value)}. */
  public static List<String> keys(Object value) {
    if (nullish(value)) {
      throw JSError.typeError("Cannot convert undefined or null to object");
    }
    if (value instanceof JSObject) return ((JSObject) value).keys();
    if (value instanceof JSArray) {
      JSArray array = (JSArray) value;
      List<String> out = new ArrayList<>();
      for (int i = 0; i < array.length(); i++) {
        if (array.hasIndex(i)) out.add(String.valueOf(i));
      }
      return out;
    }
    if (value instanceof String) {
      List<String> out = new ArrayList<>();
      for (int i = 0; i < ((String) value).length(); i++) out.add(String.valueOf(i));
      return out;
    }
    if (value instanceof JSMembers) return ((JSMembers) value).ownKeys();
    return new ArrayList<>();
  }

  private static int asIndex(String key) {
    if (key.isEmpty() || key.length() > 10) return -1;
    for (int i = 0; i < key.length(); i++) {
      char c = key.charAt(i);
      if (c < '0' || c > '9') return -1;
    }
    if (key.length() > 1 && key.charAt(0) == '0') return -1;
    long value = Long.parseLong(key);
    return value > Integer.MAX_VALUE ? -1 : (int) value;
  }

  /** Calls a function value, with the TypeError JavaScript throws when it is not one. */
  public static Object call(Object fn, String description, Object thisArg, Object... args) {
    if (!(fn instanceof JSFunction)) {
      throw JSError.typeError(description + " is not a function");
    }
    return ((JSFunction) fn).call(thisArg, args);
  }
}
