/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the fast-xml-builder package
 * (https://www.npmjs.com/package/fast-xml-builder), a runtime dependency of fast-xml-parser.
 */
package fxp.deps.xmlbuilder;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSFunction;
import fxp.js.regexp.JSRegExp;

/**
 * Turns the builder's {@code ignoreAttributes} option into the predicate it calls.
 *
 * <p>The option may be a predicate, a list of names and regular expressions, or anything else,
 * which keeps every attribute.</p>
 */
final class BuilderIgnoreAttributes {

  private BuilderIgnoreAttributes() {
  }

  /**
   * The predicate of an {@code ignoreAttributes} option.
   *
   * @param ignoreAttributes the option value
   * @return the predicate to call with the attribute name and the path
   */
  static JSFunction of(Object ignoreAttributes) {
    if (ignoreAttributes instanceof JSFunction function) {
      return function;
    }
    if (ignoreAttributes instanceof JSArray patterns) {
      return args -> {
        Object attrName = JSFunction.arg(args, 0);
        for (Object pattern : patterns.items()) {
          if (pattern instanceof String text && JS.strictEquals(attrName, text)) {
            return Boolean.TRUE;
          }
          if (pattern instanceof JSRegExp regexp && regexp.test(JS.toStr(attrName))) {
            return Boolean.TRUE;
          }
        }
        return null;
      };
    }
    return args -> Boolean.FALSE;
  }
}
