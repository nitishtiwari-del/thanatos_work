// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/cdata_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.nio.file.Files;
import java.nio.file.Path;
import org.junit.jupiter.api.Test;

/** The tests of spec/cdata_spec.js, ported one by one. */
class CdataSpecTest {

  @Test
  void shouldParseMultilineTagValueWhenTagsWithoutSpaces() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<root><person>lastname\\nfirstname\\npatronymic</person></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"person\": \"lastname\\nfirstname\\npatronymic\"}}")));
  }

  @Test
  void shouldParseMultilineTagValueWhenTagsWithoutSpaces2() {
    JsValue result = XMLValidator.validate("<root><person>lastname\nfirstname\npatronymic</person></root>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseTagHavingCDATA() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n<any_name>\\n    <person>\\n        <phone>+122233344550</phone>\\n        <name><![CDATA[<some>Jack</some>]]><![CDATA[Jack]]></name>\\n        <name><![CDATA[<some>Mohan</some>]]></name>\\n        <blank><![CDATA[]]></blank>\\n        <regx><![CDATA[^[ ].*$]]></regx>\\n        <phone>+122233344551</phone>\\n    </person>\\n</any_name>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"any_name\": {\"person\": {\"phone\": [122233344550, 122233344551], \"name\": [\"<some>Jack</some>Jack\", \"<some>Mohan</some>\"], \"blank\": \"\", \"regx\": \"^[ ].*$\"}}}")));
  }

  @Test
  void shouldParseTagHavingCDATA2() {
    JsValue result = XMLValidator.validate("\n<any_name>\n    <person>\n        <phone>+122233344550</phone>\n        <name><![CDATA[<some>Jack</some>]]><![CDATA[Jack]]></name>\n        <name><![CDATA[<some>Mohan</some>]]></name>\n        <blank><![CDATA[]]></blank>\n        <regx><![CDATA[^[ ].*$]]></regx>\n        <phone>+122233344551</phone>\n    </person>\n</any_name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseTagHavingCDATA22() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<sql-queries>\\n    <sql-query id='testquery'><![CDATA[select * from search_urls]]></sql-query>\\n    <sql-query id='searchinfo'><![CDATA[select * from search_urls where search_urls=?]]></sql-query>\\n    <sql-query id='searchurls'><![CDATA[select search_url from search_urls ]]></sql-query>\\n</sql-queries>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"sql-queries\": {\"sql-query\": [{\"@_id\": \"testquery\", \"#text\": \"select * from search_urls\"}, {\"@_id\": \"searchinfo\", \"#text\": \"select * from search_urls where search_urls=?\"}, {\"@_id\": \"searchurls\", \"#text\": \"select search_url from search_urls \"}]}}")));
  }

  @Test
  void shouldParseTagHavingCDATA23() {
    JsValue result = XMLValidator.validate("<sql-queries>\n    <sql-query id='testquery'><![CDATA[select * from search_urls]]></sql-query>\n    <sql-query id='searchinfo'><![CDATA[select * from search_urls where search_urls=?]]></sql-query>\n    <sql-query id='searchurls'><![CDATA[select search_url from search_urls ]]></sql-query>\n</sql-queries>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseTagHavingWhitespacesBeforeAfterCDATA() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<xml>\\n    <a>text</a>\\n    <b>\\n       text    \\n</b>\\n    <c>     <![CDATA[text]]>    </c>\\n    <d><![CDATA[text]]></d>\\n</xml>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"xml\": {\"a\": \"text\", \"b\": \"text\", \"c\": \"text\", \"d\": \"text\"}}")));
  }

  @Test
  void shouldParseTagHavingWhitespacesBeforeAfterCDATA2() {
    JsValue result = XMLValidator.validate("<xml>\n    <a>text</a>\n    <b>\n       text    \n</b>\n    <c>     <![CDATA[text]]>    </c>\n    <d><![CDATA[text]]></d>\n</xml>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldIgnoreComment() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><!-- <tag> - - --><tag>1</tag><tag>val</tag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": [1, \"val\"]}}")));
  }

  @Test
  void shouldIgnoreComment2() {
    JsValue result = XMLValidator.validate("<rootNode><!-- <tag> - - --><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldIgnoreMultilineComments() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><!-- <tag> - - \\n--><tag>1</tag><tag>val</tag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": [1, \"val\"]}}")));
  }

  @Test
  void shouldIgnoreMultilineComments2() {
    JsValue result = XMLValidator.validate("<rootNode><!-- <tag> - - \n--><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseTagHavingTextBeforeAfterCDATA() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<xml>\\n    <a>text</a>\\n    <b>\\n       text    \\n</b>\\n    <c>     <![CDATA[text]]>after    </c>\\n    <d>before<![CDATA[text]]>   after  t</d>\\n</xml>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"xml\": {\"a\": \"text\", \"b\": \"text\", \"c\": \"textafter\", \"d\": \"beforetextafter  t\"}}")));
  }

  @Test
  void shouldNotParseTagValueIfHavingCDATA() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<xml>\\n    <a>text</a>\\n    <b>\\n       text    \\n</b>\\n    <c>     <![CDATA[text]]>after    </c>\\n    <d>23<![CDATA[]]>   24</d>\\n</xml>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"xml\": {\"a\": \"text\", \"b\": \"text\", \"c\": \"textafter\", \"d\": \"2324\"}}")));
  }

  @Test
  void shouldParseCDATAAsSeparateTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"cdataPropName\": \"__cdata\"}"));
    JsValue result = parser.parse(Spec.json("\"<xml>\\n    <a><![CDATA[text]]></a>\\n    <b>\\n       text    \\n</b>\\n    <c>     <![CDATA[text]]>after    </c>\\n    <d>23<![CDATA[]]>   24</d>\\n</xml>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"xml\": {\"a\": {\"__cdata\": \"text\"}, \"b\": \"text\", \"c\": {\"#text\": \"after\", \"__cdata\": \"text\"}, \"d\": {\"#text\": \"2324\", \"__cdata\": \"\"}}}")));
  }

  @Test
  void shouldParseCDATAAsSeparateTagWithoutPreservingCdataPosition() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"cdataPropName\": \"__cdata\"}"));
    JsValue result = parser.parse(Spec.json("\"<xml>\\n    <a><![CDATA[text]]></a>\\n    <b>\\n       text    \\n</b>\\n    <c>     <![CDATA[text]]>after    </c>\\n    <d>23<![CDATA[]]>   24</d>\\n</xml>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"xml\": {\"a\": {\"__cdata\": \"text\"}, \"b\": \"text\", \"c\": {\"#text\": \"after\", \"__cdata\": \"text\"}, \"d\": {\"#text\": \"2324\", \"__cdata\": \"\"}}}")));
  }

  @Test
  void shouldValidateXMLWithRepeatedMultilineCDATAAndComments() throws Exception {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"allowBooleanAttributes\": true}"));
    String xmlData = Files.readString(Path.of("spec", "assets", "mixed.xml"));
    JsValue result = parser.parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"@_version\": \"1.0\", \"@_standalone\": \"yes\"}, \"ns:root\": {\"ptag\": [{\"nestedtag\": \"nesteddata\", \"@_attr\": \"val\", \"@_boolean\": true, \"#text\": \"some dataafter\"}, \"before text\\n        <nestedtag>\\n            nested cdata 1<!--single line comment-->\\n        </nestedtag>\\n    middle\\n        <nestedtag>\\n            nested cdata 2<!--multi line\\n             comment-->\\n        </nestedtag>\\n    after\\n        <nestedtag>\\n            nested cdata 3\\n        </nestedtag>\\n    end\"], \"@_xmlns:soap\": \"http://schemas.xmlsoap.org/soap/envelope/\"}}")));
  }

  @Test
  void shouldParseCDATAWith0() {
    XMLParser parser = new XMLParser(Spec.json("{\"cdataPropName\": \"##cdata\"}"));
    JsValue result = parser.parse(Spec.json("\"<a> <![CDATA[0]]> </a>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"a\": {\"##cdata\": \"0\"}}")));
  }

  @Test
  void shouldNotProcessEntitiesInCDATA() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<xml><![CDATA[&lt;text&gt;]]></xml>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"xml\": \"&lt;text&gt;\"}")));
  }
}
