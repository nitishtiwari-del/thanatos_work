// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * A built-in function value, standing in for the methods every JavaScript object inherits
 * and for the default callbacks of the ported library. Only their identity and truthiness
 * matter to the ported code, so the calls always return undefined.
 */
public final class JsNativeFunction extends JsFunction {

  /** The shared functions standing in for the built-in methods, keyed by name. */
  private static final Map<String, JsNativeFunction> BUILT_IN_METHODS = builtInMethods();

  private final String source;

  private JsNativeFunction(String source) {
    this.source = source;
  }

  /** Builds the shared functions of the names the built-in methods can have. */
  private static Map<String, JsNativeFunction> builtInMethods() {
    Map<String, JsNativeFunction> methods = new HashMap<>();
    for (String name : new String[] {
        "constructor", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable",
        "toString", "toLocaleString", "valueOf", "__proto__", "__defineGetter__",
        "__defineSetter__", "__lookupGetter__", "__lookupSetter__", "toFixed",
        "toPrecision", "toExponential"}) {
      methods.put(name, new JsNativeFunction("function " + name + "() { [native code] }"));
    }
    return Collections.unmodifiableMap(methods);
  }

  /** Returns the function standing in for an Object.prototype method of that name. */
  static JsValue prototypeMethod(String name) {
    JsNativeFunction shared = BUILT_IN_METHODS.get(name);
    if (shared != null) {
      return shared;
    }
    return new JsNativeFunction("function " + name + "() { [native code] }");
  }

  /** Returns the names of the properties every plain object inherits. */
  private static final List<String> OBJECT_PROTOTYPE_NAMES = List.of(
      "constructor", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable",
      "toString", "toLocaleString", "valueOf", "__proto__", "__defineGetter__",
      "__defineSetter__", "__lookupGetter__", "__lookupSetter__");

  /** Returns true when the name is a property every plain object inherits. */
  public static boolean isObjectPrototypeName(String name) {
    for (String candidate : OBJECT_PROTOTYPE_NAMES) {
      if (candidate.equals(name)) {
        return true;
      }
    }
    return false;
  }

  /** Returns the shared function standing in for an Array.prototype method. */
  static JsValue arrayPrototypeMethod(String name) {
    switch (name) {
      case "toString": case "toLocaleString": case "concat": case "join": case "pop":
      case "push": case "shift": case "unshift": case "slice": case "splice":
      case "indexOf": case "lastIndexOf": case "includes": case "find": case "findIndex":
      case "filter": case "map": case "forEach": case "every": case "some": case "reduce":
      case "at": case "copyWithin": case "entries": case "fill": case "flat": case "flatMap":
      case "keys": case "reverse": case "sort": case "values":
        return prototypeMethod(name);
      default:
        return UNDEFINED;
    }
  }

  @Override
  public JsValue call(List<JsValue> args) {
    return UNDEFINED;
  }

  @Override
  public String sourceText() {
    return source;
  }

  @Override
  public String toString() {
    return source;
  }
}
