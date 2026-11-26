// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/startIndex_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/startIndex_spec.js, ported one by one. */
class StartindexSpecTest {

  @Test
  void shouldSupportCaptureMetadataPreserveOrder() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": false, \"ignoreAttributes\": false, \"captureMetaData\": true}"));
    JsValue result = parser.parse(Spec.json("\"<root><foo/><bar type=\\\"quux\\\"/><bar type=\\\"bat\\\"/><baz type=\\\"foo\\\">FOO</baz></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"foo\": \"\", \"bar\": [{\"@_type\": \"quux\"}, {\"@_type\": \"bat\"}], \"baz\": {\"@_type\": \"foo\", \"#text\": \"FOO\"}}}")));
  }

  @Test
  void shouldSupportCaptureMetadataPreserveOrder2() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true, \"ignoreAttributes\": false, \"captureMetaData\": true}"));
    JsValue result = parser.parse(Spec.json("\"<root><foo/><bar type=\\\"quux\\\"/><bar type=\\\"bat\\\"/><baz type=\\\"foo\\\">FOO</baz></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"root\": [{\"foo\": []}, {\"bar\": [], \":@\": {\"@_type\": \"quux\"}}, {\"bar\": [], \":@\": {\"@_type\": \"bat\"}}, {\"baz\": [{\"#text\": \"FOO\"}], \":@\": {\"@_type\": \"foo\"}}]}]")));
  }

  /** The XML of the metadata tests of spec/startIndex_spec.js, with its metadata expectations. */
  private static final String METADATA_XML = "<root><foo/><bar type=\"quux\"/>"
      + "<bar type=\"bat\"/><baz type=\"foo\">FOO</baz><stop>This is a <b>stop</b> node.</stop>"
      + "<unpaired attr=\"1\"></root>";

  @Test
  void shouldSupportCaptureMetadataIsArrayStopNodesUnpairedTagsUpdateTag() {
    JsObject options = (JsObject) Spec.json("{\"preserveOrder\": false,"
        + " \"ignoreAttributes\": false, \"captureMetaData\": true,"
        + " \"stopNodes\": [\"root.stop\"], \"unpairedTags\": [\"unpaired\"]}");
    options.set("isArray", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of(args.get(0).asString().equals("foo"));
      }

      @Override
      public String sourceText() {
        return "isArray(tagName) { return (tagName == 'foo'); }";
      }
    });
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (args.get(0).asString().equals("root")) {
          return JsValue.of("ROOT");
        }
        return args.get(0);
      }

      @Override
      public String sourceText() {
        return "updateTag(tagName) { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(METADATA_XML), JsValue.UNDEFINED);
    JsValue root = result.get("ROOT");
    assertTrue(Spec.equal(root.asObject().getXmlMetadata(),
        Spec.json("{\"startIndex\": 0, \"endIndex\": 138}")));
    assertTrue(Spec.equal(root.get("foo"), Spec.json("[\"\"]")));
    assertTrue(Spec.equal(root.get("bar").asArray().at(0).asObject().getXmlMetadata(),
        Spec.json("{\"startIndex\": 12, \"endIndex\": 30}")));
    assertTrue(Spec.equal(root.get("bar").asArray().at(0).get("@_type"), JsValue.of("quux")));
    assertTrue(Spec.equal(root.get("bar").asArray().at(1).asObject().getXmlMetadata(),
        Spec.json("{\"startIndex\": 30, \"endIndex\": 47}")));
    assertTrue(Spec.equal(root.get("bar").asArray().at(1).get("@_type"), JsValue.of("bat")));
    assertTrue(Spec.equal(root.get("baz").asObject().getXmlMetadata(),
        Spec.json("{\"startIndex\": 47, \"endIndex\": 72}")));
    assertTrue(Spec.equal(root.get("baz").get("#text"), JsValue.of("FOO")));
    assertTrue(Spec.equal(root.get("baz").get("@_type"), JsValue.of("foo")));
    assertTrue(Spec.equal(root.get("stop"), JsValue.of("This is a <b>stop</b> node.")));
    assertTrue(Spec.equal(root.get("unpaired").asObject().getXmlMetadata(),
        Spec.json("{\"startIndex\": 112, \"endIndex\": 131}")));
    assertTrue(Spec.equal(root.get("unpaired").get("@_attr"), JsValue.of("1")));
  }
}
