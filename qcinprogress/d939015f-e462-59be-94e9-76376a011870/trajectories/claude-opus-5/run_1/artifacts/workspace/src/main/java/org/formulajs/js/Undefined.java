package org.formulajs.js;

/**
 * The JavaScript {@code undefined} value.
 *
 * <p>JavaScript distinguishes {@code undefined} from {@code null}; this singleton stands for the former, while a Java
 * {@code null} reference stands for the latter. Array holes read as this value too.
 */
public final class Undefined {
  public static final Undefined VALUE = new Undefined();

  private Undefined() {}

  @Override
  public String toString() {
    return "undefined";
  }
}
