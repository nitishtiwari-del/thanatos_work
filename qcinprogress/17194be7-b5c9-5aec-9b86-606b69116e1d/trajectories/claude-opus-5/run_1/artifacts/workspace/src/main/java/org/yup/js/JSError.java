/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

/**
 * A JavaScript {@code Error}. The {@code name} and the {@code message} are properties, as they are
 * in JavaScript, and a message is not always a string.
 */
public class JSError extends RuntimeException implements JSMembers {
  private static final long serialVersionUID = 1L;

  private String name;
  private Object message;
  /** Whether {@code name} was assigned to the error itself rather than inherited. */
  private boolean ownName;

  public JSError(String name, Object message) {
    super(message instanceof String ? (String) message : String.valueOf(message), null,
        false, false);
    this.name = name;
    this.message = message;
  }

  public static JSError error(String message) {
    return new JSError("Error", message);
  }

  public static JSError typeError(String message) {
    return new JSError("TypeError", message);
  }

  public static JSError rangeError(String message) {
    return new JSError("RangeError", message);
  }

  public static JSError syntaxError(String message) {
    return new JSError("SyntaxError", message);
  }

  public String jsName() {
    return name;
  }

  /** {@code error.name = name}, which makes the name an own property. */
  public void setJsName(String name) {
    this.name = name;
    this.ownName = true;
  }

  @Override
  public Object getMember(String key) {
    switch (key) {
      case "name":
        return name;
      case "message":
        return message;
      default:
        return JSUndefined.VALUE;
    }
  }

  @Override
  public java.util.List<String> ownKeys() {
    java.util.List<String> keys = new java.util.ArrayList<>();
    if (ownName) keys.add("name");
    return keys;
  }

  public Object jsMessage() {
    return message;
  }

  public void setJsMessage(Object message) {
    this.message = message;
  }

  /** Whether the value is an {@code instanceof Error} in JavaScript. */
  public boolean isNativeError() {
    return true;
  }

  /** {@code Error.prototype.toString()}. */
  public String errorToString() {
    String n = name == null ? "Error" : JS.toStr(name);
    String m = message == JSUndefined.VALUE || message == null ? "" : JS.toStr(message);
    if (m.isEmpty()) return n;
    if (n.isEmpty()) return m;
    return n + ": " + m;
  }
}
