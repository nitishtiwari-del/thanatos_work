// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsMatcherView;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.pathmatcher.Matcher;
import io.github.naturalintelligence.fastxml.pathmatcher.MatcherView;

import java.util.ArrayList;
import java.util.List;

/**
 * Compresses the parser's ordered tree into a JavaScript object: repeated tags become
 * arrays, text nodes become the textNodeName property, attribute lists are merged in
 * and the metadata of the ordered tree is copied to the objects it belongs to.
 */
public final class Node2Json {

  private final ParserOptions options;

  /** Creates the compressor with the parser's built options. */
  public Node2Json(ParserOptions options) {
    this.options = options;
  }

  /** Compresses the ordered result of the parser into an object. */
  public JsObject prettify(JsArray node, Matcher matcher, MatcherView readonlyMatcher) {
    return compress(node, matcher, readonlyMatcher).asObject();
  }

  /** Compresses one level of the ordered tree, collecting its text nodes. */
  private JsValue compress(JsValue arr, Matcher matcher, MatcherView readonlyMatcher) {
    JsValue text = JsValue.UNDEFINED;
    JsObject compressedObj = JsValue.object();
    String textNodeName = options.textNodeName();
    int length = (int) OrderedObjParser.jsLength(arr);
    for (int i = 0; i < length; i++) {
      JsValue tagObj = arr.getElement(i);
      String property = propName(tagObj);
      boolean isText = JsValue.strictEquals(JsValue.of(property),
          options.get("textNodeName"));
      if (property != null && !isText) {
        matcher.push(JsValue.of(property),
            stripAttributePrefix(
                tagObj.get(":@").truthy() ? tagObj.get(":@") : JsValue.object(),
                options.get("attributeNamePrefix")));
      }
      if (isText) {
        if (text.isUndefined()) {
          text = tagObj.get(property);
        } else {
          text = JsValue.of(text.toDisplayString() + tagObj.get(property).toDisplayString());
        }
        continue;
      }
      if (property == null) {
        continue;
      }
      JsValue children = tagObj.get(property);
      if (!children.truthy()) {
        continue;
      }
      JsValue val = compress(children, matcher, readonlyMatcher);
      boolean isLeaf = isLeafTag(val.asObject(), options);
      if (val.asObject().size() == 0 && options.truthy("alwaysCreateTextNode")) {
        val.asObject().set(textNodeName, JsValue.of(""));
      }
      if (tagObj.get(":@").truthy()) {
        assignAttributes(val.asObject(), tagObj.get(":@"), readonlyMatcher, options);
      } else if (val.asObject().size() == 1 && !val.asObject().get(textNodeName).isUndefined()
          && !options.truthy("alwaysCreateTextNode")) {
        val = val.asObject().get(textNodeName);
      } else if (val.asObject().size() == 0) {
        if (options.truthy("alwaysCreateTextNode")) {
          val.asObject().set(textNodeName, JsValue.of(""));
        } else {
          val = JsValue.of("");
        }
      }
      if (tagObj instanceof JsObject tag
          && tag.hasXmlMetadata() && val.isObject() && !val.isArray() && !val.isNull()) {
        val.asObject().setXmlMetadata(tag.getXmlMetadata());
      }
      if (!compressedObj.get(property).isUndefined() && compressedObj.containsKey(property)) {
        JsValue existing = compressedObj.value(property);
        if (!existing.isArray()) {
          JsArray list = JsValue.array();
          list.push(existing);
          compressedObj.set(property, list);
        }
        compressedObj.value(property).asArray().push(val);
      } else {
        JsValue jPathArgument = options.truthy("jPath")
            ? JsValue.of(readonlyMatcher.toString()) : JsMatcherView.of(readonlyMatcher);
        if (isArrayCallback(JsValue.of(property), jPathArgument, JsValue.of(isLeaf)).truthy()) {
          JsArray list = JsValue.array();
          list.push(val);
          compressedObj.set(property, list);
        } else {
          compressedObj.set(property, val);
        }
      }
      if (property != null && !isText) {
        matcher.pop();
      }
    }
    if (text.isString()) {
      if (text.asString().length() > 0) {
        compressedObj.set(textNodeName, text);
      }
    } else if (!text.isUndefined()) {
      compressedObj.set(textNodeName, text);
    }
    return compressedObj;
  }

  /** Calls the isArray option, or throws the error the runtime reports for a non-function. */
  private JsValue isArrayCallback(JsValue property, JsValue jPathArgument, JsValue isLeaf) {
    JsValue fn = options.get("isArray");
    if (!fn.isFunction()) {
      throw JsError.typeError("options.isArray is not a function");
    }
    return fn.asFunction().call(property, jPathArgument, isLeaf);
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

  /** Strips the attribute prefix from the attribute map, for the matcher's path. */
  private static JsObject stripAttributePrefix(JsValue attrs, JsValue prefix) {
    JsObject rawAttrs = JsValue.object();
    if (!attrs.truthy() || !attrs.isObject()) {
      return rawAttrs;
    }
    if (!prefix.truthy()) {
      return attrs.asObject();
    }
    String prefixText = prefix.toDisplayString();
    JsObject map = attrs.asObject();
    for (String key : map.keys()) {
      if (key.startsWith(prefixText)) {
        rawAttrs.set(key.substring(prefixText.length()), map.value(key));
      } else {
        rawAttrs.set(key, map.value(key));
      }
    }
    return rawAttrs;
  }

  /** Copies the attribute list of the tag into the compressed object. */
  private static void assignAttributes(JsObject obj, JsValue attrMap,
      MatcherView readonlyMatcher, ParserOptions options) {
    if (!attrMap.truthy()) {
      return;
    }
    String prefix = options.get("attributeNamePrefix").toDisplayString();
    for (String attrName : keysOf(attrMap)) {
      String rawAttrName = attrName.startsWith(prefix)
          ? attrName.substring(prefix.length()) : attrName;
      JsValue jPathArgument = options.truthy("jPath")
          ? JsValue.of(readonlyMatcher.toString() + "." + rawAttrName)
          : JsMatcherView.of(readonlyMatcher);
      JsValue fn = options.get("isArray");
      if (!fn.isFunction()) {
        throw JsError.typeError("this.options.isArray is not a function");
      }
      if (fn.asFunction().call(JsValue.of(attrName), jPathArgument, JsValue.TRUE,
          JsValue.TRUE).truthy()) {
        JsArray list = JsValue.array();
        list.push(propertyOf(attrMap, attrName));
        obj.set(attrName, list);
      } else {
        obj.set(attrName, propertyOf(attrMap, attrName));
      }
    }
  }

  /** Returns the keys the runtime's Object.keys returns for the value. */
  private static List<String> keysOf(JsValue value) {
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
      return value.asObject().keys();
    }
    return keys;
  }

  /** Returns the property of a value, as a member access does. */
  private static JsValue propertyOf(JsValue value, String name) {
    if (value.isUndefined() || value.isNull()) {
      return JsValue.UNDEFINED;
    }
    return value.get(name);
  }

  /** Returns true when the object holds nothing but its text node. */
  private static boolean isLeafTag(JsObject obj, ParserOptions options) {
    String textNodeName = options.textNodeName();
    int propCount = obj.size();
    if (propCount == 0) {
      return true;
    }
    JsValue textValue = obj.get(textNodeName);
    if (propCount == 1 && (textValue.truthy() || textValue.isBoolean()
        || (textValue.isNumber() && textValue.asNumber() == 0))) {
      return true;
    }
    return false;
  }
}
