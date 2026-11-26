// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from fast-xml-builder (github.com/NaturalIntelligence/fast-xml-builder), MIT licensed.

package io.github.naturalintelligence.fastxml.builder;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.IgnoreAttributes;
import io.github.naturalintelligence.fastxml.parser.OptionsCallbacks;

import java.util.ArrayList;
import java.util.List;

/**
 * The options of the builder, built the way the fast-xml-builder library builds them:
 * the defaults merged with the given options, with the old stop nodes converted and
 * the stop node patterns compiled to expressions.
 */
public final class BuilderOptions {

  /** The options after they have been built, as a JavaScript object. */
  public final JsObject options;
  private final boolean ignoreAllAttributes;
  private final int attrPrefixLen;
  private final JsFunction ignoreAttributesFn;

  private BuilderOptions(JsObject options) {
    this.options = options;
    this.ignoreAllAttributes = options.get("ignoreAttributes").isBoolean()
        && options.get("ignoreAttributes").asBoolean() || options.get("attributesGroupName")
        .truthy();
    this.attrPrefixLen = prefixLength(options.get("attributeNamePrefix"));
    this.ignoreAttributesFn = IgnoreAttributes.getIgnoreAttributesFn(
        options.get("ignoreAttributes"));
  }

  /** Returns the length a non-string prefix makes the attribute name keep, as substr does. */
  private static int prefixLength(JsValue prefix) {
    return prefix.isString() ? prefix.asString().length() : 0;
  }

  /** Builds the options of the builder from the given value, which may be anything. */
  public static BuilderOptions build(JsValue given) {
    JsObject options = JsValue.object();
    JsObject.assignFrom(options, defaults());
    JsObject.assignFrom(options, given);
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
    return new BuilderOptions(options);
  }

  /** Returns the default options of the builder. */
  public static JsObject defaults() {
    JsObject options = JsValue.object();
    options.set("attributeNamePrefix", JsValue.of("@_"));
    options.set("attributesGroupName", JsValue.FALSE);
    options.set("textNodeName", JsValue.of("#text"));
    options.set("ignoreAttributes", JsValue.TRUE);
    options.set("cdataPropName", JsValue.FALSE);
    options.set("format", JsValue.FALSE);
    options.set("indentBy", JsValue.of("  "));
    options.set("suppressEmptyNode", JsValue.FALSE);
    options.set("suppressUnpairedNode", JsValue.TRUE);
    options.set("suppressBooleanAttributes", JsValue.TRUE);
    options.set("tagValueProcessor", OptionsCallbacks.defaultTagValueProcessor());
    options.set("attributeValueProcessor", OptionsCallbacks.defaultAttributeValueProcessor());
    options.set("preserveOrder", JsValue.FALSE);
    options.set("commentPropName", JsValue.FALSE);
    options.set("unpairedTags", JsValue.array());
    JsArray entities = JsValue.array();
    entities.push(entity("&", "&amp;"));
    entities.push(entity(">", "&gt;"));
    entities.push(entity("<", "&lt;"));
    entities.push(entity("'", "&apos;"));
    entities.push(entity("\"", "&quot;"));
    options.set("entities", entities);
    options.set("processEntities", JsValue.TRUE);
    options.set("stopNodes", JsValue.array());
    options.set("oneListGroup", JsValue.FALSE);
    options.set("maxNestedTags", JsValue.of(100));
    options.set("jPath", JsValue.TRUE);
    options.set("sanitizeName", JsValue.FALSE);
    return options;
  }

  /** Builds one default entity entry of the builder. */
  private static JsObject entity(String pattern, String value) {
    JsObject entry = JsValue.object();
    entry.set("regex", JsRegExp.create(pattern, "g"));
    entry.set("val", JsValue.of(value));
    return entry;
  }

  /** Returns the value of an option. */
  public JsValue get(String name) {
    return options.get(name);
  }

  /** Returns true when the option is strictly true. */
  public boolean isTrue(String name) {
    JsValue value = options.get(name);
    return value.isBoolean() && value.asBoolean();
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

  /** Returns the textNodeName option, with the value's string conversion. */
  public String textNodeName() {
    return options.get("textNodeName").toDisplayString();
  }

  /** Returns true when the builder ignores every attribute. */
  public boolean ignoresAllAttributes() {
    return ignoreAllAttributes;
  }

  /** Returns the attribute name of a key, or null when the key is not an attribute. */
  public String isAttribute(String name) {
    if (ignoreAllAttributes) {
      return null;
    }
    String prefix = options.get("attributeNamePrefix").toDisplayString();
    JsValue textNodeName = options.get("textNodeName");
    boolean isTextNodeName = textNodeName.isString() && textNodeName.asString().equals(name);
    if (name.startsWith(prefix) && !isTextNodeName) {
      return name.substring(Math.min(attrPrefixLen, name.length()));
    }
    return null;
  }

  /** Calls the ignoreAttributes function of the options. */
  boolean ignoresAttribute(String attrName, JsValue jPath) {
    return ignoreAttributesFn.call(JsValue.of(attrName), jPath).truthy();
  }

  /** Returns the stop nodes of the options as expressions. */
  public List<Object> stopNodeExpressions() {
    List<Object> expressions = new ArrayList<>();
    JsValue stopNodes = options.get("stopNodes");
    if (stopNodes.isArray()) {
      for (JsValue node : stopNodes.elementList()) {
        if (node.isString()) {
          expressions.add(node.asString());
        } else if (node.isExpression()) {
          expressions.add(node);
        }
      }
    }
    return expressions;
  }

  /** Throws the error the runtime reports for calling a non-function option. */
  static JsValue callOrThrow(String expression, JsValue value, JsValue... args) {
    if (!value.isFunction()) {
      throw JsError.typeError(expression + " is not a function");
    }
    return value.asFunction().call(args);
  }
}
