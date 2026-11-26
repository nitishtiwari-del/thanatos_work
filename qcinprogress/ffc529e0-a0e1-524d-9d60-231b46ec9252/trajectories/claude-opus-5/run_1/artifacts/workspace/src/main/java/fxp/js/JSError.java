/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

/**
 * A thrown JavaScript error, with the {@code name} and {@code message} the command reports.
 */
public class JSError extends RuntimeException {

  /** The version of this class, which never changes because the errors are never serialised. */
  private static final long serialVersionUID = 1L;

  /** The error's {@code name} property. */
  private final String name;

  /**
   * Creates an error.
   *
   * @param name the error's {@code name} property
   * @param message the error's {@code message} property
   */
  public JSError(String name, String message) {
    super(message, null, false, false);
    this.name = name;
  }

  /**
   * The error's {@code name} property.
   *
   * @return the name
   */
  public String name() {
    return name;
  }

  /**
   * Creates a plain {@code Error}.
   *
   * @param message the message
   * @return the error
   */
  public static JSError error(String message) {
    return new JSError("Error", message);
  }

  /**
   * Creates a {@code TypeError}.
   *
   * @param message the message
   * @return the error
   */
  public static JSError typeError(String message) {
    return new JSError("TypeError", message);
  }

  /**
   * Creates a {@code SyntaxError}.
   *
   * @param message the message
   * @return the error
   */
  public static JSError syntaxError(String message) {
    return new JSError("SyntaxError", message);
  }

  /**
   * Creates a {@code RangeError}.
   *
   * @param message the message
   * @return the error
   */
  public static JSError rangeError(String message) {
    return new JSError("RangeError", message);
  }
}
