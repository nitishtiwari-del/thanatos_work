// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// A port of the `toposort` package (MIT, by Marcel Klehr), including its own oddities: the
// visited marks belong to node positions, not nodes, and the recursion marks the predecessor
// set only around a node with outgoing edges.
package com.jquense.yup.util;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/** Topological sorting, as the library sorts the fields of an object schema. */
public final class Toposort {
  private Toposort() {}

  /** The unique nodes of the edges, in the order the edges name them. */
  public static List<String> uniqueNodes(List<String[]> edges) {
    Set<String> nodes = new LinkedHashSet<>();
    for (String[] edge : edges) {
      nodes.add(edge[0]);
      nodes.add(edge[1]);
    }
    return new ArrayList<>(nodes);
  }

  /** toposort(nodes, edges), the package's own entry point for a known node set. */
  public static List<String> sort(List<String> nodes, List<String[]> edges) {
    int cursor = nodes.size();
    String[] sorted = new String[nodes.size()];
    boolean[] visited = new boolean[nodes.size()];
    Map<String, Set<String>> outgoingEdges = new HashMap<>();
    Map<String, Integer> nodesHash = new HashMap<>();
    for (String[] edge : edges) {
      outgoingEdges.computeIfAbsent(edge[0], k -> new LinkedHashSet<>()).add(edge[1]);
      outgoingEdges.computeIfAbsent(edge[1], k -> new LinkedHashSet<>());
    }
    for (int i = 0; i < nodes.size(); i++) nodesHash.put(nodes.get(i), i);

    for (String[] edge : edges) {
      if (!nodesHash.containsKey(edge[0]) || !nodesHash.containsKey(edge[1])) {
        throw new IllegalStateException(
            "Unknown node. There is an unknown node in the supplied edges.");
      }
    }

    int[] cursorAndVisited = new int[] {cursor};
    for (int i = nodes.size() - 1; i >= 0; i--) {
      if (!visited[i]) {
        visit(nodes.get(i), i, new HashSet<>(), nodes, sorted, visited, cursorAndVisited,
            outgoingEdges, nodesHash);
      }
    }
    List<String> result = new ArrayList<>();
    for (String node : sorted) result.add(node);
    return result;
  }

  private static void visit(
      String node,
      int index,
      Set<String> predecessors,
      List<String> nodes,
      String[] sorted,
      boolean[] visited,
      int[] cursor,
      Map<String, Set<String>> outgoingEdges,
      Map<String, Integer> nodesHash) {
    if (predecessors.contains(node)) {
      throw new IllegalStateException("Cyclic dependency, node was:" + quote(node));
    }
    if (!nodesHash.containsKey(node)) {
      throw new IllegalStateException(
          "Found unknown node. Make sure to provided all involved nodes. Unknown node:"
              + quote(node));
    }
    if (visited[index]) return;
    visited[index] = true;

    List<String> outgoing =
        new ArrayList<>(outgoingEdges.getOrDefault(node, new LinkedHashSet<>()));
    if (!outgoing.isEmpty()) {
      predecessors.add(node);
      for (int i = outgoing.size() - 1; i >= 0; i--) {
        String child = outgoing.get(i);
        visit(child, nodesHash.get(child), predecessors, nodes, sorted, visited, cursor,
            outgoingEdges, nodesHash);
      }
      predecessors.remove(node);
    }
    sorted[--cursor[0]] = node;
  }

  private static String quote(String node) {
    return "\"" + node + "\"";
  }
}
