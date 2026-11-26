package org.formulajs.js;

/**
 * The JavaScript {@code undefined} value. A single instance is used as a marker in the value model
 * so that "argument present but undefined" can be distinguished from "argument absent".
 */
public final class Undefined {
  public static final Undefined VALUE = new Undefined();

  private Undefined() {}

  @Override
  public String toString() {
    return "undefined";
  }
}
