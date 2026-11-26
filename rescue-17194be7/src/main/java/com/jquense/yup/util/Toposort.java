// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from toposort by Marcel Klehr (https://github.com/marcelklehr/toposort), the topological sort the
// object schema orders its fields with.
package com.jquense.yup.util;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/** The topological sort of a graph's nodes and edges, with the dependency cycles as the original reports them. */
public final class Toposort {
  private Toposort() {}

  /** The edges of a list of pairs, as the module's default export sorts them. */
  public static List<String> sort(List<String[]> edges) {
    return toposort(uniqueNodes(edges), edges);
  }

  public static List<String> toposort(List<String> nodes, List<String[]> edges) {
    int cursor = nodes.size();
    String[] sorted = new String[cursor];
    Map<String, Set<String>> outgoingEdges = makeOutgoingEdges(edges);
    Map<String, Integer> nodesHash = makeNodesHash(nodes);

    for (String[] edge : edges) {
      if (!nodesHash.containsKey(edge[0]) || !nodesHash.containsKey(edge[1])) {
        throw com.jquense.yup.js.JsThrow.plainError(
            "Unknown node. There is an unknown node in the supplied edges.");
      }
    }

    boolean[] visited = new boolean[nodes.size()];
    for (int i = nodes.size() - 1; i >= 0; i--) {
      if (!visited[i]) {
        cursor = visit(nodes.get(i), i, new LinkedHashSet<>(), outgoingEdges, nodesHash, visited, sorted, cursor);
      }
    }

    List<String> result = new ArrayList<>(nodes.size());
    for (String node : sorted) {
      result.add(node);
    }
    return result;
  }

  private static int visit(String node, int i, Set<String> predecessors, Map<String, Set<String>> outgoingEdges,
      Map<String, Integer> nodesHash, boolean[] visited, String[] sorted, int cursor) {
    if (predecessors.contains(node)) {
      throw com.jquense.yup.js.JsThrow.plainError(
          "Cyclic dependency, node was:" + com.jquense.yup.js.Json.stringify(node));
    }
    if (!nodesHash.containsKey(node)) {
      throw com.jquense.yup.js.JsThrow.plainError(
          "Found unknown node. Make sure to provided all involved nodes. Unknown node: "
              + com.jquense.yup.js.Json.stringify(node));
    }
    if (visited[i]) {
      return cursor;
    }
    visited[i] = true;

    Set<String> raw = outgoingEdges.get(node);
    List<String> outgoing = new ArrayList<>(raw == null ? Set.of() : raw);

    if (!outgoing.isEmpty()) {
      predecessors.add(node);
      for (int index = outgoing.size() - 1; index >= 0; index--) {
        String child = outgoing.get(index);
        cursor = visit(child, nodesHash.get(child), predecessors, outgoingEdges, nodesHash, visited, sorted, cursor);
      }
      predecessors.remove(node);
    }

    cursor--;
    sorted[cursor] = node;
    return cursor;
  }

  private static List<String> uniqueNodes(List<String[]> arr) {
    Set<String> res = new LinkedHashSet<>();
    for (String[] edge : arr) {
      res.add(edge[0]);
      res.add(edge[1]);
    }
    return new ArrayList<>(res);
  }

  private static Map<String, Set<String>> makeOutgoingEdges(List<String[]> arr) {
    Map<String, Set<String>> edges = new LinkedHashMap<>();
    for (String[] edge : arr) {
      edges.computeIfAbsent(edge[0], k -> new LinkedHashSet<>());
      edges.computeIfAbsent(edge[1], k -> new LinkedHashSet<>());
      edges.get(edge[0]).add(edge[1]);
    }
    return edges;
  }

  private static Map<String, Integer> makeNodesHash(List<String> arr) {
    Map<String, Integer> res = new LinkedHashMap<>();
    for (int i = 0; i < arr.size(); i++) {
      res.put(arr.get(i), i);
    }
    return res;
  }
}
