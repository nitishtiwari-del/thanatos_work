package org.formulajs.cli;

import java.util.LinkedHashMap;
import java.util.Map;
import org.formulajs.js.JsException;

/**
 * The operations of the library: every function the reference command exposes, by the name it is
 * exported under, and by its dotted path through the members of the {@code utils} export.
 */
public final class Ops {
  private Ops() {}

  /** A function of the library, called with its arguments. */
  public interface Op {
    Object apply(Object[] args);
  }

  private static final Map<String, Op> OPERATIONS = new LinkedHashMap<>();

  /** Registers an operation under its name. */
  static void register(String name, Op op) {
    OPERATIONS.put(name, op);
  }

  /** The operation with the given name, or null. */
  public static Op get(String name) {
    return OPERATIONS.get(name);
  }

  /** The names of all the operations, in registration order. */
  public static java.util.Set<String> names() {
    return OPERATIONS.keySet();
  }

  static {
    Registry.registerAll();
  }

  /** Turns an exception into the {name, message} pair of the response. */
  public static String[] errorNameAndMessage(Throwable error) {
    if (error instanceof JsException) {
      return new String[] {((JsException) error).name, error.getMessage()};
    }
    if (error instanceof RequestError) {
      return new String[] {"RequestError", error.getMessage()};
    }
    if (error.getCause() instanceof JsException) {
      return new String[] {((JsException) error.getCause()).name, error.getCause().getMessage()};
    }
    return new String[] {"Error", String.valueOf(error.getMessage())};
  }

  /** One of the front end's request errors. */
  public static final class RequestError extends RuntimeException {
    public RequestError(String message) {
      super(message);
    }
  }
}
