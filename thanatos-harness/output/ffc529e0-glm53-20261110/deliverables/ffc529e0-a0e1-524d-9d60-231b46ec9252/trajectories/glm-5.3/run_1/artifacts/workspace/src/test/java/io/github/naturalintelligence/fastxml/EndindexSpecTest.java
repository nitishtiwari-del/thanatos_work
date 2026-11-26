// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/endIndex_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Test;

/** The tests of spec/endIndex_spec.js, ported one by one, with its collectMeta helper. */
class EndindexSpecTest {

  /** Collects [rawTagName, metadata] for every node carrying metadata, in document order. */
  private static Map<String, JsValue> collectMeta(JsValue node) {
    LinkedHashMap<String, JsValue> out = new LinkedHashMap<>();
    collectMeta(node, out);
    return out;
  }

  private static void collectMeta(JsValue node, LinkedHashMap<String, JsValue> out) {
    if (node == null || !node.isObject()) {
      return;
    }
    JsValue metadata = node.asObject().getXmlMetadata();
    if (metadata != null && !metadata.isUndefined()) {
      for (String key : node.asObject().keys()) {
        if (!key.equals(":@") && !key.equals("#text")) {
          out.put(key, metadata);
          break;
        }
      }
    }
    if (node.isArray()) {
      for (JsValue member : node.asArray().elements()) {
        collectMeta(member, out);
      }
    } else {
      for (String key : node.asObject().keys()) {
        collectMeta(node.asObject().get(key), out);
      }
    }
  }

  /** Parses with metadata capture on and maps every raw tag name to its raw text span. */
  private static Map<String, String> parseSpans(String xml) {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true,"
        + " \"ignoreAttributes\": false, \"captureMetaData\": true}"));
    JsValue result = parser.parse(JsValue.of(xml), JsValue.UNDEFINED);
    Map<String, JsValue> meta = collectMeta(result);
    LinkedHashMap<String, String> spans = new LinkedHashMap<>();
    for (Map.Entry<String, JsValue> entry : meta.entrySet()) {
      int start = (int) entry.getValue().asObject().get("startIndex").asNumber();
      int end = (int) entry.getValue().asObject().get("endIndex").asNumber();
      spans.put(entry.getKey(), xml.substring(start, end));
    }
    return spans;
  }

  @Test
  void doesNotAddMetadataStartOrEndWhenCaptureMetaDataIsOff() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true,"
        + " \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(JsValue.of("<root><child/></root>"), JsValue.UNDEFINED);
    assertEquals(0, collectMeta(result).size());
  }

  @Test
  void recordsAnExclusiveEndIndex() {
    String xml = "<root><foo/><bar type=\"quux\"/><baz type=\"foo\">FOO</baz></root>";
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true,"
        + " \"ignoreAttributes\": false, \"captureMetaData\": true}"));
    JsValue result = parser.parse(JsValue.of(xml), JsValue.UNDEFINED);

    JsArray spans = new JsArray();
    for (Map.Entry<String, JsValue> entry : collectMeta(result).entrySet()) {
      JsArray span = new JsArray();
      span.push(JsValue.of(entry.getKey()));
      JsValue metadata = entry.getValue();
      int start = (int) metadata.asObject().get("startIndex").asNumber();
      int end = (int) metadata.asObject().get("endIndex").asNumber();
      span.push(JsValue.of(xml.substring(start, end)));
      spans.push(span);
    }
    assertTrue(Spec.equal(spans, Spec.json("[[\"root\","
        + " \"<root><foo/><bar type=\\\"quux\\\"/><baz type=\\\"foo\\\">FOO</baz></root>\"],"
        + " [\"foo\", \"<foo/>\"], [\"bar\", \"<bar type=\\\"quux\\\"/>\"],"
        + " [\"baz\", \"<baz type=\\\"foo\\\">FOO</baz>\"]]")));
  }

  @Test
  void coversSelfClosingElements() {
    Map<String, String> spans = parseSpans("<a><c/></a>");
    assertEquals("<c/>", spans.get("c"));
  }

  @Test
  void coversPairedElementsWithTextContent() {
    Map<String, String> spans = parseSpans("<a><d>text</d></a>");
    assertEquals("<d>text</d>", spans.get("d"));
  }

  @Test
  void coversElementsWithInlineAttributes() {
    Map<String, String> spans = parseSpans("<a><e id=\"1\" name=\"foo\"/>"
        + "<f class=\"bar\">text</f></a>");
    assertEquals("<e id=\"1\" name=\"foo\"/>", spans.get("e"));
    assertEquals("<f class=\"bar\">text</f>", spans.get("f"));
  }

  @Test
  void coversDeeplyNestedElements() {
    Map<String, String> spans = parseSpans("<a><b><c/></b><d>text</d></a>");
    assertEquals("<a><b><c/></b><d>text</d></a>", spans.get("a"));
    assertEquals("<b><c/></b>", spans.get("b"));
  }

  @Test
  void coversProcessingInstructionNodes() {
    Map<String, String> spans = parseSpans("<?xml version=\"1.0\"?><a><?pi target?><c/></a>");
    assertEquals("<?xml version=\"1.0\"?>", spans.get("?xml"));
    assertEquals("<?pi target?>", spans.get("?pi"));
  }

  @Test
  void doesNotCorruptASiblingSEndIndexWhenUpdateTagDropsANode() {
    String xml = "<a><b>x</b><skip/><?skip pi?><skip>y</skip></a>";
    JsObject options = (JsObject) Spec.json("{\"preserveOrder\": true,"
        + " \"ignoreAttributes\": false, \"captureMetaData\": true}");
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        String tagName = args.get(0).asString();
        return tagName.equals("skip") || tagName.equals("?skip") ? JsValue.of(false)
            : args.get(0);
      }

      @Override
      public String sourceText() {
        return "(tagName) => (tagName === \"skip\" || tagName === \"?skip\" ? false : tagName)";
      }
    });
    JsValue result = new XMLParser(options).parse(JsValue.of(xml), JsValue.UNDEFINED);

    Map<String, JsValue> meta = collectMeta(result);
    LinkedHashMap<String, String> spans = new LinkedHashMap<>();
    for (Map.Entry<String, JsValue> entry : meta.entrySet()) {
      int start = (int) entry.getValue().asObject().get("startIndex").asNumber();
      int end = (int) entry.getValue().asObject().get("endIndex").asNumber();
      spans.put(entry.getKey(), xml.substring(start, end));
    }
    assertEquals("<b>x</b>", spans.get("b"));
    assertEquals(xml, spans.get("a"));
  }
}
