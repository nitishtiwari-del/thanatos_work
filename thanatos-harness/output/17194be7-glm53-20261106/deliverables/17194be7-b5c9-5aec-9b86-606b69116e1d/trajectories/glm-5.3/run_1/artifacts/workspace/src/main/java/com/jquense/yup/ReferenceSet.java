// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsObject;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/**
 * The values a schema's `oneOf` and `notOneOf` keep: an insertion-ordered set that compares values
 * the way the runtime's Set does, so that references and plain values live side by side.
 */
public final class ReferenceSet {
  private final LinkedHashSet<Object> values = new LinkedHashSet<>();

  public ReferenceSet() {}

  /** The runtime's SameValueZero, so that -0 and 0 are one value and NaN is itself. */
  private static Object normalize(Object value) {
    if (value instanceof Double d && d == 0.0) return 0.0;
    return value;
  }

  /** A wrapper whose equality and hash are SameValueZero over the wrapped value. */
  private static final class Key {
    private final Object value;

    Key(Object value) {
      this.value = normalize(value);
    }

    @Override
    public int hashCode() {
      if (value instanceof Double d) return Double.hashCode(d == 0.0 ? 0.0 : d);
      return value == null ? 0 : value.hashCode();
    }

    @Override
    public boolean equals(Object other) {
      if (!(other instanceof Key key)) return false;
      return sameValueZero(value, key.value);
    }
  }

  /** SameValueZero. */
  public static boolean sameValueZero(Object a, Object b) {
    if (a == null && b == null) return true;
    if (a == null || b == null) return false;
    if (a instanceof Double x && b instanceof Double y) {
      // Doubles compare by value, as the runtime's numbers do.
      return x.doubleValue() == y.doubleValue() || (x.isNaN() && y.isNaN());
    }
    return a == b || a.equals(b);
  }

  /** set.add(value). */
  public void add(Object value) {
    values.add(normalize(value));
  }

  /** set.delete(value). */
  public void delete(Object value) {
    values.remove(normalize(value));
  }

  /** Whether the set holds the value. */
  public boolean has(Object value) {
    return values.contains(normalize(value));
  }

  /** The values in the order they were added. */
  public List<Object> items() {
    return new ArrayList<>(values);
  }

  public int size() {
    return values.size();
  }

  /** The descriptions of the values: a reference describes itself, a value is itself. */
  public List<Object> describe() {
    List<Object> description = new ArrayList<>();
    for (Object item : values) description.add(Reference.isRef(item) ? ((Reference) item).describe() : item);
    return description;
  }

  /** Every value with the references among them resolved. */
  public List<Object> resolveAll(java.util.function.UnaryOperator<Object> resolve) {
    List<Object> result = new ArrayList<>();
    for (Object item : values) result.add(resolve.apply(item));
    return result;
  }

  /** clone(). */
  public ReferenceSet copy() {
    ReferenceSet next = new ReferenceSet();
    next.values.addAll(values);
    return next;
  }

  /** merge(newItems, removeItems). */
  public ReferenceSet merge(ReferenceSet newItems, ReferenceSet removeItems) {
    ReferenceSet next = copy();
    for (Object value : newItems.values) next.values.add(value);
    for (Object value : removeItems.values) next.values.remove(value);
    return next;
  }

  /** The values of the set, as the description of `oneOf` and `notOneOf` shows them. */
  public JsObject asDescription(String key, List<Object> description) {
    return JsObject.of(key, description);
  }

  /** Object.keys over the set, unused but for the completeness of the original. */
  public Set<Object> raw() {
    return values;
  }
}
