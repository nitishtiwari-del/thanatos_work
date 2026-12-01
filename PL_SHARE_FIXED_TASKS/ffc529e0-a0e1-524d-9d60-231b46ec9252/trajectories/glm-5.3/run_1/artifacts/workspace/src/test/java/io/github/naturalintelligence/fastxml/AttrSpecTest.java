// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/attr_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import org.junit.jupiter.api.Test;

/** The tests of spec/attr_spec.js, ported one by one. */
class AttrSpecTest {

  @Test
  void shouldParseAttributesWithValidNames() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true}"));
    JsValue result = parser.parse(Spec.json("\"<issue _ent-ity.23=\\\"Mjg2MzY2OTkyNA==\\\" state=\\\"partial\\\" version=\\\"1\\\"></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"_ent-ity.23\": \"Mjg2MzY2OTkyNA==\", \"state\": \"partial\", \"version\": 1}}")));
  }

  @Test
  void shouldParseAttributesWithValidNames2() {
    JsValue result = XMLValidator.validate("<issue _ent-ity.23=\"Mjg2MzY2OTkyNA==\" state=\"partial\" version=\"1\"></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseAttributesWithNewlineChar() {
    JsValue result = XMLValidator.validate("<element id=\"7\" data=\"foo\nbar\" bug=\"true\"/>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseAttributesSeparatedByNewlineChar() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true}"));
    JsValue result = parser.parse(Spec.json("\"<element\\nid=\\\"7\\\" data=\\\"foo bar\\\" bug=\\\"true\\\"/>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"element\": {\"id\": 7, \"data\": \"foo bar\", \"bug\": true}}")));
  }

  @Test
  void shouldParseAttributesSeparatedByNewlineChar2() {
    JsValue result = XMLValidator.validate("<element\nid=\"7\" data=\"foo bar\" bug=\"true\"/>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldParseBooleanAttributes() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"allowBooleanAttributes\": true}"));
    JsValue result = parser.parse(Spec.json("\"<element id=\\\"7\\\" str=\\\"\\\" data><selfclosing/><selfclosing /><selfclosingwith attr/></element>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"element\": {\"id\": 7, \"str\": \"\", \"data\": true, \"selfclosing\": [\"\", \"\"], \"selfclosingwith\": {\"attr\": true}}}")));
  }

  @Test
  void shouldParseBooleanAttributes2() {
    JsValue result = XMLValidator.validate("<element id=\"7\" str=\"\" data><selfclosing/><selfclosing /><selfclosingwith attr/></element>", Spec.json("{\"allowBooleanAttributes\": true}"));
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotRemoveXmlnsWhenNamespacesAreNotSetToBeIgnored() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<project xmlns=\\\"http://maven.apache.org/POM/4.0.0\\\" xmlns:xsi=\\\"http://www.w3.org/2001/XMLSchema-instance\\\" xsi:schemaLocation=\\\"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\\\"></project>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"project\": {\"xmlns\": \"http://maven.apache.org/POM/4.0.0\", \"xmlns:xsi\": \"http://www.w3.org/2001/XMLSchema-instance\", \"xsi:schemaLocation\": \"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\"}}")));
  }

  @Test
  void shouldNotRemoveXmlnsWhenNamespacesAreNotSetToBeIgnored2() {
    JsValue result = XMLValidator.validate("<project xmlns=\"http://maven.apache.org/POM/4.0.0\" xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\" xsi:schemaLocation=\"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\"></project>", Spec.json("{\"allowBooleanAttributes\": true}"));
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldRemoveXmlnsWhenNamespacesAreSetToBeIgnored() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"removeNSPrefix\": true}"));
    JsValue result = parser.parse(Spec.json("\"<project xmlns=\\\"http://maven.apache.org/POM/4.0.0\\\" xmlns:xsi-ns=\\\"http://www.w3.org/2001/XMLSchema-instance\\\" xsi-ns:schemaLocation=\\\"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\\\"></project>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"project\": {\"schemaLocation\": \"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\"}}")));
  }

  @Test
  void shouldRemoveXmlnsWhenNamespacesAreSetToBeIgnored2() {
    JsValue result = XMLValidator.validate("<project xmlns=\"http://maven.apache.org/POM/4.0.0\" xmlns:xsi-ns=\"http://www.w3.org/2001/XMLSchema-instance\" xsi-ns:schemaLocation=\"http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd\"></project>", Spec.json("{\"allowBooleanAttributes\": true}"));
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotParseAttributesWithNameStartWithNumber() {
    JsValue result = XMLValidator.validate("<issue 35entity=\"Mjg2MzY2OTkyNA==\" ></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"Attribute '35entity' is an invalid name.\", \"line\": 1, \"col\": 8}}")));
  }

  @Test
  void shouldNotParseAttributesWithInvalidChar() {
    JsValue result = XMLValidator.validate("<issue enti+ty=\"Mjg2MzY2OTkyNA==\"></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"Attribute 'enti+ty' is an invalid name.\", \"line\": 1, \"col\": 8}}")));
  }

  @Test
  void shouldNotParseAttributesInClosingTag() {
    JsValue result = XMLValidator.validate("<issue></issue invalid=\"true\">", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidTag\", \"msg\": \"Closing tag 'issue' can't have attributes or invalid starting.\", \"line\": 1, \"col\": 8}}")));
  }

  @Test
  void shouldErrForInvalidAttributes() {
    JsValue result = XMLValidator.validate("<rootNode =''></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"Attribute '''' has no space in starting.\", \"line\": 1, \"col\": 12}}")));
  }

  @Test
  void shouldValidateXmlWithAttributes() {
    JsValue result = XMLValidator.validate("<rootNode attr=\"123\"><tag></tag><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXmlAttributeHasInValue() {
    JsValue result = XMLValidator.validate("<rootNode attr=\"123>234\"><tag></tag><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateXmlWithInvalidAttributes() {
    JsValue result = XMLValidator.validate("<rootNode attr=\"123><tag></tag><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"Attributes for 'rootNode' have open quote.\", \"line\": 1, \"col\": 10}}")));
  }

  @Test
  void shouldNotValidateXmlWithInvalidAttributesWhenDuplicateAttributesPresent() {
    JsValue result = XMLValidator.validate("<rootNode  abc='123' abc=\"567\" />", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"Attribute 'abc' is repeated.\", \"line\": 1, \"col\": 22}}")));
  }

  @Test
  void shouldNotValidateXmlWithInvalidAttributesWhenNoSpaceBetween2Attributes() {
    JsValue result = XMLValidator.validate("<rootNode  abc='123'bc='567' />", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"Attribute 'bc' has no space in starting.\", \"line\": 1, \"col\": 21}}")));
  }

  @Test
  void shouldNotValidateATagWithAttributePresentsWithoutValue() {
    JsValue result = XMLValidator.validate("<rootNode ab cd='ef'></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute 'ab' is not allowed.\", \"line\": 1, \"col\": 11}}")));
  }

  @Test
  void shouldNotValidateXmlWithInvalidAttributesPresentsWithoutValue() {
    JsValue result = XMLValidator.validate("<rootNode  123 abc='123' bc='567' />", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute '123' is not allowed.\", \"line\": 1, \"col\": 12}}")));
  }

  @Test
  void shouldValidateXmlWithAttributesHavingOpenQuoteInValue() {
    JsValue result = XMLValidator.validate("<rootNode  123 abc='1\"23' bc=\"56'7\" />", JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"err\": {\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute '123' is not allowed.\", \"line\": 1, \"col\": 12}}")));
  }

  @Test
  void shouldPreserveOrderWithAttributeGroup() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributesGroupName\": \":@\", \"preserveOrder\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode  abc='23' />\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"rootNode\": [], \":@\": {\"@_abc\": \"23\"}}]")));
  }

  @Test
  void shouldRemoveSpaceFromTagExpressionButNotFromAtttibuteValue() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<rootNode\\tabc='\\t23' />\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": {\"@_abc\": \"23\"}}")));
  }
}
