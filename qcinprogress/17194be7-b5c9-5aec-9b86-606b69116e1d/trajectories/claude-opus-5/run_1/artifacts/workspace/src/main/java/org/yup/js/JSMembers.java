/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.util.ArrayList;
import java.util.List;

/** A runtime value whose properties JavaScript code can read. */
public interface JSMembers {
  /** The value of a property, {@code undefined} when there is none. */
  Object getMember(String key);

  default boolean hasMember(String key) {
    return getMember(key) != JSUndefined.VALUE;
  }

  default void setMember(String key, Object value) {
    throw JSError.typeError("Cannot add property " + key + ", object is not extensible");
  }

  /** The enumerable own string-keyed properties, in property order. */
  default List<String> ownKeys() {
    return new ArrayList<>();
  }
}
