/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlparser/OptionsBuilder.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSMap;
import fxp.js.JSNull;
import fxp.js.JSObject;
import fxp.js.JSString;
import java.util.List;

/**
 * The options of the parser: the defaults, and the normalization the parser applies to whatever
 * the caller supplied.
 */
public final class ParserOptions {

  private ParserOptions() {
  }

  /**
   * Renames a property name that is dangerous to use as a key.
   *
   * @return the default {@code onDangerousProperty} callback
   */
  private static JSFunction defaultOnDangerousProperty() {
    return args -> {
      Object name = JSFunction.arg(args, 0);
      if (includes(ParserUtil.DANGEROUS_PROPERTY_NAMES, name)) {
        return "__" + JS.toStr(name);
      }
      return name;
    };
  }

  private static boolean includes(List<String> names, Object value) {
    for (String name : names) {
      if (JS.strictEquals(name, value)) {
        return true;
      }
    }
    return false;
  }

  /**
   * The options the parser uses when the caller supplies none.
   *
   * @return a new object holding the defaults
   */
  public static JSObject defaults() {
    JSObject options = new JSObject();
    options.put("preserveOrder", Boolean.FALSE);
    options.put("attributeNamePrefix", "@_");
    options.put("attributesGroupName", Boolean.FALSE);
    options.put("textNodeName", "#text");
    options.put("ignoreAttributes", Boolean.TRUE);
    options.put("removeNSPrefix", Boolean.FALSE);
    options.put("allowBooleanAttributes", Boolean.FALSE);
    options.put("parseTagValue", Boolean.TRUE);
    options.put("parseAttributeValue", Boolean.FALSE);
    options.put("trimValues", Boolean.TRUE);
    options.put("cdataPropName", Boolean.FALSE);
    JSObject numberParseOptions = new JSObject();
    numberParseOptions.put("hex", Boolean.TRUE);
    numberParseOptions.put("leadingZeros", Boolean.TRUE);
    numberParseOptions.put("eNotation", Boolean.TRUE);
    numberParseOptions.put("unicode", Boolean.FALSE);
    options.put("numberParseOptions", numberParseOptions);
    options.put("tagValueProcessor", (JSFunction) args -> JSFunction.arg(args, 1));
    options.put("attributeValueProcessor", (JSFunction) args -> JSFunction.arg(args, 1));
    options.put("stopNodes", new JSArray());
    options.put("alwaysCreateTextNode", Boolean.FALSE);
    options.put("isArray", (JSFunction) args -> Boolean.FALSE);
    options.put("commentPropName", Boolean.FALSE);
    options.put("unpairedTags", new JSArray());
    options.put("processEntities", Boolean.TRUE);
    options.put("htmlEntities", Boolean.FALSE);
    options.put("entityDecoder", JSNull.NULL);
    options.put("ignoreDeclaration", Boolean.FALSE);
    options.put("ignorePiTags", Boolean.FALSE);
    options.put("transformTagName", Boolean.FALSE);
    options.put("transformAttributeName", Boolean.FALSE);
    options.put("updateTag", (JSFunction) args -> JSFunction.arg(args, 0));
    options.put("captureMetaData", Boolean.FALSE);
    options.put("maxNestedTags", 100.0);
    options.put("strictReservedNames", Boolean.TRUE);
    options.put("jPath", Boolean.TRUE);
    options.put("onDangerousProperty", defaultOnDangerousProperty());
    return options;
  }

  /**
   * Builds the options the parser works with.
   *
   * @param options what the caller supplied, which may be any value
   * @return the options, with the property names checked and the entity settings normalized
   */
  public static JSObject build(Object options) {
    JSObject built = JS.assign(defaults(), options);
    String[] propertyNameOptions = {"attributeNamePrefix", "attributesGroupName", "textNodeName",
        "cdataPropName", "commentPropName"};
    for (String name : propertyNameOptions) {
      Object value = built.get(name);
      if (JS.truthy(value)) {
        validatePropertyName(value, name);
      }
    }
    if (built.get("onDangerousProperty") == JSNull.NULL) {
      built.put("onDangerousProperty", defaultOnDangerousProperty());
    }
    built.put("processEntities", normalizeProcessEntities(built.get("processEntities")));
    built.put("unpairedTagsSet", iterableToSet(built.get("unpairedTags")));
    Object stopNodes = built.get("stopNodes");
    if (JS.truthy(stopNodes) && stopNodes instanceof JSArray nodes) {
      JSArray converted = new JSArray();
      for (Object node : nodes.items()) {
        if (node instanceof String text && text.startsWith("*.")) {
          converted.push(".." + text.substring(2));
        } else {
          converted.push(node);
        }
      }
      built.put("stopNodes", converted);
    }
    return built;
  }

  /**
   * Refuses a property name that could pollute an object's prototype.
   *
   * @param propertyName the name an option asks for
   * @param optionName the option that asked for it
   */
  private static void validatePropertyName(Object propertyName, String optionName) {
    if (!(propertyName instanceof String name)) {
      return;
    }
    String normalized = JSString.toLowerCase(name);
    for (String dangerous : ParserUtil.DANGEROUS_PROPERTY_NAMES) {
      if (normalized.equals(JSString.toLowerCase(dangerous))) {
        throw JSError.error("[SECURITY] Invalid " + optionName + ": \"" + name
            + "\" is a reserved JavaScript keyword that could cause prototype pollution");
      }
    }
    for (String dangerous : ParserUtil.CRITICAL_PROPERTIES) {
      if (normalized.equals(JSString.toLowerCase(dangerous))) {
        throw JSError.error("[SECURITY] Invalid " + optionName + ": \"" + name
            + "\" is a reserved JavaScript keyword that could cause prototype pollution");
      }
    }
  }

  /**
   * Normalizes the {@code processEntities} option, which may be a flag or an object of limits.
   *
   * @param value the option value
   * @return the normalized object
   */
  private static JSObject normalizeProcessEntities(Object value) {
    if (value instanceof Boolean flag) {
      JSObject config = new JSObject();
      config.put("enabled", flag);
      config.put("maxEntitySize", 10000.0);
      config.put("maxExpansionDepth", 10000.0);
      config.put("maxTotalExpansions", Double.POSITIVE_INFINITY);
      config.put("maxExpandedLength", 100000.0);
      config.put("maxEntityCount", 1000.0);
      config.put("allowedTags", JSNull.NULL);
      config.put("tagFilter", JSNull.NULL);
      config.put("appliesTo", "all");
      return config;
    }
    if (JS.isObject(value)) {
      JSObject config = new JSObject();
      config.put("enabled", !JS.strictEquals(JS.getProperty(value, "enabled"), Boolean.FALSE));
      config.put("maxEntitySize", JS.mathMax(1.0, orDefault(value, "maxEntitySize", 10000.0)));
      config.put("maxExpansionDepth",
          JS.mathMax(1.0, orDefault(value, "maxExpansionDepth", 10000.0)));
      config.put("maxTotalExpansions",
          JS.mathMax(1.0, orDefault(value, "maxTotalExpansions", Double.POSITIVE_INFINITY)));
      config.put("maxExpandedLength",
          JS.mathMax(1.0, orDefault(value, "maxExpandedLength", 100000.0)));
      config.put("maxEntityCount", JS.mathMax(1.0, orDefault(value, "maxEntityCount", 1000.0)));
      config.put("allowedTags", orDefault(value, "allowedTags", JSNull.NULL));
      config.put("tagFilter", orDefault(value, "tagFilter", JSNull.NULL));
      config.put("appliesTo", orDefault(value, "appliesTo", "all"));
      return config;
    }
    return normalizeProcessEntities(Boolean.TRUE);
  }

  /**
   * Reads a member, falling back when it is absent or null, as {@code ??} does.
   *
   * @param target the object
   * @param key the member name
   * @param fallback what to use when the member is absent or null
   * @return the member or the fallback
   */
  private static Object orDefault(Object target, String key, Object fallback) {
    Object value = JS.getProperty(target, key);
    return value == null || value == JSNull.NULL ? fallback : value;
  }

  /**
   * Builds the set of unpaired tags, as {@code new Set(iterable)} does.
   *
   * @param value the option value
   * @return the values of the set
   * @throws JSError a {@code TypeError} when the value cannot be iterated
   */
  private static JSMap iterableToSet(Object value) {
    JSMap members = new JSMap();
    if (value == null || value == JSNull.NULL) {
      return members;
    }
    if (value instanceof JSArray array) {
      for (Object item : array.items()) {
        members.set(item, Boolean.TRUE);
      }
      return members;
    }
    if (value instanceof String text) {
      int index = 0;
      while (index < text.length()) {
        int codePoint = text.codePointAt(index);
        members.set(new String(Character.toChars(codePoint)), Boolean.TRUE);
        index += Character.charCount(codePoint);
      }
      return members;
    }
    throw JSError.typeError(describe(value)
        + " is not iterable (cannot read property Symbol(Symbol.iterator))");
  }

  /**
   * Describes a value the way V8 does in the message of a {@code TypeError}.
   *
   * @param value the value
   * @return its description
   */
  private static String describe(Object value) {
    if (value instanceof Double || value instanceof Boolean) {
      return JS.typeOf(value) + " " + JS.toStr(value);
    }
    return JS.typeOf(value);
  }
}
