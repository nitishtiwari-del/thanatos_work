package org.formulajs.js;

/**
 * A JavaScript error thrown by the runtime or the library. It travels to the command, which
 * turns it into an {@code {"error":{"name":...,"message":...}}} response.
 */
public final class JsException extends RuntimeException {
  public final String name;

  public JsException(String name, String message) {
    super(message);
    this.name = name;
  }

  public static JsException type(String message) {
    return new JsException("TypeError", message);
  }

  public static JsException range(String message) {
    return new JsException("RangeError", message);
  }

  public static JsException error(String message) {
    return new JsException("Error", message);
  }
}
