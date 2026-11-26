// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's request context: the catalog functions and definitions a request names,
// the methods it installs, and everything they share.
package com.jquense.yup.cli;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.Json;
import com.jquense.yup.js.JsSymbol;
import com.jquense.yup.js.Undefined;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * The context one request runs in: the named catalog functions and schema definitions it declares, each built
 * once, and the methods it installs on the schema types, which are removed after it.
 */
public final class Context {
  /** The raw specs of the named functions, the request's "functions" member. */
  public final Object functionSpecs;

  /** The functions built so far, by name. */
  public final Map<String, Object> functions = new HashMap<>();

  /** The names of the functions being built, to break cycles. */
  public final Set<String> making = new HashSet<>();

  /** The raw specs of the named schemas, the request's "defs" member. */
  public final Object defSpecs;

  /** The schemas built so far, by name. */
  public final Map<String, Object> defs = new HashMap<>();

  /** The names of the definitions being built, to break cycles. */
  public final Set<String> building = new HashSet<>();

  /** The names of the methods this request installed, callable in its schema expressions. */
  public final Set<String> added = new HashSet<>();

  /** The methods this request installed, as the schema type's prototype and the method name. */
  public final List<InstalledMethod> installed = new ArrayList<>();

  /** A method this request installed on a schema type's prototype. */
  public record InstalledMethod(Methods.Proto proto, String name) {
  }

  public Context(Object functionSpecs, Object defSpecs) {
    this.functionSpecs = functionSpecs;
    this.defSpecs = defSpecs;
  }

  /** The front end's isObject: not null, an object, and not an array. */
  public static boolean isObject(Object value) {
    return value != null && value != Undefined.VALUE && Js.typeOf(value).equals("object")
        && !(value instanceof JsArray);
  }

  /** Whether the value is a plain object, as the runtime's toString tag decides. */
  public static boolean isPlainObject(Object value) {
    return Js.objectTag(value).equals("[object Object]");
  }

  /**
   * JSON.stringify of a value in a template literal, as the command quotes a name or a tag in its error
   * messages: undefined, functions and symbols stringify to undefined, which the template prints.
   */
  public static String quote(Object value) {
    if (value == Undefined.VALUE || value instanceof JsFunction || value instanceof JsSymbol) {
      return "undefined";
    }
    return Json.stringify(value);
  }
}
