// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.List;

/** The default callbacks the parser and the builder use, as JavaScript functions. */
public final class OptionsCallbacks {

  private OptionsCallbacks() {
  }

  /** Returns the default tagValueProcessor, which returns the value it is given. */
  public static JsFunction defaultTagValueProcessor() {
    return TagValueProcessor.INSTANCE;
  }

  /** Returns the default attributeValueProcessor, which returns the value it is given. */
  public static JsFunction defaultAttributeValueProcessor() {
    return TagValueProcessor.INSTANCE;
  }

  /** Returns the default isArray callback, which is always false. */
  public static JsFunction defaultIsArray() {
    return IsArrayFalse.INSTANCE;
  }

  /** Returns the default updateTag callback, which returns the tag name it is given. */
  public static JsFunction defaultUpdateTag() {
    return UpdateTag.INSTANCE;
  }

  /** Returns the default onDangerousProperty callback, which prefixes dangerous names. */
  public static JsFunction defaultOnDangerousProperty() {
    return OnDangerousProperty.INSTANCE;
  }

  /** The default value processor: function (name, val) { return val; } */
  private static final class TagValueProcessor extends JsFunction {
    static final TagValueProcessor INSTANCE = new TagValueProcessor();

    @Override
    public JsValue call(List<JsValue> args) {
      return args.size() > 1 ? args.get(1) : JsValue.UNDEFINED;
    }

    @Override
    public String sourceText() {
      return "function (tagName, val) {\n    return val;\n  }";
    }
  }

  /** The default isArray callback: () => false. */
  private static final class IsArrayFalse extends JsFunction {
    static final IsArrayFalse INSTANCE = new IsArrayFalse();

    @Override
    public JsValue call(List<JsValue> args) {
      return JsValue.FALSE;
    }

    @Override
    public String sourceText() {
      return "() => false";
    }
  }

  /** The default updateTag callback: function (tagName, jPath, attrs) { return tagName }. */
  private static final class UpdateTag extends JsFunction {
    static final UpdateTag INSTANCE = new UpdateTag();

    @Override
    public JsValue call(List<JsValue> args) {
      return args.isEmpty() ? JsValue.UNDEFINED : args.get(0);
    }

    @Override
    public String sourceText() {
      return "function (tagName, jPath, attrs) {\n    return tagName\n  }";
    }
  }

  /** The default onDangerousProperty callback, which prefixes dangerous property names. */
  private static final class OnDangerousProperty extends JsFunction {
    static final OnDangerousProperty INSTANCE = new OnDangerousProperty();

    @Override
    public JsValue call(List<JsValue> args) {
      JsValue name = args.isEmpty() ? JsValue.UNDEFINED : args.get(0);
      if (name.isString() && ParserUtil.DANGEROUS_PROPERTY_NAMES.contains(name.asString())) {
        return JsValue.of("__" + name.asString());
      }
      return name;
    }

    @Override
    public String sourceText() {
      return "(name) => {\n    if (DANGEROUS_PROPERTY_NAMES.includes(name)) {\n"
          + "    return \"__\" + name;\n  }\n  return name;\n  }";
    }
  }
}
