/*
 * SPDX-License-Identifier: MIT
 *
 * A port of toposort (MIT, Copyright (c) 2012 by Marcel Klehr <mklehr@gmx.net>).
 */
package org.yup.util;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import org.yup.js.JSError;
import org.yup.js.Json;

/** Topological sorting of the field dependencies of an object schema. */
public final class Toposort {
  private Toposort() {}

  /** {@code toposort.array(nodes, edges)}. */
  public static List<String> sort(List<String> nodes, List<String[]> edges) {
    int count = nodes.size();
    String[] sorted = new String[count];
    boolean[] visited = new boolean[count];
    Map<String, Set<String>> outgoing = new LinkedHashMap<>();
    Map<String, Integer> indexes = new LinkedHashMap<>();

    for (String[] edge : edges) {
      outgoing.computeIfAbsent(edge[0], key -> new LinkedHashSet<>());
      outgoing.computeIfAbsent(edge[1], key -> new LinkedHashSet<>());
      outgoing.get(edge[0]).add(edge[1]);
    }
    for (int i = 0; i < count; i++) indexes.put(nodes.get(i), i);

    for (String[] edge : edges) {
      if (!indexes.containsKey(edge[0]) || !indexes.containsKey(edge[1])) {
        throw JSError.error("Unknown node. There is an unknown node in the supplied edges.");
      }
    }

    int[] cursor = {count};
    for (int i = count - 1; i >= 0; i--) {
      if (!visited[i]) {
        visit(nodes.get(i), i, new LinkedHashSet<>(), sorted, visited, outgoing, indexes, cursor);
      }
    }
    List<String> out = new ArrayList<>(count);
    for (String node : sorted) out.add(node);
    return out;
  }

  private static void visit(String node, int index, Set<String> predecessors, String[] sorted,
      boolean[] visited, Map<String, Set<String>> outgoing, Map<String, Integer> indexes,
      int[] cursor) {
    if (predecessors.contains(node)) {
      throw JSError.error("Cyclic dependency, node was:" + Json.stringify(node));
    }
    if (!indexes.containsKey(node)) {
      throw JSError.error("Found unknown node. Make sure to provided all involved nodes. "
          + "Unknown node: " + Json.stringify(node));
    }
    if (visited[index]) return;
    visited[index] = true;

    Set<String> children = outgoing.get(node);
    List<String> list = children == null ? new ArrayList<>() : new ArrayList<>(children);
    if (!list.isEmpty()) {
      predecessors.add(node);
      for (int i = list.size() - 1; i >= 0; i--) {
        String child = list.get(i);
        visit(child, indexes.getOrDefault(child, -1), predecessors, sorted, visited, outgoing,
            indexes, cursor);
      }
      predecessors.remove(node);
    }
    sorted[--cursor[0]] = node;
  }
}
