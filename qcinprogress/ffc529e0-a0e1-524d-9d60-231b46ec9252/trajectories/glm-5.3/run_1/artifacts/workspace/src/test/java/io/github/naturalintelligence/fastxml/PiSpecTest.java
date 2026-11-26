// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/pi_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import org.junit.jupiter.api.Test;

/** The tests of spec/pi_spec.js, ported one by one. */
class PiSpecTest {

  @Test
  void shouldErrorForWhenAnyTagIsLeftToClose() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?><?pi  \""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Pi Tag is not closed.", error.getMessageText());
  }

  @Test
  void shouldProcessPITagWithoutAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\"?>\\n        <?mso-contentType?>\\n        <h1></h1>\\n        \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"?xml\": [{\"#text\": \"\"}], \":@\": {\"@_version\": \"1.0\"}}, {\"?mso-contentType\": [{\"#text\": \"\"}]}, {\"h1\": []}]")));
  }

  @Test
  void shouldProcessPITagWithAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\"?>\\n        <?xml-stylesheet href=\\\"mystyle.xslt\\\" type=\\\"text/xsl\\\"?>\\n        <?TeamAlpha member=\\\"Jesper\\\" date=\\\"2008-04-15\\\" comment=\\\"I strongly feel that the attributes in the product element below are really not needed and should be dropped.\\\" ?> \\n        <h1></h1>\\n        \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"?xml\": [{\"#text\": \"\"}], \":@\": {\"@_version\": \"1.0\"}}, {\"?xml-stylesheet\": [{\"#text\": \"\"}], \":@\": {\"@_href\": \"mystyle.xslt\", \"@_type\": \"text/xsl\"}}, {\"?TeamAlpha\": [{\"#text\": \"\"}], \":@\": {\"@_member\": \"Jesper\", \"@_date\": \"2008-04-15\", \"@_comment\": \"I strongly feel that the attributes in the product element below are really not needed and should be dropped.\"}}, {\"h1\": []}]")));
  }

  @Test
  void shouldProcessPITagWithBooleanAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true, \"allowBooleanAttributes\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\"?>\\n        <?textinfo whitespace is allowed ?>\\n        \\n        <h1></h1>\\n        \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"?xml\": [{\"#text\": \"\"}], \":@\": {\"@_version\": \"1.0\"}}, {\"?textinfo\": [{\"#text\": \"\"}], \":@\": {\"@_whitespace\": true, \"@_is\": true, \"@_allowed\": true}}, {\"h1\": []}]")));
  }

  @Test
  void shouldProcessPITagWithTagAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true, \"allowBooleanAttributes\": true}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?>\\n        <?elementnames <fred>, <bert>, <harry> ?>\\n        <h1></h1>\\n        \""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("[{\"?xml\": [{\"#text\": \"\"}], \":@\": {\"@_version\": \"1.0\"}}, {\"?elementnames\": [{\"#text\": \"\"}], \":@\": {\"@_<fred>,\": true, \"@_<bert>,\": true, \"@_<harry>\": true}}, {\"h1\": []}]")));
  }

  @Test
  void shouldProcessPITagWithTagAttributesWhenOrderIsNotPreserved() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"attributesGroupName\": \"attr\", \"textNodeName\": \"text\", \"ignoreAttributes\": false, \"removeNSPrefix\": false, \"allowBooleanAttributes\": true, \"parseTagValue\": true, \"parseAttributeValue\": false, \"trimValues\": true, \"parseTrueNumberOnly\": false, \"arrayMode\": false, \"alwaysCreateTextNode\": true, \"numberParseOptions\": {\"hex\": true, \"leadingZeros\": false}}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?>\\n        <?elementnames <fred>, <bert>, <harry> ?>\\n        <h1></h1>\\n        \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"text\": \"\", \"attr\": {\"version\": \"1.0\"}}, \"?elementnames\": {\"text\": \"\", \"attr\": {\"<fred>,\": true, \"<bert>,\": true, \"<harry>\": true}}, \"h1\": {\"text\": \"\"}}")));
  }

  @Test
  void shouldNotAddAnyEmptyLineInTheStart() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n      <?xml version=\\\"1.0\\\"?>\\n      <?mso-contentType?>\\n      <h1></h1>\\n      \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"?xml\": [{\"#text\": \"\"}], \":@\": {\"@_version\": \"1.0\"}}, {\"?mso-contentType\": [{\"#text\": \"\"}]}, {\"h1\": []}]")));
  }
  @Test
  void shouldStripXmlDeclarationTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreDeclaration\": true}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?>\\n      <?elementnames <fred>, <bert>, <harry> ?>\\n      <h1></h1>\\n      \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?elementnames\": \"\", \"h1\": \"\"}")));
  }

  @Test
  void shouldStripXmlDeclarionTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreDeclaration\": true, \"ignorePiTags\": true}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?>\\n      <?elementnames <fred>, <bert>, <harry> ?>\\n      <h1></h1>\\n      \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"h1\": \"\"}")));
  }
}
