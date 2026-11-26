// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/xmlParser_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.nio.file.Files;
import java.nio.file.Path;
import org.junit.jupiter.api.Test;

/** The tests of spec/xmlParser_spec.js, ported one by one. */
class XmlparserSpecTest {

  @Test
  void shouldParseAllValuesAsStringIntBooleanFloatHexadecimal() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n        <tag>value</tag>\\n        <boolean>true</boolean>\\n        <intTag>045</intTag>\\n        <floatTag>65.34</floatTag>\\n        <hexadecimal>0x15</hexadecimal>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"boolean\": true, \"intTag\": 45, \"floatTag\": 65.34, \"hexadecimal\": 21}}")));
  }

  @Test
  void shouldParseOnlyTrueNumbers() {
    XMLParser parser = new XMLParser(Spec.json("{\"numberParseOptions\": {\"leadingZeros\": false}}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n        <tag>value</tag>\\n        <boolean>true</boolean>\\n        <intTag>045</intTag>\\n        <floatTag>65.340</floatTag>\\n        <long>420926189200190257681175017717</long>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"boolean\": true, \"intTag\": \"045\", \"floatTag\": 65.34, \"long\": 4.209261892001902e+29}}")));
  }

  @Test
  void shouldParseNumberEndingIn0ForParseTrueNumberOnlyFalse() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"parseAttributeValue\": true, \"numberParseOptions\": {\"leadingZeros\": false}}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n        <floatTag0>0.0</floatTag0>\\n        <floatTag1>1.0</floatTag1>\\n        <floatTag2>2.0000</floatTag2>\\n        <floatTag3 float=\\\"3.00\\\"/>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"floatTag0\": 0, \"floatTag1\": 1, \"floatTag2\": 2, \"floatTag3\": {\"@_float\": 3}}}")));
  }

  @Test
  void shouldParseNumberEndingIn0ForParseTrueNumberOnlyTrue() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"parseAttributeValue\": true, \"numberParseOptions\": {\"leadingZeros\": false}}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n        <floatTag0>0.0</floatTag0>\\n        <floatTag1>1.0</floatTag1>\\n        <floatTag2>2.0000</floatTag2>\\n        <floatTag3 float=\\\"3.00\\\"/>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"floatTag0\": 0, \"floatTag1\": 1, \"floatTag2\": 2, \"floatTag3\": {\"@_float\": 3}}}")));
  }

  @Test
  void shouldNotParseValuesToPrimitiveType() {
    XMLParser parser = new XMLParser(Spec.json("{\"parseTagValue\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><tag>value</tag><boolean>true</boolean><intTag>045</intTag><floatTag>65.34</floatTag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"boolean\": \"true\", \"intTag\": \"045\", \"floatTag\": \"65.34\"}}")));
  }

  @Test
  void shouldParseNumberValuesOfAttributesAsNumber() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"parseAttributeValue\": true}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><tag int='045' intNegative='-045' float='65.34' floatNegative='-65.34'>value</tag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": {\"#text\": \"value\", \"@_int\": 45, \"@_intNegative\": -45, \"@_float\": 65.34, \"@_floatNegative\": -65.34}}}")));
  }

  @Test
  void shouldParseNumberValuesAsNumberIfFlagIsSet() {
    XMLParser parser = new XMLParser(Spec.json("{\"parseTagValue\": true}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><tag>value</tag><intTag>045</intTag><intTag>0</intTag><floatTag>65.34</floatTag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"intTag\": [45, 0], \"floatTag\": 65.34}}")));
  }

  @Test
  void shouldSkipTagArguments() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><tag ns:arg='value'>value</tag><intTag ns:arg='value' ns:arg2='value2' >45</intTag><floatTag>65.34</floatTag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"value\", \"intTag\": 45, \"floatTag\": 65.34}}")));
  }

  @Test
  void shouldIgnoreNamespaceAndTextNodeAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"removeNSPrefix\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<root:node>\\n    <tag ns:arg='value'>value</tag>\\n    <intTag ns:arg='value' ns:arg2='value2' >45</intTag>\\n    <floatTag>65.34</floatTag>\\n    <nsTag xmlns:tns-ns='urn:none' tns-ns:attr='tns'></nsTag>\\n    <nsTagNoAttr xmlns:tns-ns='urn:none'></nsTagNoAttr>\\n</root:node>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"node\": {\"tag\": {\"@_arg\": \"value\", \"#text\": \"value\"}, \"intTag\": {\"@_arg\": \"value\", \"@_arg2\": \"value2\", \"#text\": 45}, \"floatTag\": 65.34, \"nsTag\": {\"@_attr\": \"tns\"}, \"nsTagNoAttr\": \"\"}}")));
  }

  @Test
  void shouldParseEmptyTextNode() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><tag></tag></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": \"\"}}")));
  }

  @Test
  void shouldParseSelfClosingTags() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode><tag ns:arg='value'/></rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": {\"@_ns:arg\": \"value\"}}}")));
  }

  @Test
  void shouldParseSingleSelfClosingTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<tag arg='value'/>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"@_arg\": \"value\"}}")));
  }

  @Test
  void shouldParseRepeatedNodesInArray() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n    <tag>value</tag>\\n    <tag>45</tag>\\n    <tag>65.34</tag>\\n</rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": [\"value\", 45, 65.34]}}")));
  }

  @Test
  void shouldParseNestedNodesInNestedProperties() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n    <parenttag>\\n        <tag>value</tag>\\n        <tag>45</tag>\\n        <tag>65.34</tag>\\n    </parenttag>\\n</rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"parenttag\": {\"tag\": [\"value\", 45, 65.34]}}}")));
  }

  @Test
  void shouldParseNonTextNodesWithValueForRepeatedNodes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n<rootNode>\\n    <parenttag attr1='some val' attr2='another val'>\\n        <tag>value</tag>\\n        <tag attr1='val' attr2='234'>45</tag>\\n        <tag>65.34</tag>\\n    </parenttag>\\n    <parenttag attr1='some val' attr2='another val'>\\n        <tag>value</tag>\\n        <tag attr1='val' attr2='234'>45</tag>\\n        <tag>65.34</tag>\\n    </parenttag>\\n</rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"parenttag\": [{\"@_attr1\": \"some val\", \"@_attr2\": \"another val\", \"tag\": [\"value\", {\"@_attr1\": \"val\", \"@_attr2\": \"234\", \"#text\": 45}, 65.34]}, {\"@_attr1\": \"some val\", \"@_attr2\": \"another val\", \"tag\": [\"value\", {\"@_attr1\": \"val\", \"@_attr2\": \"234\", \"#text\": 45}, 65.34]}]}}")));
  }

  @Test
  void shouldPreserveNodeValue() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"trimValues\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode attr1=' some val ' name='another val'> some val </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"@_attr1\": \" some val \", \"@_name\": \"another val\", \"#text\": \" some val \"}}")));
  }

  @Test
  void shouldParseWithAttributesAndValueWhenThereIsSingleNode() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode attr1='some val' attr2='another val'>val</rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"@_attr1\": \"some val\", \"@_attr2\": \"another val\", \"#text\": \"val\"}}")));
  }

  @Test
  void shouldParseDifferentTags() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<tag.1>val1</tag.1><tag.2>val2</tag.2>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"tag.1\": \"val1\", \"tag.2\": \"val2\"}")));
  }

  @Test
  void shouldNotParseTextValueWithTag() {
    XMLParser parser = new XMLParser(Spec.json("{\"textNodeName\": \"_text\", \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<score><c1>71<message>23</message>29</c1></score>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"score\": {\"c1\": {\"message\": 23, \"_text\": \"7129\"}}}")));
  }

  @Test
  void shouldParseNestedElementsWithAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"ignoreNonTextNodeAttr\": false}"));
    JsValue result = parser.parse(Spec.json("\"<root>\\n    <Meet date=\\\"2017-05-03\\\" type=\\\"A\\\" name=\\\"Meeting 'A'\\\">\\n        <Event time=\\\"00:05:00\\\" ID=\\\"574\\\" Name=\\\"Some Event Name\\\">\\n            <User ID=\\\"1\\\">Bob</User>\\n        </Event>\\n    </Meet>\\n</root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"Meet\": {\"@_date\": \"2017-05-03\", \"@_type\": \"A\", \"@_name\": \"Meeting 'A'\", \"Event\": {\"@_time\": \"00:05:00\", \"@_ID\": \"574\", \"@_Name\": \"Some Event Name\", \"User\": {\"@_ID\": \"1\", \"#text\": \"Bob\"}}}}}")));
  }

  @Test
  void shouldParseNestedElementsWithAttributesWrappedInObject() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"attributesGroupName\": \"$\", \"removeNSPrefix\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<root xmlns=\\\"urn:none\\\" xmlns:tns-ns=\\\"urn:none\\\">\\n    <Meet xmlns=\\\"urn:none\\\" tns-ns:nsattr=\\\"attr\\\" date=\\\"2017-05-03\\\" type=\\\"A\\\" name=\\\"Meeting 'A'\\\">\\n        <Event time=\\\"00:05:00\\\" ID=\\\"574\\\" Name=\\\"Some Event Name\\\">\\n            <User ID=\\\"1\\\">Bob</User>\\n        </Event>\\n    </Meet>\\n</root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"Meet\": {\"$\": {\"nsattr\": \"attr\", \"date\": \"2017-05-03\", \"type\": \"A\", \"name\": \"Meeting 'A'\"}, \"Event\": {\"$\": {\"time\": \"00:05:00\", \"ID\": \"574\", \"Name\": \"Some Event Name\"}, \"User\": {\"$\": {\"ID\": \"1\"}, \"#text\": \"Bob\"}}}}}")));
  }

  @Test
  void shouldParseAllTypeOfNodes() throws Exception {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"attributeNamePrefix\": \"@\", \"textNodeName\": \"#_text\"}"));
    String xmlData = Files.readString(Path.of("spec", "assets", "sample.xml"));
    JsValue result = parser.parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"@version\": \"1.0\"}, \"any_name\": {\"@attr\": \"https://example.com/somepath\", \"person\": [{\"@id\": \"101\", \"phone\": [122233344550, 122233344551], \"name\": \"Jack\", \"age\": 33, \"emptyNode\": \"\", \"booleanNode\": [false, true], \"selfclosing\": [\"\", {\"@with\": \"value\"}], \"married\": {\"@firstTime\": \"No\", \"@attr\": \"val 2\", \"#_text\": \"Yes\"}, \"birthday\": \"Wed, 28 Mar 1979 12:13:14 +0300\", \"address\": [{\"city\": \"New York\", \"street\": \"Park Ave\", \"buildingNo\": 1, \"flatNo\": 1}, {\"city\": \"Boston\", \"street\": \"Centre St\", \"buildingNo\": 33, \"flatNo\": 24}]}, {\"@id\": \"102\", \"phone\": [122233344553, 122233344554], \"name\": \"Boris\", \"age\": 34, \"married\": {\"@firstTime\": \"Yes\", \"#_text\": \"Yes\"}, \"birthday\": \"Mon, 31 Aug 1970 02:03:04 +0300\", \"address\": [{\"city\": \"Moscow\", \"street\": \"Kahovka\", \"buildingNo\": 1, \"flatNo\": 2}, {\"city\": \"Tula\", \"street\": \"Lenina\", \"buildingNo\": 3, \"flatNo\": 78}]}]}}")));
  }

  @Test
  void shouldSkipNamespace() {
    XMLParser parser = new XMLParser(Spec.json("{\"removeNSPrefix\": true}"));
    JsValue result = parser.parse(Spec.json("\"<soap-env:Envelope xmlns:soap-env=\\\"http://schemas.xmlsoap.org/soap/envelope/\\\" >\\n    <soap-env:Header>\\n        <cor:applicationID>dashboardweb</cor:applicationID>\\n        <cor:providerID>abc</cor:providerID>\\n    </soap-env:Header>\\n    <soap-env:Body>\\n        <man:getOffers>\\n            <man:customerId>\\n                <cor:msisdn>123456789</cor:msisdn>\\n            </man:customerId>\\n        </man:getOffers>\\n    </soap-env:Body>\\n</soap-env:Envelope>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"Envelope\": {\"Header\": {\"applicationID\": \"dashboardweb\", \"providerID\": \"abc\"}, \"Body\": {\"getOffers\": {\"customerId\": {\"msisdn\": 123456789}}}}}")));
  }

  @Test
  void shouldNotTrimTagValueIfNotAllowed() {
    XMLParser parser = new XMLParser(Spec.json("{\"parseTagValue\": false, \"trimValues\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>       123        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": \"       123        \"}")));
  }

  @Test
  void shouldNotTrimTagValueButNotParseIfNotAllowed() {
    XMLParser parser = new XMLParser(Spec.json("{\"parseTagValue\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>       123        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": \"123\"}")));
  }

  @Test
  void shouldEncodeHTMLEntitiesByDefault() {
    XMLParser parser = new XMLParser(Spec.json("{\"parseTagValue\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>       foo&ampbar&apos;        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": \"foo&ampbar'\"}")));
  }

  @Test
  void shouldParseNodeWithSpaceInClosingNode() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version='1.0'?><any_name>    <person>        <name1>Jack 1</name1 >        <name2>Jack 2</name2>    </person></any_name>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"any_name\": {\"person\": {\"name1\": \"Jack 1\", \"name2\": \"Jack 2\"}}}")));
  }

  @Test
  void shouldParseNodeWithTextBeforeAfterAndBetweenOfSubtags() {
    JsValue result = XMLValidator.validate("<tag>before    <subtag>subtag text</subtag>    middle    <self />    after self    <subtag2>subtag text</subtag2>    after</tag>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseNodeWithTextBeforeAfterAndBetweenOfSubtags2() {
    XMLParser parser = new XMLParser(Spec.json("{\"trimValues\": false}"));
    JsValue result = parser.parse(Spec.json("\"<tag>before    <subtag>subtag text</subtag>    middle    <self />    after self    <subtag2>subtag text</subtag2>    after</tag>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"#text\": \"before        middle        after self        after\", \"subtag\": \"subtag text\", \"self\": \"\", \"subtag2\": \"subtag text\"}}")));
  }

  @Test
  void shouldNotCrashWhenAClosingTagHasNoMatchingOpeningTag() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(Spec.json("\"</a><b>text</b>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"b\": \"text\"}")));
  }

  @Test
  void shouldNotCrashWhenAClosingTagHasNoMatchingOpeningTag2() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(Spec.json("\"<a/></a><b/>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"a\": \"\", \"b\": \"\"}")));
  }

  @Test
  void shouldNotCrashWhenAClosingTagHasNoMatchingOpeningTag3() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(Spec.json("\"</a><![CDATA[x]]><b/>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"#text\": \"x\", \"b\": \"\"}")));
  }

  @Test
  void shouldNotCrashWhenAClosingTagHasNoMatchingOpeningTag4() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(Spec.json("\"</a>text</b>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"#text\": \"text\"}")));
  }

  @Test
  void shouldValidateBeforeParsing() {
    XMLParser parser = new XMLParser(Spec.json("{\"trimValues\": true}"));
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<tag>    <subtag2>subtag text</subtag2></tag\""), Spec.json("true")));
    assertEquals("Error", error.getName());
    assertEquals("Closing tag 'tag' doesn't have proper closing.:1:45", error.getMessageText());
  }

  @Test
  void shouldValidateWithOptionsBeforeParsing() {
    XMLParser parser = new XMLParser(Spec.json("{\"trimValues\": true, \"allowBooleanAttributes\": true}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version='1.0'?><tag foo>    <subtag2>subtag text</subtag2></tag>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"tag\": {\"subtag2\": \"subtag text\"}}")));
  }

  @Test
  void shouldNotParseNumbersWithLeadingZerosWhenLeadingZerosFalse() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"parseAttributeValue\": true, \"numberParseOptions\": {\"leadingZeros\": false}}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode attr1='0045' name='004.5'>.005</rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"@_attr1\": \"0045\", \"@_name\": \"004.5\", \"#text\": 0.005}}")));
  }

  @Test
  void shouldParseNumbersWithLeadingZerosWhenLeadingZerosTrue() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"parseAttributeValue\": true, \"numberParseOptions\": {\"leadingZeros\": true}}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode attr1='0045' name='004.5'>.005</rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"@_attr1\": 45, \"@_name\": 4.5, \"#text\": 0.005}}")));
  }

  @Test
  void shouldCreateTextNodeEvenIfThereAreNoAttributesOrNodeChildren() {
    XMLParser parser = new XMLParser(Spec.json("{\"alwaysCreateTextNode\": true, \"ignoreAttributes\": false, \"parseAttributeValue\": true}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode>\\n        <tag>value</tag>\\n        <tag2 some=\\\"attribute\\\">12345</tag2>\\n        <empty></empty>\\n        <empty/>\\n        </rootNode>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"tag\": {\"#text\": \"value\"}, \"tag2\": {\"#text\": 12345, \"@_some\": \"attribute\"}, \"empty\": [{\"#text\": \"\"}, {\"#text\": \"\"}]}}")));
  }

  @Test
  void shouldNotParseValueWhenTrimValuesFalseTagValueHasWhiteSpaces() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"trimValues\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <root attri=\\\"   ibu  te   \\\">\\n        35       <nested>34</nested>\\n      </root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"nested\": 34, \"#text\": \"\\n        35       \\n      \", \"@_attri\": \"   ibu  te   \"}}")));
  }

  @Test
  void shouldParseValueWhenTrimValuesTrueValueHasWhiteSpaces() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"trimValues\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <root attri=\\\"   ibu  te   \\\">\\n        35       <nested>34</nested>\\n      </root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"nested\": 34, \"#text\": 35, \"@_attri\": \"ibu  te\"}}")));
  }

  @Test
  void shouldRemoveWhiteSpacesFromValuesWhenTrimValuesTrueParseTagValueFalse() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"parseTagValue\": false}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <root attri=\\\"   ibu  te   \\\">\\n        35       <nested>34</nested>\\n      </root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"nested\": \"34\", \"#text\": \"35\", \"@_attri\": \"ibu  te\"}}")));
  }

  @Test
  void shouldNotParseNumberOfSpecificFormatIfSkipLikeIsSet() {
    JsObject numberParseOptions = (JsObject) Spec.json("{\"leadingZeros\": true}");
    numberParseOptions.set("skipLike", JsRegExp.create("[0-9]{10}", ""));
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"parseAttributeValue\": true}");
    options.set("numberParseOptions", numberParseOptions);

    JsValue result = new XMLParser(options).parse(
        JsValue.of("<rootNode attr1='0045' name='004.5'>0000000005</rootNode>"),
        JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"@_attr1\": 45,"
        + " \"@_name\": 4.5, \"#text\": \"0000000005\"}}")));
  }
}
