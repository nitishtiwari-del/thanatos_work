// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// A minimal dynamic value model mirroring JavaScript's value kinds, so that the ported
// library can stay as faithful to the original as possible.

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.List;

/**
 * A JavaScript value: undefined, null, boolean, number, string, object or function.
 *
 * <p>The ported library treats values dynamically, exactly as the JavaScript original does,
 * so this class provides the value operations the original relies on: property access with
 * JavaScript's prototype behaviour, truthiness, type names and conversion to strings.</p>
 */
public abstract class JsValue {

  /** JavaScript's {@code undefined} singleton. */
  public static final JsValue UNDEFINED = JsUndefined.INSTANCE;

  /** JavaScript's {@code null} singleton. */
  public static final JsValue NULL = JsNull.INSTANCE;

  /** The {@code true} value. */
  public static final JsValue TRUE = new JsBool(true);

  /** The {@code false} value. */
  public static final JsValue FALSE = new JsBool(false);

  // ------------------------------------------------------------------
  // Type predicates
  // ------------------------------------------------------------------

  /** Returns true for JavaScript's {@code undefined}. */
  public boolean isUndefined() {
    return false;
  }

  /** Returns true for JavaScript's {@code null}. */
  public boolean isNull() {
    return false;
  }

  /** Returns true for any object value, including arrays and host objects. */
  public boolean isObject() {
    return this instanceof JsObject || this instanceof JsHost;
  }

  /** Returns true for objects that are not arrays, as in the front end's {@code isObject}. */
  public boolean isPlainObject() {
    return this instanceof JsObject && !(this instanceof JsArray);
  }

  /** Returns true for JavaScript arrays. */
  public boolean isArray() {
    return this instanceof JsArray;
  }

  /** Returns true for strings. */
  public boolean isString() {
    return this instanceof JsStr;
  }

  /** Returns true for numbers. */
  public boolean isNumber() {
    return this instanceof JsNum;
  }

  /** Returns true for booleans. */
  public boolean isBoolean() {
    return this instanceof JsBool;
  }

  /** Returns true for callable values. */
  public boolean isFunction() {
    return this instanceof JsFunction;
  }

  /** Returns true for regular expressions. */
  public boolean isRegExp() {
    return this instanceof JsRegExp;
  }

  /** Returns true for path-expression-matcher expressions. */
  public boolean isExpression() {
    return this instanceof JsExpression;
  }

  /** Returns true for path matchers, mutable and read-only views alike. */
  public boolean isMatcher() {
    return this instanceof JsMatcherView;
  }

  /** Returns true for entity decoders. */
  public boolean isEntityDecoder() {
    return this instanceof JsEntityDecoder;
  }

  /** Returns true for byte arrays, the command's Uint8Array values. */
  public boolean isBytes() {
    return this instanceof JsBytes;
  }

  /** Returns the bytes of a byte array value. */
  public byte[] asBytes() {
    return this instanceof JsBytes bytes ? bytes.bytes() : null;
  }

  /** Returns true for values JavaScript's {@code typeof} reports as object or function. */
  public boolean isObjectLike() {
    return isObject() || isFunction();
  }

  // ------------------------------------------------------------------
  // Value accessors
  // ------------------------------------------------------------------

  /** Returns the string value, or null if this is not a string. */
  public String asString() {
    return null;
  }

  /** Returns the number value, or NaN if this is not a number. */
  public double asNumber() {
    return Double.NaN;
  }

  /** Returns the boolean value, or false if this is not a boolean. */
  public boolean asBoolean() {
    return false;
  }

  /** Returns this value as a plain object, or null if it is not one. */
  public JsObject asObject() {
    return this instanceof JsObject obj ? obj : null;
  }

  /** Returns this value as an array, or null if it is not one. */
  public JsArray asArray() {
    return this instanceof JsArray arr ? arr : null;
  }

  /** Returns this value as a callable, or null if it is not one. */
  public JsFunction asFunction() {
    return this instanceof JsFunction fn ? fn : null;
  }

  /** Returns this value as a host object, or null if it is not one. */
  public JsHost asHost() {
    return this instanceof JsHost host ? host : null;
  }

  // ------------------------------------------------------------------
  // Semantics
  // ------------------------------------------------------------------

  /** Returns JavaScript's {@code typeof} for this value. */
  public String typeof() {
    if (isNull()) {
      return "object";
    }
    if (isUndefined()) {
      return "undefined";
    }
    if (isBoolean()) {
      return "boolean";
    }
    if (isNumber()) {
      return "number";
    }
    if (isString()) {
      return "string";
    }
    if (isFunction()) {
      return "function";
    }
    return "object";
  }

  /** Returns true when the two values are the same, as JavaScript's strict equality does. */
  public static boolean strictEquals(JsValue left, JsValue right) {
    if (left.isString() && right.isString()) {
      return left.asString().equals(right.asString());
    }
    if (left.isNumber() && right.isNumber()) {
      return left.asNumber() == right.asNumber();
    }
    if (left.isBoolean() && right.isBoolean()) {
      return left.asBoolean() == right.asBoolean();
    }
    if (left.isUndefined() && right.isUndefined()) {
      return true;
    }
    if (left.isNull() && right.isNull()) {
      return true;
    }
    return left == right;
  }

  /** Compares the values the way the Set constructor and Map keys compare them. */
  public static boolean sameValueZero(JsValue left, JsValue right) {
    if (left.isNumber() && right.isNumber()) {
      return left.asNumber() == right.asNumber()
          || (left.asNumber() != left.asNumber() && right.asNumber() != right.asNumber());
    }
    return strictEquals(left, right);
  }

  /** Returns the {@code length} a member access on the value reads, as the runtime does. */
  public static double lengthOf(JsValue value) {
    if (value.isUndefined() || value.isNull()) {
      throw JsError.cannotRead(value, "length");
    }
    return value.get("length").toNumber();
  }

  /** Returns JavaScript's truthiness for this value. */
  public boolean truthy() {
    if (isUndefined() || isNull()) {
      return false;
    }
    if (isBoolean()) {
      return asBoolean();
    }
    if (isNumber()) {
      double number = asNumber();
      return number == number && number != 0;
    }
    if (isString()) {
      return !asString().isEmpty();
    }
    return true;
  }

  /** Returns the string JavaScript's String conversion gives for this value. */
  public String toDisplayString() {
    return toString();
  }

  /** Returns the number JavaScript's {@code Number(value)} conversion produces. */
  public double toNumber() {
    return JsNumbers.toNumber(this);
  }

  // ------------------------------------------------------------------
  // Property access
  // ------------------------------------------------------------------

  /**
   * Reads a property, following JavaScript's semantics: own properties first, then the
   * object prototype for plain objects, then undefined.
   *
   * @param name the property name
   * @return the property value, or undefined
   */
  public JsValue get(String name) {
    if (isNull() || isUndefined()) {
      throw JsError.cannotRead(this, name);
    }
    return UNDEFINED;
  }

  /** Reads an indexed property (array element). */
  public JsValue getElement(int index) {
    return get(Integer.toString(index));
  }

  /**
   * Writes a property.
   *
   * @throws JsError when this value is null or undefined
   */
  public void set(String name, JsValue value) {
    if (isNull() || isUndefined()) {
      throw JsError.cannotSet(this, name);
    }
    // Writing a property of any other primitive is a silent no-op in sloppy mode.
  }

  /**
   * Writes a property the way strict mode does.
   *
   * @throws JsError when this value is null, undefined or a primitive
   */
  public void setStrict(String name, JsValue value) {
    if (isNull() || isUndefined()) {
      throw JsError.cannotSet(this, name);
    }
    if (isNumber()) {
      throw JsError.typeError("Cannot create property '" + name + "' on number '"
          + JsNumbers.numberToString(asNumber()) + "'");
    }
    if (isString()) {
      throw JsError.typeError("Cannot create property '" + name + "' on string '"
          + asString() + "'");
    }
    if (isBoolean()) {
      throw JsError.typeError("Cannot create property '" + name + "' on boolean '"
          + (asBoolean() ? "true" : "false") + "'");
    }
    set(name, value);
  }

  /** Writes an indexed property (array element). */
  public void setElement(int index, JsValue value) {
    set(Integer.toString(index), value);
  }

  /** Deletes a property, silently ignoring impossible deletions. */
  public void delete(String name) {
    if (isNull() || isUndefined()) {
      throw JsError.cannotDelete(this, name);
    }
  }

  /** Deletes a property the way strict mode does. */
  public void deleteStrict(String name) {
    if (isNull() || isUndefined()) {
      throw JsError.typeError("Cannot convert undefined or null to object");
    }
    delete(name);
  }

  /** Returns true when the value has this own property. */
  public final boolean hasOwn(String name) {
    if (this instanceof JsObject obj) {
      return obj.containsKey(name);
    }
    if (this instanceof JsHost host) {
      return host.hasOwnProperty(name);
    }
    return false;
  }

  /** Returns the value of an own property, or undefined (no prototype lookup). */
  public JsValue getOwn(String name) {
    return get(name);
  }

  /** Returns true when the given property name is inherited from Object.prototype. */
  static boolean isObjectPrototypeName(String name) {
    return JsStrings.OBJECT_PROTOTYPE_NAMES.contains(name);
  }

  // ------------------------------------------------------------------
  // Construction helpers
  // ------------------------------------------------------------------

  /** Wraps a Java boolean. */
  public static JsValue of(boolean value) {
    return value ? TRUE : FALSE;
  }

  /** Wraps a Java double. */
  public static JsValue of(double value) {
    return JsNum.of(value);
  }

  /** Wraps a Java string. */
  public static JsValue of(String value) {
    return new JsStr(value);
  }

  /** Returns the single undefined value. */
  public static JsValue undefined() {
    return UNDEFINED;
  }

  /** Creates a plain object with JavaScript's Object.prototype as its prototype. */
  public static JsObject object() {
    return new JsObject(false);
  }

  /** Creates an object without a prototype, as {@code Object.create(null)} does. */
  public static JsObject nullProtoObject() {
    return new JsObject(true);
  }

  /** Creates an empty array. */
  public static JsArray array() {
    return new JsArray();
  }

  /** Creates an array holding the given elements. */
  public static JsArray array(List<JsValue> elements) {
    return new JsArray(elements);
  }

  /** Creates an array holding the given elements. */
  public static JsArray array(JsValue... elements) {
    JsArray arr = array();
    for (JsValue element : elements) {
      arr.push(element);
    }
    return arr;
  }

  // ------------------------------------------------------------------
  // Array conveniences
  // ------------------------------------------------------------------

  /** Returns the array length, or -1 if this value is not an array. */
  public int length() {
    JsArray arr = asArray();
    return arr != null ? arr.size() : -1;
  }

  /** Returns a mutable view of the elements, or null if this value is not an array. */
  public List<JsValue> elements() {
    JsArray arr = asArray();
    return arr != null ? arr.elements() : null;
  }

  /** Returns a fresh list of this value's elements, or an empty list when not an array. */
  public List<JsValue> elementList() {
    JsArray arr = asArray();
    return arr != null ? new ArrayList<>(arr.elements()) : new ArrayList<>();
  }

  /** Returns the string keys of this value, as {@code Object.keys} does. */
  public List<String> ownKeys() {
    if (this instanceof JsArray arr) {
      List<String> keys = new ArrayList<>(arr.size());
      for (int i = 0; i < arr.size(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (this instanceof JsObject obj) {
      return obj.keys();
    }
    return new ArrayList<>();
  }
}
