/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.util;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;
import org.yup.Reference;
import org.yup.ValidationError;
import org.yup.Yup;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSObject;

/** Field ordering of object schemas, and the error order it implies. */
public final class Sorting {
  private Sorting() {}

  /** Orders the errors of an object by the order of its fields. */
  public static Comparator<ValidationError> byKeyOrder(List<String> keys) {
    return (a, b) -> {
      double difference = findIndex(keys, a) - findIndex(keys, b);
      return Double.isNaN(difference) ? 0 : (int) Math.signum(difference);
    };
  }

  private static double findIndex(List<String> keys, ValidationError error) {
    Object path = error.path();
    for (int i = 0; i < keys.size(); i++) {
      if (JS.nullish(path)) return Double.POSITIVE_INFINITY;
      if (!(path instanceof String)) {
        throw JSError.typeError("err.path.includes is not a function");
      }
      if (((String) path).contains(keys.get(i))) return i;
    }
    return Double.POSITIVE_INFINITY;
  }

  /** The order in which the fields of an object schema are cast and validated. */
  public static List<String> sortFields(JSObject fields, List<String[]> excludedEdges) {
    List<String[]> edges = new ArrayList<>();
    Set<String> nodes = new LinkedHashSet<>();
    Set<String> excludes = new LinkedHashSet<>();
    for (String[] edge : excludedEdges) excludes.add(edge[0] + "-" + edge[1]);

    for (String key : fields.keys()) {
      Object value = fields.get(key);
      nodes.add(key);
      if (Reference.isRef(value) && ((Reference) value).isSibling()) {
        addNode(nodes, edges, excludes, JS.toStr(((Reference) value).path()), key);
      } else if (Yup.isSchema(value) && JS.propertyIn(value, "deps")) {
        Object deps = JS.get(value, "deps");
        if (deps instanceof JSArray) {
          for (Object dep : ((JSArray) deps).toList()) {
            addNode(nodes, edges, excludes, JS.toStr(dep), key);
          }
        }
      }
    }

    List<String> sorted = Toposort.sort(new ArrayList<>(nodes), edges);
    List<String> reversed = new ArrayList<>(sorted);
    java.util.Collections.reverse(reversed);
    return reversed;
  }

  private static void addNode(Set<String> nodes, List<String[]> edges, Set<String> excludes,
      String dependencyPath, String key) {
    String node = PropertyExpr.split(dependencyPath).get(0);
    nodes.add(node);
    if (!excludes.contains(key + "-" + node)) edges.add(new String[] {key, node});
  }
}
