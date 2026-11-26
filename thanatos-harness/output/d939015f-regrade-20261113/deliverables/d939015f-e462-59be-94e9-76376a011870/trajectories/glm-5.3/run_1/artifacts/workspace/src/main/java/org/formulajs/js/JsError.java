package org.formulajs.js;

/** A JavaScript {@code Error} object, used for the library's error values. */
public final class JsError {
  public final String name;
  public final String message;

  public JsError(String name, String message) {
    this.name = name;
    this.message = message;
  }

  public JsError(String message) {
    this("Error", message);
  }

  /** Error.prototype.toString. */
  public String toStringValue() {
    if (message.isEmpty()) {
      return name;
    }
    return name + ": " + message;
  }
}
