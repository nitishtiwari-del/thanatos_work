// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.LinkedHashMap;
import java.util.Map;
import org.formulajs.js.JSError;

/** The error values of the library, which are JavaScript {@code Error} objects compared by identity. */
public final class Errors {
  public static final JSError NIL = new JSError("#NULL!");
  public static final JSError DIV0 = new JSError("#DIV/0!");
  public static final JSError VALUE = new JSError("#VALUE!");
  public static final JSError REF = new JSError("#REF!");
  public static final JSError NAME = new JSError("#NAME?");
  public static final JSError NUM = new JSError("#NUM!");
  public static final JSError NA = new JSError("#N/A");
  public static final JSError ERROR = new JSError("#ERROR!");
  public static final JSError DATA = new JSError("#GETTING_DATA");
  public static final JSError CALC = new JSError("#CALC!");

  /** The error values by the name they are exported under, in order. */
  public static final Map<String, JSError> ALL = new LinkedHashMap<>();

  static {
    ALL.put("nil", NIL);
    ALL.put("div0", DIV0);
    ALL.put("value", VALUE);
    ALL.put("ref", REF);
    ALL.put("name", NAME);
    ALL.put("num", NUM);
    ALL.put("na", NA);
    ALL.put("error", ERROR);
    ALL.put("data", DATA);
    ALL.put("calc", CALC);
  }

  private Errors() {}
}
