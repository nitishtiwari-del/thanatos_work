// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from fast-xml-builder (github.com/NaturalIntelligence/fast-xml-builder), MIT licensed.

package io.github.naturalintelligence.fastxml.builder;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsExpression;
import io.github.naturalintelligence.fastxml.js.JsMatcherView;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.naming.XmlNaming;
import io.github.naturalintelligence.fastxml.pathmatcher.Expression;
import io.github.naturalintelligence.fastxml.pathmatcher.Matcher;

import java.util.ArrayList;
import java.util.List;

/**
 * Builds XML text from the parser's ordered tree: each entry of the tree becomes a tag
 * with its attribute list and its nested entries, with comments, CDATA sections and
 * processing instructions at their place in the document order.
 */
final class OrderedJs2Xml {

  private OrderedJs2Xml() {
  }

  /** Builds the XML text of the ordered tree with the options. */
  static String toXml(JsValue jArray, BuilderOptions options) {
    String indentation = options.truthy("format") ? "\n" : "";
    List<Expression> stopNodeExpressions = new ArrayList<>();
    JsValue stopNodes = options.get("stopNodes");
    if (stopNodes.isArray()) {
      for (JsValue node : stopNodes.elementList()) {
        if (node.isString()) {
          stopNodeExpressions.add(new Expression(node.asString()));
        } else if (node.isExpression()) {
          stopNodeExpressions.add(((JsExpression) node).expression());
        }
      }
    }
    String xmlVersion = detectXmlVersionFromArray(jArray, options);
    Matcher matcher = new Matcher();
    return arrToStr(jArray, options, indentation, matcher, stopNodeExpressions, xmlVersion);
  }

  /** Detects the XML version of the declaration at the start of the ordered tree. */
  private static String detectXmlVersionFromArray(JsValue jArray, BuilderOptions options) {
    if (!jArray.isArray() || jArray.asArray().isEmpty()) {
      return "1.0";
    }
    JsValue first = jArray.asArray().at(0);
    if ("?xml".equals(propName(first))) {
      JsValue attrs = property(first, ":@");
      if (attrs.truthy()) {
        String versionKey = options.get("attributeNamePrefix").toDisplayString() + "version";
        JsValue version = property(attrs, versionKey);
        if (version.truthy()) {
          return version.toDisplayString();
        }
      }
    }
    return "1.0";
  }

  /** Builds one level of the ordered tree. */
  private static String arrToStr(JsValue arr, BuilderOptions options, String indentation,
      Matcher matcher, List<Expression> stopNodeExpressions, String xmlVersion) {
    String xmlStr = "";
    boolean isPreviousElementTag = false;
    JsValue maxNestedTags = options.get("maxNestedTags");
    if (maxNestedTags.truthy() && matcher.getDepth() > maxNestedTags.toNumber()) {
      throw JsError.error("Maximum nested tags exceeded");
    }
    if (!arr.isArray()) {
      if (!arr.isUndefined() && !arr.isNull()) {
        String text = arr.toDisplayString();
        return replaceEntitiesValue(JsValue.of(text), options).toDisplayString();
      }
      return "";
    }
    for (int index = 0; index < arr.asArray().size(); index++) {
      JsValue tagObj = arr.asArray().at(index);
      String rawTagName = propName(tagObj);
      if (rawTagName == null) {
        continue;
      }
      boolean isSpecialName = strictEquals(rawTagName, options.get("textNodeName"))
          || strictEquals(rawTagName, options.get("cdataPropName"))
          || strictEquals(rawTagName, options.get("commentPropName"))
          || charAt(rawTagName, 0) == '?';
      String tagName = isSpecialName ? rawTagName
          : resolveTagName(rawTagName, false, options, matcher, xmlVersion);

      JsObject attrValues = extractAttributeValues(property(tagObj, ":@"), options);
      matcher.push(JsValue.of(tagName), attrValues);
      boolean isStopNode = checkStopNode(matcher, stopNodeExpressions);

      if (strictEquals(tagName, options.get("textNodeName"))) {
        JsValue tagText = property(tagObj, rawTagName);
        if (!isStopNode) {
          tagText = BuilderOptions.callOrThrow("options.tagValueProcessor",
              options.get("tagValueProcessor"), JsValue.of(tagName), tagText);
          tagText = replaceEntitiesValue(tagText, options);
        }
        if (isPreviousElementTag) {
          xmlStr += indentation;
        }
        xmlStr += tagText.toDisplayString();
        isPreviousElementTag = false;
        matcher.pop();
        continue;
      } else if (strictEquals(tagName, options.get("cdataPropName"))) {
        if (isPreviousElementTag) {
          xmlStr += indentation;
        }
        JsValue val = textNode(property(tagObj, rawTagName), options);
        xmlStr += "<![CDATA[" + BuilderUtil.safeCdata(val) + "]]>";
        isPreviousElementTag = false;
        matcher.pop();
        continue;
      } else if (strictEquals(tagName, options.get("commentPropName"))) {
        JsValue val = textNode(property(tagObj, rawTagName), options);
        xmlStr += indentation + "<!--" + BuilderUtil.safeComment(val) + "-->";
        isPreviousElementTag = true;
        matcher.pop();
        continue;
      } else if (charAt(tagName, 0) == '?') {
        String attStr = attrToStr(property(tagObj, ":@"), options, isStopNode, matcher,
            xmlVersion);
        String tempInd = "?xml".equals(tagName) ? "" : indentation;
        xmlStr += tempInd + "<" + tagName + attStr + "?>";
        isPreviousElementTag = true;
        matcher.pop();
        continue;
      }

      String newIndentation = indentation;
      if (!newIndentation.isEmpty()) {
        newIndentation += options.get("indentBy").toDisplayString();
      }
      String attStr = attrToStr(property(tagObj, ":@"), options, isStopNode, matcher,
          xmlVersion);
      String tagStart = indentation + "<" + tagName + attStr;

      String tagValue;
      if (isStopNode) {
        tagValue = getRawContent(property(tagObj, rawTagName), options);
      } else {
        tagValue = arrToStr(property(tagObj, rawTagName), options, newIndentation, matcher,
            stopNodeExpressions, xmlVersion);
      }

      if (indexOfTag(options.get("unpairedTags"), tagName) != -1) {
        xmlStr += options.truthy("suppressUnpairedNode") ? tagStart + ">"
            : tagStart + "/>";
      } else if ((tagValue == null || tagValue.isEmpty())
          && options.truthy("suppressEmptyNode")) {
        xmlStr += tagStart + "/>";
      } else if (tagValue != null && tagValue.endsWith(">")) {
        xmlStr += tagStart + ">" + tagValue + indentation + "</" + tagName + ">";
      } else {
        xmlStr += tagStart + ">";
        if (tagValue != null && !indentation.isEmpty()
            && (tagValue.contains("/>") || tagValue.contains("</"))) {
          xmlStr += indentation + options.get("indentBy").toDisplayString() + tagValue
              + indentation;
        } else {
          xmlStr += tagValue == null ? "" : tagValue;
        }
        xmlStr += "</" + tagName + ">";
      }
      isPreviousElementTag = true;
      matcher.pop();
    }
    return xmlStr;
  }

  /** Reads the text node of a comment or CDATA entry of the ordered tree. */
  private static JsValue textNode(JsValue entry, BuilderOptions options) {
    String textNodeName = options.textNodeName();
    JsValue first = entry.isArray() && !entry.asArray().isEmpty()
        ? entry.asArray().at(0) : JsValue.UNDEFINED;
    if (first.isUndefined() || first.isNull()) {
      throw JsError.cannotRead(first, textNodeName);
    }
    return property(first, textNodeName);
  }

  /** Compares the string with the value as JavaScript's strict equality does. */
  private static boolean strictEquals(String text, JsValue value) {
    return value.isString() && value.asString().equals(text);
  }

  /** Returns the character at the position, or 0 when it is out of range. */
  private static char charAt(String text, int index) {
    return index >= 0 && index < text.length() ? text.charAt(index) : '\0';
  }

  /** Returns the length of the attribute name prefix, as substr's start takes it. */
  private static int prefixLength(BuilderOptions options) {
    JsValue prefix = options.get("attributeNamePrefix");
    return prefix.isString() ? prefix.asString().length() : 0;
  }

  /** Returns the index of the key in the unpaired tags option, as indexOf does. */
  private static int indexOfTag(JsValue unpairedTags, String key) {
    if (unpairedTags.isArray()) {
      for (int i = 0; i < unpairedTags.length(); i++) {
        JsValue member = unpairedTags.getElement(i);
        if (member.isString() && member.asString().equals(key)) {
          return i;
        }
      }
      return -1;
    }
    if (unpairedTags.isString()) {
      return unpairedTags.asString().indexOf(key);
    }
    throw JsError.typeError("options.unpairedTags.indexOf is not a function");
  }

  /** Returns the first key of the entry that is not the attribute list. */
  private static String propName(JsValue obj) {
    for (String key : keysOf(obj)) {
      if (!":@".equals(key)) {
        return key;
      }
    }
    return null;
  }

  /** Returns the keys the runtime's Object.keys returns for the value. */
  private static List<String> keysOf(JsValue value) {
    List<String> keys = new ArrayList<>();
    if (value.isUndefined() || value.isNull()) {
      throw JsError.typeError("Cannot convert undefined or null to object");
    }
    if (value.isString()) {
      for (int i = 0; i < value.asString().length(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isArray()) {
      for (int i = 0; i < value.asArray().size(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isObject()) {
      return value.asObject().keys();
    }
    return keys;
  }

  /** Returns the property of a value, as a member access does. */
  private static JsValue property(JsValue value, String name) {
    if (value.isUndefined() || value.isNull()) {
      return JsValue.UNDEFINED;
    }
    return value.get(name);
  }

  /** Extracts the attribute values of the entry, escaped, for the matcher. */
  private static JsObject extractAttributeValues(JsValue attrMap, BuilderOptions options) {
    if (!attrMap.truthy() || options.truthy("ignoreAttributes")) {
      return null;
    }
    JsObject attrValues = JsValue.object();
    boolean hasAttrs = false;
    String prefix = options.get("attributeNamePrefix").toDisplayString();
    for (String attr : keysOf(attrMap)) {
      String cleanAttrName = attr.startsWith(prefix) ? attr.substring(prefix.length()) : attr;
      attrValues.set(cleanAttrName, JsValue.of(
          BuilderUtil.escapeAttribute(property(attrMap, attr))));
      hasAttrs = true;
    }
    return hasAttrs ? attrValues : null;
  }

  /** Extracts the raw content of a stop node, without any processing. */
  private static String getRawContent(JsValue arr, BuilderOptions options) {
    if (!arr.isArray()) {
      if (!arr.isUndefined() && !arr.isNull()) {
        return arr.toDisplayString();
      }
      return "";
    }
    StringBuilder content = new StringBuilder();
    for (int index = 0; index < arr.asArray().size(); index++) {
      JsValue item = arr.asArray().at(index);
      String tagName = propName(item);
      if (tagName == null) {
        continue;
      }
      if (strictEquals(tagName, options.get("textNodeName"))) {
        content.append(property(item, tagName).toDisplayString());
      } else if (strictEquals(tagName, options.get("cdataPropName"))) {
        content.append(textNode(property(item, tagName), options).toDisplayString());
      } else if (strictEquals(tagName, options.get("commentPropName"))) {
        content.append(textNode(property(item, tagName), options).toDisplayString());
      } else if (charAt(tagName, 0) == '?') {
        continue;
      } else {
        String attStr = attrToStrRaw(property(item, ":@"), options);
        String nestedContent = getRawContent(property(item, tagName), options);
        if (nestedContent.isEmpty()) {
          content.append('<').append(tagName).append(attStr).append("/>");
        } else {
          content.append('<').append(tagName).append(attStr).append('>')
              .append(nestedContent).append("</").append(tagName).append('>');
        }
      }
    }
    return content.toString();
  }

  /** Builds the attribute string of a stop node, without entity replacement. */
  private static String attrToStrRaw(JsValue attrMap, BuilderOptions options) {
    StringBuilder attrStr = new StringBuilder();
    if (attrMap.truthy() && !options.truthy("ignoreAttributes")) {
      int prefixLength = prefixLength(options);
      for (String attr : keysOf(attrMap)) {
        String name = attr.substring(Math.min(prefixLength, attr.length()));
        JsValue attrVal = property(attrMap, attr);
        if (attrVal.isBoolean() && attrVal.asBoolean()
            && options.truthy("suppressBooleanAttributes")) {
          attrStr.append(' ').append(name);
        } else {
          attrStr.append(' ').append(name).append("=\"")
              .append(BuilderUtil.escapeAttribute(attrVal)).append('"');
        }
      }
    }
    return attrStr.toString();
  }

  /** Builds the attribute string of a tag, resolving names and processing values. */
  private static String attrToStr(JsValue attrMap, BuilderOptions options, boolean isStopNode,
      Matcher matcher, String xmlVersion) {
    StringBuilder attrStr = new StringBuilder();
    if (attrMap.truthy() && !options.truthy("ignoreAttributes")) {
      int prefixLength = prefixLength(options);
      for (String attr : keysOf(attrMap)) {
        String cleanAttrName = attr.substring(Math.min(prefixLength, attr.length()));
        String resolvedAttrName = isStopNode ? cleanAttrName
            : resolveTagName(cleanAttrName, true, options, matcher, xmlVersion);
        JsValue attrVal;
        if (isStopNode) {
          attrVal = property(attrMap, attr);
        } else {
          JsValue processed = BuilderOptions.callOrThrow("options.attributeValueProcessor",
              options.get("attributeValueProcessor"), JsValue.of(attr),
              property(attrMap, attr));
          attrVal = replaceEntitiesValue(processed, options);
        }
        if (attrVal.isBoolean() && attrVal.asBoolean()
            && options.truthy("suppressBooleanAttributes")) {
          attrStr.append(' ').append(resolvedAttrName);
        } else {
          attrStr.append(' ').append(resolvedAttrName).append("=\"")
              .append(BuilderUtil.escapeAttribute(attrVal)).append('"');
        }
      }
    }
    return attrStr.toString();
  }

  /** Resolves a tag or attribute name through the sanitizeName callback. */
  private static String resolveTagName(String name, boolean isAttribute,
      BuilderOptions options, Matcher matcher, String xmlVersion) {
    JsValue sanitizeName = options.get("sanitizeName");
    if (!sanitizeName.truthy()) {
      return name;
    }
    if (XmlNaming.qName(name, "1.1".equals(xmlVersion))) {
      return name;
    }
    JsObject context = JsValue.object();
    context.set("isAttribute", JsValue.of(isAttribute));
    context.set("matcher", JsMatcherView.of(matcher.readOnly()));
    JsValue result = BuilderOptions.callOrThrow("options.sanitizeName", sanitizeName,
        JsValue.of(name), context);
    return result.toDisplayString();
  }

  /** Returns true when the current path matches one of the stop nodes. */
  private static boolean checkStopNode(Matcher matcher, List<Expression> stopNodeExpressions) {
    if (stopNodeExpressions.isEmpty()) {
      return false;
    }
    for (Expression expression : stopNodeExpressions) {
      if (matcher.matches(expression)) {
        return true;
      }
    }
    return false;
  }

  /** Replaces the entities of a text value, as the builder's entities option asks. */
  private static JsValue replaceEntitiesValue(JsValue textValue, BuilderOptions options) {
    if (!options.truthy("processEntities") || !textValue.truthy()) {
      return textValue;
    }
    double length = lengthOf(textValue);
    if (!(length > 0)) {
      return textValue;
    }
    if (!textValue.isString()) {
      throw JsError.typeError("textValue.replace is not a function");
    }
    String text = textValue.asString();
    JsValue entities = options.get("entities");
    int count = (int) lengthOf(entities);
    for (int i = 0; i < count; i++) {
      JsValue entity = entities.getElement(i);
      JsValue regex = entity.isObject() && !entity.isArray()
          ? entity.asObject().get("regex") : JsValue.UNDEFINED;
      String replacement = (entity.isObject() && !entity.isArray()
          ? entity.asObject().get("val") : JsValue.UNDEFINED).toDisplayString();
      if (regex.isRegExp()) {
        text = ((JsRegExp) regex).replace(text, replacement);
      } else {
        text = replaceLiteral(text, regex.toDisplayString(), replacement);
      }
    }
    return JsValue.of(text);
  }

  /** Returns the length the value's length property holds, or NaN when it has none. */
  private static double lengthOf(JsValue value) {
    if (value.isString()) {
      return value.asString().length();
    }
    if (value.isArray()) {
      return value.asArray().size();
    }
    if (value.isFunction()) {
      return 0;
    }
    return Double.NaN;
  }

  /** Replaces the first occurrence of the text, as String.prototype.replace does. */
  private static String replaceLiteral(String text, String search, String replacement) {
    if (search.isEmpty()) {
      return replacement + text;
    }
    int index = text.indexOf(search);
    if (index == -1) {
      return text;
    }
    return text.substring(0, index) + replacement + text.substring(index + search.length());
  }
}
