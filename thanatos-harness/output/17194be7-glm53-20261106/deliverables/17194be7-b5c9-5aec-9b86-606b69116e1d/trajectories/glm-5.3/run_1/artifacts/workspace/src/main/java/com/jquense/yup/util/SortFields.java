// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.util;

import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.Yup;
import com.jquense.yup.js.JsObject;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/** The field order of an object schema: the fields sorted by what they depend on. */
public final class SortFields {
  private SortFields() {}

  /**
   * sortFields(fields, excludedEdges): the keys of a shape in topological order, an edge excluded
   * when it names a pair that may not constrain each other.
   */
  public static List<String> sortFields(JsObject fields, List<String[]> excludedEdges) {
    List<String[]> edges = new ArrayList<>();
    Set<String> nodes = new LinkedHashSet<>();
    Set<String> excludes = new LinkedHashSet<>();
    // The original's own default for a missing list of edges is none at all.
    for (String[] edge : excludedEdges == null ? new ArrayList<String[]>() : excludedEdges) {
      excludes.add(edge[0] + "-" + edge[1]);
    }

    for (String key : fields.keys()) {
      Object value = fields.get(key);
      nodes.add(key);
      if (Reference.isRef(value) && ((Reference) value).isSibling()) {
        addNode(((Reference) value).path(), key, nodes, excludes, edges);
      } else if (Yup.isSchema(value) && value instanceof Schema && ((Schema) value).hasDeps()) {
        for (Object dep : ((Schema) value).deps) addNode(dep instanceof String string ? string : String.valueOf(dep), key, nodes, excludes, edges);
      }
    }

    List<String> sorted = Toposort.sort(new ArrayList<>(nodes), edges);
    java.util.Collections.reverse(sorted);
    return sorted;
  }

  private static void addNode(
      String depPath,
      String key,
      Set<String> nodes,
      Set<String> excludes,
      List<String[]> edges) {
    String node = PropertyExpr.split(depPath).get(0);
    nodes.add(node);
    if (!excludes.contains(key + "-" + node)) edges.add(new String[] {key, node});
  }
}
