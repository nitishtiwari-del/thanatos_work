// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsSet;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.ArrayList;
import java.util.List;

/**
 * The options of the parser, built the way the library's buildOptions builds them: the
 * defaults merged with the given options, their property names validated, processEntities
 * normalised, the unpaired tags collected in a set and the old stop nodes converted.
 */
public final class ParserOptions {

  /** The options after they have been built, as a JavaScript object. */
  public final JsObject options;

  private final JsSet unpairedTagsSet;

  private ParserOptions(JsObject options) {
    this.options = options;
    this.unpairedTagsSet = JsSet.of(options.get("unpairedTags"));
  }

  /** Builds the options of the parser from the given value, which may be anything. */
  public static ParserOptions build(JsValue given) {
    JsObject options = JsValue.object();
    JsObject.assignFrom(options, defaults());
    JsObject.assignFrom(options, given);
    validatePropertyNames(options);
    if (options.get("onDangerousProperty").isNull()) {
      options.set("onDangerousProperty", OptionsCallbacks.defaultOnDangerousProperty());
    }
    options.set("processEntities", normalizeProcessEntities(options.get("processEntities")));
    if (options.get("stopNodes").isArray()) {
      JsArray converted = JsValue.array();
      for (JsValue node : options.get("stopNodes").elementList()) {
        if (node.isString() && node.asString().startsWith("*.")) {
          converted.push(JsValue.of(".." + node.asString().substring(2)));
          continue;
        }
        converted.push(node);
      }
      options.set("stopNodes", converted);
    }
    return new ParserOptions(options);
  }

  /** Returns the default options of the parser. */
  public static JsObject defaults() {
    JsObject options = JsValue.object();
    options.set("preserveOrder", JsValue.FALSE);
    options.set("attributeNamePrefix", JsValue.of("@_"));
    options.set("attributesGroupName", JsValue.FALSE);
    options.set("textNodeName", JsValue.of("#text"));
    options.set("ignoreAttributes", JsValue.TRUE);
    options.set("removeNSPrefix", JsValue.FALSE);
    options.set("allowBooleanAttributes", JsValue.FALSE);
    options.set("parseTagValue", JsValue.TRUE);
    options.set("parseAttributeValue", JsValue.FALSE);
    options.set("trimValues", JsValue.TRUE);
    options.set("cdataPropName", JsValue.FALSE);
    options.set("numberParseOptions", defaultNumberParseOptions());
    options.set("tagValueProcessor", OptionsCallbacks.defaultTagValueProcessor());
    options.set("attributeValueProcessor", OptionsCallbacks.defaultAttributeValueProcessor());
    options.set("stopNodes", JsValue.array());
    options.set("alwaysCreateTextNode", JsValue.FALSE);
    options.set("isArray", OptionsCallbacks.defaultIsArray());
    options.set("commentPropName", JsValue.FALSE);
    options.set("unpairedTags", JsValue.array());
    options.set("processEntities", JsValue.TRUE);
    options.set("htmlEntities", JsValue.FALSE);
    options.set("entityDecoder", JsValue.NULL);
    options.set("ignoreDeclaration", JsValue.FALSE);
    options.set("ignorePiTags", JsValue.FALSE);
    options.set("transformTagName", JsValue.FALSE);
    options.set("transformAttributeName", JsValue.FALSE);
    options.set("updateTag", OptionsCallbacks.defaultUpdateTag());
    options.set("captureMetaData", JsValue.FALSE);
    options.set("maxNestedTags", JsValue.of(100));
    options.set("strictReservedNames", JsValue.TRUE);
    options.set("jPath", JsValue.TRUE);
    options.set("onDangerousProperty", OptionsCallbacks.defaultOnDangerousProperty());
    return options;
  }

  /** Returns the default numberParseOptions of the parser. */
  private static JsObject defaultNumberParseOptions() {
    JsObject number = JsValue.object();
    number.set("hex", JsValue.TRUE);
    number.set("leadingZeros", JsValue.TRUE);
    number.set("eNotation", JsValue.TRUE);
    number.set("unicode", JsValue.FALSE);
    return number;
  }

  /** Validates the option values that hold property names. */
  private static void validatePropertyNames(JsObject options) {
    String[] names = {"attributeNamePrefix", "attributesGroupName", "textNodeName",
        "cdataPropName", "commentPropName"};
    for (String name : names) {
      JsValue value = options.get(name);
      if (!value.truthy() || !value.isString()) {
        continue;
      }
      String normalized = JsStrings.toLowerCase(value.asString());
      boolean dangerous = false;
      for (String property : ParserUtil.DANGEROUS_PROPERTY_NAMES) {
        if (normalized.equals(JsStrings.toLowerCase(property))) {
          dangerous = true;
        }
      }
      for (String property : ParserUtil.CRITICAL_PROPERTIES) {
        if (normalized.equals(JsStrings.toLowerCase(property))) {
          dangerous = true;
        }
      }
      if (dangerous) {
        throw JsError.error("[SECURITY] Invalid " + name + ": \"" + value.asString()
            + "\" is a reserved JavaScript keyword that could cause prototype pollution");
      }
    }
  }

  /** Normalises the processEntities option into an object with limits. */
  public static JsObject normalizeProcessEntities(JsValue value) {
    JsObject normalized = JsValue.object();
    if (value.isBoolean()) {
      normalized.set("enabled", JsValue.of(value.asBoolean()));
      normalized.set("maxEntitySize", JsValue.of(10000));
      normalized.set("maxExpansionDepth", JsValue.of(10000));
      normalized.set("maxTotalExpansions", JsValue.of(Double.POSITIVE_INFINITY));
      normalized.set("maxExpandedLength", JsValue.of(100000));
      normalized.set("maxEntityCount", JsValue.of(1000));
      normalized.set("allowedTags", JsValue.NULL);
      normalized.set("tagFilter", JsValue.NULL);
      normalized.set("appliesTo", JsValue.of("all"));
      return normalized;
    }
    JsObject config = value.isObject() && !value.isArray() ? value.asObject() : null;
    if (config != null) {
      JsValue enabled = config.get("enabled");
      normalized.set("enabled", JsValue.of(!(enabled.isBoolean() && !enabled.asBoolean())));
      normalized.set("maxEntitySize", maxOr(config.get("maxEntitySize"), 10000));
      normalized.set("maxExpansionDepth", maxOr(config.get("maxExpansionDepth"), 10000));
      normalized.set("maxTotalExpansions", maxOr(config.get("maxTotalExpansions"),
          Double.POSITIVE_INFINITY));
      normalized.set("maxExpandedLength", maxOr(config.get("maxExpandedLength"), 100000));
      normalized.set("maxEntityCount", maxOr(config.get("maxEntityCount"), 1000));
      normalized.set("allowedTags", absentOrNull(config.get("allowedTags")));
      normalized.set("tagFilter", absentOrNull(config.get("tagFilter")));
      normalized.set("appliesTo", absentOr(config.get("appliesTo"), "all"));
      return normalized;
    }
    return normalizeProcessEntities(JsValue.TRUE);
  }

  /** Returns the value when it is not absent, or null otherwise. */
  private static JsValue absentOrNull(JsValue value) {
    return value.isUndefined() ? JsValue.NULL : value;
  }

  /** Returns the value when it is not absent, or the default otherwise. */
  private static JsValue absentOr(JsValue value, String fallback) {
    return value.isUndefined() ? JsValue.of(fallback) : value;
  }

  /** Returns Math.max(1, value ?? fallback) with the runtime's number conversion. */
  private static JsValue maxOr(JsValue value, double fallback) {
    double number = value.isUndefined() ? fallback : value.toNumber();
    return JsValue.of(Math.max(1, number));
  }

  /** Returns the value's type as the runtime's error message describes it. */
  private static String typeDescription(JsValue value) {
    if (value.isNumber()) {
      return "number " + JsStrings.toString(value);
    }
    if (value.isObject()) {
      return "object";
    }
    if (value.isFunction()) {
      return "function";
    }
    if (value.isBoolean()) {
      return "boolean " + JsStrings.toString(value);
    }
    return "symbol";
  }

  // ------------------------------------------------------------------
  // Typed accessors
  // ------------------------------------------------------------------

  /** Returns the value of an option. */
  public JsValue get(String name) {
    return options.get(name);
  }

  /** Returns true when the option is strictly true. */
  public boolean isTrue(String name) {
    JsValue value = options.get(name);
    return value.isBoolean() && value.asBoolean();
  }

  /** Returns true when the option is strictly false. */
  public boolean isFalse(String name) {
    JsValue value = options.get(name);
    return value.isBoolean() && !value.asBoolean();
  }

  /** Returns true when the option is truthy. */
  public boolean truthy(String name) {
    return options.get(name).truthy();
  }

  /** Returns the option's string, or null when it is not a string. */
  public String string(String name) {
    JsValue value = options.get(name);
    return value.isString() ? value.asString() : null;
  }

  /** Returns the option's number. */
  public double number(String name) {
    return options.get(name).toNumber();
  }

  /** Returns the option's function, or null when it is not callable. */
  public JsFunction function(String name) {
    JsValue value = options.get(name);
    return value.isFunction() ? value.asFunction() : null;
  }

  /** Returns the unpaired tags set of the options. */
  public JsSet unpairedTags() {
    return unpairedTagsSet;
  }

  /** Returns the textNodeName option, with the value's string conversion. */
  public String textNodeName() {
    return options.get("textNodeName").toDisplayString();
  }

  /** Returns the built options as a JavaScript object. */
  public JsObject asObject() {
    return options;
  }

  /** Returns the keys of the built options. */
  public List<String> keys() {
    return options.keys();
  }

  /** Returns the stopNodes of the options as a list of values. */
  public List<JsValue> stopNodes() {
    JsValue value = options.get("stopNodes");
    List<JsValue> nodes = new ArrayList<>();
    if (value.isArray()) {
      nodes.addAll(value.elementList());
    }
    return nodes;
  }
}
