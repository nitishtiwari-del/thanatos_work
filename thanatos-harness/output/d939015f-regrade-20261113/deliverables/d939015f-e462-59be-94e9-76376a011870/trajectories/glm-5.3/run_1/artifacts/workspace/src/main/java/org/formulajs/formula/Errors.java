package org.formulajs.formula;

import java.util.LinkedHashMap;
import java.util.Map;
import org.formulajs.js.JsError;

/**
 * The library's error values (utils/error.js): {@code Error} objects that functions return and
 * tests compare against.
 */
public final class Errors {
  private Errors() {}

  public static final JsError NIL = new JsError("#NULL!");
  public static final JsError DIV0 = new JsError("#DIV/0!");
  public static final JsError VALUE = new JsError("#VALUE!");
  public static final JsError REF = new JsError("#REF!");
  public static final JsError NAME = new JsError("#NAME?");
  public static final JsError NUM = new JsError("#NUM!");
  public static final JsError NA = new JsError("#N/A");
  public static final JsError ERROR = new JsError("#ERROR!");
  public static final JsError DATA = new JsError("#GETTING_DATA");
  public static final JsError CALC = new JsError("#CALC!");

  /** utils.errors, by the message the value notation of the command uses. */
  public static final Map<String, JsError> BY_MESSAGE = new LinkedHashMap<>();

  static {
    JsError[] all = {NIL, DIV0, VALUE, REF, NAME, NUM, NA, ERROR, DATA, CALC};
    for (JsError e : all) {
      BY_MESSAGE.put(e.message, e);
    }
  }
}
