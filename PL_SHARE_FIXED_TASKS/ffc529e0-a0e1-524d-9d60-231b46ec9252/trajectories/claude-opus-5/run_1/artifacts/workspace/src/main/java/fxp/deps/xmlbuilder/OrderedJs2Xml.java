/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the fast-xml-builder package
 * (https://www.npmjs.com/package/fast-xml-builder), a runtime dependency of fast-xml-parser.
 */
package fxp.deps.xmlbuilder;

import fxp.deps.pathexpr.Expression;
import fxp.deps.pathexpr.Matcher;
import fxp.deps.xmlnaming.XmlNaming;
import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSNull;
import fxp.js.JSObject;
import fxp.js.JSString;
import java.util.ArrayList;
import java.util.List;

/**
 * Builds XML text from the ordered array form, the one the parser produces with
 * {@code preserveOrder}.
 *
 * <p>Each element of the array is an object with one property, named after the tag, holding the
 * children of that tag in document order, and optionally a {@code :@} property holding its
 * attributes.</p>
 */
final class OrderedJs2Xml {

  private static final String EOL = "\n";

  private OrderedJs2Xml() {
  }

  /**
   * Builds the XML text of an ordered array.
   *
   * @param array the array
   * @param options the builder options
   * @return the XML text
   */
  static String toXml(Object array, JSObject options) {
    String indentation = "";
    if (JS.truthy(options.get("format"))) {
      indentation = EOL;
    }
    List<Expression> stopNodeExpressions = new ArrayList<>();
    Object stopNodes = options.get("stopNodes");
    if (JS.truthy(stopNodes) && stopNodes instanceof JSArray nodes) {
      for (Object node : nodes.items()) {
        if (node instanceof String text) {
          stopNodeExpressions.add(new Expression(text, null));
        } else if (node instanceof Expression expression) {
          stopNodeExpressions.add(expression);
        }
      }
    }
    Object xmlVersion = detectXmlVersion(array, options);
    Matcher matcher = new Matcher();
    return arrToStr(array, options, indentation, matcher, stopNodeExpressions, xmlVersion);
  }

  /**
   * The version the {@code ?xml} declaration at the head of the array declares.
   *
   * @param array the array
   * @param options the builder options
   * @return the version, or {@code "1.0"} when there is no declaration
   */
  private static Object detectXmlVersion(Object array, JSObject options) {
    if (!JS.isArray(array) || ((JSArray) array).length() == 0) {
      return "1.0";
    }
    Object first = ((JSArray) array).get(0);
    String firstKey = propName(first);
    if ("?xml".equals(firstKey)) {
      Object attrs = JS.getProperty(first, ":@");
      if (JS.truthy(attrs)) {
        Object versionKey = JS.add(options.get("attributeNamePrefix"), "version");
        Object version = JS.getProperty(attrs, JS.toStr(versionKey));
        if (JS.truthy(version)) {
          return version;
        }
      }
    }
    return "1.0";
  }

  /**
   * Resolves a tag or attribute name through {@code sanitizeName} when it is set.
   *
   * @param name the name as the value spells it
   * @param isAttribute whether the name is an attribute's
   * @param options the builder options
   * @param matcher the matcher of the current path
   * @param xmlVersion the version the document declares
   * @return the name to write
   */
  private static Object resolveTagName(Object name, boolean isAttribute, JSObject options,
      Matcher matcher, Object xmlVersion) {
    Object sanitizeName = options.get("sanitizeName");
    if (!JS.truthy(sanitizeName)) {
      return name;
    }
    if (XmlNaming.qName(JS.toStr(name), JS.strictEquals(xmlVersion, "1.1"))) {
      return name;
    }
    JSObject context = new JSObject();
    context.put("isAttribute", isAttribute);
    context.put("matcher", matcher.readOnly());
    return JS.call(sanitizeName, "options.sanitizeName", name, context);
  }

  private static String arrToStr(Object arr, JSObject options, String indentation,
      Matcher matcher, List<Expression> stopNodeExpressions, Object xmlVersion) {
    StringBuilder xmlStr = new StringBuilder();
    boolean isPreviousElementTag = false;
    if (JS.truthy(options.get("maxNestedTags"))
        && JS.greaterThan((double) matcher.getDepth(), options.get("maxNestedTags"))) {
      throw JSError.error("Maximum nested tags exceeded");
    }
    if (!JS.isArray(arr)) {
      if (arr != null && arr != JSNull.NULL) {
        return JS.toStr(replaceEntitiesValue(JS.toStr(arr), options));
      }
      return "";
    }
    JSArray items = (JSArray) arr;
    for (int i = 0; i < items.length(); i++) {
      Object tagObj = items.get(i);
      String rawTagName = propName(tagObj);
      if (rawTagName == null) {
        continue;
      }
      boolean isSpecialName = JS.strictEquals(rawTagName, options.get("textNodeName"))
          || JS.strictEquals(rawTagName, options.get("cdataPropName"))
          || JS.strictEquals(rawTagName, options.get("commentPropName"))
          || (!rawTagName.isEmpty() && rawTagName.charAt(0) == '?');
      Object tagName = isSpecialName ? rawTagName
          : resolveTagName(rawTagName, false, options, matcher, xmlVersion);
      Object attrValues = extractAttributeValues(JS.getProperty(tagObj, ":@"), options);
      matcher.push(tagName, attrValues, null);
      boolean isStopNode = checkStopNode(matcher, stopNodeExpressions);
      if (JS.strictEquals(tagName, options.get("textNodeName"))) {
        Object tagText = JS.getProperty(tagObj, rawTagName);
        if (!isStopNode) {
          tagText = JS.call(options.get("tagValueProcessor"), "options.tagValueProcessor",
              tagName, tagText);
          tagText = replaceEntitiesValue(tagText, options);
        }
        if (isPreviousElementTag) {
          xmlStr.append(indentation);
        }
        xmlStr.append(JS.toStr(tagText));
        isPreviousElementTag = false;
        matcher.pop();
        continue;
      } else if (JS.strictEquals(tagName, options.get("cdataPropName"))) {
        if (isPreviousElementTag) {
          xmlStr.append(indentation);
        }
        Object val = JS.getProperty(JS.getProperty(JS.getProperty(tagObj, rawTagName), "0"),
            JS.toStr(options.get("textNodeName")));
        xmlStr.append("<![CDATA[").append(BuilderUtil.safeCdata(val)).append("]]>");
        isPreviousElementTag = false;
        matcher.pop();
        continue;
      } else if (JS.strictEquals(tagName, options.get("commentPropName"))) {
        Object val = JS.getProperty(JS.getProperty(JS.getProperty(tagObj, rawTagName), "0"),
            JS.toStr(options.get("textNodeName")));
        xmlStr.append(indentation).append("<!--").append(BuilderUtil.safeComment(val))
            .append("-->");
        isPreviousElementTag = true;
        matcher.pop();
        continue;
      } else if (startsWithQuestionMark(tagName)) {
        String attStr = attrToStr(JS.getProperty(tagObj, ":@"), options, isStopNode, matcher,
            xmlVersion);
        String tempInd = JS.strictEquals(tagName, "?xml") ? "" : indentation;
        xmlStr.append(tempInd).append('<').append(JS.toStr(tagName)).append(attStr).append("?>");
        isPreviousElementTag = true;
        matcher.pop();
        continue;
      }
      String newIndentation = indentation;
      if (!newIndentation.isEmpty()) {
        newIndentation = newIndentation + JS.toStr(options.get("indentBy"));
      }
      String attStr = attrToStr(JS.getProperty(tagObj, ":@"), options, isStopNode, matcher,
          xmlVersion);
      String tagStart = indentation + "<" + JS.toStr(tagName) + attStr;
      Object tagValue;
      if (isStopNode) {
        tagValue = getRawContent(JS.getProperty(tagObj, rawTagName), options);
      } else {
        tagValue = arrToStr(JS.getProperty(tagObj, rawTagName), options, newIndentation, matcher,
            stopNodeExpressions, xmlVersion);
      }
      String value = JS.toStr(tagValue);
      if (JS.indexOf(options.get("unpairedTags"), tagName, "options.unpairedTags")
          != -1) {
        if (JS.truthy(options.get("suppressUnpairedNode"))) {
          xmlStr.append(tagStart).append(">");
        } else {
          xmlStr.append(tagStart).append("/>");
        }
      } else if ((!JS.truthy(tagValue) || value.isEmpty())
          && JS.truthy(options.get("suppressEmptyNode"))) {
        xmlStr.append(tagStart).append("/>");
      } else if (JS.truthy(tagValue) && value.endsWith(">")) {
        xmlStr.append(tagStart).append('>').append(value).append(indentation).append("</")
            .append(JS.toStr(tagName)).append('>');
      } else {
        xmlStr.append(tagStart).append(">");
        if (JS.truthy(tagValue) && !indentation.isEmpty()
            && (value.contains("/>") || value.contains("</"))) {
          xmlStr.append(indentation).append(JS.toStr(options.get("indentBy"))).append(value)
              .append(indentation);
        } else {
          xmlStr.append(value);
        }
        xmlStr.append("</").append(JS.toStr(tagName)).append('>');
      }
      isPreviousElementTag = true;
      matcher.pop();
    }
    return xmlStr.toString();
  }

  /**
   * The attributes of a tag under their plain names, for the matcher to see.
   *
   * @param attrMap the attribute map
   * @param options the builder options
   * @return the attributes, or null when there are none
   */
  private static Object extractAttributeValues(Object attrMap, JSObject options) {
    if (!JS.truthy(attrMap) || JS.truthy(options.get("ignoreAttributes"))) {
      return null;
    }
    JSObject attrValues = new JSObject();
    boolean hasAttrs = false;
    String prefix = JS.toStr(options.get("attributeNamePrefix"));
    for (String attr : JS.keys(attrMap)) {
      String cleanAttrName = attr.startsWith(prefix) ? JSString.substr(attr, prefix.length())
          : attr;
      attrValues.put(cleanAttrName, BuilderUtil.escapeAttribute(JS.getProperty(attrMap, attr)));
      hasAttrs = true;
    }
    return hasAttrs ? attrValues : null;
  }

  /**
   * The content of a stop node, written without any processing.
   *
   * @param arr the children of the stop node
   * @param options the builder options
   * @return the raw content
   */
  private static String getRawContent(Object arr, JSObject options) {
    if (!JS.isArray(arr)) {
      if (arr != null && arr != JSNull.NULL) {
        return JS.toStr(arr);
      }
      return "";
    }
    StringBuilder content = new StringBuilder();
    JSArray items = (JSArray) arr;
    for (int i = 0; i < items.length(); i++) {
      Object item = items.get(i);
      String tagName = propName(item);
      if (JS.strictEquals(tagName, options.get("textNodeName"))) {
        content.append(JS.toStr(JS.getProperty(item, tagName)));
      } else if (JS.strictEquals(tagName, options.get("cdataPropName"))) {
        content.append(JS.toStr(JS.getProperty(JS.getProperty(JS.getProperty(item, tagName), "0"),
            JS.toStr(options.get("textNodeName")))));
      } else if (JS.strictEquals(tagName, options.get("commentPropName"))) {
        content.append(JS.toStr(JS.getProperty(JS.getProperty(JS.getProperty(item, tagName), "0"),
            JS.toStr(options.get("textNodeName")))));
      } else if (tagName != null && tagName.charAt(0) == '?') {
        continue;
      } else if (tagName != null) {
        String attStr = attrToStrRaw(JS.getProperty(item, ":@"), options);
        String nestedContent = getRawContent(JS.getProperty(item, tagName), options);
        if (nestedContent.isEmpty()) {
          content.append('<').append(tagName).append(attStr).append("/>");
        } else {
          content.append('<').append(tagName).append(attStr).append('>').append(nestedContent)
              .append("</").append(tagName).append('>');
        }
      }
    }
    return content.toString();
  }

  /**
   * The attribute text of a stop node, written without any processing.
   *
   * @param attrMap the attribute map
   * @param options the builder options
   * @return the attribute text
   */
  private static String attrToStrRaw(Object attrMap, JSObject options) {
    StringBuilder attrStr = new StringBuilder();
    if (JS.truthy(attrMap) && !JS.truthy(options.get("ignoreAttributes"))) {
      Object prefixLength = JS.getProperty(options.get("attributeNamePrefix"), "length");
      for (String attr : JS.keys(attrMap)) {
        Object attrVal = JS.getProperty(attrMap, attr);
        String name = substr(attr, prefixLength);
        if (JS.strictEquals(attrVal, Boolean.TRUE)
            && JS.truthy(options.get("suppressBooleanAttributes"))) {
          attrStr.append(' ').append(name);
        } else {
          attrStr.append(' ').append(name).append("=\"")
              .append(BuilderUtil.escapeAttribute(attrVal)).append('"');
        }
      }
    }
    return attrStr.toString();
  }

  /**
   * The name of the tag an element of the array stands for.
   *
   * @param obj the element
   * @return its only property name other than the attribute map, or null when there is none
   */
  private static String propName(Object obj) {
    for (String key : JS.keys(obj)) {
      if (!key.equals(":@")) {
        return key;
      }
    }
    return null;
  }

  /**
   * The attribute text of a tag.
   *
   * @param attrMap the attribute map
   * @param options the builder options
   * @param isStopNode whether the tag is a stop node, whose values are kept raw
   * @param matcher the matcher of the current path
   * @param xmlVersion the version the document declares
   * @return the attribute text
   */
  private static String attrToStr(Object attrMap, JSObject options, boolean isStopNode,
      Matcher matcher, Object xmlVersion) {
    StringBuilder attrStr = new StringBuilder();
    if (JS.truthy(attrMap) && !JS.truthy(options.get("ignoreAttributes"))) {
      Object prefixLength = JS.getProperty(options.get("attributeNamePrefix"), "length");
      for (String attr : JS.keys(attrMap)) {
        String cleanAttrName = substr(attr, prefixLength);
        Object resolvedAttrName = isStopNode ? cleanAttrName
            : resolveTagName(cleanAttrName, true, options, matcher, xmlVersion);
        Object attrVal;
        if (isStopNode) {
          attrVal = JS.getProperty(attrMap, attr);
        } else {
          attrVal = JS.call(options.get("attributeValueProcessor"),
              "options.attributeValueProcessor", attr, JS.getProperty(attrMap, attr));
          attrVal = replaceEntitiesValue(attrVal, options);
        }
        if (JS.strictEquals(attrVal, Boolean.TRUE)
            && JS.truthy(options.get("suppressBooleanAttributes"))) {
          attrStr.append(' ').append(JS.toStr(resolvedAttrName));
        } else {
          attrStr.append(' ').append(JS.toStr(resolvedAttrName)).append("=\"")
              .append(BuilderUtil.escapeAttribute(attrVal)).append('"');
        }
      }
    }
    return attrStr.toString();
  }

  /**
   * The {@code substr} of a name by a prefix length that may be anything.
   *
   * @param name the name
   * @param length the length of the prefix
   * @return the rest of the name
   */
  private static String substr(String name, Object length) {
    double start = JS.toNumber(length);
    if (Double.isNaN(start)) {
      return name;
    }
    return JSString.substr(name, (int) start);
  }

  private static boolean checkStopNode(Matcher matcher, List<Expression> stopNodeExpressions) {
    for (Expression expression : stopNodeExpressions) {
      if (matcher.matches(expression)) {
        return true;
      }
    }
    return false;
  }

  /**
   * Replaces the characters the {@code entities} option names.
   *
   * @param textValue the text
   * @param options the builder options
   * @return the text with its entities replaced
   */
  private static Object replaceEntitiesValue(Object textValue, JSObject options) {
    Object value = textValue;
    if (!JS.truthy(value)) {
      return value;
    }
    if (!JS.greaterThan(JS.getProperty(value, "length"), 0.0)
        || !JS.truthy(options.get("processEntities"))) {
      return value;
    }
    Object entities = options.get("entities");
    Object length = JS.getProperty(entities, "length");
    for (int i = 0; JS.lessThan((double) i, length); i++) {
      Object entity = JS.getProperty(entities, Integer.toString(i));
      Object regex = JS.getProperty(entity, "regex");
      Object replacement = JS.getProperty(entity, "val");
      value = BuilderUtil.replace(value, "textValue", regex, replacement);
    }
    return value;
  }

  private static boolean startsWithQuestionMark(Object key) {
    return key instanceof String text && !text.isEmpty() && text.charAt(0) == '?';
  }
}
