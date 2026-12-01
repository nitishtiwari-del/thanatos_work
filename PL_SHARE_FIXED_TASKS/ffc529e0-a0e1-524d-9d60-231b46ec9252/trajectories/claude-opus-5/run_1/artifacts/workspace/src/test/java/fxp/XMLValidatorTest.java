/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import static fxp.TestSupport.validate;
import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

/**
 * Tests of the validator, ported from {@code spec/validator_spec.js},
 * {@code spec/validator_utf8_with_BOM_spec.js} and the validation cases of
 * {@code spec/attr_spec.js} and {@code spec/cdata_spec.js}.
 */
class XMLValidatorTest {

  /**
   * The error of a document, as JSON text.
   *
   * @param code the error code
   * @param message the message
   * @param line the line
   * @param column the column
   * @return the JSON text the validator produces
   */
  private static String error(String code, String message, int line, int column) {
    return "{\"err\":{\"code\":\"" + code + "\",\"msg\":"
        + fxp.js.JSJson.quote(message) + ",\"line\":" + line + ",\"col\":" + column + "}}";
  }

  @Test
  void validatesSimpleDocuments() {
    assertEquals("true", validate("<rootNode></rootNode>", null));
    assertEquals("true", validate("<rootNode></rootNode     >", null));
    assertEquals("true", validate("<root:Node>some value</root:Node>", null));
    assertEquals("true", validate("<rootNode><tag></tag><tag>1</tag></rootNode>", null));
  }

  @Test
  void refusesASpaceAfterTheOpeningBracket() {
    assertEquals(error("InvalidTag", "Invalid space after '<'.", 1, 2),
        validate("< rootNode></rootNode>", null));
    assertEquals(error("InvalidTag", "Invalid space after '<'.", 1, 12),
        validate("<rootNode>< /rootnode>", null));
  }

  @Test
  void refusesAnIncompleteDocument() {
    assertEquals(error("InvalidTag", "Unclosed tag 'rootNode'.", 1, 1),
        validate("<rootNode>", null));
    assertEquals(error("InvalidTag", "Unclosed tag 'root:Node'.", 1, 1),
        validate("<root:Node>some value", null));
  }

  @Test
  void refusesAnInvalidTagName() {
    assertEquals(error("InvalidTag", "Tag 'rootNode#@aa' is an invalid name.", 1, 14),
        validate("<rootNode#@aa></rootNode#@aa>", null));
  }

  @Test
  void refusesTextOutsideAnyTag() {
    assertEquals(error("InvalidChar", "char 'r' is not expected.", 1, 1),
        validate("rootNode", null));
    assertEquals(error("InvalidXml", "Start tag expected.", 1, 0).replace(",\"col\":0", ""),
        validate("", null));
  }

  @Test
  void validatesSelfClosingTags() {
    assertEquals("true", validate("<rootNode><a  /><b/><c  with='attrib'/>text<d/></rootNode>",
        null));
    assertEquals(error("InvalidAttr", "boolean attribute 'tag' is not allowed.", 1, 32),
        validate("<rootNode><validtag1/><invalid tag/></rootNode>", null));
    assertEquals(error("InvalidAttr", "Attribute '/' has no space in starting.", 1, 26),
        validate("<rootNode><notSelfClosing/ ></rootNode>", null));
  }

  @Test
  void refusesAClosingTagThatDoesNotMatch() {
    assertEquals(error("InvalidTag", "Expected closing tag 'rootNode' (opened in line 1, col 1) "
        + "instead of closing tag 'rootnode'.", 1, 11),
        validate("<rootNode></rootnode>", null));
    assertEquals(error("InvalidTag", "Expected closing tag 'tag1' (opened in line 1, col 16) "
        + "instead of closing tag 'tag'.", 1, 22),
        validate("<rootNode><tag><tag1></tag>1</tag1><tag>val</tag></rootNode>", null));
  }

  @Test
  void refusesAClosingTagWithAttributes() {
    assertEquals(error("InvalidTag",
        "Closing tag 'rootnode' can't have attributes or invalid starting.", 1, 11),
        validate("<rootNode></rootnode 123>", null));
  }

  @Test
  void refusesAClosingTagThatWasNeverOpened() {
    assertEquals(error("InvalidTag", "Closing tag 'rootNode' has not been opened.", 1, 1),
        validate("</rootNode>", null));
  }

  @Test
  void validatesCommentsAndCdata() {
    assertEquals("true",
        validate("<rootNode><!-- <tag> - - --><tag>1</tag></rootNode>", null));
    assertEquals("true",
        validate("<rootNode><![CDATA[ <tag> ]]><tag>1</tag></rootNode>", null));
  }

  @Test
  void refusesMoreThanOneRootNode() {
    assertEquals(error("InvalidXml", "Multiple possible root nodes found.", 1, 10),
        validate("<a></a><b></b>", null));
    assertEquals(error("InvalidXml", "Extra text at the end", 1, 8),
        validate("<a></a>text", null));
  }

  @Test
  void refusesInvalidAttributes() {
    assertEquals(error("InvalidAttr", "Attribute 'a' is repeated.", 1, 10),
        validate("<a a=\"1\" a=\"2\"/>", null));
    assertEquals(error("InvalidAttr", "Attribute 'b' has no space in starting.", 1, 9),
        validate("<a a=\"1\"b=\"2\"/>", null));
    assertEquals(error("InvalidAttr", "Attribute 'a' is without value.", 1, 4),
        validate("<a a=/>", null));
    assertEquals(error("InvalidAttr", "boolean attribute 'a' is not allowed.", 1, 4),
        validate("<a a/>", null));
    assertEquals("true", validate("<a a/>", "{\"allowBooleanAttributes\":true}"));
    assertEquals(error("InvalidAttr", "Attributes for 'a' have open quote.", 1, 3),
        validate("<a a=\"1/>", null));
    assertEquals(error("InvalidAttr", "Attribute '1a' is an invalid name.", 1, 4),
        validate("<a 1a=\"1\"/>", null));
  }

  @Test
  void acceptsAnAngleBracketInsideAnAttributeValue() {
    assertEquals("true", validate("<a b=\"1>2\"/>", null));
  }

  @Test
  void refusesAnUnexpectedAmpersand() {
    assertEquals(error("InvalidChar", "char '&' is not expected.", 1, 4),
        validate("<a>&</a>", null));
    assertEquals("true", validate("<a>&amp;</a>", null));
    assertEquals("true", validate("<a>&#65;</a>", null));
    assertEquals("true", validate("<a>&#x41;</a>", null));
    assertEquals(error("InvalidChar", "char '&' is not expected.", 1, 4),
        validate("<a>&#xZZ;</a>", null));
  }

  @Test
  void reportsTheLineAndColumnOfAnError() {
    assertEquals(error("InvalidTag", "Unclosed tag 'a'.", 2, 1),
        validate("\n<a>\n", null));
    assertEquals(error("InvalidXml", "Extra text at the end", 3, 2),
        validate("<a>\n</a>\n x", null));
  }

  @Test
  void skipsAByteOrderMark() {
    assertEquals("true", validate("\ufeff<a/>", null));
  }

  @Test
  void refusesAnXmlDeclarationThatDoesNotStartTheDocument() {
    assertEquals(error("InvalidXml",
        "XML declaration allowed only at the start of the document.", 1, 7),
        validate(" <?xml version=\"1.0\"?><a/>", null));
    assertEquals("true", validate("<?xml version=\"1.0\"?><a/>", null));
  }

  @Test
  void allowsUnpairedTagsWhenTheyAreListed() {
    assertEquals(error("InvalidTag", "Expected closing tag 'br' (opened in line 1, col 4) "
        + "instead of closing tag 'a'.", 1, 8),
        validate("<a><br></a>", null));
    assertEquals("true", validate("<a><br></a>", "{\"unpairedTags\":[\"br\"]}"));
  }

  @Test
  void listsTheTagsThatStayedOpen() {
    assertEquals("{\"err\":{\"code\":\"InvalidXml\",\"msg\":\"Invalid '[    \\\"a\\\",    \\\"b\\\"]' "
        + "found.\",\"line\":1,\"col\":1}}", validate("<a><b>text", null));
  }

  @Test
  void validatesTheRepositoryAssets() {
    assertEquals("true", validate(TestSupport.asset("sample.xml"), null));
    assertEquals("true", validate(TestSupport.asset("crlf.xml"), null));
    assertEquals(error("InvalidTag", "Expected closing tag 'selfclosing' (opened in line 11, "
        + "col 2) instead of closing tag 'person'.", 27, 5),
        validate(TestSupport.asset("invalid.xml"), null));
  }
}
