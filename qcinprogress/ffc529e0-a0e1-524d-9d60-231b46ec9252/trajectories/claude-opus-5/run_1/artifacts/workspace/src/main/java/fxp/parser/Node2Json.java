/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlparser/node2json.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.deps.pathexpr.Matcher;
import fxp.deps.pathexpr.MatcherView;
import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSNull;
import fxp.js.JSObject;
import fxp.js.JSString;

/**
 * Turns the ordered tree into the plain object the parser returns.
 *
 * <p>Children with the same name collapse into an array, a tag whose only child is text
 * collapses into that text, and attributes are added after the children of their tag.</p>
 */
public final class Node2Json {

  private Node2Json() {
  }

  /**
   * Compresses an ordered tree.
   *
   * @param node the children of the document
   * @param options the built options
   * @param matcher the matcher to track the path with
   * @param readonlyMatcher the read-only view callbacks receive
   * @return the plain object
   */
  public static JSObject prettify(Object node, JSObject options, Matcher matcher,
      MatcherView readonlyMatcher) {
    return compress(node, options, matcher, readonlyMatcher);
  }

  private static JSObject compress(Object arr, JSObject options, Matcher matcher,
      MatcherView readonlyMatcher) {
    Object text = null;
    boolean textSeen = false;
    JSObject compressedObj = new JSObject();
    Object textNodeName = options.get("textNodeName");
    Object length = JS.getProperty(arr, "length");
    for (int i = 0; JS.lessThan((double) i, length); i++) {
      Object tagObj = JS.getProperty(arr, Integer.toString(i));
      String property = propName(tagObj);
      if (property != null && !JS.strictEquals(property, textNodeName)) {
        Object attributes = JS.getProperty(tagObj, ":@");
        JSObject rawAttrs = stripAttributePrefix(JS.truthy(attributes) ? attributes : new JSObject(),
            options.get("attributeNamePrefix"));
        matcher.push(property, rawAttrs, null);
      }
      if (JS.strictEquals(property, textNodeName)) {
        if (!textSeen) {
          text = JS.getProperty(tagObj, property);
          textSeen = true;
        } else {
          text = JS.concat(text, JS.concat("", JS.getProperty(tagObj, property)));
        }
      } else if (property == null) {
        continue;
      } else if (JS.truthy(JS.getProperty(tagObj, property))) {
        Object val = compress(JS.getProperty(tagObj, property), options, matcher,
            readonlyMatcher);
        boolean isLeaf = isLeafTag((JSObject) val, options);
        if (((JSObject) val).size() == 0 && JS.truthy(options.get("alwaysCreateTextNode"))) {
          ((JSObject) val).put(JS.toStr(textNodeName), "");
        }
        Object nodeAttributes = JS.getProperty(tagObj, ":@");
        if (JS.truthy(nodeAttributes)) {
          assignAttributes((JSObject) val, nodeAttributes, readonlyMatcher, options);
        } else if (((JSObject) val).size() == 1
            && ((JSObject) val).get(JS.toStr(textNodeName)) != null
            && !JS.truthy(options.get("alwaysCreateTextNode"))) {
          val = ((JSObject) val).get(JS.toStr(textNodeName));
        } else if (((JSObject) val).size() == 0) {
          if (JS.truthy(options.get("alwaysCreateTextNode"))) {
            ((JSObject) val).put(JS.toStr(textNodeName), "");
          } else {
            val = "";
          }
        }
        Object metadata = tagObj instanceof JSObject holder ? holder.metadata() : null;
        if (metadata != null && JS.isObject(val)) {
          ((JSObject) val).setMetadata(metadata);
        }
        if (compressedObj.get(property) != null && compressedObj.hasOwn(property)) {
          if (!JS.isArray(compressedObj.get(property))) {
            compressedObj.put(property, JSArray.of(compressedObj.get(property)));
          }
          ((JSArray) compressedObj.get(property)).push(val);
        } else {
          Object jpathOrMatcher = JS.truthy(options.get("jPath")) ? readonlyMatcher.toString()
              : readonlyMatcher;
          if (JS.truthy(JS.call(options.get("isArray"), "options.isArray", property,
              jpathOrMatcher, isLeaf))) {
            compressedObj.put(property, JSArray.of(val));
          } else {
            compressedObj.put(property, val);
          }
        }
        if (!JS.strictEquals(property, textNodeName)) {
          matcher.pop();
        }
      }
    }
    if (text instanceof String line) {
      if (!line.isEmpty()) {
        compressedObj.put(JS.toStr(textNodeName), line);
      }
    } else if (textSeen) {
      compressedObj.put(JS.toStr(textNodeName), text);
    }
    return compressedObj;
  }

  /**
   * The name of the tag a child object stands for.
   *
   * @param obj the child object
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
   * The attributes of a tag under their plain names, for the matcher to see.
   *
   * @param attrs the attribute map
   * @param prefix the attribute name prefix
   * @return the attributes without the prefix
   */
  private static JSObject stripAttributePrefix(Object attrs, Object prefix) {
    if (!JS.truthy(attrs) || !JS.isObject(attrs)) {
      return new JSObject();
    }
    if (!JS.truthy(prefix)) {
      return (JSObject) attrs;
    }
    JSObject rawAttrs = new JSObject();
    String text = JS.toStr(prefix);
    for (String key : JS.keys(attrs)) {
      Object value = JS.getProperty(attrs, key);
      if (key.startsWith(text)) {
        rawAttrs.put(key.substring(text.length()), value);
      } else {
        rawAttrs.put(key, value);
      }
    }
    return rawAttrs;
  }

  /**
   * Adds the attributes of a tag to its object.
   *
   * @param obj the object of the tag
   * @param attrMap the attribute map
   * @param readonlyMatcher the read-only matcher
   * @param options the built options
   */
  private static void assignAttributes(JSObject obj, Object attrMap, MatcherView readonlyMatcher,
      JSObject options) {
    if (!JS.truthy(attrMap)) {
      return;
    }
    Object prefixOption = options.get("attributeNamePrefix");
    String prefix = JS.toStr(prefixOption);
    for (String attrName : JS.keys(attrMap)) {
      String rawAttrName = attrName;
      if (attrName.startsWith(prefix)) {
        int prefixLength = (int) JS.toNumber(JS.getProperty(prefixOption, "length"));
        rawAttrName = JSString.substring(attrName, prefixLength);
      }
      Object jpathOrMatcher = JS.truthy(options.get("jPath"))
          ? readonlyMatcher.toString() + "." + rawAttrName : readonlyMatcher;
      Object value = JS.getProperty(attrMap, attrName);
      if (JS.truthy(JS.call(options.get("isArray"), "options.isArray", attrName, jpathOrMatcher,
          Boolean.TRUE, Boolean.TRUE))) {
        obj.put(attrName, JSArray.of(value));
      } else {
        obj.put(attrName, value);
      }
    }
  }

  /**
   * Tells whether a tag has no element children, which {@code isArray} is told about.
   *
   * @param obj the object of the tag
   * @param options the built options
   * @return true when the tag holds nothing but text
   */
  private static boolean isLeafTag(JSObject obj, JSObject options) {
    Object textNodeName = options.get("textNodeName");
    int propCount = obj.size();
    if (propCount == 0) {
      return true;
    }
    Object text = obj.get(JS.toStr(textNodeName));
    return propCount == 1 && (JS.truthy(text) || text instanceof Boolean
        || JS.strictEquals(text, 0.0));
  }
}
