// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.util;

import java.util.List;

/**
 * The error order of an object schema: errors sort by the first field of the shape whose path the
 * error's path mentions, and errors that mention no field of the shape come last.
 */
public final class SortByKeyOrder {
  private SortByKeyOrder() {}

  /** sortByKeyOrder(keys): the comparator the schema sorts its field errors with. */
  public static java.util.Comparator<Object> sortByKeyOrder(List<String> keys) {
    return (a, b) -> findIndex(keys, a) - findIndex(keys, b);
  }

  private static int findIndex(List<String> keys, Object error) {
    Object path = ((com.jquense.yup.ValidationError) error).path();
    for (int i = 0; i < keys.size(); i++) {
      if (path instanceof String string && string.contains(keys.get(i))) return i;
    }
    return Integer.MAX_VALUE;
  }
}
