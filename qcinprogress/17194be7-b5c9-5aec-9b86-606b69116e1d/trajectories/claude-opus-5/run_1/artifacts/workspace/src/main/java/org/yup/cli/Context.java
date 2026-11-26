/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import org.yup.Proto;
import org.yup.js.JS;
import org.yup.js.JSUndefined;

/** What one request carries beside its operation: functions, definitions and methods. */
final class Context {
  final Object functionSpecs;
  final Map<String, Object> functions = new LinkedHashMap<>();
  final Set<String> making = new LinkedHashSet<>();
  final Object defSpecs;
  final Map<String, Object> defs = new LinkedHashMap<>();
  final Set<String> building = new LinkedHashSet<>();
  final Set<String> added = new LinkedHashSet<>();
  final List<Installed> installed = new ArrayList<>();

  /** A method {@code addMethod} put on a prototype, to be removed after the request. */
  static final class Installed {
    final Proto proto;
    final String name;

    Installed(Proto proto, String name) {
      this.proto = proto;
      this.name = name;
    }
  }

  private Context(Object functionSpecs, Object defSpecs) {
    this.functionSpecs = functionSpecs;
    this.defSpecs = defSpecs;
  }

  /** {@code makeContext(request)}. */
  static Context of(Object request) {
    Object functions = JS.get(request, "functions");
    if (functions != JSUndefined.VALUE && !isObject(functions)) {
      throw new RequestError("functions must be an object");
    }
    Object defs = JS.get(request, "defs");
    if (defs != JSUndefined.VALUE && !isObject(defs)) {
      throw new RequestError("defs must be an object");
    }
    return new Context(functions, defs);
  }

  /** {@code isObject(value)}: an object that is not an array. */
  static boolean isObject(Object value) {
    return !JS.nullish(value) && JS.typeOf(value).equals("object") && !JS.isArray(value);
  }
}
