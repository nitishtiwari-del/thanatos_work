// SPDX-License-Identifier-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/** The state one request runs with: its named functions, its definitions and its methods. */
final class Context {
  /** The named function specs of the request, undefined when it has none. */
  final Object functionSpecs;

  /** The functions already made, by name, so that every use is the same function. */
  final Map<String, Object> functions = new HashMap<>();

  /** The names of the functions being made, which refer to themselves. */
  final Set<String> making = new HashSet<>();

  /** The named schema expressions of the request, undefined when it has none. */
  final Object defSpecs;

  /** The schemas already built, by name, so that every use is the same schema. */
  final Map<String, Object> defs = new HashMap<>();

  /** The names of the definitions being built, which refer to themselves. */
  final Set<String> building = new HashSet<>();

  Context(Object functionSpecs, Object defSpecs) {
    this.functionSpecs = functionSpecs;
    this.defSpecs = defSpecs;
  }

  /** The names of the methods the request installed, which its schema expressions may call. */
  final Set<String> added = new HashSet<>();

  /** The prototypes the request installed methods on, with the names, to remove them after. */
  final List<Object[]> installed = new ArrayList<>();
}
