// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

/**
 * A JavaScript error: an exception carrying the name and message the JavaScript original
 * throws, so the command can report the same error object in its responses.
 */
public class JsError extends RuntimeException {

  private static final long serialVersionUID = 1L;

  private final String name;

  /** Creates an error of the given kind with the given message. */
  public JsError(String name, String message) {
    super(message);
    this.name = name;
  }

  /** Creates an ordinary {@code Error} with the given message. */
  public static JsError error(String message) {
    return new JsError("Error", message);
  }

  /** Creates a {@code TypeError} with the given message. */
  public static JsError typeError(String message) {
    return new JsError("TypeError", message);
  }

  /** Creates a {@code RangeError} with the given message. */
  public static JsError rangeError(String message) {
    return new JsError("RangeError", message);
  }

  /** Creates the {@code TypeError} of reading a property of null or undefined. */
  public static JsError cannotRead(JsValue target, String name) {
    return typeError("Cannot read properties of " + target.toDisplayString()
        + " (reading '" + name + "')");
  }

  /** Creates the {@code TypeError} of writing a property of null or undefined. */
  public static JsError cannotSet(JsValue target, String name) {
    return typeError("Cannot set properties of " + target.toDisplayString()
        + " (reading '" + name + "')");
  }

  /** Creates the {@code TypeError} of deleting a property of null or undefined. */
  public static JsError cannotDelete(JsValue target, String name) {
    return typeError("Cannot delete properties of " + target.toDisplayString()
        + " (reading '" + name + "')");
  }

  /** Returns the error's name, as the JavaScript {@code error.name} property does. */
  public String getName() {
    return name;
  }

  /** Returns the error's message, as the JavaScript {@code error.message} property does. */
  public String getMessageText() {
    return getMessage();
  }
}
