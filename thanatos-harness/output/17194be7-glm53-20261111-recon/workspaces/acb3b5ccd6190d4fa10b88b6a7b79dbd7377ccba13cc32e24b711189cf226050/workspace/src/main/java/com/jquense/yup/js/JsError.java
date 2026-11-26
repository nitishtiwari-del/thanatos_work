// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;

/**
 * A JavaScript {@code Error} object. Errors are values here (they travel through the command's responses), and
 * throwing one is represented by {@link JsThrow}, so that a rejection can carry any value, as JavaScript does.
 */
public class JsError implements HasOwnKeys, ErrorToString {
  private final String name;
  private final String message;

  public JsError(String name, String message) {
    this.name = name;
    this.message = message;
  }

  public static JsError typeError(String message) {
    return new JsError("TypeError", message);
  }

  public static JsError rangeError(String message) {
    return new JsError("RangeError", message);
  }

  public static JsError plain(String message) {
    return new JsError("Error", message);
  }

  public String name() {
    return name;
  }

  public String message() {
    return message;
  }

  /** The Object.prototype.toString tag of this error: its name, as the runtime prints it. */
  public String tag() {
    return name == null ? "Error" : name;
  }

  /**
   * An error's own properties, message and stack, are not enumerable: {@code Object.keys} of an error is empty.
   * The members are still readable, which {@link #own} provides.
   */
  @Override
  public List<String> keys() {
    return List.of();
  }

  @Override
  public Object own(String key) {
    return switch (key) {
      case "stack" -> "Error\n    at <anonymous>";
      case "message" -> message;
      case "name" -> name == null ? "Error" : name;
      default -> Undefined.VALUE;
    };
  }

  @Override
  public String errorName() {
    return name == null ? "Error" : name;
  }

  @Override
  public Object errorRawMessage() {
    return message;
  }

  @Override
  public String toString() {
    return name + ": " + message;
  }
}
