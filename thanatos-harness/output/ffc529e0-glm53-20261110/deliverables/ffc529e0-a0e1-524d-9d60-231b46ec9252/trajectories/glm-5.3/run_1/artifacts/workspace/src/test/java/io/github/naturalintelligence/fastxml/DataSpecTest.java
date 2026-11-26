// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/data_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import org.junit.jupiter.api.Test;

/** The tests of spec/data_spec.js, ported one by one. */
class DataSpecTest {

  @Test
  void shouldParseAttributesHavingInValue() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <testStep type=\\\"restrequest\\\" name=\\\"test step name (bankId -> Error)\\\" id=\\\"90e453d3-30cd-4958-a3be-61ecfe7a7cbe\\\">\\n              <settings/>\\n              <encoding>UTF-8</encoding>\\n        </testStep>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"testStep\": {\"type\": \"restrequest\", \"name\": \"test step name (bankId -> Error)\", \"id\": \"90e453d3-30cd-4958-a3be-61ecfe7a7cbe\", \"settings\": \"\", \"encoding\": \"UTF-8\"}}")));
  }

  @Test
  void shouldParseAttributesHavingInValue2() {
    JsValue result = XMLValidator.validate("\n        <testStep type=\"restrequest\" name=\"test step name (bankId -> Error)\" id=\"90e453d3-30cd-4958-a3be-61ecfe7a7cbe\">\n              <settings/>\n              <encoding>UTF-8</encoding>\n        </testStep>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseAttributesWithValidNames() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <a>\\n            <bug atr=\\\"sasa\\\" boolean>val\\n                <b/>\\n                <br/>\\n                <br b/>\\n                <c>some<!--single line comment--></c>here\\n            </bug>as well\\n        </a>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"a\": {\"#text\": \"as well\", \"bug\": {\"#text\": \"valhere\", \"@_atr\": \"sasa\", \"@_boolean\": true, \"b\": \"\", \"br\": [\"\", {\"@_b\": true}], \"c\": \"some\"}}}")));
  }

  @Test
  void shouldParseAttributesWithValidNames2() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false, \"processEntities\": false}"));
    JsValue result = parser.parse(Spec.json("\"<a:root xmlns:a=\\\"urn:none\\\" xmlns:a-b=\\\"urn:none\\\">\\n        <a:a attr=\\\"2foo&ampbar&apos;\\\">1</a:a>\\n        <a:b>2</a:b>\\n        <a-b:b-a>2</a-b:b-a>\\n        <a:c>test&amp;\\r\\n\\u0442\\u0435\\u0441\\u0442&lt;\\r\\ntest</a:c>\\n        <a:el><![CDATA[<a>&lt;<a/>&lt;b&gt;2</b>]]]]>\\r\\n<![CDATA[]]]]><![CDATA[>&amp;]]>a</a:el>\\n        <c:string lang=\\\"ru\\\">    &#x441;&#x442;&#x440;&#x430;&#x445;&#x43e;&#x432;&#x430;&#x43d;&#x438;&#x44f;    \\u00bb &#x43e;&#x442; &#x441;&#x443;&#x43c;&#x43c;&#x44b;     &#x435;&#x433;&#x43e; &#x430;&#x43a;&#x442;&#x438;&#x432;&#x43e;&#x432;    </c:string>\\n    </a:root>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"a:root\": {\"@_xmlns:a\": \"urn:none\", \"@_xmlns:a-b\": \"urn:none\", \"a:a\": {\"#text\": 1, \"@_attr\": \"2foo&ampbar&apos;\"}, \"a:b\": 2, \"a-b:b-a\": 2, \"a:c\": \"test&amp;\\n\\u0442\\u0435\\u0441\\u0442&lt;\\ntest\", \"a:el\": \"<a>&lt;<a/>&lt;b&gt;2</b>]]]]>&amp;a\", \"c:string\": {\"#text\": \"&#x441;&#x442;&#x440;&#x430;&#x445;&#x43e;&#x432;&#x430;&#x43d;&#x438;&#x44f;    \\u00bb &#x43e;&#x442; &#x441;&#x443;&#x43c;&#x43c;&#x44b;     &#x435;&#x433;&#x43e; &#x430;&#x43a;&#x442;&#x438;&#x432;&#x43e;&#x432;\", \"@_lang\": \"ru\"}}}")));
  }

  @Test
  void shouldParseTagNameWithoutWhitespaceChars() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<a:root\\n         attr='df'>val\\n    </a:root>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"a:root\": {\"@_attr\": \"df\", \"#text\": \"val\"}}")));
  }

  @Test
  void shouldParseXMLWhenNamespacedIgnored() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"allowBooleanAttributes\": true, \"removeNSPrefix\": true}"));
    JsValue result = parser.parse(Spec.json("\"<root><a:b>c</a:b><a:d/><a:e atr=\\\"sasa\\\" boolean></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"b\": \"c\", \"d\": \"\", \"e\": {\"@_atr\": \"sasa\", \"@_boolean\": true}}}")));
  }

  @Test
  void shouldParseXMLWithUndefinedAsText() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<tag><![CDATA[undefined]]><nested>undefined</nested></tag>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"#text\": \"undefined\", \"nested\": \"undefined\"}}")));
  }

  @Test
  void shouldTrimOrChars() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"allowBooleanAttributes\": true, \"attributesGroupName\": \"$\", \"attributeNamePrefix\": \"\"}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n<MPD\\n\\tavailabilityStartTime=\\\"2020-02-16T10:52:03.119Z\\\"\\n\\txmlns:xsi=\\\"http://www.w3.org/2001/XMLSchema-instance\\\">\\n\\t<Period\\n\\t\\tid=\\\"1578477220\\\">\\n\\t</Period>\\n</MPD>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"$\": {\"version\": \"1.0\", \"encoding\": \"UTF-8\"}}, \"MPD\": {\"$\": {\"availabilityStartTime\": \"2020-02-16T10:52:03.119Z\", \"xmlns:xsi\": \"http://www.w3.org/2001/XMLSchema-instance\"}, \"Period\": {\"$\": {\"id\": \"1578477220\"}}}}")));
  }

  @Test
  void shouldErrorForWhenAnyTagIsLeftToClose() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?><tag></tag\""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Closing Tag is not closed.", error.getMessageText());
  }

  @Test
  void shouldErrorForWhenAnyTagIsLeftToClose2() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?><!-- bad \""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Comment is not closed.", error.getMessageText());
  }

  @Test
  void shouldErrorForWhenAnyTagIsLeftToClose3() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?><![CDATA ]\""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("CDATA is not closed.", error.getMessageText());
  }

  @Test
  void shouldErrorForWhenAnyTagIsLeftToClose4() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?><?pi  \""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Pi Tag is not closed.", error.getMessageText());
  }

  @Test
  void shouldParseXMLWhenThereIsASpaceAfterTagname() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<tag ><![CDATA[undefined]]><nested>undefined</nested></tag>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"#text\": \"undefined\", \"nested\": \"undefined\"}}")));
  }
}
