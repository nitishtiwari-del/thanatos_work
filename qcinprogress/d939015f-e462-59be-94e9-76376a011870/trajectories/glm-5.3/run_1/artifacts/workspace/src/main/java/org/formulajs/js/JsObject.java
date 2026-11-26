package org.formulajs.js;

import java.util.LinkedHashMap;

/** A JavaScript object with own enumerable members, in order. */
public final class JsObject extends LinkedHashMap<String, Object> {
  /** "[object Object]" as ToPrimitive gives. */
  public String toStringValue() {
    return "[object Object]";
  }
}
