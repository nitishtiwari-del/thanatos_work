/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.Arrays;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Set;
import org.yup.js.JSFunction;

/**
 * The methods of one schema class, and of the classes it inherits from. It stands for the
 * prototype chain of the JavaScript classes, so that {@code addMethod} can add a method to a type
 * and every schema of that type can call it.
 */
public final class Proto {
  /** The members every object inherits; {@code addMethod} refuses to replace them. */
  private static final Set<String> OBJECT_MEMBERS = new HashSet<>(Arrays.asList("constructor",
      "toString", "toLocaleString", "valueOf", "hasOwnProperty", "isPrototypeOf",
      "propertyIsEnumerable", "__proto__", "__defineGetter__", "__defineSetter__",
      "__lookupGetter__", "__lookupSetter__"));

  private final Proto parent;
  private final Map<String, JSFunction> members = new LinkedHashMap<>();
  /** Members of the prototype that a schema expression cannot call, but that do exist. */
  private final Set<String> reserved = new HashSet<>();

  public Proto(Proto parent) {
    this.parent = parent;
  }

  /** Records members that exist on the prototype beside the builder methods. */
  public void reserve(String... names) {
    reserved.addAll(Arrays.asList(names));
  }

  /** The method of a name, or null when there is none. */
  public JSFunction lookup(String name) {
    JSFunction member = members.get(name);
    if (member != null) return member;
    return parent == null ? null : parent.lookup(name);
  }

  /** {@code name in proto}. */
  public boolean has(String name) {
    if (lookup(name) != null || OBJECT_MEMBERS.contains(name) || reserved.contains(name)) {
      return true;
    }
    return parent != null && parent.has(name);
  }

  public void define(String name, JSFunction method) {
    members.put(name, method);
  }

  public void remove(String name) {
    members.remove(name);
  }
}
