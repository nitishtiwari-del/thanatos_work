package org.formulajs.js;

/** A JavaScript function value. */
public final class JsFunction {
  public final String name;
  public final String source;

  public JsFunction(String name, String source) {
    this.name = name;
    this.source = source;
  }
}
