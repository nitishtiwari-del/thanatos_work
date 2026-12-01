/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

/**
 * A callable JavaScript value.
 *
 * <p>Arguments beyond the ones the caller passes read as {@code undefined} (Java {@code null}),
 * which is what {@link #arg(Object[], int)} returns for an index that is out of range.</p>
 */
@FunctionalInterface
public interface JSFunction {

  /**
   * Calls the function.
   *
   * @param args the arguments, each a JavaScript value
   * @return the returned JavaScript value
   */
  Object call(Object... args);

  /**
   * Reads one argument of a call, {@code undefined} when the index is out of range.
   *
   * @param args the arguments of the call
   * @param index the index to read
   * @return the argument, or {@code null} for {@code undefined}
   */
  static Object arg(Object[] args, int index) {
    return index >= 0 && index < args.length ? args[index] : null;
  }
}
