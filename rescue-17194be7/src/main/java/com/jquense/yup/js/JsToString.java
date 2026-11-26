// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * A value whose prototype carries a {@code toString} of its own, which the runtime's string conversion calls
 * before it falls back to the {@code [object Object]} tag the plain objects print.
 */
public interface JsToString {
  /** The value's {@code toString()}, as the string conversion reads it. */
  String jsToString();
}
