// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.List;

/** Builds the function that decides whether an attribute name is ignored. */
public final class IgnoreAttributes {

  private IgnoreAttributes() {
  }

  /**
   * Returns the ignore function of the given ignoreAttributes option: the option itself
   * when it is callable, a function testing the patterns of an array, or one that never
   * ignores anything.
   */
  public static JsFunction getIgnoreAttributesFn(JsValue ignoreAttributes) {
    if (ignoreAttributes.isFunction()) {
      return ignoreAttributes.asFunction();
    }
    if (ignoreAttributes.isArray()) {
      List<JsValue> patterns = ignoreAttributes.elementList();
      return new PatternMatcher(patterns);
    }
    return NeverIgnore.INSTANCE;
  }

  /** The function of an array of patterns: a name matches a string or a pattern. */
  private static final class PatternMatcher extends JsFunction {
    private final List<JsValue> patterns;

    PatternMatcher(List<JsValue> patterns) {
      this.patterns = patterns;
    }

    @Override
    public JsValue call(List<JsValue> args) {
      String attrName = args.isEmpty() ? "" : args.get(0).toDisplayString();
      for (JsValue pattern : patterns) {
        if (pattern.isString() && pattern.asString().equals(attrName)) {
          return JsValue.TRUE;
        }
        if (pattern.isRegExp() && ((JsRegExp) pattern).test(attrName)) {
          return JsValue.TRUE;
        }
      }
      return JsValue.UNDEFINED;
    }

    @Override
    public String sourceText() {
      StringBuilder sb = new StringBuilder("(attrName) => {\n");
      sb.append("            for (const pattern of ignoreAttributes) {\n");
      sb.append("                if (typeof pattern === 'string' && attrName === pattern)"
          + " {\n                    return true\n                }\n");
      sb.append("                if (pattern instanceof RegExp && pattern.test(attrName))"
          + " {\n                    return true\n                }\n");
      sb.append("            }\n        }");
      return sb.toString();
    }
  }

  /** The function that never ignores an attribute. */
  private static final class NeverIgnore extends JsFunction {
    static final NeverIgnore INSTANCE = new NeverIgnore();

    @Override
    public JsValue call(List<JsValue> args) {
      return JsValue.FALSE;
    }

    @Override
    public String sourceText() {
      return "() => false";
    }
  }
}
