// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;

/**
 * A node of the parser's ordered tree: a tag with its name, its children in order, and
 * its attributes, with the metadata the captureMetaData option asks for.
 */
public final class XmlNode {

  /** The tag name, which a transformTagName callback may have turned into any value. */
  private JsValue tagname;

  /** The nested tags, text, cdata and comments, in order. */
  private final JsArray child = JsValue.array();

  /** The attributes map, or null when the tag has none. */
  private JsObject attributes;

  /** Creates a node with the given tag name and an empty attributes map. */
  public XmlNode(JsValue tagname) {
    this.tagname = tagname;
    this.attributes = JsValue.nullProtoObject();
  }

  /** Creates a node with the given tag name. */
  public static XmlNode of(JsValue tagname) {
    return new XmlNode(tagname);
  }

  /** Returns the tag name. */
  public JsValue tagname() {
    return tagname;
  }

  /** Replaces the tag name. */
  public void setTagname(JsValue tagname) {
    this.tagname = tagname;
  }

  /** Returns the children in order. */
  public JsArray child() {
    return child;
  }

  /** Returns the attributes map, or null when the tag has none. */
  public JsObject attributes() {
    return attributes;
  }

  /** Replaces the attributes map. */
  public void setAttributes(JsObject attributes) {
    this.attributes = attributes;
  }

  /** Adds a child entry holding the key and the value, as the parser's add does. */
  public void add(String key, JsValue value) {
    if ("__proto__".equals(key)) {
      key = "#__proto__";
    }
    JsObject entry = JsValue.object();
    entry.set(key, value);
    child.push(entry);
  }

  /** Adds the node as a child entry, with its attributes and metadata start index. */
  public void addChild(XmlNode node, JsValue startIndex) {
    if (node.tagname.isString() && "__proto__".equals(node.tagname.asString())) {
      node.tagname = JsValue.of("#__proto__");
    }
    JsObject entry = JsValue.object();
    String name = node.tagname.toDisplayString();
    if (node.attributes != null && node.attributes.size() > 0) {
      entry.set(name, node.child);
      entry.set(":@", node.attributes);
    } else {
      entry.set(name, node.child);
    }
    child.push(entry);
    addStartIndex(startIndex);
  }

  /** Attaches the start index to the last child entry, when it is given. */
  public void addStartIndex(JsValue startIndex) {
    if (!startIndex.isUndefined()) {
      JsObject metadata = JsValue.object();
      metadata.set("startIndex", startIndex);
      lastChild().setXmlMetadata(metadata);
    }
  }

  /** Adds the end index to the metadata of the last child entry, when it has none yet. */
  public void addEndIndex(int endIndex) {
    if (child.isEmpty()) {
      return;
    }
    JsObject last = (JsObject) child.at(child.size() - 1);
    if (last.hasXmlMetadata()) {
      JsObject metadata = (JsObject) last.getXmlMetadata();
      if (metadata.get("endIndex").isUndefined()) {
        metadata.set("endIndex", JsValue.of(endIndex));
      }
    }
  }

  /** Returns the last child entry. */
  private JsObject lastChild() {
    return (JsObject) child.at(child.size() - 1);
  }
}
