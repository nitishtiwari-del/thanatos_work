/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the @nodable/entities package (https://www.npmjs.com/package/@nodable/entities), a
 * runtime dependency of fast-xml-parser.
 */
package fxp.deps.entities;

import fxp.js.JSObject;

/**
 * The named entity maps the parser can use: the five XML entities, the common HTML ones and the
 * currency symbols.
 *
 * <p>Each accessor returns a new object, as the library spreads these maps into its own.</p>
 */
public final class Entities {

  private Entities() {
  }

  /**
   * The five entities XML defines.
   *
   * @return a new map from entity name to replacement text
   */
  public static JSObject xml() {
    JSObject map = new JSObject();
    map.put("amp", "&");
    map.put("apos", "'");
    map.put("gt", ">");
    map.put("lt", "<");
    map.put("quot", "\"");
    return map;
  }

  /**
   * The HTML entities the package counts as common.
   *
   * @return a new map from entity name to replacement text
   */
  public static JSObject commonHtml() {
    JSObject map = new JSObject();
    map.put("nbsp", "\u00a0");
    map.put("copy", "\u00a9");
    map.put("reg", "\u00ae");
    map.put("trade", "\u2122");
    map.put("mdash", "\u2014");
    map.put("ndash", "\u2013");
    map.put("hellip", "\u2026");
    map.put("laquo", "\u00ab");
    map.put("raquo", "\u00bb");
    map.put("lsquo", "\u2018");
    map.put("rsquo", "\u2019");
    map.put("ldquo", "\u201c");
    map.put("rdquo", "\u201d");
    map.put("bull", "\u2022");
    map.put("para", "\u00b6");
    map.put("sect", "\u00a7");
    map.put("deg", "\u00b0");
    map.put("frac12", "\u00bd");
    map.put("frac14", "\u00bc");
    map.put("frac34", "\u00be");
    return map;
  }

  /**
   * The currency symbol entities.
   *
   * @return a new map from entity name to replacement text
   */
  public static JSObject currency() {
    JSObject map = new JSObject();
    map.put("cent", "\u00a2");
    map.put("pound", "\u00a3");
    map.put("curren", "\u00a4");
    map.put("yen", "\u00a5");
    map.put("euro", "\u20ac");
    map.put("dollar", "$");
    map.put("fnof", "\u0192");
    map.put("inr", "\u20b9");
    map.put("af", "\u060b");
    map.put("birr", "\u1265\u122d");
    map.put("peso", "\u20b1");
    map.put("rub", "\u20bd");
    map.put("won", "\u20a9");
    map.put("yuan", "\u00a5");
    map.put("cedil", "\u00b8");
    return map;
  }
}
