// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.entities.EntityDecoder;
import io.github.naturalintelligence.fastxml.entities.EntityMaps;
import io.github.naturalintelligence.fastxml.isunsafe.IsUnsafe;
import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsEntityDecoder;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsExpression;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsNumbers;
import io.github.naturalintelligence.fastxml.js.JsMatcherView;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.pathmatcher.Expression;
import io.github.naturalintelligence.fastxml.pathmatcher.ExpressionSet;
import io.github.naturalintelligence.fastxml.pathmatcher.Matcher;
import io.github.naturalintelligence.fastxml.pathmatcher.MatcherView;
import io.github.naturalintelligence.fastxml.strnum.Strnum;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Parses XML text into the parser's ordered tree: a root whose children hold each tag,
 * attribute list, text, CDATA section and comment in document order, handing entity
 * references to the entity decoder and the tag, attribute and value callbacks their
 * options.
 */
public final class OrderedObjParser {

  /** The attributes pattern the parser matches attribute expressions with. */
  private static final JsRegExp ATTRS_REGEX = JsRegExp.create(
      "([^\\s=]+)\\s*(=\\s*(['\"])([\\s\\S]*?)\\3)?", "gm");

  /** The result of reading a tag expression: its name, attributes and closing position. */
  static final class TagExpression {
    final String tagName;
    final String rawTagName;
    final String tagExp;
    final boolean attrExpPresent;
    final int closeIndex;

    TagExpression(String tagName, String rawTagName, String tagExp, boolean attrExpPresent,
        int closeIndex) {
      this.tagName = tagName;
      this.rawTagName = rawTagName;
      this.tagExp = tagExp;
      this.attrExpPresent = attrExpPresent;
      this.closeIndex = closeIndex;
    }
  }

  /** The content of a stop node and where its paired closing tag ends. */
  static final class StopNodeData {
    final String tagContent;
    final int position;

    StopNodeData(String tagContent, int position) {
      this.tagContent = tagContent;
      this.position = position;
    }
  }

  private final ParserOptions options;
  private final Matcher matcher = new Matcher();
  private final MatcherView readonlyMatcher = matcher.readOnly();
  private final JsFunction ignoreAttributesFn;
  private final JsValue entityDecoder;
  private final Strnum.Consider numberParseOptions;
  private final ExpressionSet stopNodeExpressionsSet = new ExpressionSet();
  private final List<XmlNode> tagsNodeStack = new ArrayList<>();
  private boolean isCurrentNodeStopNode;
  private boolean doctypeFound;

  /** Creates the parser with the built options and the entities added to the parser. */
  public OrderedObjParser(ParserOptions options, JsObject externalEntities) {
    this.options = options;
    this.ignoreAttributesFn = IgnoreAttributes.getIgnoreAttributesFn(
        options.get("ignoreAttributes"));
    this.numberParseOptions = Strnum.consider(
        options.get("numberParseOptions").isObject() && !options.get("numberParseOptions").isArray()
            ? options.get("numberParseOptions").asObject() : null);
    JsValue decoderOption = options.get("entityDecoder");
    if (decoderOption.truthy()) {
      this.entityDecoder = decoderOption;
    } else {
      JsValue namedEntities = toValueMap(EntityMaps.xml());
      JsValue htmlEntities = options.get("htmlEntities");
      if (htmlEntities.isObject() || htmlEntities.isNull()) {
        namedEntities = htmlEntities;
      } else if (htmlEntities.isBoolean() && htmlEntities.asBoolean()) {
        JsObject merged = JsValue.object();
        for (Map.Entry<String, String> entry : EntityMaps.commonHtml().entrySet()) {
          merged.set(entry.getKey(), JsValue.of(entry.getValue()));
        }
        for (Map.Entry<String, String> entry : EntityMaps.currency().entrySet()) {
          merged.set(entry.getKey(), JsValue.of(entry.getValue()));
        }
        namedEntities = merged;
      }
      JsObject processEntities = options.get("processEntities").asObject();
      this.entityDecoder = JsEntityDecoder.of(new EntityDecoder(
          mergedEntities(namedEntities, externalEntities), htmlEntities,
          processEntities.get("maxTotalExpansions").asNumber(),
          processEntities.get("maxExpandedLength").asNumber(),
          processEntities.get("appliesTo").toDisplayString(),
          new BlockUnsafeEntity()));
    }
    JsValue stopNodes = options.get("stopNodes");
    int stopNodeCount = (int) stopNodes.length();
    if (stopNodes.truthy() && stopNodeCount > 0) {
      for (int i = 0; i < stopNodeCount; i++) {
        JsValue stopNodeExp = stopNodes.getElement(i);
        if (stopNodeExp.isString()) {
          stopNodeExpressionsSet.add(new Expression(stopNodeExp.asString()));
        } else if (stopNodeExp.isExpression()) {
          stopNodeExpressionsSet.add(((JsExpression) stopNodeExp).expression());
        }
      }
      stopNodeExpressionsSet.seal();
    }
  }

  /** Reads the string entries the spread of the value carries, in their key order. */
  private static LinkedHashMap<String, String> spreadToStringMap(JsValue value) {
    LinkedHashMap<String, String> strings = new LinkedHashMap<>();
    if (value == null || value.isNull() || value.isUndefined()) {
      return strings;
    }
    if (value.isArray()) {
      JsArray elements = value.asArray();
      for (int i = 0; i < elements.size(); i++) {
        mergeEntry(strings, Integer.toString(i), elements.at(i));
      }
      return strings;
    }
    if (value.isObject()) {
      JsObject object = value.asObject();
      for (String key : object.keys()) {
        mergeEntry(strings, key, object.value(key));
      }
    }
    return strings;
  }

  /** Copies one entry of an entity map, keeping the string values the original keeps. */
  private static void mergeEntry(LinkedHashMap<String, String> target, String key,
      JsValue raw) {
    if (raw.isString()) {
      target.put(key, raw.asString());
    } else if (raw.isObject() && !raw.isArray()) {
      JsValue val = raw.asObject().get("val");
      if (val.isString()) {
        target.put(key, val.asString());
      }
    }
  }

  /** Builds the object holding the map's entries, in their key order. */
  private static JsObject toValueMap(LinkedHashMap<String, String> map) {
    JsObject object = JsValue.object();
    for (Map.Entry<String, String> entry : map.entrySet()) {
      object.set(entry.getKey(), JsValue.of(entry.getValue()));
    }
    return object;
  }

  /** Merges the named entities with the parser's external entities, in their key order. */
  private static LinkedHashMap<String, String> mergedEntities(JsValue namedEntities,
      JsObject externalEntities) {
    LinkedHashMap<String, String> merged = spreadToStringMap(namedEntities);
    if (externalEntities != null) {
      for (String key : externalEntities.keys()) {
        mergeEntry(merged, key, externalEntities.value(key));
      }
    }
    return merged;
  }

  /** The hook the parser's own entity decoder blocks unsafe input entities with. */
  private static final class BlockUnsafeEntity extends JsFunction {
    @Override
    public JsValue call(List<JsValue> args) {
      JsValue value = args.size() > 1 ? args.get(1) : JsValue.UNDEFINED;
      if (value == null || !value.isString()) {
        throw JsError.typeError("is-unsafe: first argument must be a string, got "
            + (value == null ? "undefined" : value.typeof()));
      }
      if (IsUnsafe.isUnsafe(value.asString())) {
        return JsValue.of(EntityDecoder.ACTION_BLOCK);
      }
      return JsValue.of(EntityDecoder.ACTION_ALLOW);
    }

    @Override
    public String sourceText() {
      return "(name, value) => isUnsafe(value, [HTML_CONTEXT, XML_CONTEXT])"
          + " ? ENTITY_ACTION.BLOCK : ENTITY_ACTION.ALLOW";
    }
  }

  /** Returns the matcher the parser tracks the path with. */
  public Matcher matcher() {
    return matcher;
  }

  /** Returns the read-only view of the parser's matcher. */
  public MatcherView readonlyMatcher() {
    return readonlyMatcher;
  }

  /** Returns the entity decoder of the parser, or the value given as one. */
  JsValue entityDecoder() {
    return entityDecoder;
  }

  /** Resets the per document state of the entity decoder. */
  private void decoderReset() {
    if (entityDecoder.isEntityDecoder()) {
      ((JsEntityDecoder) entityDecoder).decoder().reset();
      return;
    }
    throw JsError.typeError("this.entityDecoder.reset is not a function");
  }

  /** Adds the DOCTYPE entities of the current document to the decoder. */
  private void decoderAddInputEntities(JsObject entities) {
    if (entityDecoder.isEntityDecoder()) {
      ((JsEntityDecoder) entityDecoder).decoder().addInputEntities(entities);
      return;
    }
    throw JsError.typeError("this.entityDecoder.addInputEntities is not a function");
  }

  /** Sets the XML version the decoder classifies numeric references with. */
  private void decoderSetXmlVersion(double version) {
    if (entityDecoder.isEntityDecoder()) {
      ((JsEntityDecoder) entityDecoder).decoder().setXmlVersion(version);
      return;
    }
    throw JsError.typeError("this.entityDecoder.setXmlVersion is not a function");
  }

  /** Decodes the entities of a value with the decoder of the parser. */
  private JsValue decoderDecode(JsValue value) {
    if (entityDecoder.isEntityDecoder()) {
      return ((JsEntityDecoder) entityDecoder).decoder().decode(value);
    }
    throw JsError.typeError("this.entityDecoder.decode is not a function");
  }

  // ------------------------------------------------------------------
  // Parsing
  // ------------------------------------------------------------------

  /** Parses the XML data into the root's ordered children. */
  public JsArray parseXml(String xmlData) {
    String data = JsRegExp.create("\\r\\n?", "g").replace(xmlData, "\n");
    XmlNode xmlObj = XmlNode.of(JsValue.of("!xml"));
    XmlNode currentNode = xmlObj;
    StringBuilder textData = new StringBuilder();
    matcher.reset();
    decoderReset();
    doctypeFound = false;
    tagsNodeStack.clear();
    isCurrentNodeStopNode = false;
    DocTypeReader docTypeReader = new DocTypeReader(
        options.get("processEntities").asObject());
    int xmlLen = data.length();
    for (int i = 0; i < xmlLen; i++) {
      char ch = data.charAt(i);
      if (ch != '<') {
        textData.append(ch);
        continue;
      }
      int c1 = unitAt(data, i + 1);
      if (c1 == 47) {
        int closeIndex = parseClosingTag(data, i, currentNode, textData);
        currentNode = tagsNodeStack.isEmpty() ? xmlObj
            : tagsNodeStack.remove(tagsNodeStack.size() - 1);
        if (options.isTrue("captureMetaData") && currentNode != null) {
          currentNode.addEndIndex(closeIndex + 1);
        }
        textData.setLength(0);
        i = closeIndex;
      } else if (c1 == 63) {
        i = parsePiTag(data, i, currentNode, textData);
      } else if (c1 == 33 && unitAt(data, i + 2) == 45 && unitAt(data, i + 3) == 45) {
        i = parseComment(data, i, currentNode, textData);
      } else if (c1 == 33 && unitAt(data, i + 2) == 68) {
        if (doctypeFound) {
          throw JsError.error("Multiple DOCTYPE declarations found.");
        }
        doctypeFound = true;
        DocTypeReader.Result result = docTypeReader.readDocType(data, i);
        decoderAddInputEntities(result.entities);
        i = result.position;
      } else if (c1 == 33 && unitAt(data, i + 2) == 91) {
        i = parseCdata(data, i, currentNode, textData);
      } else {
        TagExpression result = readTagExp(data, i, options.isTrue("removeNSPrefix"), ">");
        if (result == null) {
          String context = data.substring(Math.max(0, i - 50), Math.min(xmlLen, i + 50));
          throw JsError.error("readTagExp returned undefined at position " + i
              + ". Context: \"" + context + "\"");
        }
        JsValue tagName = JsValue.of(result.tagName);
        String rawTagName = result.rawTagName;
        JsValue tagExp = JsValue.of(result.tagExp);
        boolean attrExpPresent = result.attrExpPresent;
        int closeIndex = result.closeIndex;

        JsValue[] transformed = transformTagNameWithExp(tagName, tagExp);
        tagName = transformed[0];
        tagExp = transformed[1];

        if (options.isTrue("strictReservedNames") && isReservedName(tagName, options)) {
          throw JsError.error("Invalid tag name: " + tagName.toDisplayString());
        }
        if (currentNode != null && textData.length() > 0
            && !("!xml".equals(currentNode.tagname().toDisplayString()))) {
          saveTextToParentTag(textData, currentNode, readonlyMatcher, false);
        }
        XmlNode lastTag = currentNode;
        if (lastTag != null && lastTag.tagname().isString()
            && options.unpairedTags().has(lastTag.tagname())) {
          currentNode = tagsNodeStack.isEmpty() ? null
              : tagsNodeStack.remove(tagsNodeStack.size() - 1);
          matcher.pop();
        }
        boolean isSelfClosing = false;
        double tagExpLength = jsLength(tagExp);
        if (tagExpLength > 0) {
          String tagExpText = tagExp.isString() ? tagExp.asString() : null;
          if (tagExpText != null
              && tagExpText.lastIndexOf('/') == tagExpText.length() - 1) {
            isSelfClosing = true;
            double tagNameLength = jsLength(tagName);
            if (JsValue.strictEquals(jsIndex(tagName, tagNameLength - 1), JsValue.of("/"))) {
              tagName = substr(tagName, 0, tagNameLength - 1, "tagName");
              tagExp = tagName;
            } else {
              tagExp = substr(tagExp, 0, tagExpLength - 1, "tagExp");
            }
            attrExpPresent = !JsValue.strictEquals(tagName, tagExp);
          }
        }
        JsObject prefixedAttrs = null;
        String namespace = extractNamespace(rawTagName);
        boolean isRootTag = JsValue.strictEquals(tagName, xmlObj.tagname());
        if (!isRootTag) {
          matcher.push(tagName, JsValue.object(), namespace);
        }
        if (!JsValue.strictEquals(tagName, tagExp) && attrExpPresent) {
          JsValue built = buildAttributesMap(tagExp.isString() ? tagExp.asString() : null,
              matcher, tagName, false);
          if (built != null && built.isObject() && !built.isArray()) {
            prefixedAttrs = built.asObject();
          }
        }
        if (!isRootTag) {
          isCurrentNodeStopNode = isItStopNode();
        }
        int startIndex = i;
        if (isCurrentNodeStopNode) {
          String tagContent = "";
          if (isSelfClosing) {
            i = result.closeIndex;
          } else if (tagName.isString() && options.unpairedTags().has(tagName)) {
            i = result.closeIndex;
          } else {
            StopNodeData stopResult = readStopNodeData(data, rawTagName, closeIndex + 1);
            if (stopResult == null) {
              throw JsError.error("Unexpected end of " + rawTagName);
            }
            i = stopResult.position;
            tagContent = stopResult.tagContent;
          }
          XmlNode childNode = XmlNode.of(tagName);
          if (prefixedAttrs != null) {
            childNode.setAttributes(prefixedAttrs);
          }
          childNode.add(options.textNodeName(), JsValue.of(tagContent));
          matcher.pop();
          isCurrentNodeStopNode = false;
          addChild(currentNode, childNode, readonlyMatcher, startIndex);
          if (options.isTrue("captureMetaData") && currentNode != null) {
            currentNode.addEndIndex(i + 1);
          }
          continue;
        }
        if (isSelfClosing) {
          JsValue[] again = transformTagNameWithExp(tagName, tagExp);
          tagName = again[0];
          tagExp = again[1];
          XmlNode childNode = XmlNode.of(tagName);
          if (prefixedAttrs != null) {
            childNode.setAttributes(prefixedAttrs);
          }
          addChild(currentNode, childNode, readonlyMatcher, startIndex);
          if (options.isTrue("captureMetaData") && currentNode != null) {
            currentNode.addEndIndex(closeIndex + 1);
          }
          matcher.pop();
          isCurrentNodeStopNode = false;
        } else if (tagName.isString() && options.unpairedTags().has(tagName)) {
          XmlNode childNode = XmlNode.of(tagName);
          if (prefixedAttrs != null) {
            childNode.setAttributes(prefixedAttrs);
          }
          addChild(currentNode, childNode, readonlyMatcher, startIndex);
          if (options.isTrue("captureMetaData") && currentNode != null) {
            currentNode.addEndIndex(result.closeIndex + 1);
          }
          matcher.pop();
          isCurrentNodeStopNode = false;
          i = result.closeIndex;
          continue;
        } else {
          XmlNode childNode = XmlNode.of(tagName);
          if (tagsNodeStack.size() > options.number("maxNestedTags")) {
            throw JsError.error("Maximum nested tags exceeded");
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
    return xmlObj.child();
  }

  /** Parses a closing tag, returning the index of its closing character. */
  private int parseClosingTag(String data, int i, XmlNode currentNode,
      StringBuilder textData) {
    int closeIndex = findClosingIndex(data, ">", i, "Closing Tag is not closed.");
    String tagName = JsStrings.trim(data.substring(i + 2, closeIndex));
    if (options.isTrue("removeNSPrefix")) {
      int colonIndex = tagName.indexOf(':');
      if (colonIndex != -1) {
        tagName = tagName.substring(colonIndex + 1);
      }
    }
    tagName = transformTagName(JsValue.of(tagName)).toDisplayString();
    saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
    JsValue lastTagName = matcher.getCurrentTag();
    if (JsValue.of(tagName).truthy() && tagName != null
        && options.unpairedTags().has(JsValue.of(tagName))) {
      throw JsError.error("Unpaired tag can not be used as closing tag: </" + tagName + ">");
    }
    if (lastTagName.truthy() && lastTagName.isString()
        && options.unpairedTags().has(lastTagName)) {
      matcher.pop();
      if (!tagsNodeStack.isEmpty()) {
        tagsNodeStack.remove(tagsNodeStack.size() - 1);
      }
    }
    matcher.pop();
    isCurrentNodeStopNode = false;
    return closeIndex;
  }

  /** Parses a processing instruction, returning the index after its closing characters. */
  private int parsePiTag(String data, int i, XmlNode currentNode, StringBuilder textData) {
    TagExpression tagData = readTagExp(data, i, false, "?>");
    if (tagData == null) {
      throw JsError.error("Pi Tag is not closed.");
    }
    saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
    JsValue attsMap = buildAttributesMap(tagData.tagExp, matcher,
        JsValue.of(tagData.tagName), true);
    if (attsMap != null && attsMap.isObject() && !attsMap.isArray()) {
      String versionKey = options.get("attributeNamePrefix").toDisplayString() + "version";
      double version = attsMap.asObject().get(versionKey).toNumber();
      decoderSetXmlVersion(version != 0 && !Double.isNaN(version) ? version : 1.0);
      docTypeVersion(version != 0 && !Double.isNaN(version) ? version : 1.0);
    }
    boolean ignored = (options.isTrue("ignoreDeclaration") && "?xml".equals(tagData.tagName))
        || options.isTrue("ignorePiTags");
    if (!ignored) {
      XmlNode childNode = XmlNode.of(JsValue.of(tagData.tagName));
      childNode.add(options.textNodeName(), JsValue.of(""));
      if (!tagData.tagName.equals(tagData.tagExp) && tagData.attrExpPresent
          && !options.isTrue("ignoreAttributes") && attsMap != null
          && attsMap.isObject() && !attsMap.isArray()) {
        childNode.setAttributes(attsMap.asObject());
      }
      addChild(currentNode, childNode, readonlyMatcher, i);
      if (options.isTrue("captureMetaData")) {
        currentNode.addEndIndex(tagData.closeIndex + 2);
      }
    }
    return tagData.closeIndex + 1;
  }

  /** Remembers the XML version for the DOCTYPE reader, which the original ignores. */
  private static double docTypeVersion(double version) {
    return version;
  }

  /** Parses a comment, returning the index of its closing character. */
  private int parseComment(String data, int i, XmlNode currentNode, StringBuilder textData) {
    int endIndex = findClosingIndex(data, "-->", i + 4, "Comment is not closed.");
    JsValue commentPropName = options.get("commentPropName");
    if (commentPropName.truthy()) {
      String comment = data.substring(i + 4, endIndex - 2);
      saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
      currentNode.add(commentPropName.toDisplayString(),
          textEntry(options.textNodeName(), JsValue.of(comment)));
    }
    return endIndex;
  }

  /** Builds the ordered entry of a text, comment or CDATA value. */
  private static JsArray textEntry(String name, JsValue value) {
    JsArray entry = JsValue.array();
    JsObject text = JsValue.object();
    text.set(name, value);
    entry.push(text);
    return entry;
  }

  /** Parses a CDATA section, returning the index after its closing characters. */
  private int parseCdata(String data, int i, XmlNode currentNode, StringBuilder textData) {
    int closeIndex = findClosingIndex(data, "]]>", i, "CDATA is not closed.") - 2;
    String tagExp = data.substring(i + 9, closeIndex);
    saveTextToParentTag(textData, currentNode, readonlyMatcher, null);
    JsValue val = parseTextData(JsValue.of(tagExp), currentNode.tagname(), readonlyMatcher,
        true, false, true, true);
    if (val.isUndefined() || val.isNull()) {
      val = JsValue.of("");
    }
    JsValue cdataPropName = options.get("cdataPropName");
    if (cdataPropName.truthy()) {
      currentNode.add(cdataPropName.toDisplayString(),
          textEntry(options.textNodeName(), JsValue.of(tagExp)));
    } else {
      currentNode.add(options.textNodeName(), val);
    }
    return closeIndex + 2;
  }

  /** Returns true when the tag name equals one of the reserved property names. */
  private static boolean isReservedName(JsValue tagName, ParserOptions options) {
    return JsValue.strictEquals(tagName, options.get("commentPropName"))
        || JsValue.strictEquals(tagName, options.get("cdataPropName"))
        || JsValue.strictEquals(tagName, options.get("textNodeName"))
        || JsValue.strictEquals(tagName, options.get("attributesGroupName"));
  }

  // ------------------------------------------------------------------
  // Text and attributes
  // ------------------------------------------------------------------

  /**
   * Parses a text value: trims it, decodes its entities unless told not to, hands it to
   * the tagValueProcessor and parses the result to a primitive value.
   */
  public JsValue parseTextData(JsValue val, JsValue tagName, Object jPath, boolean dontTrim,
      boolean hasAttributes, boolean isLeafNode, boolean escapeEntities) {
    if (val.isUndefined()) {
      return JsValue.UNDEFINED;
    }
    String text = val.toDisplayString();
    if (options.isTrue("trimValues") && !dontTrim) {
      text = JsStrings.trim(text);
    }
    if (text.length() == 0) {
      return JsValue.UNDEFINED;
    }
    JsValue value = JsValue.of(text);
    if (!escapeEntities) {
      value = replaceEntitiesValue(value, tagName, jPath);
    }
    JsValue jPathArgument = jPathValue(jPath);
    JsValue newval = callOrThrow("options.tagValueProcessor",
        options.get("tagValueProcessor"), tagName, value,
        jPathArgument,
        JsValue.of(hasAttributes), JsValue.of(isLeafNode));
    if (newval.isNull() || newval.isUndefined()) {
      return value;
    }
    if (!newval.typeof().equals(value.typeof()) || !JsValue.strictEquals(newval, value)) {
      return newval;
    }
    if (options.isTrue("trimValues")) {
      return parseValue(value, options.isTrue("parseTagValue"), numberParseOptions);
    }
    String trimmed = JsStrings.trim(value.asString());
    if (trimmed.equals(value.asString())) {
      return parseValue(value, options.isTrue("parseTagValue"), numberParseOptions);
    }
    return value;
  }

  /** Calls the value, or throws the error the runtime reports for a non-function. */
  private static JsValue callOrThrow(String expression, JsValue value, JsValue... args) {
    if (!value.isFunction()) {
      throw JsError.typeError(expression + " is not a function");
    }
    return value.asFunction().call(args);
  }

  /** Parses a value to a primitive when the option asks for it, as the parser does. */
  static JsValue parseValue(JsValue val, boolean shouldParse, Strnum.Consider numberOptions) {
    if (shouldParse && val.isString()) {
      String newval = JsStrings.trim(val.asString());
      if ("true".equals(newval)) {
        return JsValue.TRUE;
      }
      if ("false".equals(newval)) {
        return JsValue.FALSE;
      }
      return Strnum.toNumber(val, numberOptions);
    }
    if (!val.isUndefined() && !val.isNull()) {
      return val;
    }
    return JsValue.of("");
  }

  /** Renders the jPath argument the parser passes to a callback. */
  private JsValue jPathValue(Object jPath) {
    if (jPath instanceof MatcherView view) {
      return options.truthy("jPath") ? JsValue.of(view.toString())
          : JsMatcherView.of(view);
    }
    if (jPath instanceof Matcher matcher) {
      return options.truthy("jPath") ? JsValue.of(matcher.getPath())
          : JsMatcherView.of(matcher.readOnly());
    }
    if (jPath instanceof JsValue value) {
      return value;
    }
    return JsValue.UNDEFINED;
  }

  /** Resolves the namespace of an attribute name, as removeNSPrefix asks for. */
  public String resolveNameSpace(String tagname) {
    if (options.isTrue("removeNSPrefix")) {
      String[] tags = split(tagname);
      String prefix = tagname.charAt(0) == '/' ? "/" : "";
      if ("xmlns".equals(tags[0])) {
        return "";
      }
      if (tags.length == 2) {
        tagname = prefix + tags[1];
      }
    }
    return tagname;
  }

  /** Splits the name at every colon, as JavaScript's split does. */
  private static String[] split(String text) {
    List<String> parts = new ArrayList<>();
    int start = 0;
    for (int i = 0; i < text.length(); i++) {
      if (text.charAt(i) == ':') {
        parts.add(text.substring(start, i));
        start = i + 1;
      }
    }
    parts.add(text.substring(start));
    return parts.toArray(new String[0]);
  }

  /** Builds the attribute map of a tag expression, or null when it has none. */
  public JsValue buildAttributesMap(String attrStr, Object jPath, JsValue tagName,
      boolean force) {
    if (!(force || (!options.isTrue("ignoreAttributes") && attrStr != null))) {
      return null;
    }
    List<JsArray> matches = ParserUtil.getAllMatches(attrStr, ATTRS_REGEX);
    int len = matches.size();
    JsObject attrs = JsValue.object();
    JsValue[] processedVals = new JsValue[len];
    boolean hasRawAttrs = false;
    JsObject rawAttrsForMatcher = JsValue.object();
    for (int i = 0; i < len; i++) {
      JsArray match = matches.get(i);
      String attrName = resolveNameSpace(match.at(1).asString());
      JsValue oldVal = match.at(4);
      if (attrName.length() > 0 && !oldVal.isUndefined()) {
        JsValue val = oldVal;
        if (options.isTrue("trimValues") && val.isString()) {
          val = JsValue.of(JsStrings.trim(val.asString()));
        }
        val = replaceEntitiesValue(val, tagName, readonlyMatcher);
        processedVals[i] = val;
        rawAttrsForMatcher.set(attrName, val);
        hasRawAttrs = true;
      }
    }
    if (hasRawAttrs && jPath instanceof Matcher) {
      ((Matcher) jPath).updateCurrent(rawAttrsForMatcher);
    }
    JsValue jPathArgument = jPathValue(jPath);
    boolean hasAttrs = false;
    for (int i = 0; i < len; i++) {
      JsArray match = matches.get(i);
      String attrName = resolveNameSpace(match.at(1).asString());
      if (ignoreAttributesFn.call(JsValue.of(attrName), jPathArgument).truthy()) {
        continue;
      }
      String aName = options.get("attributeNamePrefix").toDisplayString() + attrName;
      if (attrName.length() > 0) {
        if (options.get("transformAttributeName").truthy()) {
          aName = callOrThrow("options.transformAttributeName",
              options.get("transformAttributeName"), JsValue.of(aName)).toDisplayString();
        }
        aName = sanitizeName(aName);
        if (!match.at(4).isUndefined()) {
          JsValue oldVal = processedVals[i];
          JsValue newVal = callOrThrow("options.attributeValueProcessor",
              options.get("attributeValueProcessor"), JsValue.of(attrName), oldVal,
              jPathArgument);
          if (newVal.isNull() || newVal.isUndefined()) {
            attrs.set(aName, oldVal);
          } else if (!newVal.typeof().equals(oldVal.typeof())
              || !JsValue.strictEquals(newVal, oldVal)) {
            attrs.set(aName, newVal);
          } else {
            attrs.set(aName, parseValue(oldVal, options.isTrue("parseAttributeValue"),
                numberParseOptions));
          }
          hasAttrs = true;
        } else if (options.isTrue("allowBooleanAttributes")) {
          attrs.set(aName, JsValue.TRUE);
          hasAttrs = true;
        }
      }
    }
    if (!hasAttrs) {
      return null;
    }
    JsValue groupName = options.get("attributesGroupName");
    if (groupName.truthy() && !options.isTrue("preserveOrder")) {
      JsObject attrCollection = JsValue.object();
      attrCollection.set(groupName.toDisplayString(), attrs);
      return attrCollection;
    }
    return attrs;
  }

  /** Extracts the raw attributes without the prefix, for the matcher. */
  static JsObject extractRawAttributes(JsObject prefixedAttrs, ParserOptions options) {
    JsObject rawAttrs = JsValue.object();
    if (prefixedAttrs == null) {
      return rawAttrs;
    }
    JsObject attrs = prefixedAttrs;
    JsValue groupName = options.get("attributesGroupName");
    if (groupName.truthy()) {
      JsValue group = prefixedAttrs.get(groupName.toDisplayString());
      if (!group.isObject() || group.isArray()) {
        return rawAttrs;
      }
      attrs = group.asObject();
    }
    String prefix = options.get("attributeNamePrefix").toDisplayString();
    for (String key : attrs.keys()) {
      if (key.startsWith(prefix)) {
        rawAttrs.set(key.substring(prefix.length()), attrs.value(key));
      } else {
        rawAttrs.set(key, attrs.value(key));
      }
    }
    return rawAttrs;
  }

  /** Extracts the namespace of a raw tag name, or null when it has none. */
  static String extractNamespace(String rawTagName) {
    if (rawTagName == null || rawTagName.isEmpty()) {
      return null;
    }
    int colonIndex = rawTagName.indexOf(':');
    if (colonIndex != -1 && colonIndex > 0) {
      String ns = rawTagName.substring(0, colonIndex);
      if (!"xmlns".equals(ns)) {
        return ns;
      }
    }
    return null;
  }

  /** Adds the child node to the current node, applying the updateTag callback. */
  public void addChild(XmlNode currentNode, XmlNode childNode, MatcherView matcherView,
      int startIndex) {
    JsValue startIndexValue = options.isTrue("captureMetaData") ? JsValue.of(startIndex)
        : JsValue.UNDEFINED;
    JsValue jPathArgument = jPathValue(matcherView);
    JsValue attrs = childNode.attributes() == null ? JsValue.UNDEFINED
        : childNode.attributes();
    JsValue result = callOrThrow("this.options.updateTag", options.get("updateTag"),
        childNode.tagname(), jPathArgument, attrs);
    if (result.isBoolean() && !result.asBoolean()) {
      return;
    }
    if (result.isString()) {
      childNode.setTagname(result);
    }
    currentNode.addChild(childNode, startIndexValue);
  }

  /** Decodes the entities of a value, honouring the allowedTags and tagFilter hooks. */
  public JsValue replaceEntitiesValue(JsValue val, JsValue tagName, Object jPath) {
    JsValue configValue = options.get("processEntities");
    if (!configValue.truthy()) {
      return val;
    }
    JsObject entityConfig = configValue.asObject();
    if (!entityConfig.get("enabled").truthy()) {
      return val;
    }
    JsValue allowedTags = entityConfig.get("allowedTags");
    if (allowedTags.truthy()) {
      JsValue jPathArgument = jPathValue(jPath);
      boolean allowed;
      if (allowedTags.isArray()) {
        allowed = false;
        for (JsValue member : allowedTags.elementList()) {
          if (JsValue.strictEquals(member, tagName)) {
            allowed = true;
            break;
          }
        }
      } else {
        allowed = callOrThrow("entityConfig.allowedTags", allowedTags, tagName,
            jPathArgument).truthy();
      }
      if (!allowed) {
        return val;
      }
    }
    JsValue tagFilter = entityConfig.get("tagFilter");
    if (tagFilter.truthy()) {
      JsValue jPathArgument = jPathValue(jPath);
      if (!callOrThrow("entityConfig.tagFilter", tagFilter, tagName,
          jPathArgument).truthy()) {
        return val;
      }
    }
    return decoderDecode(val);
  }

  /** Saves the collected text to the parent tag as a text node. */
  void saveTextToParentTag(StringBuilder textData, XmlNode parentNode, MatcherView matcherView,
      Boolean isLeafNodeGiven) {
    if (textData.length() > 0) {
      boolean isLeafNode = isLeafNodeGiven != null ? isLeafNodeGiven
          : parentNode.child().isEmpty();
      JsValue textValue = parseTextData(JsValue.of(textData.toString()), parentNode.tagname(),
          matcherView, false,
          parentNode.attributes() != null && parentNode.attributes().size() != 0,
          isLeafNode, false);
      if (!textValue.isUndefined()
          && !(textValue.isString() && textValue.asString().isEmpty())) {
        parentNode.add(options.textNodeName(), textValue);
      }
      textData.setLength(0);
    }
  }

  /** Returns true when the current path matches one of the stop nodes. */
  boolean isItStopNode() {
    if (stopNodeExpressionsSet.size() == 0) {
      return false;
    }
    return stopNodeExpressionsSet.matchesAny(matcher);
  }

  // ------------------------------------------------------------------
  // Tag expressions
  // ------------------------------------------------------------------

  /** The result of scanning for the end of a tag expression. */
  private static final class TagScan {
    final String data;
    final int index;

    TagScan(String data, int index) {
      this.data = data;
      this.index = index;
    }
  }

  /** Reads a tag expression and where it ends, honouring quoted attribute values. */
  static TagExpression readTagExp(String xmlData, int start, boolean removeNSPrefix,
      String closingChar) {
    TagScan scan = tagExpWithClosingIndex(xmlData, start + 1, closingChar);
    if (scan == null) {
      return null;
    }
    String tagExp = scan.data;
    int closeIndex = scan.index;
    int separatorIndex = searchWhiteSpace(tagExp);
    String tagName = tagExp;
    boolean attrExpPresent = true;
    if (separatorIndex != -1) {
      tagName = tagExp.substring(0, separatorIndex);
      tagExp = JsStrings.trimStart(tagExp.substring(separatorIndex + 1));
    }
    String rawTagName = tagName;
    if (removeNSPrefix) {
      int colonIndex = tagName.indexOf(':');
      if (colonIndex != -1) {
        tagName = tagName.substring(colonIndex + 1);
        attrExpPresent = !tagName.equals(scan.data.substring(colonIndex + 1));
      }
    }
    return new TagExpression(tagName, rawTagName, tagExp, attrExpPresent, closeIndex);
  }

  /** Finds the tag expression's text and where it ends, replacing tabs outside values. */
  static TagScan tagExpWithClosingIndex(String xmlData, int start, String closingChar) {
    int attrBoundary = 0;
    int len = xmlData.length();
    int closeCode0 = closingChar.charAt(0);
    int closeCode1 = closingChar.length() > 1 ? closingChar.charAt(1) : -1;
    StringBuilder result = new StringBuilder();
    int segmentStart = start;
    for (int index = start; index < len; index++) {
      int code = xmlData.charAt(index);
      if (attrBoundary != 0) {
        if (code == attrBoundary) {
          attrBoundary = 0;
        }
      } else if (code == 34 || code == 39) {
        attrBoundary = code;
      } else if (code == closeCode0) {
        if (closeCode1 != -1) {
          if (unitAt(xmlData, index + 1) == closeCode1) {
            result.append(xmlData, segmentStart, index);
            return new TagScan(result.toString(), index);
          }
        } else {
          result.append(xmlData, segmentStart, index);
          return new TagScan(result.toString(), index);
        }
      } else if (code == 9) {
        result.append(xmlData, segmentStart, index).append(' ');
        segmentStart = index + 1;
      }
    }
    return null;
  }

  /** Finds the index of the first whitespace character, or -1 when there is none. */
  private static int searchWhiteSpace(String text) {
    for (int i = 0; i < text.length(); i++) {
      if (JsStrings.isWhiteSpace(text.charAt(i))) {
        return i;
      }
    }
    return -1;
  }

  /** Returns the index of the end of the string to find, or throws the error. */
  static int findClosingIndex(String xmlData, String str, int i, String errMsg) {
    int closingIndex = xmlData.indexOf(str, i);
    if (closingIndex == -1) {
      throw JsError.error(errMsg);
    }
    return closingIndex + str.length() - 1;
  }

  /** Returns the index of the character to find, or throws the error. */
  static int findClosingChar(String xmlData, char character, int i, String errMsg) {
    int closingIndex = xmlData.indexOf(character, i);
    if (closingIndex == -1) {
      throw JsError.error(errMsg);
    }
    return closingIndex;
  }

  /** Reads the content of a stop node, counting its nested opening and closing tags. */
  StopNodeData readStopNodeData(String xmlData, String tagName, int start) {
    int startIndex = start;
    int openTagCount = 1;
    int xmlLen = xmlData.length();
    for (int i = start; i < xmlLen; i++) {
      if (xmlData.charAt(i) != '<') {
        continue;
      }
      int c1 = unitAt(xmlData, i + 1);
      if (c1 == 47) {
        int closeIndex = findClosingChar(xmlData, '>', i, tagName + " is not closed");
        String closeTagName = JsStrings.trim(xmlData.substring(i + 2, closeIndex));
        if (closeTagName.equals(tagName)) {
          openTagCount--;
          if (openTagCount == 0) {
            return new StopNodeData(xmlData.substring(startIndex, i), closeIndex);
          }
        }
        i = closeIndex;
      } else if (c1 == 63) {
        i = findClosingIndex(xmlData, "?>", i + 1, "StopNode is not closed.");
      } else if (c1 == 33 && unitAt(xmlData, i + 2) == 45 && unitAt(xmlData, i + 3) == 45) {
        i = findClosingIndex(xmlData, "-->", i + 3, "StopNode is not closed.");
      } else if (c1 == 33 && unitAt(xmlData, i + 2) == 91) {
        i = findClosingIndex(xmlData, "]]>", i, "StopNode is not closed.") - 2;
      } else {
        TagExpression tagData = readTagExp(xmlData, i, false, ">");
        if (tagData != null) {
          String openTagName = tagData.tagName;
          boolean endsWithSlash = tagData.tagExp.length() > 0
              && tagData.tagExp.charAt(tagData.tagExp.length() - 1) == '/';
          if (openTagName.equals(tagName) && !endsWithSlash) {
            openTagCount++;
          }
          i = tagData.closeIndex;
        }
      }
    }
    return null;
  }

  /** Transforms the tag name through the transformTagName callback and sanitizes it. */
  private JsValue transformTagName(JsValue tagName) {
    return transformTagNameWithExp(tagName, JsValue.UNDEFINED)[0];
  }

  /** Transforms the tag name and, when it matches, the tag expression as well. */
  private JsValue[] transformTagNameWithExp(JsValue tagName, JsValue tagExp) {
    JsValue newTagName = tagName;
    JsValue newTagExp = tagExp;
    JsValue fn = options.get("transformTagName");
    if (fn.truthy()) {
      newTagName = callOrThrow("fn", fn, tagName);
      if (JsValue.strictEquals(tagExp, tagName)) {
        newTagExp = newTagName;
      }
    }
    return new JsValue[] {sanitizeNameValue(newTagName), newTagExp};
  }

  /** Rejects a critical property name and renames a dangerous one through the callback. */
  private String sanitizeName(String name) {
    return sanitizeNameValue(JsValue.of(name)).toDisplayString();
  }

  /** Rejects a critical property name and renames a dangerous one through the callback. */
  JsValue sanitizeNameValue(JsValue name) {
    if (name.isString() && ParserUtil.CRITICAL_PROPERTIES.contains(name.asString())) {
      throw JsError.error("[SECURITY] Invalid name: \"" + name.asString()
          + "\" is a reserved JavaScript keyword that could cause prototype pollution");
    }
    if (name.isString() && ParserUtil.DANGEROUS_PROPERTY_NAMES.contains(name.asString())) {
      return callOrThrow("options.onDangerousProperty",
          options.get("onDangerousProperty"), name);
    }
    return name;
  }

  /** Returns the code unit at the position, or -1 when it is out of range. */
  private static int unitAt(String text, int position) {
    return position >= 0 && position < text.length() ? text.charAt(position) : -1;
  }

  /** Returns the length a member access on the value reports, as the runtime reads it. */
  static double jsLength(JsValue value) {
    if (value.isUndefined() || value.isNull()) {
      throw JsError.cannotRead(value, "length");
    }
    return value.get("length").toNumber();
  }

  /** Returns the value the indexed access on the value gives, as the runtime reads it. */
  private static JsValue jsIndex(JsValue value, double index) {
    if (value.isString()) {
      int position = (int) index;
      return position == index && position >= 0 && position < value.asString().length()
          ? JsValue.of(String.valueOf(value.asString().charAt(position)))
          : JsValue.UNDEFINED;
    }
    if (value.isArray()) {
      int position = (int) index;
      return position == index ? value.asArray().at(position) : JsValue.UNDEFINED;
    }
    if (value.isObject()) {
      return value.get(JsNumbers.numberToString(index));
    }
    return JsValue.UNDEFINED;
  }

  /** Returns the substring or subvalue the value's substr method gives. */
  private static JsValue substr(JsValue value, double start, double length, String receiver) {
    if (!value.isString()) {
      throw JsError.typeError(receiver + ".substr is not a function");
    }
    int from = (int) Math.max(0, Math.min(start, value.asString().length()));
    int to = (int) Math.max(from, Math.min(start + length, value.asString().length()));
    return JsValue.of(value.asString().substring(from, to));
  }
}
