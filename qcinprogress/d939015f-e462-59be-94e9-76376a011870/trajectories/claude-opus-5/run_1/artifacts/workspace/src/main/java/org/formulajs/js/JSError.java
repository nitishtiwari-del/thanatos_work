package org.formulajs.js;

/**
 * A JavaScript {@code Error} object used as a value rather than thrown, which is how the library represents the Excel
 * error values. Instances are compared by identity, as {@code ===} does in JavaScript.
 */
public final class JSError {
  private final String name;
  private final String message;

  public JSError(String message) {
    this("Error", message);
  }

  public JSError(String name, String message) {
    this.name = name;
    this.message = message;
  }

  public String name() {
    return name;
  }

  public String message() {
    return message;
  }

  /** {@code Error.prototype.toString}. */
  @Override
  public String toString() {
    if (name.isEmpty()) {
      return message;
    }
    if (message.isEmpty()) {
      return name;
    }
    return name + ": " + message;
  }
}
