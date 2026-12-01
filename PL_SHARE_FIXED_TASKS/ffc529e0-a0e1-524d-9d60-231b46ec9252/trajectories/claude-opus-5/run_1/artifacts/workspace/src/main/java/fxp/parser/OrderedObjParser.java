/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlparser/OrderedObjParser.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.deps.entities.Entities;
import fxp.deps.entities.EntityDecoder;
import fxp.deps.isunsafe.IsUnsafe;
import fxp.deps.pathexpr.Expression;
import fxp.deps.pathexpr.ExpressionSet;
import fxp.deps.pathexpr.Matcher;
import fxp.deps.pathexpr.MatcherView;
import fxp.deps.strnum.StrNum;
import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSMap;
import fxp.js.JSNull;
import fxp.js.JSNumber;
import fxp.js.JSObject;
import fxp.js.JSString;
import fxp.js.regexp.MatchResult;
import fxp.js.regexp.RegExpPattern;
import fxp.js.regexp.StringMatching;
import java.util.ArrayList;
import java.util.List;

/**
 * Reads XML text into the ordered tree of {@link XmlNode}s the parser works with.
 *
 * <p>The scan goes forward through the document one character at a time, recognizing tags,
 * processing instructions, comments, CDATA sections and the DOCTYPE declaration, and keeping the
 * current path in a matcher so that every callback sees where it is.</p>
 */
public final class OrderedObjParser {

  private static final RegExpPattern LINE_BREAKS = RegExpPattern.compile("\\r\\n?", "g");
  private static final RegExpPattern ATTRIBUTES =
      RegExpPattern.compile("([^\\s=]+)\\s*(=\\s*(['\"])([\\s\\S]*?)\\3)?", "gm");
  private static final RegExpPattern WHITESPACE = RegExpPattern.compile("\\s", "");

  private final JSObject options;
  private final List<XmlNode> tagsNodeStack = new ArrayList<>();
  private final JSFunction ignoreAttributesFn;
  private final EntityDecoderRef entityDecoder;
  private final Matcher matcher = new Matcher();
  private final MatcherView readonlyMatcher = matcher.readOnly();
  private final ExpressionSet stopNodeExpressionsSet = new ExpressionSet();
  private boolean doctypefound;
  private boolean isCurrentNodeStopNode;

  /**
   * Creates a parser.
   *
   * @param options the built options
   * @param externalEntities the entities {@code addEntity} registered
   */
  public OrderedObjParser(JSObject options, JSObject externalEntities) {
    this.options = options;
    this.ignoreAttributesFn = IgnoreAttributes.of(options.get("ignoreAttributes"));
    if (JS.truthy(options.get("entityDecoder"))) {
      this.entityDecoder = new EntityDecoderRef(options.get("entityDecoder"));
    } else {
      Object namedEntities = Entities.xml();
      Object htmlEntities = options.get("htmlEntities");
      if ("object".equals(JS.typeOf(htmlEntities)) && htmlEntities != JSNull.NULL) {
        namedEntities = htmlEntities;
      } else if (JS.strictEquals(htmlEntities, Boolean.TRUE)) {
        namedEntities = JS.assign(JS.assign(new JSObject(), Entities.commonHtml()),
            Entities.currency());
      }
      JSObject decoderOptions = new JSObject();
      decoderOptions.put("namedEntities",
          JS.assign(JS.assign(new JSObject(), namedEntities), externalEntities));
      decoderOptions.put("numericAllowed", htmlEntities);
      JSObject limit = new JSObject();
      Object processEntities = options.get("processEntities");
      limit.put("maxTotalExpansions", JS.getProperty(processEntities, "maxTotalExpansions"));
      limit.put("maxExpandedLength", JS.getProperty(processEntities, "maxExpandedLength"));
      limit.put("applyLimitsTo", JS.getProperty(processEntities, "appliesTo"));
      decoderOptions.put("limit", limit);
      decoderOptions.put("onInputEntity", (JSFunction) args -> {
        Object value = JSFunction.arg(args, 1);
        return IsUnsafe.inHtmlOrXml(value) ? EntityDecoder.ACTION_BLOCK
            : EntityDecoder.ACTION_ALLOW;
      });
      this.entityDecoder = new EntityDecoderRef(new EntityDecoder(decoderOptions));
    }
    Object stopNodes = options.get("stopNodes");
    if (JS.truthy(stopNodes) && JS.greaterThan(JS.getProperty(stopNodes, "length"), 0.0)) {
      Object count = JS.getProperty(stopNodes, "length");
      for (int i = 0; JS.lessThan((double) i, count); i++) {
        Object stopNodeExp = JS.getProperty(stopNodes, Integer.toString(i));
        if (stopNodeExp instanceof String text) {
          stopNodeExpressionsSet.add(new Expression(text, null));
        } else if (stopNodeExp instanceof Expression expression) {
          stopNodeExpressionsSet.add(expression);
        }
      }
      stopNodeExpressionsSet.seal();
    }
  }

  /**
   * The matcher that tracks the current path, which the output builder goes on using.
   *
   * @return the matcher
   */
  public Matcher matcher() {
    return matcher;
  }

  /**
   * The read-only view of the matcher, which callbacks receive.
   *
   * @return the view
   */
  public MatcherView readonlyMatcher() {
    return readonlyMatcher;
  }

  /**
   * Parses a document into the ordered tree.
   *
   * @param input the document text
   * @return the children of the root, which is the document itself
   */
  public JSArray parseXml(String input) {
    String xmlData = StringMatching.replaceAll(input, LINE_BREAKS, "\n");
    XmlNode xmlObj = new XmlNode("!xml");
    XmlNode currentNode = xmlObj;
    StringBuilder textData = new StringBuilder();
    matcher.reset();
    entityDecoder.reset();
    doctypefound = false;
    DocTypeReader docTypeReader = new DocTypeReader(options.get("processEntities"));
    int xmlLen = xmlData.length();
    for (int i = 0; i < xmlLen; i++) {
      char ch = xmlData.charAt(i);
      if (ch == '<') {
        int c1 = JSString.charCodeAt(xmlData, i + 1);
        if (c1 == 47) {
          int closeIndex = findClosingIndex(xmlData, ">", i, "Closing Tag is not closed.");
          String tagNameText = JSString.trim(JSString.substring(xmlData, i + 2, closeIndex));
          Object tagName = tagNameText;
          if (JS.truthy(options.get("removeNSPrefix"))) {
            int colonIndex = tagNameText.indexOf(':');
            if (colonIndex != -1) {
              tagName = JSString.substr(tagNameText, colonIndex + 1);
            }
          }
          tagName = transformTagName(options.get("transformTagName"), tagName, "").tagName();
          if (currentNode != null) {
            textData = saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
          }
          Object lastTagName = matcher.getCurrentTag();
          if (JS.truthy(tagName) && unpairedTagsSet().has(tagName)) {
            throw JSError.error("Unpaired tag can not be used as closing tag: </"
                + JS.toStr(tagName) + ">");
          }
          if (JS.truthy(lastTagName) && unpairedTagsSet().has(lastTagName)) {
            matcher.pop();
            if (!tagsNodeStack.isEmpty()) {
              tagsNodeStack.remove(tagsNodeStack.size() - 1);
            }
          }
          matcher.pop();
          isCurrentNodeStopNode = false;
          currentNode = tagsNodeStack.isEmpty() ? xmlObj
              : tagsNodeStack.remove(tagsNodeStack.size() - 1);
          if (JS.truthy(options.get("captureMetaData"))) {
            currentNode.addEndIndex(closeIndex + 1);
          }
          textData.setLength(0);
          i = closeIndex;
        } else if (c1 == 63) {
          TagExpression tagData = readTagExp(xmlData, i, false, "?>");
          if (tagData == null) {
            throw JSError.error("Pi Tag is not closed.");
          }
          textData = saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
          Object attsMap = buildAttributesMap(tagData.tagExp(), matcher, tagData.tagName(), true);
          if (JS.truthy(attsMap)) {
            Object version = JS.getProperty(attsMap,
                JS.concat(options.get("attributeNamePrefix"), "version"));
            double parsed = JS.toNumber(version);
            Object numeric = parsed == 0 || Double.isNaN(parsed) ? 1.0 : parsed;
            entityDecoder.setXmlVersion(numeric);
            docTypeReader.setXmlVersion(numeric);
          }
          if ((JS.truthy(options.get("ignoreDeclaration"))
              && JS.strictEquals(tagData.tagName(), "?xml"))
              || JS.truthy(options.get("ignorePiTags"))) {
            // the declaration or the processing instruction is dropped
          } else {
            XmlNode childNode = new XmlNode(tagData.tagName());
            childNode.add(options.get("textNodeName"), "");
            if (!JS.strictEquals(tagData.tagName(), tagData.tagExp()) && tagData.attrExpPresent()
                && !JS.strictEquals(options.get("ignoreAttributes"), Boolean.TRUE)) {
              childNode.setAttributes(attsMap instanceof JSObject map ? map : null);
            }
            addChild(currentNode, childNode, readonlyMatcher, i);
            if (JS.truthy(options.get("captureMetaData"))) {
              currentNode.addEndIndex(tagData.closeIndex() + 2);
            }
          }
          i = tagData.closeIndex() + 1;
        } else if (c1 == 33 && JSString.charCodeAt(xmlData, i + 2) == 45
            && JSString.charCodeAt(xmlData, i + 3) == 45) {
          int endIndex = findClosingIndex(xmlData, "-->", i + 4, "Comment is not closed.");
          if (JS.truthy(options.get("commentPropName"))) {
            String comment = JSString.substring(xmlData, i + 4, endIndex - 2);
            textData = saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
            JSObject entry = new JSObject();
            entry.put(JS.toStr(options.get("textNodeName")), comment);
            currentNode.add(options.get("commentPropName"), JSArray.of(entry));
          }
          i = endIndex;
        } else if (c1 == 33 && JSString.charCodeAt(xmlData, i + 2) == 68) {
          if (doctypefound) {
            throw JSError.error("Multiple DOCTYPE declarations found.");
          }
          doctypefound = true;
          DocTypeReader.Result result = docTypeReader.readDocType(xmlData, i);
          entityDecoder.addInputEntities(result.entities());
          i = result.index();
        } else if (c1 == 33 && JSString.charCodeAt(xmlData, i + 2) == 91) {
          int closeIndex = findClosingIndex(xmlData, "]]>", i, "CDATA is not closed.") - 2;
          String tagExp = JSString.substring(xmlData, i + 9, closeIndex);
          textData = saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
          Object val = parseTextData(tagExp, currentNode.tagname(), readonlyMatcher, true, false,
              true, true);
          if (val == null || val == JSNull.NULL) {
            val = "";
          }
          if (JS.truthy(options.get("cdataPropName"))) {
            JSObject entry = new JSObject();
            entry.put(JS.toStr(options.get("textNodeName")), tagExp);
            currentNode.add(options.get("cdataPropName"), JSArray.of(entry));
          } else {
            currentNode.add(options.get("textNodeName"), val);
          }
          i = closeIndex + 2;
        } else {
          TagExpression result = readTagExp(xmlData, i, JS.truthy(options.get("removeNSPrefix")),
              ">");
          if (result == null) {
            String context = JSString.substring(xmlData, Math.max(0, i - 50),
                Math.min(xmlLen, i + 50));
            throw JSError.error("readTagExp returned undefined at position " + i + ". Context: \""
                + context + "\"");
          }
          Object tagName = result.tagName();
          Object rawTagName = result.rawTagName();
          Object tagExp = result.tagExp();
          boolean attrExpPresent = result.attrExpPresent();
          int closeIndex = result.closeIndex();
          TagNames transformed = transformTagName(options.get("transformTagName"), tagName,
              tagExp);
          tagName = transformed.tagName();
          tagExp = transformed.tagExp();
          if (JS.truthy(options.get("strictReservedNames"))
              && (JS.strictEquals(tagName, options.get("commentPropName"))
                  || JS.strictEquals(tagName, options.get("cdataPropName"))
                  || JS.strictEquals(tagName, options.get("textNodeName"))
                  || JS.strictEquals(tagName, options.get("attributesGroupName")))) {
            throw JSError.error("Invalid tag name: " + JS.toStr(tagName));
          }
          if (currentNode != null && textData.length() > 0
              && !JS.strictEquals(currentNode.tagname(), "!xml")) {
            textData = saveTextToParentTag(textData, currentNode, readonlyMatcher, Boolean.FALSE);
          }
          XmlNode lastTag = currentNode;
          if (lastTag != null && unpairedTagsSet().has(lastTag.tagname())) {
            currentNode = tagsNodeStack.isEmpty() ? null
                : tagsNodeStack.remove(tagsNodeStack.size() - 1);
            matcher.pop();
          }
          boolean isSelfClosing = false;
          Object tagExpLength = JS.getProperty(tagExp, "length");
          if (JS.greaterThan(tagExpLength, 0.0)
              && lastIndexOfSlash(tagExp) == (int) JS.toNumber(tagExpLength) - 1) {
            isSelfClosing = true;
            Object tagNameLength = JS.getProperty(tagName, "length");
            Object lastUnit = JS.getProperty(tagName,
                JS.toStr(JS.add(tagNameLength, -1.0)));
            if (JS.strictEquals(lastUnit, "/")) {
              tagName = substrOf(tagName, "tagName", (int) JS.toNumber(tagNameLength) - 1);
              tagExp = tagName;
            } else {
              tagExp = substrOf(tagExp, "tagExp", (int) JS.toNumber(tagExpLength) - 1);
            }
            attrExpPresent = !JS.strictEquals(tagName, tagExp);
          }
          JSObject prefixedAttrs = null;
          Object namespace = extractNamespace(rawTagName);
          if (!JS.strictEquals(tagName, xmlObj.tagname())) {
            matcher.push(tagName, new JSObject(), namespace);
          }
          if (!JS.strictEquals(tagName, tagExp) && attrExpPresent) {
            Object built = buildAttributesMap(tagExp, matcher, tagName, false);
            if (JS.truthy(built)) {
              prefixedAttrs = built instanceof JSObject map ? map : null;
            }
          }
          if (!JS.strictEquals(tagName, xmlObj.tagname())) {
            isCurrentNodeStopNode = isItStopNode();
          }
          int startIndex = i;
          if (isCurrentNodeStopNode) {
            Object tagContent = "";
            if (isSelfClosing) {
              i = result.closeIndex();
            } else if (unpairedTagsSet().has(tagName)) {
              i = result.closeIndex();
            } else {
              StopNodeData data = readStopNodeData(xmlData, rawTagName, closeIndex + 1);
              if (data == null) {
                throw JSError.error("Unexpected end of " + JS.toStr(rawTagName));
              }
              i = data.index();
              tagContent = data.tagContent();
            }
            XmlNode childNode = new XmlNode(tagName);
            if (prefixedAttrs != null) {
              childNode.setAttributes(prefixedAttrs);
            }
            childNode.add(options.get("textNodeName"), tagContent);
            matcher.pop();
            isCurrentNodeStopNode = false;
            addChild(currentNode, childNode, readonlyMatcher, startIndex);
            if (JS.truthy(options.get("captureMetaData"))) {
              currentNode.addEndIndex(i + 1);
            }
          } else {
            if (isSelfClosing) {
              TagNames again = transformTagName(options.get("transformTagName"), tagName, tagExp);
              tagName = again.tagName();
              XmlNode childNode = new XmlNode(tagName);
              if (prefixedAttrs != null) {
                childNode.setAttributes(prefixedAttrs);
              }
              addChild(currentNode, childNode, readonlyMatcher, startIndex);
              if (JS.truthy(options.get("captureMetaData"))) {
                currentNode.addEndIndex(closeIndex + 1);
              }
              matcher.pop();
              isCurrentNodeStopNode = false;
            } else if (unpairedTagsSet().has(tagName)) {
              XmlNode childNode = new XmlNode(tagName);
              if (prefixedAttrs != null) {
                childNode.setAttributes(prefixedAttrs);
              }
              addChild(currentNode, childNode, readonlyMatcher, startIndex);
              if (JS.truthy(options.get("captureMetaData"))) {
                currentNode.addEndIndex(result.closeIndex() + 1);
              }
              matcher.pop();
              isCurrentNodeStopNode = false;
              i = result.closeIndex();
              continue;
            } else {
              XmlNode childNode = new XmlNode(tagName);
              if (JS.greaterThan((double) tagsNodeStack.size(), options.get("maxNestedTags"))) {
                throw JSError.error("Maximum nested tags exceeded");
              }
              tagsNodeStack.add(currentNode);
              if (prefixedAttrs != null) {
                childNode.setAttributes(prefixedAttrs);
              }
              addChild(currentNode, childNode, readonlyMatcher, startIndex);
              currentNode = childNode;
            }
            textData.setLength(0);
            i = closeIndex;
          }
        }
      } else {
        textData.append(ch);
      }
    }
    return xmlObj.child();
  }

  private JSMap unpairedTagsSet() {
    return (JSMap) options.get("unpairedTagsSet");
  }

  /**
   * The {@code lastIndexOf("/")} of a tag expression, which a callback may have turned into
   * something other than a string.
   *
   * @param tagExp the tag expression
   * @return the index of the last slash, or -1 when there is none
   */
  private static int lastIndexOfSlash(Object tagExp) {
    if (tagExp instanceof String text) {
      return text.lastIndexOf('/');
    }
    if (tagExp instanceof JSArray array) {
      for (int i = array.length() - 1; i >= 0; i--) {
        if (JS.strictEquals(array.get(i), "/")) {
          return i;
        }
      }
      return -1;
    }
    throw JS.notAFunction("tagExp.lastIndexOf");
  }

  /**
   * The {@code substr(0, count)} of a value a callback may have turned into something other than
   * a string.
   *
   * @param value the value
   * @param expression the source text of the call, used in the error message
   * @param count how many code units to keep
   * @return the shortened string
   */
  private static Object substrOf(Object value, String expression, int count) {
    if (value instanceof String text) {
      return JSString.substr(text, 0, count);
    }
    throw JS.notAFunction(expression + ".substr");
  }

  /**
   * Resolves a text value: trims it, replaces its entities and lets the callback see it.
   *
   * @param value the text
   * @param tagName the tag the text belongs to
   * @param jpath the matcher of the current path
   * @param dontTrim whether to keep the whitespace of the value
   * @param hasAttributes whether the tag has attributes
   * @param isLeafNode whether the tag has no element children
   * @param escapeEntities whether to leave the entities of the value alone
   * @return the value to store, or null when there is nothing to store
   */
  public Object parseTextData(Object value, Object tagName, Object jpath, boolean dontTrim,
      boolean hasAttributes, boolean isLeafNode, boolean escapeEntities) {
    if (value == null) {
      return null;
    }
    Object val = value;
    if (JS.truthy(options.get("trimValues")) && !dontTrim) {
      val = JSString.trim(JS.toStr(val));
    }
    if (JS.toStr(val).isEmpty()) {
      return null;
    }
    if (!escapeEntities) {
      val = replaceEntitiesValue(val, tagName, jpath);
    }
    Object jpathOrMatcher = JS.truthy(options.get("jPath")) ? JS.toStr(jpath) : jpath;
    Object newval = JS.call(options.get("tagValueProcessor"), "options.tagValueProcessor",
        tagName, val, jpathOrMatcher, hasAttributes, isLeafNode);
    if (newval == null || newval == JSNull.NULL) {
      return val;
    }
    if (!JS.typeOf(newval).equals(JS.typeOf(val)) || !JS.strictEquals(newval, val)) {
      return newval;
    }
    if (JS.truthy(options.get("trimValues"))) {
      return parseValue(val, options.get("parseTagValue"), options.get("numberParseOptions"));
    }
    String trimmedVal = JSString.trim(requireString(val, "val.trim"));
    if (JS.strictEquals(trimmedVal, val)) {
      return parseValue(val, options.get("parseTagValue"), options.get("numberParseOptions"));
    }
    return val;
  }

  private static String requireString(Object value, String expression) {
    if (!(value instanceof String text)) {
      throw JS.notAFunction(expression);
    }
    return text;
  }

  /**
   * Removes the namespace prefix of a name when the option asks for it.
   *
   * @param tagname the name
   * @return the name without its prefix
   */
  public Object resolveNameSpace(Object tagname) {
    if (!JS.truthy(options.get("removeNSPrefix"))) {
      return tagname;
    }
    String text = JS.toStr(tagname);
    List<String> tags = JSString.split(text, ":");
    String prefix = JSString.charIs(text, 0, '/') ? "/" : "";
    if (tags.get(0).equals("xmlns")) {
      return "";
    }
    if (tags.size() == 2) {
      return prefix + tags.get(1);
    }
    return tagname;
  }

  /**
   * Builds the attribute map of a tag.
   *
   * @param attrStr the attribute text
   * @param jpath the matcher of the current path
   * @param tagName the tag name
   * @param force whether to read the attributes even when they are ignored
   * @return the attributes, or null when the tag has none
   */
  public Object buildAttributesMap(Object attrStr, Matcher jpath, Object tagName, boolean force) {
    if (!force && (JS.strictEquals(options.get("ignoreAttributes"), Boolean.TRUE)
        || !(attrStr instanceof String))) {
      return null;
    }
    String text = JS.toStr(attrStr);
    List<MatchResult> matches = ParserUtil.getAllMatches(text, ATTRIBUTES);
    int len = matches.size();
    JSObject attrs = new JSObject();
    Object[] processedVals = new Object[len];
    boolean hasRawAttrs = false;
    JSObject rawAttrsForMatcher = new JSObject();
    for (int i = 0; i < len; i++) {
      Object attrName = resolveNameSpace(matches.get(i).group(1));
      String oldVal = matches.get(i).group(4);
      if (!JS.toStr(attrName).isEmpty() && oldVal != null) {
        Object val = oldVal;
        if (JS.truthy(options.get("trimValues"))) {
          val = JSString.trim(oldVal);
        }
        val = replaceEntitiesValue(val, tagName, readonlyMatcher);
        processedVals[i] = val;
        rawAttrsForMatcher.put(JS.toStr(attrName), val);
        hasRawAttrs = true;
      }
    }
    if (hasRawAttrs) {
      jpath.updateCurrent(rawAttrsForMatcher);
    }
    Object jpathStr = JS.truthy(options.get("jPath")) ? jpath.pathString() : readonlyMatcher;
    boolean hasAttrs = false;
    for (int i = 0; i < len; i++) {
      Object attrName = resolveNameSpace(matches.get(i).group(1));
      if (JS.truthy(ignoreAttributesFn.call(attrName, jpathStr))) {
        continue;
      }
      Object aName = JS.add(options.get("attributeNamePrefix"), attrName);
      if (!JS.toStr(attrName).isEmpty()) {
        if (JS.truthy(options.get("transformAttributeName"))) {
          aName = JS.call(options.get("transformAttributeName"),
              "options.transformAttributeName", aName);
        }
        aName = sanitizeName(aName);
        if (matches.get(i).group(4) != null) {
          Object oldVal = processedVals[i];
          Object newVal = JS.call(options.get("attributeValueProcessor"),
              "options.attributeValueProcessor", attrName, oldVal, jpathStr);
          if (newVal == null || newVal == JSNull.NULL) {
            attrs.put(JS.toStr(aName), oldVal);
          } else if (!JS.typeOf(newVal).equals(JS.typeOf(oldVal))
              || !JS.strictEquals(newVal, oldVal)) {
            attrs.put(JS.toStr(aName), newVal);
          } else {
            attrs.put(JS.toStr(aName), parseValue(oldVal, options.get("parseAttributeValue"),
                options.get("numberParseOptions")));
          }
          hasAttrs = true;
        } else if (JS.truthy(options.get("allowBooleanAttributes"))) {
          attrs.put(JS.toStr(aName), Boolean.TRUE);
          hasAttrs = true;
        }
      }
    }
    if (!hasAttrs) {
      return null;
    }
    if (JS.truthy(options.get("attributesGroupName")) && !JS.truthy(options.get("preserveOrder"))) {
      JSObject collection = new JSObject();
      collection.put(JS.toStr(options.get("attributesGroupName")), attrs);
      return collection;
    }
    return attrs;
  }

  /**
   * Hands a finished node to its parent, letting {@code updateTag} rename or drop it.
   *
   * @param currentNode the parent
   * @param childNode the node to add
   * @param matcherView the read-only matcher
   * @param startIndex where the node starts in the document
   */
  private void addChild(XmlNode currentNode, XmlNode childNode, MatcherView matcherView,
      int startIndex) {
    Integer recorded = JS.truthy(options.get("captureMetaData")) ? startIndex : null;
    Object jpathOrMatcher = JS.truthy(options.get("jPath")) ? matcherView.toString() : matcherView;
    Object result = JS.call(options.get("updateTag"), "this.options.updateTag",
        childNode.tagname(), jpathOrMatcher, childNode.attributes());
    if (JS.strictEquals(result, Boolean.FALSE)) {
      return;
    }
    if (result instanceof String name) {
      childNode.setTagname(name);
    }
    if (currentNode == null) {
      throw JS.cannotRead(null, "addChild");
    }
    currentNode.addChild(childNode, recorded);
  }

  /**
   * Replaces the entity references of a value, when the options allow it for this tag.
   *
   * @param val the value
   * @param tagName the tag the value belongs to
   * @param jpath the matcher of the current path
   * @return the value with its entities replaced
   */
  public Object replaceEntitiesValue(Object val, Object tagName, Object jpath) {
    Object entityConfig = options.get("processEntities");
    if (!JS.truthy(entityConfig) || !JS.truthy(JS.getProperty(entityConfig, "enabled"))) {
      return val;
    }
    Object allowedTags = JS.getProperty(entityConfig, "allowedTags");
    if (JS.truthy(allowedTags)) {
      Object jpathOrMatcher = JS.truthy(options.get("jPath")) ? JS.toStr(jpath) : jpath;
      boolean allowed;
      if (allowedTags instanceof JSArray array) {
        allowed = false;
        for (Object item : array.items()) {
          if (JS.strictEquals(item, tagName)) {
            allowed = true;
            break;
          }
        }
      } else {
        allowed = JS.truthy(JS.call(allowedTags, "entityConfig.allowedTags", tagName,
            jpathOrMatcher));
      }
      if (!allowed) {
        return val;
      }
    }
    Object tagFilter = JS.getProperty(entityConfig, "tagFilter");
    if (JS.truthy(tagFilter)) {
      Object jpathOrMatcher = JS.truthy(options.get("jPath")) ? JS.toStr(jpath) : jpath;
      if (!JS.truthy(JS.call(tagFilter, "entityConfig.tagFilter", tagName, jpathOrMatcher))) {
        return val;
      }
    }
    return entityDecoder.decode(val);
  }

  /**
   * Stores the text collected so far as a child of the tag it belongs to.
   *
   * @param textData the collected text
   * @param parentNode the tag the text belongs to
   * @param matcherView the read-only matcher
   * @param isLeafNode whether the tag has no element children, or null to work it out
   * @return an empty buffer, as the text has been stored
   */
  private StringBuilder saveTextToParentTag(StringBuilder textData, XmlNode parentNode,
      MatcherView matcherView, Boolean isLeafNode) {
    if (textData.length() > 0) {
      if (parentNode == null) {
        throw JS.cannotRead(null, isLeafNode == null ? "child" : "tagname");
      }
      boolean leaf = isLeafNode == null ? parentNode.child().length() == 0 : isLeafNode;
      boolean hasAttributes = parentNode.attributes() != null
          && parentNode.attributes().size() != 0;
      Object value = parseTextData(textData.toString(), parentNode.tagname(), matcherView, false,
          hasAttributes, leaf, false);
      if (value != null && !JS.strictEquals(value, "")) {
        parentNode.add(options.get("textNodeName"), value);
      }
      return new StringBuilder();
    }
    return textData;
  }

  /**
   * Tells whether the current path names a stop node.
   *
   * @return true when the tag's content must be kept as it is
   */
  private boolean isItStopNode() {
    if (stopNodeExpressionsSet.size() == 0) {
      return false;
    }
    return matcher.matchesAny(stopNodeExpressionsSet);
  }

  /** The text of a tag expression and where it ends. */
  private record TagText(String data, int index) {
  }

  /**
   * Reads a tag's text up to its closing character, honouring quoted attribute values.
   *
   * @param xmlData the document
   * @param from where the tag's name starts
   * @param closingChar the closing character or pair
   * @return the text and the index of the closing character, or null when it is missing
   */
  private static TagText tagExpWithClosingIndex(String xmlData, int from, String closingChar) {
    int attrBoundary = 0;
    int len = xmlData.length();
    int closeCode0 = closingChar.charAt(0);
    int closeCode1 = closingChar.length() > 1 ? closingChar.charAt(1) : -1;
    StringBuilder result = new StringBuilder();
    int segmentStart = from;
    for (int index = from; index < len; index++) {
      int code = xmlData.charAt(index);
      if (attrBoundary != 0) {
        if (code == attrBoundary) {
          attrBoundary = 0;
        }
      } else if (code == 34 || code == 39) {
        attrBoundary = code;
      } else if (code == closeCode0) {
        if (closeCode1 != -1) {
          if (JSString.charCodeAt(xmlData, index + 1) == closeCode1) {
            result.append(xmlData, segmentStart, index);
            return new TagText(result.toString(), index);
          }
        } else {
          result.append(xmlData, segmentStart, index);
          return new TagText(result.toString(), index);
        }
      } else if (code == 9) {
        result.append(xmlData, segmentStart, index).append(' ');
        segmentStart = index + 1;
      }
    }
    return null;
  }

  /**
   * Finds where a string ends in the document.
   *
   * @param xmlData the document
   * @param str the string to find
   * @param from where to start looking
   * @param errMsg the message of the error to throw when it is missing
   * @return the index of the last character of the string
   */
  private static int findClosingIndex(String xmlData, String str, int from, String errMsg) {
    int closingIndex = xmlData.indexOf(str, from);
    if (closingIndex == -1) {
      throw JSError.error(errMsg);
    }
    return closingIndex + str.length() - 1;
  }

  private static int findClosingChar(String xmlData, String ch, int from, String errMsg) {
    int closingIndex = xmlData.indexOf(ch, from);
    if (closingIndex == -1) {
      throw JSError.error(errMsg);
    }
    return closingIndex;
  }

  /** A tag expression: its name, its attribute text and where it ends. */
  private record TagExpression(Object tagName, Object tagExp, int closeIndex,
      boolean attrExpPresent, Object rawTagName) {
  }

  /**
   * Reads a tag expression.
   *
   * @param xmlData the document
   * @param from the index of the {@code <}
   * @param removeNsPrefix whether to drop the namespace prefix of the tag name
   * @param closingChar the closing character or pair
   * @return the tag expression, or null when the tag is not closed
   */
  private static TagExpression readTagExp(String xmlData, int from, boolean removeNsPrefix,
      String closingChar) {
    TagText result = tagExpWithClosingIndex(xmlData, from + 1, closingChar);
    if (result == null) {
      return null;
    }
    String tagExp = result.data();
    int closeIndex = result.index();
    int separatorIndex = StringMatching.search(tagExp, WHITESPACE);
    String tagName = tagExp;
    boolean attrExpPresent = true;
    if (separatorIndex != -1) {
      tagName = tagExp.substring(0, separatorIndex);
      tagExp = JSString.trimStart(tagExp.substring(separatorIndex + 1));
    }
    String rawTagName = tagName;
    if (removeNsPrefix) {
      int colonIndex = tagName.indexOf(':');
      if (colonIndex != -1) {
        tagName = JSString.substr(tagName, colonIndex + 1);
        attrExpPresent = !tagName.equals(JSString.substr(result.data(), colonIndex + 1));
      }
    }
    return new TagExpression(tagName, tagExp, closeIndex, attrExpPresent, rawTagName);
  }

  /** The raw content of a stop node and where it ends. */
  private record StopNodeData(String tagContent, int index) {
  }

  /**
   * Reads the content of a stop node, up to its matching closing tag.
   *
   * @param xmlData the document
   * @param tagName the name of the stop node
   * @param from where its content starts
   * @return the content and the index of the closing tag, or null when it is missing
   */
  private StopNodeData readStopNodeData(String xmlData, Object tagName, int from) {
    int startIndex = from;
    int openTagCount = 1;
    int xmllen = xmlData.length();
    for (int i = from; i < xmllen; i++) {
      if (xmlData.charAt(i) == '<') {
        int c1 = JSString.charCodeAt(xmlData, i + 1);
        if (c1 == 47) {
          int closeIndex = findClosingChar(xmlData, ">", i,
              JS.toStr(tagName) + " is not closed");
          String closeTagName = JSString.trim(JSString.substring(xmlData, i + 2, closeIndex));
          if (JS.strictEquals(closeTagName, tagName)) {
            openTagCount--;
            if (openTagCount == 0) {
              return new StopNodeData(JSString.substring(xmlData, startIndex, i), closeIndex);
            }
          }
          i = closeIndex;
        } else if (c1 == 63) {
          i = findClosingIndex(xmlData, "?>", i + 1, "StopNode is not closed.");
        } else if (c1 == 33 && JSString.charCodeAt(xmlData, i + 2) == 45
            && JSString.charCodeAt(xmlData, i + 3) == 45) {
          i = findClosingIndex(xmlData, "-->", i + 3, "StopNode is not closed.");
        } else if (c1 == 33 && JSString.charCodeAt(xmlData, i + 2) == 91) {
          i = findClosingIndex(xmlData, "]]>", i, "StopNode is not closed.") - 2;
        } else {
          TagExpression tagData = readTagExp(xmlData, i, false, ">");
          if (tagData != null) {
            Object openTagName = tagData.tagName();
            String exp = JS.toStr(tagData.tagExp());
            if (JS.strictEquals(openTagName, tagName)
                && !JSString.charIs(exp, exp.length() - 1, '/')) {
              openTagCount++;
            }
            i = tagData.closeIndex();
          }
        }
      }
    }
    return null;
  }

  /**
   * Converts a value to a number or a boolean when the options ask for it.
   *
   * @param val the value
   * @param shouldParse whether to parse it
   * @param numberOptions the options of the number parser
   * @return the converted value
   */
  private static Object parseValue(Object val, Object shouldParse, Object numberOptions) {
    if (JS.truthy(shouldParse) && val instanceof String text) {
      String newval = JSString.trim(text);
      if (newval.equals("true")) {
        return Boolean.TRUE;
      }
      if (newval.equals("false")) {
        return Boolean.FALSE;
      }
      return StrNum.toNumber(text, numberOptions);
    }
    return val == null ? "" : val;
  }

  /** A tag name and the attribute text that may have changed with it. */
  private record TagNames(Object tagName, Object tagExp) {
  }

  /**
   * Lets {@code transformTagName} rename a tag, then checks the name is safe to use as a key.
   *
   * @param fn the callback, or a falsy value when there is none
   * @param tagName the tag name
   * @param tagExp the attribute text
   * @return the new name and attribute text
   */
  private TagNames transformTagName(Object fn, Object tagName, Object tagExp) {
    Object name = tagName;
    Object exp = tagExp;
    if (JS.truthy(fn)) {
      Object newTagName = JS.call(fn, "fn", name);
      if (JS.strictEquals(exp, name)) {
        exp = newTagName;
      }
      name = newTagName;
    }
    name = sanitizeName(name);
    return new TagNames(name, exp);
  }

  /**
   * Refuses a name that would pollute an object's prototype, and renames the merely dangerous
   * ones through the {@code onDangerousProperty} callback.
   *
   * @param name the name
   * @return the name to use
   */
  private Object sanitizeName(Object name) {
    for (String critical : ParserUtil.CRITICAL_PROPERTIES) {
      if (JS.strictEquals(critical, name)) {
        throw JSError.error("[SECURITY] Invalid name: \"" + JS.toStr(name)
            + "\" is a reserved JavaScript keyword that could cause prototype pollution");
      }
    }
    for (String dangerous : ParserUtil.DANGEROUS_PROPERTY_NAMES) {
      if (JS.strictEquals(dangerous, name)) {
        return JS.call(options.get("onDangerousProperty"), "options.onDangerousProperty", name);
      }
    }
    return name;
  }

  /**
   * The namespace prefix of a raw tag name.
   *
   * @param rawTagName the tag name as the document spells it
   * @return the prefix, or null when there is none
   */
  private static Object extractNamespace(Object rawTagName) {
    if (!JS.truthy(rawTagName) || !(rawTagName instanceof String text)) {
      return null;
    }
    int colonIndex = text.indexOf(':');
    if (colonIndex != -1 && colonIndex > 0) {
      String ns = text.substring(0, colonIndex);
      if (!ns.equals("xmlns")) {
        return ns;
      }
    }
    return null;
  }
}
