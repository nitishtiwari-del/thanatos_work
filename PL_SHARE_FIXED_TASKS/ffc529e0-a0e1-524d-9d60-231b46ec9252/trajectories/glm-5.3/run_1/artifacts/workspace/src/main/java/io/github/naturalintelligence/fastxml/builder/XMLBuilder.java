// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from fast-xml-builder (github.com/NaturalIntelligence/fast-xml-builder), MIT licensed.

package io.github.naturalintelligence.fastxml.builder;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsExpression;
import io.github.naturalintelligence.fastxml.js.JsMatcherView;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.naming.XmlNaming;
import io.github.naturalintelligence.fastxml.pathmatcher.Expression;
import io.github.naturalintelligence.fastxml.pathmatcher.Matcher;
import io.github.naturalintelligence.fastxml.pathmatcher.MatcherView;

import java.util.ArrayList;
import java.util.List;

/**
 * Builds XML text from a JavaScript value: tags, attributes, text nodes, CDATA sections
 * and comments, with the tag and attribute name sanitizing, the stop nodes and the entity
 * replacement of the fast-xml-builder library.
 */
public final class XMLBuilder {

  /** The attributes and the value the recursion of one object builds. */
  private static final class Result {
    String attrStr = "";
    String val = "";
  }

  private final BuilderOptions options;
  private final boolean format;
  private final String tagEndChar;
  private final String newLine;
  private final List<Expression> stopNodeExpressions = new ArrayList<>();

  /** Creates the builder with the given options, which may be anything. */
  public XMLBuilder(JsValue optionsValue) {
    this.options = BuilderOptions.build(optionsValue);
    this.format = options.truthy("format");
    this.tagEndChar = format ? ">\n" : ">";
    this.newLine = format ? "\n" : "";
    for (Object node : options.stopNodeExpressions()) {
      if (node instanceof String) {
        stopNodeExpressions.add(new Expression((String) node));
      } else if (node instanceof JsValue value && value.isExpression()) {
        stopNodeExpressions.add(((JsExpression) value).expression());
      }
    }
  }

  /** Builds the XML text of the value. */
  public JsValue build(JsValue jObj) {
    if (options.truthy("preserveOrder")) {
      return JsValue.of(OrderedJs2Xml.toXml(jObj, options));
    }
    JsValue data = jObj;
    JsValue arrayNodeName = options.get("arrayNodeName");
    if (data.isArray() && arrayNodeName.truthy() && arrayNodeName.length() > 1) {
      JsObject wrapper = JsValue.object();
      wrapper.set(arrayNodeName.toDisplayString(), data);
      data = wrapper;
    }
    Matcher matcher = new Matcher();
    String xmlVersion = detectXmlVersionFromObj(data);
    return JsValue.of(j2x(data, 0, matcher, xmlVersion).val);
  }

  /** Detects the XML version of the declaration at the root of a plain object input. */
  private String detectXmlVersionFromObj(JsValue jObj) {
    JsValue decl = jObj.get("?xml");
    if (decl.truthy() && decl.isObject()) {
      JsValue groupName = options.get("attributesGroupName");
      if (groupName.truthy()) {
        JsValue group = decl.get(groupName.toDisplayString());
        if (group.truthy() && group.isObject()) {
          JsValue version = group.get(
              options.get("attributeNamePrefix").toDisplayString() + "version");
          if (version.truthy()) {
            return version.toDisplayString();
          }
        }
      }
      JsValue version = decl.get(
          options.get("attributeNamePrefix").toDisplayString() + "version");
      if (version.truthy()) {
        return version.toDisplayString();
      }
    }
    return "1.0";
  }

  // ------------------------------------------------------------------
  // Object to XML
  // ------------------------------------------------------------------

  /** Builds the attributes and the value of one object at the level. */
  private Result j2x(JsValue jObj, int level, Matcher matcher, String xmlVersion) {
    Result result = new Result();
    JsValue maxNestedTags = options.get("maxNestedTags");
    if (maxNestedTags.truthy() && matcher.getDepth() >= maxNestedTags.toNumber()) {
      throw JsError.error("Maximum nested tags exceeded");
    }
    JsValue jPathArgument = options.truthy("jPath") ? JsValue.of(matcher.getPath())
        : JsMatcherView.of(matcher.readOnly());
    boolean isCurrentStopNode = checkStopNode(matcher);
    for (String key : ownKeysOf(jObj)) {
      JsValue value = jObj.get(key);
      boolean isSpecialKey = isSpecialKey(key);
      String resolvedKey = isSpecialKey ? key
          : resolveTagName(key, false, matcher, xmlVersion);

      if (value.isUndefined()) {
        if (options.isAttribute(key) != null) {
          result.val += "";
        }
      } else if (value.isNull()) {
        String attr = options.isAttribute(key);
        if (attr != null) {
          result.val += "";
        } else if (strictEquals(resolvedKey, options.get("cdataPropName"))
            || strictEquals(resolvedKey, options.get("commentPropName"))) {
          result.val += "";
        } else if (charAt(resolvedKey, 0) == '?') {
          result.val += indentate(level) + '<' + resolvedKey + '?' + tagEndChar;
        } else {
          result.val += indentate(level) + '<' + resolvedKey + '/' + tagEndChar;
        }
      } else if (!value.isObject()) {
        String attr = options.isAttribute(key);
        if (attr != null && !options.ignoresAttribute(attr, jPathArgument)) {
          String resolvedAttr = resolveTagName(attr, true, matcher, xmlVersion);
          result.attrStr += buildAttrPairStr(resolvedAttr,
              value.toDisplayString(), isCurrentStopNode);
        } else if (attr == null) {
          if (strictEquals(key, options.get("textNodeName"))) {
            JsValue newval = BuilderOptions.callOrThrow("this.options.tagValueProcessor",
                options.get("tagValueProcessor"), JsValue.of(key),
                JsValue.of(value.toDisplayString()));
            result.val += replaceEntitiesValue(newval);
          } else {
            matcher.push(JsValue.of(resolvedKey));
            boolean isStopNode = checkStopNode(matcher);
            matcher.pop();
            if (isStopNode) {
              String textValue = value.toDisplayString();
              if (textValue.isEmpty()) {
                result.val += indentate(level) + '<' + resolvedKey
                    + closeTag(resolvedKey) + tagEndChar;
              } else {
                result.val += indentate(level) + '<' + resolvedKey + '>' + textValue
                    + "</" + resolvedKey + tagEndChar;
              }
            } else {
              result.val += buildTextValNode(value, resolvedKey, "", level, matcher);
            }
          }
        }
      } else if (value.isArray()) {
        buildArrayValue(result, value.asArray(), resolvedKey, level, matcher, xmlVersion);
      } else {
        JsValue groupName = options.get("attributesGroupName");
        if (groupName.truthy() && strictEquals(key, groupName)) {
          JsObject group = value.asObject();
          for (String attrKey : group.keys()) {
            String resolvedAttr = resolveTagName(attrKey, true, matcher, xmlVersion);
            result.attrStr += buildAttrPairStr(resolvedAttr,
                group.value(attrKey).toDisplayString(), isCurrentStopNode);
          }
        } else {
          result.val += processTextOrObjNode(value, resolvedKey, level, matcher, xmlVersion);
        }
      }
    }
    return result;
  }

  /** Builds the repeated values of one array property, null items going straight to the value. */
  private void buildArrayValue(Result result, JsArray array, String resolvedKey, int level,
      Matcher matcher, String xmlVersion) {
    String listTagVal = "";
    String listTagAttr = "";
    boolean oneListGroup = options.truthy("oneListGroup");
    for (int index = 0; index < array.size(); index++) {
      JsValue item = array.at(index);
      if (item.isUndefined()) {
        continue;
      } else if (item.isNull()) {
        if (charAt(resolvedKey, 0) == '?') {
          result.val += indentate(level) + '<' + resolvedKey + '?' + tagEndChar;
        } else {
          result.val += indentate(level) + '<' + resolvedKey + '/' + tagEndChar;
        }
      } else if (item.isObject() && !item.isArray()) {
        if (oneListGroup) {
          matcher.push(JsValue.of(resolvedKey));
          Result nested = j2x(item, level + 1, matcher, xmlVersion);
          matcher.pop();
          listTagVal += nested.val;
          JsValue groupName = options.get("attributesGroupName");
          if (groupName.truthy() && item.asObject().containsKey(groupName.toDisplayString())) {
            listTagAttr += nested.attrStr;
          }
        } else {
          listTagVal += processTextOrObjNode(item, resolvedKey, level, matcher, xmlVersion);
        }
      } else {
        if (oneListGroup) {
          JsValue textValue = BuilderOptions.callOrThrow("this.options.tagValueProcessor",
              options.get("tagValueProcessor"), JsValue.of(resolvedKey), item);
          textValue = replaceEntitiesValue(textValue);
          listTagVal += textValue.toDisplayString();
        } else {
          matcher.push(JsValue.of(resolvedKey));
          boolean isStopNode = checkStopNode(matcher);
          matcher.pop();
          if (isStopNode) {
            String textValue = item.toDisplayString();
            if (textValue.isEmpty()) {
              listTagVal += indentate(level) + '<' + resolvedKey + closeTag(resolvedKey)
                  + tagEndChar;
            } else {
              listTagVal += indentate(level) + '<' + resolvedKey + '>' + textValue
                  + "</" + resolvedKey + tagEndChar;
            }
          } else {
            listTagVal += buildTextValNode(item, resolvedKey, "", level, matcher);
          }
        }
      }
    }
    if (oneListGroup) {
      listTagVal = buildObjectNode(listTagVal, resolvedKey, listTagAttr, level);
    }
    result.val += listTagVal;
  }

  /** Returns the own keys a for-in loop over the value visits, in their order. */
  private static List<String> ownKeysOf(JsValue value) {
    List<String> keys = new ArrayList<>();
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
      keys.addAll(value.asObject().keys());
    }
    return keys;
  }

  /** Returns true when the key is one the builder handles by its own convention. */
  private boolean isSpecialKey(String key) {
    return strictEquals(key, options.get("textNodeName"))
        || strictEquals(key, options.get("cdataPropName"))
        || strictEquals(key, options.get("commentPropName"))
        || (options.truthy("attributesGroupName")
            && strictEquals(key, options.get("attributesGroupName")))
        || options.isAttribute(key) != null
        || charAt(key, 0) == '?';
  }

  /** Compares the string with the value as JavaScript's strict equality does. */
  private static boolean strictEquals(String text, JsValue value) {
    return value.isString() && value.asString().equals(text);
  }

  /** Returns the character at the position, or 0 when it is out of range. */
  private static char charAt(String text, int index) {
    return index >= 0 && index < text.length() ? text.charAt(index) : '\0';
  }

  /** Resolves a tag or attribute name through the sanitizeName callback. */
  private String resolveTagName(String name, boolean isAttribute, Matcher matcher,
      String xmlVersion) {
    JsValue sanitizeName = options.get("sanitizeName");
    if (!sanitizeName.truthy()) {
      return name;
    }
    if (XmlNaming.qName(name, "1.1".equals(xmlVersion))) {
      return name;
    }
    MatcherView view = matcher.readOnly();
    JsObject context = JsValue.object();
    context.set("isAttribute", JsValue.of(isAttribute));
    context.set("matcher", io.github.naturalintelligence.fastxml.js.JsMatcherView.of(view));
    JsValue result = BuilderOptions.callOrThrow("options.sanitizeName", sanitizeName,
        JsValue.of(name), context);
    return result.toDisplayString();
  }

  /** Builds one attribute pair, applying the attributeValueProcessor and entities. */
  private String buildAttrPairStr(String attrName, String val, boolean isStopNode) {
    JsValue value = JsValue.of(val);
    if (!isStopNode) {
      JsValue processed = BuilderOptions.callOrThrow("this.options.attributeValueProcessor",
          options.get("attributeValueProcessor"), JsValue.of(attrName), value);
      value = replaceEntitiesValue(processed);
    }
    if (options.truthy("suppressBooleanAttributes") && value.isString()
        && "true".equals(value.asString())) {
      return ' ' + attrName;
    }
    return ' ' + attrName + "=\"" + BuilderUtil.escapeAttribute(value) + '"';
  }

  /** Builds an object node: its tags, attributes and value. */
  private String buildObjectNode(String val, String key, String attrStr, int level) {
    if (val.isEmpty()) {
      if (charAt(key, 0) == '?') {
        return indentate(level) + '<' + key + attrStr + '?' + tagEndChar;
      }
      return indentate(level) + '<' + key + attrStr + closeTag(key) + tagEndChar;
    } else if (charAt(key, 0) == '?') {
      return indentate(level) + '<' + key + attrStr + '?' + tagEndChar;
    }
    String tagEndExp = "</" + key + tagEndChar;
    String piClosingChar = "";
    if (attrStr != null && val.indexOf('<') == -1) {
      return indentate(level) + '<' + key + attrStr + piClosingChar + '>' + val + tagEndExp;
    } else if (!isStrictFalse(options.get("commentPropName"))
        && strictEquals(key, options.get("commentPropName")) && piClosingChar.isEmpty()) {
      return indentate(level) + "<!--" + val + "-->" + newLine;
    } else {
      return indentate(level) + '<' + key + attrStr + piClosingChar + tagEndChar + val
          + indentate(level) + tagEndExp;
    }
  }

  /** Returns true when the value is the boolean false. */
  private static boolean isStrictFalse(JsValue value) {
    return value.isBoolean() && !value.asBoolean();
  }

  /** Returns the closing of a tag: self closing, unpaired or a closing tag. */
  private String closeTag(String key) {
    JsValue unpairedTags = options.get("unpairedTags");
    if (indexOfTag(unpairedTags, key) != -1) {
      return options.truthy("suppressUnpairedNode") ? "" : "/";
    } else if (options.truthy("suppressEmptyNode")) {
      return "/";
    }
    return "></" + key;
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
    throw JsError.typeError("this.options.unpairedTags.indexOf is not a function");
  }

  /** Builds a text value node, applying the tagValueProcessor and the entities. */
  private String buildTextValNode(JsValue val, String key, String attrStr, int level,
      Matcher matcher) {
    JsValue cdataPropName = options.get("cdataPropName");
    if (!isStrictFalse(cdataPropName) && strictEquals(key, cdataPropName)) {
      String safeVal = BuilderUtil.safeCdata(val);
      return indentate(level) + "<![CDATA[" + safeVal + "]]>" + newLine;
    }
    JsValue commentPropName = options.get("commentPropName");
    if (!isStrictFalse(commentPropName) && strictEquals(key, commentPropName)) {
      String safeVal = BuilderUtil.safeComment(val);
      return indentate(level) + "<!--" + safeVal + "-->" + newLine;
    }
    if (charAt(key, 0) == '?') {
      return indentate(level) + '<' + key + attrStr + '?' + tagEndChar;
    }
    JsValue textValue = BuilderOptions.callOrThrow("this.options.tagValueProcessor",
        options.get("tagValueProcessor"), JsValue.of(key), val);
    String value = replaceEntitiesValue(textValue).toDisplayString();
    if (value.isEmpty()) {
      return indentate(level) + '<' + key + attrStr + closeTag(key) + tagEndChar;
    }
    return indentate(level) + '<' + key + attrStr + '>' + value + "</" + key + tagEndChar;
  }

  /** Builds a nested object node: its attributes, its text or its children. */
  private String processTextOrObjNode(JsValue object, String key, int level, Matcher matcher,
      String xmlVersion) {
    JsObject attrValues = extractAttributes(object);
    matcher.push(JsValue.of(key), attrValues);
    boolean isStopNode = checkStopNode(matcher);
    if (isStopNode) {
      String rawContent = buildRawContent(object);
      String attrStr = buildAttributesForStopNode(object);
      matcher.pop();
      return buildObjectNode(rawContent, key, attrStr, level);
    }
    Result result = j2x(object, level + 1, matcher, xmlVersion);
    matcher.pop();
    if (charAt(key, 0) == '?') {
      return buildTextValNode(JsValue.of(""), key, result.attrStr, level, matcher);
    } else if (!object.asObject().get(options.textNodeName()).isUndefined()
        && object.asObject().size() == 1) {
      return buildTextValNode(object.asObject().get(options.textNodeName()), key,
          result.attrStr, level, matcher);
    } else {
      return buildObjectNode(result.val, key, result.attrStr, level);
    }
  }

  /** Extracts the attributes of an object, escaped, for the matcher. */
  private JsObject extractAttributes(JsValue obj) {
    if (!obj.isObject() || obj.isArray() || obj.isNull()) {
      return null;
    }
    JsObject attrValues = JsValue.object();
    boolean hasAttrs = false;
    String prefix = options.get("attributeNamePrefix").toDisplayString();
    JsValue groupName = options.get("attributesGroupName");
    JsValue group = groupName.truthy() ? obj.asObject().get(groupName.toDisplayString())
        : JsValue.UNDEFINED;
    if (groupName.truthy() && group.truthy()) {
      for (String attrKey : keysOf(group)) {
        String cleanKey = attrKey.startsWith(prefix)
            ? attrKey.substring(prefix.length()) : attrKey;
        attrValues.set(cleanKey, JsValue.of(
            BuilderUtil.escapeAttribute(propertyOf(group, attrKey))));
        hasAttrs = true;
      }
    } else {
      for (String key : obj.asObject().keys()) {
        String attr = options.isAttribute(key);
        if (attr != null) {
          attrValues.set(attr, JsValue.of(
              BuilderUtil.escapeAttribute(obj.asObject().value(key))));
          hasAttrs = true;
        }
      }
    }
    return hasAttrs ? attrValues : null;
  }

  /** Builds the raw content of a stop node, without any entity encoding. */
  private String buildRawContent(JsValue obj) {
    if (obj.isString()) {
      return obj.asString();
    }
    if (!obj.isObject() || obj.isNull() || obj.isArray()) {
      return obj.toDisplayString();
    }
    JsObject object = obj.asObject();
    JsValue textNodeName = options.get("textNodeName");
    if (!object.get(textNodeName.toDisplayString()).isUndefined()) {
      return object.get(textNodeName.toDisplayString()).toDisplayString();
    }
    StringBuilder content = new StringBuilder();
    for (String key : object.keys()) {
      if (options.isAttribute(key) != null) {
        continue;
      }
      JsValue groupName = options.get("attributesGroupName");
      if (groupName.truthy() && strictEquals(key, groupName)) {
        continue;
      }
      JsValue value = object.value(key);
      if (strictEquals(key, textNodeName)) {
        content.append(value.toDisplayString());
      } else if (value.isArray()) {
        for (JsValue item : value.elementList()) {
          if (item.isString() || item.isNumber()) {
            content.append('<').append(key).append('>')
                .append(item.toDisplayString()).append("</").append(key).append('>');
          } else if (item.isObject() && !item.isNull()) {
            String nestedContent = buildRawContent(item);
            String nestedAttrs = buildAttributesForStopNode(item);
            if (nestedContent.isEmpty()) {
              content.append('<').append(key).append(nestedAttrs).append("/>");
            } else {
              content.append('<').append(key).append(nestedAttrs).append('>')
                  .append(nestedContent).append("</").append(key).append('>');
            }
          }
        }
      } else if (value.isObject() && !value.isNull()) {
        String nestedContent = buildRawContent(value);
        String nestedAttrs = buildAttributesForStopNode(value);
        if (nestedContent.isEmpty()) {
          content.append('<').append(key).append(nestedAttrs).append("/>");
        } else {
          content.append('<').append(key).append(nestedAttrs).append('>')
              .append(nestedContent).append("</").append(key).append('>');
        }
      } else {
        content.append('<').append(key).append('>').append(value.toDisplayString())
            .append("</").append(key).append('>');
      }
    }
    return content.toString();
  }

  /** Builds the attribute string of a stop node, without any entity encoding. */
  private String buildAttributesForStopNode(JsValue obj) {
    if (!obj.isObject() || obj.isArray() || obj.isNull()) {
      return "";
    }
    StringBuilder attrStr = new StringBuilder();
    JsObject object = obj.asObject();
    String prefix = options.get("attributeNamePrefix").toDisplayString();
    JsValue groupName = options.get("attributesGroupName");
    JsValue group = groupName.truthy() ? object.get(groupName.toDisplayString())
        : JsValue.UNDEFINED;
    if (groupName.truthy() && group.truthy()) {
      for (String attrKey : keysOf(group)) {
        String cleanKey = attrKey.startsWith(prefix)
            ? attrKey.substring(prefix.length()) : attrKey;
        JsValue val = propertyOf(group, attrKey);
        if (val.isBoolean() && val.asBoolean() && options.truthy("suppressBooleanAttributes")) {
          attrStr.append(' ').append(cleanKey);
        } else {
          attrStr.append(' ').append(cleanKey).append("=\"")
              .append(val.toDisplayString()).append('"');
        }
      }
    } else {
      for (String key : object.keys()) {
        String attr = options.isAttribute(key);
        if (attr != null) {
          JsValue val = object.value(key);
          if (val.isBoolean() && val.asBoolean()
              && options.truthy("suppressBooleanAttributes")) {
            attrStr.append(' ').append(attr);
          } else {
            attrStr.append(' ').append(attr).append("=\"")
                .append(val.toDisplayString()).append('"');
          }
        }
      }
    }
    return attrStr.toString();
  }

  /** Returns the keys the for..in statement of the original iterates. */
  private static List<String> keysOf(JsValue value) {
    List<String> keys = new ArrayList<>();
    if (value.isString()) {
      for (int i = 0; i < value.asString().length(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isObject() && !value.isArray()) {
      return value.asObject().keys();
    }
    if (value.isArray()) {
      for (int i = 0; i < value.length(); i++) {
        keys.add(Integer.toString(i));
      }
    }
    return keys;
  }

  /** Returns the property of a value, as a member access does. */
  private static JsValue propertyOf(JsValue value, String key) {
    if (value.isString()) {
      return value.asObject() != null ? value.get(key) : JsValue.UNDEFINED;
    }
    if (value.isObject()) {
      return value.asObject().get(key);
    }
    return JsValue.UNDEFINED;
  }

  /** Returns true when the current path matches one of the stop nodes. */
  private boolean checkStopNode(Matcher matcher) {
    for (Expression expression : stopNodeExpressions) {
      if (matcher.matches(expression)) {
        return true;
      }
    }
    return false;
  }

  /** Replaces the entities of a text value, as the builder's entities option asks. */
  private JsValue replaceEntitiesValue(JsValue textValue) {
    if (textValue.truthy() && JsValue.lengthOf(textValue) > 0
        && options.truthy("processEntities")) {
      JsValue entities = options.get("entities");
      int count = (int) JsValue.lengthOf(entities);
      for (int i = 0; i < count; i++) {
        JsValue entity = entities.getElement(i);
        JsValue regex = entity.get("regex");
        JsValue replacement = entity.get("val");
        if (!textValue.isString()) {
          throw JsError.typeError("textValue.replace is not a function");
        }
        String text = textValue.asString();
        textValue = regex.isRegExp()
            ? JsValue.of(((JsRegExp) regex).replace(text, replacement.toDisplayString()))
            : JsValue.of(replaceLiteral(text, regex.toDisplayString(),
                replacement.toDisplayString()));
      }
    }
    return textValue;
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

  /** Returns the indentation of the level. */
  private String indentate(int level) {
    if (!format || level <= 0) {
      return "";
    }
    String indentBy = options.get("indentBy").toDisplayString();
    if (indentBy.isEmpty()) {
      return "";
    }
    StringBuilder sb = new StringBuilder(indentBy.length() * level);
    for (int i = 0; i < level; i++) {
      sb.append(indentBy);
    }
    return sb.toString();
  }
}
