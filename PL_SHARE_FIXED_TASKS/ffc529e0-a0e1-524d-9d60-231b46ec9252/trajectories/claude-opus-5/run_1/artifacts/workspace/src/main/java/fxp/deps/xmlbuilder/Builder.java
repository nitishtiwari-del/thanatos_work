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
import fxp.js.JSFunction;
import fxp.js.JSNull;
import fxp.js.JSObject;
import fxp.js.JSString;
import java.util.ArrayList;
import java.util.List;

/**
 * Builds XML text from JavaScript values.
 *
 * <p>An object becomes a tag with its members as children, an array becomes a repeated tag, a
 * member whose name starts with the attribute prefix becomes an attribute, and the text, CDATA
 * and comment property names name the content of their tag.</p>
 */
public final class Builder {

  private final JSObject options;
  private final List<Expression> stopNodeExpressions = new ArrayList<>();
  private final JSFunction ignoreAttributesFn;
  private final boolean attributesIgnored;
  private final int attrPrefixLen;
  private final boolean format;

  /**
   * Creates a builder.
   *
   * @param options the options, which may be any value
   */
  public Builder(Object options) {
    this.options = JS.assign(defaults(), options);
    Object stopNodes = this.options.get("stopNodes");
    if (JS.truthy(stopNodes) && stopNodes instanceof JSArray nodes) {
      JSArray converted = new JSArray();
      for (Object node : nodes.items()) {
        if (node instanceof String text && text.startsWith("*.")) {
          converted.push(".." + text.substring(2));
        } else {
          converted.push(node);
        }
      }
      this.options.put("stopNodes", converted);
    }
    Object compiled = this.options.get("stopNodes");
    if (JS.truthy(compiled) && compiled instanceof JSArray nodes) {
      for (Object node : nodes.items()) {
        if (node instanceof String text) {
          stopNodeExpressions.add(new Expression(text, null));
        } else if (node instanceof Expression expression) {
          stopNodeExpressions.add(expression);
        }
      }
    }
    this.attributesIgnored = JS.strictEquals(this.options.get("ignoreAttributes"), Boolean.TRUE)
        || JS.truthy(this.options.get("attributesGroupName"));
    if (attributesIgnored) {
      this.ignoreAttributesFn = null;
      this.attrPrefixLen = 0;
    } else {
      this.ignoreAttributesFn = BuilderIgnoreAttributes.of(
          this.options.get("ignoreAttributes"));
      Object prefix = this.options.get("attributeNamePrefix");
      Object length = JS.getProperty(prefix, "length");
      this.attrPrefixLen = length instanceof Double number ? number.intValue() : 0;
    }
    this.format = JS.truthy(this.options.get("format"));
  }

  /**
   * The options the builder uses when the caller supplies none.
   *
   * @return a new object holding the defaults
   */
  private static JSObject defaults() {
    JSObject options = new JSObject();
    options.put("attributeNamePrefix", "@_");
    options.put("attributesGroupName", Boolean.FALSE);
    options.put("textNodeName", "#text");
    options.put("ignoreAttributes", Boolean.TRUE);
    options.put("cdataPropName", Boolean.FALSE);
    options.put("format", Boolean.FALSE);
    options.put("indentBy", "  ");
    options.put("suppressEmptyNode", Boolean.FALSE);
    options.put("suppressUnpairedNode", Boolean.TRUE);
    options.put("suppressBooleanAttributes", Boolean.TRUE);
    options.put("tagValueProcessor", (JSFunction) args -> JSFunction.arg(args, 1));
    options.put("attributeValueProcessor", (JSFunction) args -> JSFunction.arg(args, 1));
    options.put("preserveOrder", Boolean.FALSE);
    options.put("commentPropName", Boolean.FALSE);
    options.put("unpairedTags", new JSArray());
    options.put("entities", BuilderUtil.defaultEntities());
    options.put("processEntities", Boolean.TRUE);
    options.put("stopNodes", new JSArray());
    options.put("oneListGroup", Boolean.FALSE);
    options.put("maxNestedTags", 100.0);
    options.put("jPath", Boolean.TRUE);
    options.put("sanitizeName", Boolean.FALSE);
    return options;
  }

  /**
   * Builds the XML text of a value.
   *
   * @param jsonObject the value to build from
   * @return the XML text
   */
  public Object build(Object jsonObject) {
    if (JS.truthy(options.get("preserveOrder"))) {
      return OrderedJs2Xml.toXml(jsonObject, options);
    }
    Object value = jsonObject;
    Object arrayNodeName = options.get("arrayNodeName");
    if (JS.isArray(value) && JS.truthy(arrayNodeName)
        && JS.greaterThan(JS.getProperty(arrayNodeName, "length"), 1.0)) {
      JSObject wrapper = new JSObject();
      wrapper.put(JS.toStr(arrayNodeName), value);
      value = wrapper;
    }
    Matcher matcher = new Matcher();
    Object xmlVersion = detectXmlVersion(value);
    return build(value, 0, matcher, xmlVersion).val();
  }

  /** What one level of the build produced: the attributes of the tag and its content. */
  private record Built(String attrStr, String val) {
  }

  private Built build(Object jsonObject, int level, Matcher matcher, Object xmlVersion) {
    StringBuilder attrStr = new StringBuilder();
    StringBuilder val = new StringBuilder();
    if (JS.truthy(options.get("maxNestedTags"))
        && JS.greaterOrEqual((double) matcher.getDepth(), options.get("maxNestedTags"))) {
      throw JSError.error("Maximum nested tags exceeded");
    }
    Object jpath = JS.truthy(options.get("jPath")) ? matcher.pathString() : matcher;
    boolean isCurrentStopNode = checkStopNode(matcher);
    for (String key : JS.keys(jsonObject)) {
      Object member = JS.getProperty(jsonObject, key);
      Object attribute = isAttribute(key);
      boolean isSpecialKey = JS.strictEquals(key, options.get("textNodeName"))
          || JS.strictEquals(key, options.get("cdataPropName"))
          || JS.strictEquals(key, options.get("commentPropName"))
          || (JS.truthy(options.get("attributesGroupName"))
              && JS.strictEquals(key, options.get("attributesGroupName")))
          || JS.truthy(attribute)
          || (!key.isEmpty() && key.charAt(0) == '?');
      Object resolvedKey = isSpecialKey ? key
          : resolveTagName(key, false, matcher, xmlVersion);
      if (member == null) {
        continue;
      }
      if (member == JSNull.NULL) {
        if (JS.truthy(attribute)) {
          continue;
        }
        if (JS.strictEquals(resolvedKey, options.get("cdataPropName"))
            || JS.strictEquals(resolvedKey, options.get("commentPropName"))) {
          continue;
        }
        if (startsWithQuestionMark(resolvedKey)) {
          val.append(indentate(level)).append('<').append(JS.toStr(resolvedKey)).append('?')
              .append(tagEndChar());
        } else {
          val.append(indentate(level)).append('<').append(JS.toStr(resolvedKey)).append('/')
              .append(tagEndChar());
        }
      } else if (!"object".equals(JS.typeOf(member))) {
        if (JS.truthy(attribute) && !JS.truthy(ignoreAttributesFn.call(attribute, jpath))) {
          Object resolvedAttr = resolveTagName(attribute, true, matcher, xmlVersion);
          attrStr.append(buildAttrPairStr(resolvedAttr, JS.concat("", member),
              isCurrentStopNode));
        } else if (!JS.truthy(attribute)) {
          if (JS.strictEquals(key, options.get("textNodeName"))) {
            Object newval = JS.call(options.get("tagValueProcessor"),
                "this.options.tagValueProcessor", key, JS.concat("", member));
            val.append(JS.toStr(replaceEntitiesValue(newval)));
          } else {
            matcher.push(resolvedKey, null, null);
            boolean isStopNode = checkStopNode(matcher);
            matcher.pop();
            if (isStopNode) {
              String textValue = JS.concat("", member);
              if (textValue.isEmpty()) {
                val.append(indentate(level)).append('<').append(JS.toStr(resolvedKey))
                    .append(closeTag(resolvedKey)).append(tagEndChar());
              } else {
                val.append(indentate(level)).append('<').append(JS.toStr(resolvedKey)).append('>')
                    .append(textValue).append("</").append(JS.toStr(resolvedKey))
                    .append(tagEndChar());
              }
            } else {
              val.append(buildTextValNode(member, resolvedKey, "", level));
            }
          }
        }
      } else if (JS.isArray(member)) {
        JSArray items = (JSArray) member;
        int arrLen = items.length();
        StringBuilder listTagVal = new StringBuilder();
        StringBuilder listTagAttr = new StringBuilder();
        for (int j = 0; j < arrLen; j++) {
          Object item = items.get(j);
          if (item == null) {
            continue;
          }
          if (item == JSNull.NULL) {
            if (startsWithQuestionMark(resolvedKey)) {
              val.append(indentate(level)).append('<').append(JS.toStr(resolvedKey)).append('?')
                  .append(tagEndChar());
            } else {
              val.append(indentate(level)).append('<').append(JS.toStr(resolvedKey)).append('/')
                  .append(tagEndChar());
            }
          } else if ("object".equals(JS.typeOf(item))) {
            if (JS.truthy(options.get("oneListGroup"))) {
              matcher.push(resolvedKey, null, null);
              Built result = build(item, level + 1, matcher, xmlVersion);
              matcher.pop();
              listTagVal.append(result.val());
              if (JS.truthy(options.get("attributesGroupName")) && item instanceof JSObject holder
                  && holder.hasOwn(JS.toStr(options.get("attributesGroupName")))) {
                listTagAttr.append(result.attrStr());
              }
            } else {
              listTagVal.append(processTextOrObjNode(item, resolvedKey, level, matcher,
                  xmlVersion));
            }
          } else {
            if (JS.truthy(options.get("oneListGroup"))) {
              Object textValue = JS.call(options.get("tagValueProcessor"),
                  "this.options.tagValueProcessor", resolvedKey, item);
              listTagVal.append(JS.toStr(replaceEntitiesValue(textValue)));
            } else {
              matcher.push(resolvedKey, null, null);
              boolean isStopNode = checkStopNode(matcher);
              matcher.pop();
              if (isStopNode) {
                String textValue = JS.concat("", item);
                if (textValue.isEmpty()) {
                  listTagVal.append(indentate(level)).append('<').append(JS.toStr(resolvedKey))
                      .append(closeTag(resolvedKey)).append(tagEndChar());
                } else {
                  listTagVal.append(indentate(level)).append('<').append(JS.toStr(resolvedKey))
                      .append('>').append(textValue).append("</").append(JS.toStr(resolvedKey))
                      .append(tagEndChar());
                }
              } else {
                listTagVal.append(buildTextValNode(item, resolvedKey, "", level));
              }
            }
          }
        }
        if (JS.truthy(options.get("oneListGroup"))) {
          listTagVal = new StringBuilder(buildObjectNode(listTagVal.toString(), resolvedKey,
              listTagAttr.toString(), level));
        }
        val.append(listTagVal);
      } else {
        if (JS.truthy(options.get("attributesGroupName"))
            && JS.strictEquals(key, options.get("attributesGroupName"))) {
          for (String attrKey : JS.keys(member)) {
            Object resolvedAttr = resolveTagName(attrKey, true, matcher, xmlVersion);
            attrStr.append(buildAttrPairStr(resolvedAttr,
                JS.concat("", JS.getProperty(member, attrKey)), isCurrentStopNode));
          }
        } else {
          val.append(processTextOrObjNode(member, resolvedKey, level, matcher, xmlVersion));
        }
      }
    }
    return new Built(attrStr.toString(), val.toString());
  }

  /**
   * Resolves a tag or attribute name through {@code sanitizeName} when it is set.
   *
   * @param name the name as the value spells it
   * @param isAttribute whether the name is an attribute's
   * @param matcher the matcher of the current path
   * @param xmlVersion the version the document declares
   * @return the name to write
   */
  private Object resolveTagName(Object name, boolean isAttribute, Matcher matcher,
      Object xmlVersion) {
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

  /**
   * The version the {@code ?xml} declaration of a value declares.
   *
   * @param jsonObject the value to build from
   * @return the version, or {@code "1.0"} when there is no declaration
   */
  private Object detectXmlVersion(Object jsonObject) {
    Object declaration = JS.getProperty(jsonObject, "?xml");
    if (JS.truthy(declaration) && "object".equals(JS.typeOf(declaration))) {
      Object groupName = options.get("attributesGroupName");
      if (JS.truthy(groupName) && JS.truthy(JS.getProperty(declaration, JS.toStr(groupName)))) {
        Object version = JS.getProperty(JS.getProperty(declaration, JS.toStr(groupName)),
            JS.concat(options.get("attributeNamePrefix"), "version"));
        if (JS.truthy(version)) {
          return version;
        }
      }
      Object version = JS.getProperty(declaration,
          JS.concat(options.get("attributeNamePrefix"), "version"));
      if (JS.truthy(version)) {
        return version;
      }
    }
    return "1.0";
  }

  /**
   * Writes one attribute.
   *
   * @param attrName the attribute name
   * @param value the value
   * @param isStopNode whether the attribute belongs to a stop node, whose values are kept raw
   * @return the attribute text, with its leading space
   */
  private String buildAttrPairStr(Object attrName, Object value, boolean isStopNode) {
    Object val = value;
    if (!isStopNode) {
      val = JS.call(options.get("attributeValueProcessor"),
          "this.options.attributeValueProcessor", attrName, JS.concat("", val));
      val = replaceEntitiesValue(val);
    }
    if (JS.truthy(options.get("suppressBooleanAttributes")) && JS.strictEquals(val, "true")) {
      return " " + JS.toStr(attrName);
    }
    return " " + JS.toStr(attrName) + "=\"" + BuilderUtil.escapeAttribute(val) + "\"";
  }

  private String processTextOrObjNode(Object object, Object key, int level, Matcher matcher,
      Object xmlVersion) {
    Object attrValues = extractAttributes(object);
    matcher.push(key, attrValues, null);
    boolean isStopNode = checkStopNode(matcher);
    if (isStopNode) {
      Object rawContent = buildRawContent(object);
      String attrStr = buildAttributesForStopNode(object);
      matcher.pop();
      return buildObjectNode(rawContent, key, attrStr, level);
    }
    Built result = build(object, level + 1, matcher, xmlVersion);
    matcher.pop();
    if (startsWithQuestionMark(key)) {
      return buildTextValNode("", key, result.attrStr(), level);
    }
    Object text = JS.getProperty(object, JS.toStr(options.get("textNodeName")));
    if (text != null && JS.keys(object).size() == 1) {
      return buildTextValNode(text, key, result.attrStr(), level);
    }
    return buildObjectNode(result.val(), key, result.attrStr(), level);
  }

  /**
   * The attributes of a value, for the matcher to see.
   *
   * @param object the value
   * @return the attributes under their plain names, or null when it has none
   */
  private Object extractAttributes(Object object) {
    if (!JS.truthy(object) || !"object".equals(JS.typeOf(object))) {
      return null;
    }
    JSObject attrValues = new JSObject();
    boolean hasAttrs = false;
    Object groupName = options.get("attributesGroupName");
    if (JS.truthy(groupName) && JS.truthy(JS.getProperty(object, JS.toStr(groupName)))) {
      Object attrGroup = JS.getProperty(object, JS.toStr(groupName));
      String prefix = JS.toStr(options.get("attributeNamePrefix"));
      for (String attrKey : JS.keys(attrGroup)) {
        String cleanKey = attrKey.startsWith(prefix) ? attrKey.substring(prefix.length())
            : attrKey;
        attrValues.put(cleanKey, BuilderUtil.escapeAttribute(JS.getProperty(attrGroup, attrKey)));
        hasAttrs = true;
      }
    } else {
      for (String key : JS.keys(object)) {
        Object attr = isAttribute(key);
        if (JS.truthy(attr)) {
          attrValues.put(JS.toStr(attr),
              BuilderUtil.escapeAttribute(JS.getProperty(object, key)));
          hasAttrs = true;
        }
      }
    }
    return hasAttrs ? attrValues : null;
  }

  /**
   * The content of a stop node, written without any entity replacement.
   *
   * @param object the value
   * @return the raw content
   */
  private Object buildRawContent(Object object) {
    if (object instanceof String text) {
      return text;
    }
    if (!"object".equals(JS.typeOf(object)) || object == JSNull.NULL) {
      return JS.toStr(object);
    }
    Object text = JS.getProperty(object, JS.toStr(options.get("textNodeName")));
    if (text != null) {
      return text;
    }
    StringBuilder content = new StringBuilder();
    for (String key : JS.keys(object)) {
      if (JS.truthy(isAttribute(key))) {
        continue;
      }
      if (JS.truthy(options.get("attributesGroupName"))
          && JS.strictEquals(key, options.get("attributesGroupName"))) {
        continue;
      }
      Object value = JS.getProperty(object, key);
      if (JS.strictEquals(key, options.get("textNodeName"))) {
        content.append(JS.toStr(value));
      } else if (JS.isArray(value)) {
        for (Object item : ((JSArray) value).items()) {
          if (item instanceof String || item instanceof Double) {
            content.append('<').append(key).append('>').append(JS.toStr(item)).append("</")
                .append(key).append('>');
          } else if ("object".equals(JS.typeOf(item)) && item != JSNull.NULL) {
            String nestedContent = JS.toStr(buildRawContent(item));
            String nestedAttrs = buildAttributesForStopNode(item);
            if (nestedContent.isEmpty()) {
              content.append('<').append(key).append(nestedAttrs).append("/>");
            } else {
              content.append('<').append(key).append(nestedAttrs).append('>')
                  .append(nestedContent).append("</").append(key).append('>');
            }
          }
        }
      } else if ("object".equals(JS.typeOf(value)) && value != JSNull.NULL) {
        String nestedContent = JS.toStr(buildRawContent(value));
        String nestedAttrs = buildAttributesForStopNode(value);
        if (nestedContent.isEmpty()) {
          content.append('<').append(key).append(nestedAttrs).append("/>");
        } else {
          content.append('<').append(key).append(nestedAttrs).append('>').append(nestedContent)
              .append("</").append(key).append('>');
        }
      } else {
        content.append('<').append(key).append('>').append(JS.toStr(value)).append("</")
            .append(key).append('>');
      }
    }
    return content.toString();
  }

  /**
   * The attributes of a stop node, written without any entity replacement.
   *
   * @param object the value
   * @return the attribute text
   */
  private String buildAttributesForStopNode(Object object) {
    if (!JS.truthy(object) || !"object".equals(JS.typeOf(object))) {
      return "";
    }
    StringBuilder attrStr = new StringBuilder();
    Object groupName = options.get("attributesGroupName");
    if (JS.truthy(groupName) && JS.truthy(JS.getProperty(object, JS.toStr(groupName)))) {
      Object attrGroup = JS.getProperty(object, JS.toStr(groupName));
      String prefix = JS.toStr(options.get("attributeNamePrefix"));
      for (String attrKey : JS.keys(attrGroup)) {
        String cleanKey = attrKey.startsWith(prefix) ? attrKey.substring(prefix.length())
            : attrKey;
        Object val = JS.getProperty(attrGroup, attrKey);
        if (JS.strictEquals(val, Boolean.TRUE)
            && JS.truthy(options.get("suppressBooleanAttributes"))) {
          attrStr.append(' ').append(cleanKey);
        } else {
          attrStr.append(' ').append(cleanKey).append("=\"").append(JS.toStr(val)).append('"');
        }
      }
    } else {
      for (String key : JS.keys(object)) {
        Object attr = isAttribute(key);
        if (JS.truthy(attr)) {
          Object val = JS.getProperty(object, key);
          if (JS.strictEquals(val, Boolean.TRUE)
              && JS.truthy(options.get("suppressBooleanAttributes"))) {
            attrStr.append(' ').append(JS.toStr(attr));
          } else {
            attrStr.append(' ').append(JS.toStr(attr)).append("=\"").append(JS.toStr(val))
                .append('"');
          }
        }
      }
    }
    return attrStr.toString();
  }

  /**
   * Writes a tag that has children.
   *
   * @param val the content of the tag
   * @param key the tag name
   * @param attrStr the attribute text
   * @param level how deep the tag sits
   * @return the tag text
   */
  private String buildObjectNode(Object val, Object key, String attrStr, int level) {
    if (JS.strictEquals(val, "")) {
      if (startsWithQuestionMark(key)) {
        return indentate(level) + '<' + JS.toStr(key) + attrStr + '?' + tagEndChar();
      }
      return indentate(level) + '<' + JS.toStr(key) + attrStr + closeTag(key) + tagEndChar();
    }
    if (startsWithQuestionMark(key)) {
      return indentate(level) + '<' + JS.toStr(key) + attrStr + '?' + tagEndChar();
    }
    String tagEndExp = "</" + JS.toStr(key) + tagEndChar();
    if (JS.indexOf(val, "<", "val") == -1) {
      return indentate(level) + '<' + JS.toStr(key) + attrStr + '>' + JS.toStr(val) + tagEndExp;
    }
    if (!JS.strictEquals(options.get("commentPropName"), Boolean.FALSE)
        && JS.strictEquals(key, options.get("commentPropName"))) {
      return indentate(level) + "<!--" + JS.toStr(val) + "-->" + newLine();
    }
    return indentate(level) + '<' + JS.toStr(key) + attrStr + tagEndChar() + JS.toStr(val)
        + indentate(level) + tagEndExp;
  }

  /**
   * How to close a tag that has no content.
   *
   * @param key the tag name
   * @return the text between the attributes and the closing bracket
   */
  private String closeTag(Object key) {
    String closeTag = "";
    if (JS.indexOf(options.get("unpairedTags"), key,
        "this.options.unpairedTags") != -1) {
      if (!JS.truthy(options.get("suppressUnpairedNode"))) {
        closeTag = "/";
      }
    } else if (JS.truthy(options.get("suppressEmptyNode"))) {
      closeTag = "/";
    } else {
      closeTag = "></" + JS.toStr(key);
    }
    return closeTag;
  }

  /**
   * Writes a tag whose content is a single value.
   *
   * @param val the value
   * @param key the tag name
   * @param attrStr the attribute text
   * @param level how deep the tag sits
   * @return the tag text
   */
  private String buildTextValNode(Object val, Object key, String attrStr, int level) {
    if (!JS.strictEquals(options.get("cdataPropName"), Boolean.FALSE)
        && JS.strictEquals(key, options.get("cdataPropName"))) {
      return indentate(level) + "<![CDATA[" + BuilderUtil.safeCdata(val) + "]]>" + newLine();
    }
    if (!JS.strictEquals(options.get("commentPropName"), Boolean.FALSE)
        && JS.strictEquals(key, options.get("commentPropName"))) {
      return indentate(level) + "<!--" + BuilderUtil.safeComment(val) + "-->" + newLine();
    }
    if (startsWithQuestionMark(key)) {
      return indentate(level) + '<' + JS.toStr(key) + attrStr + '?' + tagEndChar();
    }
    Object textValue = JS.call(options.get("tagValueProcessor"),
        "this.options.tagValueProcessor", key, val);
    textValue = replaceEntitiesValue(textValue);
    if (JS.strictEquals(textValue, "")) {
      return indentate(level) + '<' + JS.toStr(key) + attrStr + closeTag(key) + tagEndChar();
    }
    return indentate(level) + '<' + JS.toStr(key) + attrStr + '>' + JS.toStr(textValue) + "</"
        + JS.toStr(key) + tagEndChar();
  }

  /**
   * Replaces the characters the {@code entities} option names.
   *
   * @param textValue the text
   * @return the text with its entities replaced
   */
  private Object replaceEntitiesValue(Object textValue) {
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

  /**
   * Tells whether the current path names a stop node.
   *
   * @param matcher the matcher of the current path
   * @return true when the content of the tag must be kept as it is
   */
  private boolean checkStopNode(Matcher matcher) {
    for (Expression expression : stopNodeExpressions) {
      if (matcher.matches(expression)) {
        return true;
      }
    }
    return false;
  }

  /**
   * The attribute name a property name stands for.
   *
   * @param name the property name
   * @return the attribute name, or false when the property is not an attribute
   */
  private Object isAttribute(String name) {
    if (attributesIgnored) {
      return Boolean.FALSE;
    }
    Object prefix = options.get("attributeNamePrefix");
    if (name.startsWith(JS.toStr(prefix))
        && !JS.strictEquals(name, options.get("textNodeName"))) {
      return JSString.substr(name, attrPrefixLen);
    }
    return Boolean.FALSE;
  }

  private String indentate(int level) {
    if (!format) {
      return "";
    }
    Object indentBy = options.get("indentBy");
    if (!(indentBy instanceof String text)) {
      throw JS.notAFunction("this.options.indentBy.repeat");
    }
    return text.repeat(level);
  }

  private String tagEndChar() {
    return format ? ">\n" : ">";
  }

  private String newLine() {
    return format ? "\n" : "";
  }

  private static boolean startsWithQuestionMark(Object key) {
    return key instanceof String text && !text.isEmpty() && text.charAt(0) == '?';
  }
}
