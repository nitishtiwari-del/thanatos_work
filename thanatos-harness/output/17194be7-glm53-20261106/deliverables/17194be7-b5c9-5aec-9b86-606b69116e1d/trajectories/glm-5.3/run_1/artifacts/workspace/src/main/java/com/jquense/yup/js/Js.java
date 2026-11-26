// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// The JavaScript value model this port computes with. Values are plain Java objects:
// undefined is null, null is {@link JsNull#NULL}, numbers are Double, strings are String,
// booleans are Boolean, and everything else is one of the small classes in this package.
package com.jquense.yup.js;

import com.jquense.yup.js.regexp.JsRegExp;
import java.util.ArrayList;
import java.util.List;

/** Helpers over JavaScript values, mirroring the runtime's own coercions and checks. */
public final class Js {
  private Js() {}

  // -------------------------------------------------------------------------------------------------------------------
  // Type tests

  /** typeof x. */
  public static String typeOf(Object value) {
    if (value == null) return "undefined";
    if (value instanceof String) return "string";
    if (value instanceof Double) return "number";
    if (value instanceof Boolean) return "boolean";
    if (value instanceof JsFunction) return "function";
    if (value == JsNull.NULL) return "object";
    if (value instanceof JsSymbol) return "symbol";
    if (value instanceof JsBigInt) return "bigint";
    return "object";
  }

  /** true for undefined (Java null) and null. */
  public static boolean nullish(Object value) {
    return value == null || value == JsNull.NULL;
  }

  /** The library's own isAbsent: value == null. */
  public static boolean isAbsent(Object value) {
    return nullish(value);
  }

  /** True when the value is a plain object: Object.prototype.toString gives [object Object]. */
  public static boolean isPlainObject(Object value) {
    return value instanceof JsObject && !isSpecialObject(value);
  }

  private static boolean isSpecialObject(Object value) {
    return value instanceof JsArray
        || value instanceof JsDate
        || value instanceof JsRegExp
        || value instanceof JsError
        || value instanceof JsFunction
        || value instanceof ValidationErrorBase;
  }

  /** The value is an object or function: typeof value === 'object' || typeof value === 'function'. */
  public static boolean isObjectLike(Object value) {
    String type = typeOf(value);
    return type.equals("object") || type.equals("function");
  }

  /** The value is an object: typeof value === 'object', functions not among them. */
  public static boolean isObjectType(Object value) {
    return value != null && value != JsNull.NULL && typeOf(value).equals("object");
  }

  /** An object in the CLI's sense: not null, an object type, and not an array. */
  public static boolean isObject(Object value) {
    return isObjectLike(value) && !(value instanceof JsArray);
  }

  /** A yup ValidationError, with or without a stack. */
  public static boolean isValidationError(Object value) {
    return value instanceof ValidationErrorBase;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Truthiness and equality

  /** ToBoolean. */
  public static boolean truthy(Object value) {
    if (nullish(value)) return false;
    if (value instanceof Boolean b) return b;
    if (value instanceof String s) return !s.isEmpty();
    if (value instanceof Double d) {
      double number = d.doubleValue(); // NaN is falsy, and -0 is 0
      return number == number && number != 0.0;
    }
    return true; // objects, functions, symbols, bigints
  }

  /** The result of x ?? y. */
  public static Object coalesce(Object value, Object fallback) {
    return nullish(value) ? fallback : value;
  }

  /** x || y. */
  public static Object or(Object value, Object fallback) {
    return truthy(value) ? value : fallback;
  }

  /** ===. */
  public static boolean strictEquals(Object a, Object b) {
    if (nullish(a) || nullish(b)) {
      return nullish(a) && nullish(b);
    }
    String ta = typeOf(a);
    String tb = typeOf(b);
    if (!ta.equals(tb)) return false;
    switch (ta) {
      case "number":
        {
          double x = (Double) a;
          double y = (Double) b;
          return x == y; // NaN !== NaN, -0 === 0
        }
      default:
        return a == b || a.equals(b);
    }
  }

  /** ==, as far as this port needs it. */
  public static boolean looseEquals(Object a, Object b) {
    String ta = typeOf(a);
    String tb = typeOf(b);
    if (ta.equals(tb)) return strictEquals(a, b);
    if (nullish(a) && nullish(b)) return true;
    if (nullish(a) || nullish(b)) return false;
    if ((ta.equals("number") && tb.equals("string")) || (ta.equals("string") && tb.equals("number"))) {
      return toNumber(a) == toNumber(b);
    }
    if (ta.equals("boolean")) return looseEquals(toNumber(a), b);
    if (tb.equals("boolean")) return looseEquals(a, toNumber(b));
    if (isObjectLike(a) && (tb.equals("number") || tb.equals("string"))) {
      return looseEquals(toPrimitive(a), b);
    }
    if (isObjectLike(b) && (ta.equals("number") || ta.equals("string"))) {
      return looseEquals(a, toPrimitive(b));
    }
    return false;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Conversions

  /** ToNumber for the shapes the library and the catalog meet. */
  public static double toNumber(Object value) {
    if (value == null) return Double.NaN;
    if (value instanceof Double d) return d;
    if (value instanceof JsNull) return 0.0;
    if (value instanceof Boolean b) return b ? 1.0 : 0.0;
    if (value instanceof String s) return JsNumber.toNumber(s);
    if (value instanceof JsSymbol) {
      throw JsError.typeError("Cannot convert a Symbol value to a number");
    }
    if (value instanceof JsBigInt) {
      throw JsError.typeError("Cannot convert a BigInt value to a number");
    }
    if (value instanceof JsDate d) return d.time();
    return JsNumber.toNumber(JsString.toStringJs(toPrimitive(value)));
  }

  /** ToPrimitive with no hint: valueOf then toString, as the runtime does for plain objects. */
  public static Object toPrimitive(Object value) {
    return toPrimitive(value, false);
  }

  /**
   * ToPrimitive with the hint: `number` reads valueOf first, which the relational operators and
   * arithmetic do, while the default reads the object's own order.
   */
  public static Object toPrimitive(Object value, boolean hintNumber) {
    if (!isObjectLike(value)) return value;
    if (value instanceof JsObject o) {
      Object valueOf = o.get("valueOf");
      if (valueOf instanceof JsFunction) {
        Object result = ((JsFunction) valueOf).call(value, new Object[0]);
        if (!isObjectLike(result)) return result;
      }
      Object toString = o.get("toString");
      if (toString instanceof JsFunction) {
        Object result = ((JsFunction) toString).call(value, new Object[0]);
        if (!isObjectLike(result)) return result;
      }
      return "[object Object]";
    }
    // The runtime's own objects carry their primitive: dates their timestamp when the hint asks
    // for a number, everything else its printed form.
    if (hintNumber && value instanceof JsDate date) return date.time();
    return JsString.toStringJs(value);
  }

  /** String(x), with the runtime's own formatting. */
  public static String stringify(Object value) {
    return JsString.toStringJs(value);
  }

  /**
   * The elements a for..of loop iterates over the value: an array's elements, a string's
   * characters, or the error the loop throws when the value is not iterable.
   */
  public static List<Object> iterate(Object value, String expression) {
    if (value instanceof JsArray array) {
      List<Object> out = new ArrayList<>();
      for (int i = 0; i < array.size(); i++) out.add(array.has(i) ? array.get(i) : null);
      return out;
    }
    if (value instanceof String string) {
      List<Object> out = new ArrayList<>();
      for (int i = 0; i < string.length(); i++) out.add(String.valueOf(string.charAt(i)));
      return out;
    }
    throw JsError.notIterable(expression);
  }

  /** The own member `key` of an object or array, undefined elsewhere. */
  public static Object ownMember(Object value, String key) {
    if (value instanceof JsObject o) return o.has(key) ? o.get(key) : null;
    if (value instanceof JsArray a) {
      int index = JsObject.arrayIndex(key);
      if (index >= 0) return a.has(index) ? a.get(index) : null;
      if (key.equals("length")) return (double) a.size();
      return a.extra(key);
    }
    if (value instanceof String s) {
      int index = JsObject.arrayIndex(key);
      if (index >= 0) return index < s.length() ? String.valueOf(s.charAt(index)) : null;
      if (key.equals("length")) return (double) s.length();
    }
    if (value instanceof JsFunction f) {
      if (key.equals("name")) return f.name();
      if (key.equals("length")) return (double) f.length();
    }
    if (value instanceof JsRegExp r) {
      if (key.equals("source")) return r.source();
      if (key.equals("flags")) return r.flags();
      if (key.equals("lastIndex")) return r.lastIndex();
    }
    return null;
  }

  /** Reading a property, as leniently as this port needs it. */
  public static Object get(Object target, String key) {
    if (nullish(target)) {
      throw JsError.typeError(
          "Cannot read properties of " + typeOf(target) + " (reading '" + key + "')");
    }
    if (target instanceof JsSymbol || target instanceof Double || target instanceof Boolean) {
      return null;
    }
    if (target instanceof JsFunction f) {
      if (key.equals("name")) return f.name();
      if (key.equals("length")) return (double) f.length();
      return null;
    }
    if (target instanceof JsRegExp r) {
      if (key.equals("source")) return r.source();
      if (key.equals("flags")) return r.flags();
      if (key.equals("lastIndex")) return r.lastIndex();
      return null;
    }
    return ownMember(target, key);
  }

  /** Whether the value is a thenable: an object with a callable `then` member. */
  public static boolean isThenable(Object value) {
    // The promise resolution only follows an object: not null, whatever typeof says about it.
    if (value == null || value == JsNull.NULL) return false;
    if (value instanceof Promise) return true;
    if (!isObjectLike(value) || value instanceof JsSymbol) return false;
    Object then = value instanceof JsObject object ? object.get("then") : ownMember(value, "then");
    return then instanceof JsFunction;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Relational comparison

  /** The ECMAScript `a < b`. */
  public static boolean lessThan(Object a, Object b) {
    return relation(a, b) == Compare.LESS;
  }

  /** The ECMAScript `a <= b`: the second is not less than the first, and they compare at all. */
  public static boolean lessOrEqual(Object a, Object b) {
    Compare order = relation(b, a);
    return order == Compare.GREATER || order == Compare.EQUAL;
  }

  /** The ECMAScript `a > b`. */
  public static boolean greaterThan(Object a, Object b) {
    return relation(b, a) == Compare.LESS;
  }

  /** The ECMAScript `a >= b`: the first is not less than the second, and they compare at all. */
  public static boolean greaterOrEqual(Object a, Object b) {
    Compare order = relation(a, b);
    return order == Compare.GREATER || order == Compare.EQUAL;
  }

  /** The four answers Abstract Relational Comparison gives. */
  private enum Compare {
    LESS,
    GREATER,
    EQUAL,
    /** Neither less, greater nor equal: every comparison with NaN and undefined. */
    NONE
  }

  /**
   * Abstract Relational Comparison of {@code a} and {@code b}: whether the first is less than the
   * second, greater than it, equal to it, or none of these.
   */
  private static Compare relation(Object a, Object b) {
    // The relational comparison reads the primitives with the number hint.
    Object x = toPrimitive(a, true);
    Object y = toPrimitive(b, true);
    if (x instanceof String xa && y instanceof String ya) {
      int order = compareStrings(xa, ya);
      return order < 0
          ? Compare.LESS
          : order > 0 ? Compare.GREATER : Compare.EQUAL;
    }
    double nx = toNumber(x);
    double ny = toNumber(y);
    if (nx != nx || ny != ny) return Compare.NONE;
    return nx < ny ? Compare.LESS : nx > ny ? Compare.GREATER : Compare.EQUAL;
  }

  /** The UTF-16 code unit comparison the runtime compares strings with. */
  private static int compareStrings(String a, String b) {
    int length = Math.min(a.length(), b.length());
    for (int i = 0; i < length; i++) {
      if (a.charAt(i) != b.charAt(i)) return a.charAt(i) < b.charAt(i) ? -1 : 1;
    }
    return Integer.compare(a.length(), b.length());
  }

  // -------------------------------------------------------------------------------------------------------------------
  // The runtime's own member calls

  /** Whether `value.toString` names a callable, as the primitives' inherited members do. */
  public static boolean hasToString(Object value) {
    if (nullish(value)) return false;
    if (value instanceof JsObject o) return get(value, "toString") instanceof JsFunction;
    return true;
  }

  /** Calls `value.toString()`, with the runtime's own behaviour for every type of value. */
  public static Object callToString(Object value) {
    if (value == null) return "undefined";
    if (value instanceof String s) return s;
    if (value instanceof Double d) return JsNumber.toString(d);
    if (value instanceof Boolean b) return b ? "true" : "false";
    if (value == JsNull.NULL) return "null";
    if (value instanceof JsSymbol symbol) return symbol.toString();
    if (value instanceof JsBigInt bigInt) return bigInt.value().toString(10);
    if (value instanceof JsRegExp r) return r.toString();
    if (value instanceof JsDate d) return d.toStringJs();
    if (value instanceof JsError error) return error.toString();
    if (value instanceof JsArray array) return JsString.toStringJs(array);
    if (value instanceof JsObject o) {
      Object toString = get(o, "toString");
      if (toString instanceof JsFunction function) {
        return function.call(o, new Object[0]);
      }
      return "[object Object]";
    }
    return JsString.toStringJs(value);
  }

  /** `value.toString ? value.toString() : value`, the pattern the library's transforms use. */
  public static Object callToStringIfAny(Object value) {
    if (nullish(value)) return value;
    if (!hasToString(value)) return value;
    return callToString(value);
  }
}
