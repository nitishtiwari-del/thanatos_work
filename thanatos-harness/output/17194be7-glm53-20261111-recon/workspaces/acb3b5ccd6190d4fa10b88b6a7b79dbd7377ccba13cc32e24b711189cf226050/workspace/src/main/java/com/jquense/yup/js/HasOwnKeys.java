// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.List;

/** Implemented by every value that exposes own enumerable string-keyed JavaScript properties. */
public interface HasOwnKeys {
  /** Own property names in property order (Object.keys). */
  List<String> keys();

  /** Own property value, undefined when missing. */
  Object own(String key);
}
