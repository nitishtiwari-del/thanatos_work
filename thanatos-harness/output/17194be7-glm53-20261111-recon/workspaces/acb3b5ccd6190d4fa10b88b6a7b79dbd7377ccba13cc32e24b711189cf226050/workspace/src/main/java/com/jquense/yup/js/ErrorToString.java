// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * A value whose string form is an error's {@code toString}: the name, a colon, and the message. The library's
 * validation error shares this with the runtime's errors, because JavaScript prints both the same way.
 */
public interface ErrorToString {
  /** The error's name, never null. */
  String errorName();

  /** The error's message, undefined when it has none. */
  Object errorRawMessage();

  /** The error's toString: the name alone when the message is undefined or empty, else "name: message". */
  default String errorToString() {
    Object message = errorRawMessage();
    if (message == null || message == Undefined.VALUE) {
      return errorName();
    }
    String text = Strings.jsToString(message);
    return text.isEmpty() ? errorName() : errorName() + ": " + text;
  }
}
