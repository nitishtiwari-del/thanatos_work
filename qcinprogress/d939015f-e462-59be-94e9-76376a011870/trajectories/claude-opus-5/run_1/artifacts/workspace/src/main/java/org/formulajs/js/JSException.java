package org.formulajs.js;

/**
 * An error thrown by the JavaScript runtime or by library code, carrying the name and message a JavaScript engine
 * would report (for example {@code TypeError} and {@code "x.foo is not a function"}).
 */
public class JSException extends RuntimeException {
  private static final long serialVersionUID = 1L;

  private final String name;

  public JSException(String name, String message) {
    super(message, null, false, false);
    this.name = name;
  }

  public String name() {
    return name;
  }

  public static JSException typeError(String message) {
    return new JSException("TypeError", message);
  }

  public static JSException rangeError(String message) {
    return new JSException("RangeError", message);
  }

  public static JSException syntaxError(String message) {
    return new JSException("SyntaxError", message);
  }

  public static JSException error(String message) {
    return new JSException("Error", message);
  }

  /** {@code Cannot read properties of undefined (reading 'name')} and its null counterpart. */
  public static JSException cannotRead(Object base, String property) {
    String what = base == null ? "null" : "undefined";
    return typeError("Cannot read properties of " + what + " (reading '" + property + "')");
  }

  /** {@code expression is not a function}, the message V8 builds from the call expression. */
  public static JSException notAFunction(String expression) {
    return typeError(expression + " is not a function");
  }
}
