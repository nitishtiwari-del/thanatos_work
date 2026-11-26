// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.List;
import java.util.Locale;

/**
 * The JavaScript value operations the library and the command use: typeof, truthiness, equality, comparisons
 * and the abstract conversions, plus member access with the inherited members the runtime provides.
 */
public final class Js {
  private Js() {}

  /** typeof. */
  public static String typeOf(Object v) {
    if (v == null) {
      return "null";
    }
    if (v == Undefined.VALUE) {
      return "undefined";
    }
    if (v instanceof String) {
      return "string";
    }
    if (v instanceof Double) {
      return "number";
    }
    if (v instanceof Boolean) {
      return "boolean";
    }
    if (v instanceof JsBigInt) {
      return "bigint";
    }
    if (v instanceof JsSymbol) {
      return "symbol";
    }
    if (v instanceof JsFunction) {
      return "function";
    }
    return "object";
  }

  /** ToBoolean. */
  public static boolean truthy(Object v) {
    if (v == null || v == Undefined.VALUE) {
      return false;
    }
    if (v instanceof Boolean b) {
      return b;
    }
    if (v instanceof Double d) {
      return d != 0 && !d.isNaN();
    }
    if (v instanceof String s) {
      return !s.isEmpty();
    }
    if (v instanceof JsBigInt big) {
      return big.value().signum() != 0;
    }
    return true;
  }

  /** SameValue for numbers, then strict equality. */
  public static boolean strictEquals(Object a, Object b) {
    if (a == null && b == null) {
      return true;
    }
    if (a == null || b == null) {
      return false;
    }
    if (a == Undefined.VALUE || b == Undefined.VALUE) {
      return a == b;
    }
    if (a instanceof Double da && b instanceof Double db) {
      return da.doubleValue() == db.doubleValue();
    }
    if (a instanceof String || b instanceof String) {
      return a instanceof String && b instanceof String && a.equals(b);
    }
    if (a instanceof Boolean || b instanceof Boolean) {
      return a instanceof Boolean && b instanceof Boolean && a.equals(b);
    }
    if (a instanceof JsBigInt || b instanceof JsBigInt) {
      return a instanceof JsBigInt && b instanceof JsBigInt && a.equals(b);
    }
    if (a instanceof JsSymbol || b instanceof JsSymbol) {
      return a == b;
    }
    return a == b;
  }

  /** IsLooselyEqual. */
  public static boolean looseEquals(Object a, Object b) {
    if (a == null && b == null) {
      return true;
    }
    if (a == null || a == Undefined.VALUE) {
      return b == null || b == Undefined.VALUE;
    }
    if (b == null || b == Undefined.VALUE) {
      return false;
    }
    String ta = typeOf(a);
    String tb = typeOf(b);
    if (ta.equals(tb)) {
      return strictEquals(a, b);
    }
    if (a instanceof Double && b instanceof JsBigInt) {
      return bigIntNumberEquals((JsBigInt) b, (Double) a);
    }
    if (b instanceof Double && a instanceof JsBigInt) {
      return bigIntNumberEquals((JsBigInt) a, (Double) b);
    }
    if (a instanceof Double || b instanceof Double) {
      double na = a instanceof Double ? (Double) a : toNumber(a);
      double nb = b instanceof Double ? (Double) b : toNumber(b);
      return na == nb;
    }
    return strictEquals(a, b);
  }

  private static boolean bigIntNumberEquals(JsBigInt big, double d) {
    if (Double.isNaN(d)) {
      return false;
    }
    if (Double.isInfinite(d)) {
      return false;
    }
    return big.value().compareTo(new java.math.BigDecimal(d).toBigInteger()) == 0;
  }

  /**
   * The abstract relational comparison, returning null when incomparable: a &lt; b is truthy(null) = false.
   */
  public static Boolean lessThan(Object a, Object b) {
    Object pa = toPrimitive(a, "number");
    Object pb = toPrimitive(b, "number");
    if (pa instanceof String sa && pb instanceof String sb) {
      return compareStrings(sa, sb) < 0 ? Boolean.TRUE : Boolean.FALSE;
    }
    double na = toNumber(pa);
    double nb = toNumber(pb);
    if (Double.isNaN(na) || Double.isNaN(nb)) {
      return null;
    }
    return na < nb;
  }

  /** The result of a &lt; b comparison: false when either side is NaN or incomparable. */
  public static boolean isLessThan(Object a, Object b) {
    return Boolean.TRUE.equals(lessThan(a, b));
  }

  /** The result of a &lt;= b: false when either side is NaN, otherwise !(b &lt; a). */
  public static boolean isLessThanOrEqual(Object a, Object b) {
    return !isLessThan(b, a);
  }

  /** The result of a &gt; b. */
  public static boolean isGreaterThan(Object a, Object b) {
    return isLessThan(b, a);
  }

  /** The result of a &gt;= b. */
  public static boolean isGreaterThanOrEqual(Object a, Object b) {
    return !isLessThan(a, b);
  }

  /** String comparison by UTF-16 code units. */
  public static int compareStrings(String a, String b) {
    int n = Math.min(a.length(), b.length());
    for (int i = 0; i < n; i++) {
      int cmp = a.charAt(i) - b.charAt(i);
      if (cmp != 0) {
        return cmp;
      }
    }
    return a.length() - b.length();
  }

  /** ToPrimitive with a hint; throws the runtime's TypeError when it cannot produce a primitive. */
  public static Object toPrimitive(Object v, String hint) {
    if (isPrimitive(v)) {
      return v;
    }
    boolean numberHint = hint.equals("number");
    String first = numberHint ? "valueOf" : "toString";
    String second = numberHint ? "toString" : "valueOf";
    Object viaFirst = callableMember(v, first);
    if (viaFirst != null) {
      Object result = callFunction(viaFirst, v, List.of());
      if (isPrimitive(result)) {
        return result;
      }
    }
    Object viaSecond = callableMember(v, second);
    if (viaSecond != null) {
      Object result = callFunction(viaSecond, v, List.of());
      if (isPrimitive(result)) {
        return result;
      }
    }
    throw JsThrow.typeError("Cannot convert object to primitive value");
  }

  /** A member that is callable, own properties first, then the inherited ones, or null. */
  public static Object callableMember(Object v, String name) {
    Object member = getMember(v, name);
    return member instanceof JsFunction ? member : null;
  }

  /** ToPrimitive for string contexts. */
  public static Object toPrimitive(Object v) {
    return toPrimitive(v, "default");
  }

  public static boolean isPrimitive(Object v) {
    return v == null || v == Undefined.VALUE || v instanceof String || v instanceof Double
        || v instanceof Boolean || v instanceof JsBigInt || v instanceof JsSymbol;
  }

  /** ToString. */
  public static String toString(Object v) {
    if (isPrimitive(v)) {
      return Strings.jsToString(v);
    }
    return Strings.jsToString(toPrimitive(v, "string"));
  }

  /** ToNumber. */
  public static double toNumber(Object v) {
    if (v == null) {
      return 0;
    }
    if (v == Undefined.VALUE) {
      return Double.NaN;
    }
    if (v instanceof Double d) {
      return d;
    }
    if (v instanceof Boolean b) {
      return b ? 1 : 0;
    }
    if (v instanceof String s) {
      return Num.toNumber(s);
    }
    if (v instanceof JsBigInt big) {
      return big.value().doubleValue();
    }
    if (v instanceof JsSymbol) {
      throw JsThrow.typeError("Cannot convert a Symbol value to a number");
    }
    if (v instanceof JsDate date) {
      return date.time();
    }
    Object prim = toPrimitive(v, "number");
    return toNumber(prim);
  }

  /** ToInt32, as the number schema's truncate uses. */
  public static double toInt32(double v) {
    if (Double.isNaN(v) || Double.isInfinite(v)) {
      return 0;
    }
    double truncated = Math.signum(v) * Math.floor(Math.abs(v));
    double mod = truncated % 4294967296d;
    double signed = mod >= 2147483648d ? mod - 4294967296d : mod;
    return signed == 0 ? 0d : signed;
  }

  /** Call a value as a function, with the runtime's TypeError when it is not one, by its call site. */
  public static Object callFunction(Object fn, Object self, List<Object> args, String site) {
    if (!(fn instanceof JsFunction f)) {
      throw JsThrow.notAFunction(site);
    }
    return f.call(self, args);
  }

  /** Call a value as a function, describing the call as a plain call of the value's own form. */
  public static Object callFunction(Object fn, Object self, List<Object> args) {
    if (!(fn instanceof JsFunction f)) {
      throw JsThrow.typeError(describeReceiver(fn) + " is not a function");
    }
    return f.call(self, args);
  }

  /**
   * The receiver description for "x is not a function" messages: the source text of the call site in the
   * library, or the value's own form for a bare call.
   */
  public static String describeReceiver(Object v) {
    return Strings.jsToString(v);
  }

  /** The loose {@code != null} check of JavaScript: neither null nor undefined. */
  public static boolean isNotNull(Object v) {
    return v != null && v != Undefined.VALUE;
  }

  /**
   * Reads a member, own properties first, then the inherited members the runtime provides for the types the
   * library can meet.
   */
  public static Object getMember(Object v, String name) {
    if (v == null) {
      throw JsThrow.typeError("Cannot read properties of null (reading '" + name + "')");
    }
    if (v == Undefined.VALUE) {
      throw JsThrow.typeError("Cannot read properties of undefined (reading '" + name + "')");
    }
    if (v instanceof HasOwnKeys has) {
      Object own = has.own(name);
      if (own != Undefined.VALUE || hasOwn(has, name)) {
        return own;
      }
    }
    return inheritedMember(v, name);
  }

  /** True when the object has the own member. */
  public static boolean hasOwn(HasOwnKeys v, String name) {
    return v.keys().contains(name);
  }

  /** Array.prototype.includes: the SameValueZero search of the array's elements. */
  public static boolean arrayIncludes(JsArray array, Object value) {
    for (int i = 0; i < array.length(); i++) {
      if (!array.hasIndex(i)) {
        continue;
      }
      if (sameValueZero(array.get(i), value)) {
        return true;
      }
    }
    return false;
  }

  /** The SameValueZero comparison: NaN equals NaN, and -0 equals 0. */
  private static boolean sameValueZero(Object a, Object b) {
    if (a instanceof Double da && b instanceof Double db) {
      if (da.isNaN() && db.isNaN()) {
        return true;
      }
      return da.doubleValue() == db.doubleValue();
    }
    return strictEquals(a, b);
  }

  /** Object.keys: the own enumerable string keys, with the runtime's TypeError for null and undefined. */
  public static java.util.List<String> objectKeys(Object value) {
    if (value == null || value == Undefined.VALUE) {
      throw JsThrow.typeError("Cannot convert undefined or null to object");
    }
    if (value instanceof String s) {
      java.util.List<String> keys = new java.util.ArrayList<>(s.length());
      for (int i = 0; i < s.length(); i++) {
        keys.add(String.valueOf(i));
      }
      return keys;
    }
    if (value instanceof HasOwnKeys has) {
      return ownKeyOrder(has.keys());
    }
    return java.util.List.of();
  }

  /**
   * The own key order of an object: the array index keys ascending first, then the other keys in the order
   * they were added, which is how the runtime enumerates an object's members.
   */
  public static java.util.List<String> ownKeyOrder(java.util.List<String> keys) {
    java.util.List<String> indices = new java.util.ArrayList<>();
    java.util.List<String> other = new java.util.ArrayList<>();
    for (String key : keys) {
      if (isArrayIndex(key)) {
        indices.add(key);
      } else {
        other.add(key);
      }
    }
    indices.sort((a, b) -> Long.compareUnsigned(Long.parseLong(a), Long.parseLong(b)));
    java.util.List<String> out = new java.util.ArrayList<>(keys.size());
    out.addAll(indices);
    out.addAll(other);
    return out;
  }

  /** Whether a key is an array index: a canonical decimal number below 2^32 - 1. */
  public static boolean isArrayIndex(String key) {
    if (key.isEmpty() || key.length() > 10) {
      return false;
    }
    if (key.length() > 1 && key.charAt(0) == '0') {
      return false;
    }
    for (int i = 0; i < key.length(); i++) {
      if (key.charAt(i) < '0' || key.charAt(i) > '9') {
        return false;
      }
    }
    return Long.parseUnsignedLong(key) < 4294967295L;
  }

  /**
   * The inherited members: toString, valueOf and friends that the library reaches, or undefined.
   */
  public static Object inheritedMember(Object v, String name) {
    // an object without a prototype inherits nothing at all
    if (v instanceof NullPrototype) {
      return Undefined.VALUE;
    }
    switch (name) {
      case "length":
        if (v instanceof String s) {
          return (double) s.length();
        }
        return Undefined.VALUE;
      case "toString":
        return builtinToString(v);
      case "valueOf":
        return builtinValueOf(v);
      case "toLowerCase": case "toUpperCase":
        // String.prototype's case functions, which the number schema's round reads of its method.
        if (v instanceof String s) {
          return name.equals("toLowerCase")
              ? (JsFunction) (self, args) -> Strings.toLowerCase(s)
              : (JsFunction) (self, args) -> Strings.toUpperCase(s);
        }
        return Undefined.VALUE;
      case "includes":
        // String.prototype.includes, which sortByKeyOrder reads of an error's path.
        if (v instanceof String s) {
          return (JsFunction) (self, args) -> Js.truthy(args.get(0))
              ? s.contains(Strings.jsToString(args.get(0))) : Boolean.FALSE;
        }
        // Array.prototype.includes, which the object schema reads of the keys pick and omit take.
        if (v instanceof JsArray array) {
          return (JsFunction) (self, args) -> arrayIncludes(array,
              args.isEmpty() ? Undefined.VALUE : args.get(0));
        }
        return Undefined.VALUE;
      case "test":
        // RegExp.prototype.test, which a test call's options object carries as its test member.
        if (v instanceof JsRegExp) {
          return (JsFunction) (self, args) -> {
            if (!(self instanceof JsRegExp receiver)) {
              // V8's test goes through exec, which names itself in the receiver it rejects
              throw JsThrow.typeError("Method RegExp.prototype.exec called on incompatible receiver #<Object>");
            }
            return receiver.test(args.isEmpty() ? Undefined.VALUE : args.get(0));
          };
        }
        return Undefined.VALUE;
      default:
        if (v instanceof String s && isIndex(name)) {
          int index = Integer.parseInt(name);
          return index >= 0 && index < s.length() ? String.valueOf(s.charAt(index)) : Undefined.VALUE;
        }
        if (v instanceof JsArray array && isIndex(name)) {
          int index = Integer.parseInt(name);
          return array.hasIndex(index) ? array.get(index) : Undefined.VALUE;
        }
        return Undefined.VALUE;
    }
  }

  private static boolean isIndex(String name) {
    if (name.isEmpty() || name.length() > 10) {
      return false;
    }
    for (int i = 0; i < name.length(); i++) {
      if (name.charAt(i) < '0' || name.charAt(i) > '9') {
        return false;
      }
    }
    return true;
  }

  /** The inherited toString member as a callable, or null when the type has none. */
  public static Object inheritedCallable(Object v, String name) {
    Object member = inheritedMember(v, name);
    return member instanceof JsFunction ? member : null;
  }

  /**
   * The toString each type inherits, dispatched on the receiver the call gets: the function's own source
   * form, and the string form of every other value, which is what its prototype's toString gives.
   */
  private static Object builtinToString(Object v) {
    return JsFunction.named("toString", (self, args) -> {
      if (self instanceof JsFunction fn) {
        // Function.prototype.toString of a native function: the native code marker.
        return "function " + fn.name() + "() { [native code] }";
      }
      return Strings.jsToString(self);
    });
  }

  private static Object builtinValueOf(Object v) {
    if (v instanceof JsDate date) {
      return (JsFunction) (self, args) -> ((JsDate) self).time();
    }
    return (JsFunction) (self, args) -> self;
  }

  /** Object.prototype.toString.call(v). */
  public static String objectTag(Object v) {
    if (v == null) {
      return "[object Null]";
    }
    if (v == Undefined.VALUE) {
      return "[object Undefined]";
    }
    if (v instanceof JsArray) {
      return "[object Array]";
    }
    if (v instanceof JsFunction) {
      return "[object Function]";
    }
    if (v instanceof JsError error) {
      return "[object " + error.tag() + "]";
    }
    if (v instanceof JsDate) {
      return "[object Date]";
    }
    if (v instanceof JsRegExp) {
      return "[object RegExp]";
    }
    if (v instanceof JsSymbol || v instanceof JsBigInt) {
      return "[object " + Strings.upperFirst(typeOf(v)) + "]";
    }
    // The stackless validation error carries the Error toString tag the original gives it.
    if (v instanceof com.jquense.yup.ValidationError) {
      return "[object Error]";
    }
    if (v instanceof String) {
      return "[object String]";
    }
    if (v instanceof Double) {
      return "[object Number]";
    }
    if (v instanceof Boolean) {
      return "[object Boolean]";
    }
    return "[object Object]";
  }

  /** Sets a member, with the runtime's TypeError when the receiver refuses, by its value and member name. */
  public static void setMember(Object v, String name, Object value) {
    if (v == null) {
      throw JsThrow.typeError("Cannot set properties of null (setting '" + name + "')");
    }
    if (v == Undefined.VALUE) {
      throw JsThrow.typeError("Cannot set properties of undefined (setting '" + name + "')");
    }
    if (v instanceof JsObject o) {
      o.set(name, value);
      return;
    }
    if (v instanceof JsArray array && isIndex(name)) {
      array.set(Integer.parseInt(name), value);
      return;
    }
    throw JsThrow.typeError("Cannot create property '" + name + "' on " + typeWord(v) + " '"
        + Strings.jsToString(v) + "'");
  }

  /** The word the runtime's property-creation error names a value's type with. */
  private static String typeWord(Object v) {
    if (v instanceof String) {
      return "string";
    }
    if (v instanceof Double) {
      return "number";
    }
    if (v instanceof Boolean) {
      return "boolean";
    }
    if (v instanceof JsSymbol) {
      return "symbol";
    }
    if (v instanceof JsBigInt) {
      return "bigint";
    }
    return "object";
  }

  /** The member access a schema object uses for its own fields, or undefined for anything else. */
  public static Object ownMember(Object v, String key) {
    if (v instanceof HasOwnKeys has && hasOwn(has, key)) {
      return has.own(key);
    }
    return Undefined.VALUE;
  }
}
