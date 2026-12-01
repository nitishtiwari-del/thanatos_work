/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlparser/xmlNode.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSObject;

/**
 * One node of the ordered tree the parser builds.
 *
 * <p>A node holds its tag name, its children in document order and its attribute map. Each child
 * is an object with one property, named after the child's tag, so that the order of mixed
 * content is kept.</p>
 */
public final class XmlNode {

  /** The name the library uses for the metadata property where {@code Symbol} is missing. */
  public static final String METADATA_SYMBOL = "@@xmlMetadata";

  private Object tagname;
  private final JSArray child = new JSArray();
  private JSObject attributes = JSObject.withoutPrototype();

  /**
   * Creates a node.
   *
   * @param tagname the tag name, which a callback may have turned into any value
   */
  public XmlNode(Object tagname) {
    this.tagname = tagname;
  }

  /**
   * The tag name.
   *
   * @return the name
   */
  public Object tagname() {
    return tagname;
  }

  /**
   * Renames the node.
   *
   * @param name the new name
   */
  public void setTagname(Object name) {
    this.tagname = name;
  }

  /**
   * The children, in document order.
   *
   * @return the child list
   */
  public JSArray child() {
    return child;
  }

  /**
   * The attribute map.
   *
   * @return the attributes, a prototype-less object
   */
  public JSObject attributes() {
    return attributes;
  }

  /**
   * Replaces the attribute map.
   *
   * @param value the new attributes, which may be any value
   */
  public void setAttributes(JSObject value) {
    this.attributes = value;
  }

  /**
   * Adds a value as a child under a property name.
   *
   * @param key the property name
   * @param value the value
   */
  public void add(Object key, Object value) {
    String name = JS.toStr(key);
    if (name.equals("__proto__")) {
      name = "#__proto__";
    }
    JSObject entry = new JSObject();
    entry.put(name, value);
    child.push(entry);
  }

  /**
   * Adds a node as a child, with its attributes when it has any.
   *
   * @param node the child node
   * @param startIndex where the child starts in the document, or null to record nothing
   */
  public void addChild(XmlNode node, Integer startIndex) {
    if (JS.strictEquals(node.tagname, "__proto__")) {
      node.tagname = "#__proto__";
    }
    JSObject entry = new JSObject();
    if (node.attributes != null && node.attributes.size() > 0) {
      entry.put(JS.toStr(node.tagname), node.child);
      entry.put(":@", node.attributes);
    } else {
      entry.put(JS.toStr(node.tagname), node.child);
    }
    child.push(entry);
    addStartIndex(startIndex);
  }

  /**
   * Records where the last child starts in the document.
   *
   * @param startIndex the index, or null to record nothing
   */
  public void addStartIndex(Integer startIndex) {
    if (startIndex != null) {
      JSObject metadata = new JSObject();
      metadata.put("startIndex", (double) startIndex);
      ((JSObject) child.get(child.length() - 1)).setMetadata(metadata);
    }
  }

  /**
   * Records where the last child ends in the document, unless it already carries an end.
   *
   * @param endIndex the index
   */
  public void addEndIndex(int endIndex) {
    Object lastChild = child.get(child.length() - 1);
    if (lastChild instanceof JSObject entry && entry.metadata() instanceof JSObject metadata
        && metadata.get("endIndex") == null) {
      metadata.put("endIndex", (double) endIndex);
    }
  }
}
