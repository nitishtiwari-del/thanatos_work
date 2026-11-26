/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.List;
import java.util.function.UnaryOperator;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;

/** The allowed or forbidden values of a schema: a set that may hold references. */
public final class ReferenceSet implements org.yup.js.JSMembers {
  private final List<Object> items = new ArrayList<>();

  public void add(Object rawValue) {
    // A JavaScript Set keeps a negative zero as a positive one.
    Object value = Double.valueOf(-0.0).equals(rawValue) ? Double.valueOf(0.0) : rawValue;
    for (Object item : items) {
      if (sameValueZero(item, value)) return;
    }
    items.add(value);
  }

  public void delete(Object value) {
    items.removeIf(item -> sameValueZero(item, value));
  }

  /** The members, in the order they were added. */
  public List<Object> values() {
    return new ArrayList<>(items);
  }

  public int size() {
    return items.size();
  }

  public ReferenceSet clone() {
    ReferenceSet copy = new ReferenceSet();
    copy.items.addAll(items);
    return copy;
  }

  /** {@code this.merge(newItems, removeItems)}. */
  public ReferenceSet merge(ReferenceSet newItems, ReferenceSet removeItems) {
    if (newItems == null || removeItems == null) {
      throw JSError.typeError("Cannot read properties of undefined (reading 'forEach')");
    }
    ReferenceSet next = clone();
    for (Object item : newItems.items) next.add(item);
    for (Object item : removeItems.items) next.delete(item);
    return next;
  }

  /** {@code set.describe()}. */
  public JSArray describe() {
    JSArray out = new JSArray();
    for (Object item : items) {
      out.push(Reference.isRef(item) ? ((Reference) item).describe() : item);
    }
    return out;
  }

  /** {@code set.resolveAll(resolve)}. */
  public JSArray resolveAll(UnaryOperator<Object> resolve) {
    JSArray out = new JSArray();
    for (Object item : items) out.push(resolve.apply(item));
    return out;
  }

  /** {@code Array.from(set).join(', ')}, as the messages show the values. */
  public String joined() {
    return JS.joinArray(JSArray.from(items), ", ");
  }

  @Override
  public Object getMember(String key) {
    return org.yup.js.JSUndefined.VALUE;
  }

  /** The {@code SameValueZero} comparison a JavaScript Set uses. */
  private static boolean sameValueZero(Object a, Object b) {
    if (a instanceof Double && b instanceof Double) {
      double x = (Double) a;
      double y = (Double) b;
      return x == y || (Double.isNaN(x) && Double.isNaN(y));
    }
    return JS.strictEq(a, b);
  }
}
