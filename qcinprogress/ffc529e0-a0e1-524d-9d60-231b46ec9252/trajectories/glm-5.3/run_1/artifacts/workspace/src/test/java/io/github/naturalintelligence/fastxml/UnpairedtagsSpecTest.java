// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/unpairedTags_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/unpairedTags_spec.js, ported one by one. */
class UnpairedtagsSpecTest {

  @Test
  void shouldBeParsedWithPairedTagWhenSuppressEmptyNodeFalse() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n            <tag>value</tag>\\n            <empty />\\n            <unpaired attr=\\\"1\\\">\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"empty\": \"\", \"unpaired\": {\"@_attr\": \"1\"}}}")));
  }

  @Test
  void shouldBeParsedWithoutPairedTagWhenSuppressEmptyNodeTrue() {
    XMLParser parser = new XMLParser(Spec.json("{\"suppressEmptyNode\": true, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n            <tag>value</tag>\\n            <empty />\\n            <unpaired attr=\\\"1\\\">\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"empty\": \"\", \"unpaired\": {\"@_attr\": \"1\"}}}")));
  }

  @Test
  void shouldBeParsedWithoutPairedTagWhenSuppressEmptyNodeTrueAndTagsOrderIsPreserved() {
    XMLParser parser = new XMLParser(Spec.json("{\"suppressEmptyNode\": true, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n            <tag>value</tag>\\n            <empty />\\n            <unpaired attr=\\\"1\\\">\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"empty\": \"\", \"unpaired\": {\"@_attr\": \"1\"}}}")));
  }

  @Test
  void shouldBeParsedWhenUnpairedTagIsSelfClosingOrPairedClosingTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true, \"suppressEmptyNode\": true, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n            <unpaired attr=\\\"1\\\">\\n            <self />\\n            <unpaired>\\n            <unpaired />\\n            <unpaired>\\n            <unpaired />\\n            <unpaired>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"rootNode\": [{\"unpaired\": [], \":@\": {\"@_attr\": \"1\"}}, {\"self\": []}, {\"unpaired\": []}, {\"unpaired\": []}, {\"unpaired\": []}, {\"unpaired\": []}, {\"unpaired\": []}]}]")));
  }

  @Test
  void shouldParsedUnpairedTagBeforeStopNodes() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true, \"suppressEmptyNode\": true, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"], \"stopNodes\": [\"*.stop\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n            <unpaired attr=\\\"1\\\">\\n            <stop>here</stop>\\n            <unpaired>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"rootNode\": [{\"unpaired\": [], \":@\": {\"@_attr\": \"1\"}}, {\"stop\": [{\"#text\": \"here\"}]}, {\"unpaired\": []}]}]")));
  }

  @Test
  void shouldSuppressPairedTagButNotUnpairedTagWhenSuppressUnpairedNodeFalse() {
    XMLParser parser = new XMLParser(Spec.json("{\"suppressEmptyNode\": true, \"suppressUnpairedNode\": false, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n          <tag>value</tag>\\n          <empty />\\n          <unpaired attr=\\\"1\\\">\\n          <unpaired>\\n      </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"empty\": \"\", \"unpaired\": [{\"@_attr\": \"1\"}, \"\"]}}")));
  }

  @Test
  void shouldNotSuppressPairedTagButUnpairedTagWhenSuppressUnpairedNodeTrue() {
    XMLParser parser = new XMLParser(Spec.json("{\"suppressUnpairedNode\": true, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n          <tag>value</tag>\\n          <empty />\\n          <unpaired attr=\\\"1\\\">\\n          <unpaired>\\n      </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"empty\": \"\", \"unpaired\": [{\"@_attr\": \"1\"}, \"\"]}}")));
  }

  @Test
  void shouldSuppressPairedTagButNotUnpairedTagWhenSuppressUnpairedNodeFalseOrdered() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true, \"suppressEmptyNode\": true, \"suppressUnpairedNode\": false, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n          <tag>value</tag>\\n          <empty />\\n          <unpaired attr=\\\"1\\\">\\n          <unpaired>\\n      </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"rootNode\": [{\"tag\": [{\"#text\": \"value\"}]}, {\"empty\": []}, {\"unpaired\": [], \":@\": {\"@_attr\": \"1\"}}, {\"unpaired\": []}]}]")));
  }

  @Test
  void shouldNotSuppressPairedTagButUnpairedTagWhenSuppressUnpairedNodeTrueOrdered() {
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true, \"suppressUnpairedNode\": true, \"ignoreAttributes\": false, \"unpairedTags\": [\"unpaired\"]}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n          <tag>value</tag>\\n          <empty />\\n          <unpaired attr=\\\"1\\\">\\n          <unpaired>\\n      </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"rootNode\": [{\"tag\": [{\"#text\": \"value\"}]}, {\"empty\": []}, {\"unpaired\": [], \":@\": {\"@_attr\": \"1\"}}, {\"unpaired\": []}]}]")));
  }

  @Test
  void whenAppearsLastInNestedTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"unpairedTags\": [\"u\"]}"));
    JsValue result = parser.parse(Spec.json("\"<root><a><u></a><b>w</b></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"a\": {\"u\": \"\"}, \"b\": \"w\"}}")));
  }

  @Test
  void whenUnpairThenUnpairSelfClosed() {
    XMLParser parser = new XMLParser(Spec.json("{\"unpairedTags\": [\"u\", \"v\"]}"));
    JsValue result = parser.parse(Spec.json("\"<root><v><v/><u></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"v\": [\"\", \"\"], \"u\": \"\"}}")));
  }

  @Test
  void whenUnpairThenUnpair() {
    XMLParser parser = new XMLParser(Spec.json("{\"unpairedTags\": [\"u\", \"v\"]}"));
    JsValue result = parser.parse(Spec.json("\"<root><v><v></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"v\": [\"\", \"\"]}}")));
  }

  @Test
  void when2UnpairedThenUnpairedSelfClosed() {
    XMLParser parser = new XMLParser(Spec.json("{\"unpairedTags\": [\"u\", \"v\"]}"));
    JsValue result = parser.parse(Spec.json("\"<root><v><v><v/></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"v\": [\"\", \"\", \"\"]}}")));
  }

  @Test
  void whenUnpairedFollowedByNormalSelfClosed() {
    XMLParser parser = new XMLParser(Spec.json("{\"unpairedTags\": [\"u\", \"v\"]}"));
    JsValue result = parser.parse(Spec.json("\"<root><v><a/></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"v\": \"\", \"a\": \"\"}}")));
  }

  @Test
  void whenUnpairedIsUsedAsClosingTagThenItSError() {
    XMLParser parser = new XMLParser(Spec.json("{\"unpairedTags\": [\"u\", \"v\"]}"));
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<root><v><a/></v></root>\""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Unpaired tag can not be used as closing tag: </v>", error.getMessageText());
  }

  @Test
  void xMLParserShouldNotMoveTagDataIntoTheUnpairedTagNode785() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"]}"));
    JsValue result = parser.parse(Spec.json("\"<p>hello<br>world</p>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"p\": {\"br\": \"\", \"#text\": \"helloworld\"}}")));
  }

  @Test
  void shouldConstructJpathCorrectlyForTagAfterUnpairedTag() {
    String xmlData = "<rootNode>\n"
        + "      <unpaired>\n"
        + "      <nested>\n"
        + "        <unpaired>\n"
        + "        <empty />\n"
        + "        <unpaired>\n"
        + "      </nested>\n"
        + "      <empty />\n"
        + "      <stop />\n"
        + "      <unpaired>\n"
        + "    </rootNode>";
    final List<String> jpaths = List.of(
        "rootNode", "rootNode.unpaired", "rootNode.nested", "rootNode.nested.unpaired",
        "rootNode.nested.empty", "rootNode.nested.unpaired", "rootNode.empty",
        "rootNode.stop", "rootNode.unpaired");
    final int[] jPathIndex = {0};
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"stopNodes\": [\"stop\"], \"unpairedTags\": [\"unpaired\", \"unpaired2\"]}");
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        assertTrue(jPathIndex[0] < jpaths.size());
        assertTrue(Spec.equal(args.get(1), JsValue.of(jpaths.get(jPathIndex[0]))));
        jPathIndex[0]++;
        return args.get(0);
      }

      @Override
      public String sourceText() {
        return "function (tagName, jpath) { ... }";
      }
    });

    new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertEquals(jpaths.size(), jPathIndex[0]);
  }
}
