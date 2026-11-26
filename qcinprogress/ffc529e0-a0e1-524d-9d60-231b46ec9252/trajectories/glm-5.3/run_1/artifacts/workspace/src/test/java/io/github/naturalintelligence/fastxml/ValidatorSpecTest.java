// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/validator_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import org.junit.jupiter.api.Test;

/** The tests of spec/validator_spec.js, ported one by one. */
class ValidatorSpecTest {

  @Test
  void shouldValidateSimpleXmlString() {
    JsValue result = XMLValidator.validate("<rootNode></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateSimpleXmlString2() {
    JsValue result = XMLValidator.validate("<rootNode></rootNode     >", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateInvalidStartingTag() {
    JsValue result = XMLValidator.validate("< rootNode></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Invalid space after '<'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateIncompleteXmlString() {
    JsValue result = XMLValidator.validate("<rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Unclosed tag 'rootNode'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateInvalidStartingTagForFollowingCharacters() {
    JsValue result = XMLValidator.validate("<rootNode#@aa></rootNode#@aa>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag 'rootNode#@aa' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldReturnFalseForNonXmlText() {
    JsValue result = XMLValidator.validate("rootNode", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char 'r' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateSelfClosingTags() {
    JsValue result = XMLValidator.validate("<rootNode><validtag1  /><validtag2/><validtag3  with='attrib'/><validtag4 />text<validtag5/>text</rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotConsiderTheseAsSelfClosingTags() {
    JsValue result = XMLValidator.validate("<rootNode><validtag1/><invalid tag/><validtag3  with='attrib'/></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute 'tag' is not allowed.\", \"line\": 1}")));
  }

  @Test
  void shouldNotConsiderTheseAsSelfClosingTags2() {
    JsValue result = XMLValidator.validate("<rootNode><notSelfClosing/ ></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"Attribute '/' has no space in starting.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlStringWhenClosingTagIsDifferent() {
    JsValue result = XMLValidator.validate("<rootNode></rootnode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'rootNode' (opened in line 1, col 1) instead of closing tag 'rootnode'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlStringWhenClosingTagIsInvalid() {
    JsValue result = XMLValidator.validate("<rootNode>< /rootnode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Invalid space after '<'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlStringWhenClosingTagIsInvalid2() {
    JsValue result = XMLValidator.validate("<rootNode></ rootnode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Invalid space after '<'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlStringWhenClosingTagIsInvalid3() {
    JsValue result = XMLValidator.validate("<rootNode></rootnode 123>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Closing tag 'rootnode' can't have attributes or invalid starting.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateSimpleXmlStringWithNamespace() {
    JsValue result = XMLValidator.validate("<root:Node></root:Node>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateXmlStringWithNamespaceWhenClosingTagIsDiffrent() {
    JsValue result = XMLValidator.validate("<root:Node></root:node>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'root:Node' (opened in line 1, col 1) instead of closing tag 'root:node'.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateSimpleXmlStringWithValue() {
    JsValue result = XMLValidator.validate("<root:Node>some value</root:Node>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateSimpleXmlStringWithValueButNotMatchingClosingTag() {
    JsValue result = XMLValidator.validate("<root:Node>some value</root>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'root:Node' (opened in line 1, col 1) instead of closing tag 'root'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateSimpleXmlStringWithValueButNoClosingTag() {
    JsValue result = XMLValidator.validate("<root:Node>some value", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Unclosed tag 'root:Node'.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXmlWithNestedTags() {
    JsValue result = XMLValidator.validate("<rootNode><tag></tag><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateXmlWithWronglyNestedTags() {
    JsValue result = XMLValidator.validate("<rootNode><tag><tag1></tag>1</tag1><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'tag1' (opened in line 1, col 16) instead of closing tag 'tag'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlWithUnexpectedClosingTag() {
    JsValue result = XMLValidator.validate("</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Closing tag 'rootNode' has not been opened.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXmlWithComment() {
    JsValue result = XMLValidator.validate("<rootNode><!-- <tag> - - --><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXmlWithComment2() {
    JsValue result = XMLValidator.validate("<rootNode><!-- <tag> - - \n--><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateXmlWithCommentInAOpenTag() {
    JsValue result = XMLValidator.validate("<rootNode<!-- <tag> -- -->><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag 'rootNode<!--' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlWithCommentInAOpenTag2() {
    JsValue result = XMLValidator.validate("<rootNode <!-- <tag> -- --> ><tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute '<!--' is not allowed.\", \"line\": 1}")));
  }

  @Test
  void shouldCorrectlyIdentifySelfClosingTags() {
    JsValue result = XMLValidator.validate("<rootNode><in/valid></in/valid></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag 'in/valid' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldCorrectlyIdentifySelfClosingTags2() {
    JsValue result = XMLValidator.validate("<rootNode><in#valid/></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag 'in#valid' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlWithNonClosingComment() {
    JsValue result = XMLValidator.validate("<rootNode ><!-- <tag> -- <tag>1</tag><tag>val</tag></rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Unclosed tag 'rootNode'.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXmlWithUnclosedTag() {
    JsValue result = XMLValidator.validate("<rootNode  abc='123' bc='567'", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Unclosed tag 'rootNode'.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXmlWithCDATA() {
    JsValue result = XMLValidator.validate("<name><![CDATA[Jack]]></name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXmlWithRepeatedCDATA() {
    JsValue result = XMLValidator.validate("<name><![CDATA[Jack]]><![CDATA[Jack]]></name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXmlWhenCDATAConsistRegxOrBlankData() {
    JsValue result = XMLValidator.validate("<name><![CDATA[]]><![CDATA[^[ ].*$]]></name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldReturnTrueForValidTag() {
    JsValue result = XMLValidator.validate("<ns:start_tag-2.0></ns:start_tag-2.0>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldReturnFalseForInvalidTag() {
    JsValue result = XMLValidator.validate("<2start_tag  abc='123' bc='567'></2start_tag>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag '2start_tag' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldReturnFalseForInvalidTag2() {
    JsValue result = XMLValidator.validate("<2start_tag />", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag '2start_tag' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXmlData() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\"?>\n<any_name attr=\"https://example.com/somepath\">\n    <person id=\"101\">\n        <phone>+122233344550</phone>\n        <name>Jack</name>\n        <phone>+122233344551</phone>\n        <age>33</age>\n        <emptyNode></emptyNode>\n        <booleanNode>false</booleanNode>\n        <booleanNode>true</booleanNode>\n        <selfclosing />\n        <selfclosing with=\"value\" />\n        <married firstTime=\"No\" attr=\"val 2\">Yes</married>\n        <birthday>Wed, 28 Mar 1979 12:13:14 +0300</birthday>\n        <address>\n            <city>New York</city>\n            <street>Park Ave</street>\n            <buildingNo>1</buildingNo>\n            <flatNo>1</flatNo>\n        </address>\n        <address>\n            <city>Boston</city>\n            <street>Centre St</street>\n            <buildingNo>33</buildingNo>\n            <flatNo>24</flatNo>\n        </address>\n    </person>\n    <person id=\"102\">\n        <phone>+122233344553</phone>\n        <name>Boris</name>\n        <phone>+122233344554</phone>\n        <age>34</age>\n        <married firstTime=\"Yes\">Yes</married>\n        <birthday>Mon, 31 Aug 1970 02:03:04 +0300</birthday>\n        <address>\n            <city>Moscow</city>\n            <street>Kahovka</street>\n            <buildingNo>1</buildingNo>\n            <flatNo>2</flatNo>\n        </address>\n        <address>\n            <city>Tula</city>\n            <street>Lenina</street>\n            <buildingNo>3</buildingNo>\n            <flatNo>78</flatNo>\n        </address>\n    </person>\n</any_name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateComplexXmlData() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\"?>\n<any_name attr=\"https://example.com/somepath\">\n    <person id=\"101\">\n        <phone>+122233344550</phone>\n        <name>Jack</name>\n        <phone>+122233344551</phone>\n    <age>33</age>\n        <emptyNode></emptyNode>\n        <booleanNode>false</booleanNode>\n        <booleanNode>true</booleanNode>\n <selfclosing />\n        <selfclosing with=\"value\" />\n        <married firstTime=\"No\" attr=\"val 2\">Yes</married>\n      <birthday>Wed, 28 Mar 1979 12:13:14 +0300</birthday>\n        <address>\n            <city>New York</city>\n            <street>Park Ave</street>\n            <buildingNo>1</buildingNo>\n            <flatNo>1</flatNo>\n        </address>\n        <address>\n            <city>Boston</city>\n            <street>Centre St</street>\n            <buildingNo>33</buildingNo>\n            <flatNo>24</flatNo>\n        </address>\n    </person>\n    <person id=\"102\">\n        <phone>+122233344553</phone>\n        <name>Boris</name>\n        <phone>+122233344554</phone>\n        <age>34</age>\n        <married ns:firstTime=\"Yes\"><![CDATA[<some>Jack</some>]]><![CDATA[Jack]]></married>\n        <birthday>Mon, 31 Aug 1970 02:03:04 +0300</birthday>\n        <ns:address>\n            <city><![CDATA[<some>Jack</some>]]></city>\n            <street>Kahovka</street>\n            <buildingNo>1</buildingNo>\n            <flatNo>2</flatNo>\n        </ns:address>\n        <address>\n            <city>Tula</city>\n            <street>Lenina</street>\n            <buildingNo>3</buildingNo>\n            <flatNo>78</flatNo>\n        </address>\n    </person>\n</any_name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXmlDataWithCRLF() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n        <!DOCTYPE daily_western_horo_fr>\n        <daily_western_horo_fr>\n            <date valeur=\"2017-09-25\"><signe valeur=\"balance\">\n                        <nombre_chance>25\n                        </nombre_chance>\n                    </signe></date>\n        </daily_western_horo_fr>\n", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldReturnFalseForInvalidXml() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\"?>\n<any_name attr=\"https://example.com/somepath\">\n    <person id=\"101\">\n        <phone>+122233344550</phone>\n        <name>Jack</name>\n        <phone>+122233344551</phone>\n    <age>33</age>\n        <emptyNode></emptyNode>\n        <booleanNode>false</booleanNode>\n        <booleanNode>true</booleanNode>\n <selfclosing >\n        <selfclosing with=\"value\" />\n        <married firstTime=\"No\" attr=\"val 2\">Yes</married>\n      <birthday>Wed, 28 Mar 1979 12:13:14 +0300</birthday>\n        <address>\n            <city>New York</city>\n            <street>Park Ave</street>\n            <buildingNo>1</buildingNo>\n            <flatNo>1</flatNo>\n        </address>\n        <address>\n            <city>Boston</city>\n            <street>Centre St</street>\n            <buildingNo>33</buildingNo>\n            <flatNo>24</flatNo>\n        </address>\n    </person>\n    <person id=\"102\">\n        <phone>+122233344553</phone>\n        <name>Boris</name>\n        <phone>+122233344554</phone>\n        <age>34</age>\n        <married ns:firstTime=\"Yes\"><![CDATA[<some>Jack</some>]]><![CDATA[Jack]]></married>\n        <birthday>Mon, 31 Aug 1970 02:03:04 +0300</birthday>\n        <ns:address>\n            <city><![CDATA[<some>Jack</some>]]></city>\n            <street>Kahovka</street>\n            <buildingNo>1</buildingNo>\n            <flatNo>2</flatNo>\n        </ns:address>\n        <address>\n            <city>Tula</city>\n            <street>Lenina</street>\n            <buildingNo>3</buildingNo>\n            <flatNo>78</flatNo>\n        </address>\n    </person>\n</any_name>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'selfclosing' (opened in line 11, col 2) instead of closing tag 'person'.\", \"line\": 27, \"col\": 5}")));
  }

  @Test
  void shouldReturnTrueForValidSvg() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!-- Generator: Adobe Illustrator 13.0.2, SVG Export Plug-In . SVG Version: 6.00 Build 14948)  -->\n<!DOCTYPE svg PUBLIC \"-//W3C//DTD SVG 1.0//EN\" \"http://www.w3.org/TR/2001/REC-SVG-20010904/DTD/svg10.dtd\">\n<svg version=\"1.0\" id=\"Layer_1\" xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" x=\"0px\" y=\"0px\" width=\"64px\" height=\"64px\" viewBox=\"5.5 -3.5 64 64\" enable-background=\"new 5.5 -3.5 64 64\" xml:space=\"preserve\">\n<g>\n\t<circle fill=\"#FFFFFF\" cx=\"37.637\" cy=\"28.806\" r=\"28.276\"/>\n\t<g>\n\t\t<path d=\"M37.443-3.5c8.988,0,16.57,3.085,22.742,9.257C66.393,11.967,69.5,19.548,69.5,28.5c0,8.991-3.049,16.476-9.145,22.456    C53.879,57.319,46.242,60.5,37.443,60.5c-8.649,0-16.153-3.144-22.514-9.43C8.644,44.784,5.5,37.262,5.5,28.5    c0-8.761,3.144-16.342,9.429-22.742C21.101-0.415,28.604-3.5,37.443-3.5z M37.557,2.272c-7.276,0-13.428,2.553-18.457,7.657    c-5.22,5.334-7.829,11.525-7.829,18.572c0,7.086,2.59,13.22,7.77,18.398c5.181,5.182,11.352,7.771,18.514,7.771    c7.123,0,13.334-2.607,18.629-7.828c5.029-4.838,7.543-10.952,7.543-18.343c0-7.276-2.553-13.465-7.656-18.571    C50.967,4.824,44.795,2.272,37.557,2.272z M46.129,20.557v13.085h-3.656v15.542h-9.944V33.643h-3.656V20.557    c0-0.572,0.2-1.057,0.599-1.457c0.401-0.399,0.887-0.6,1.457-0.6h13.144c0.533,0,1.01,0.2,1.428,0.6    C45.918,19.5,46.129,19.986,46.129,20.557z M33.042,12.329c0-3.008,1.485-4.514,4.458-4.514s4.457,1.504,4.457,4.514    c0,2.971-1.486,4.457-4.457,4.457S33.042,15.3,33.042,12.329z\"/>\n\t</g>\n</g>\n</svg>\n", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXMLWithDOCTYPE() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\" standalone=\"yes\" ?><!--open the DOCTYPE declaration -  the open square bracket indicates an internal DTD--><!DOCTYPE foo [<!--define the internal DTD--><!ELEMENT foo (#PCDATA)><!--close the DOCTYPE declaration-->]><foo>Hello World.</foo>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldFailForXMLWithWhichIsNotACommentDOCTYPEOrCDATA() {
    JsValue result = XMLValidator.validate("<test><!bla></!bla></test>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Tag '!bla' is an invalid name.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXMLWhenPrologDoesnTStartFrom1stChar() {
    JsValue result = XMLValidator.validate("  <?xml version=\"1.0\" standalone=\"yes\" ?><foo>Hello World.</foo>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"XML declaration allowed only at the start of the document.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXMLWithPrologOnly() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\" standalone=\"yes\" ?><!--some comment -  end in this line-->", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"Start tag expected.\", \"line\": 1}")));
  }

  @Test
  void shouldNotValidateXMLWithPrologDOCTYPEButNotAnyOtherTag() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\" standalone=\"yes\" ?><!--open the DOCTYPE declaration - the open square bracket indicates an internal DTD--><!DOCTYPE foo [<!--define the internal DTD--><!ELEMENT foo (#PCDATA)><!--close the DOCTYPE declaration-->]>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"Start tag expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXMLPIs() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\"?><?mso-contentType?><h1></h1><?mso-contentType something=\"val\"?>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXMLPIs2() {
    JsValue result = XMLValidator.validate("<h1><?mso?> abc</h1>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXMLPIs3() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\"?>\n        <content><?tibcochar ?> something</content>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateXMLPIsWithInvalidValues() {
    JsValue result = XMLValidator.validate("<?xml version=\"1.0\"?><?mso-contentType valid=\"value\" invalid=\"?>\" ?><h1></h1><?mso-contentType something=\"val\"?>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '\\\"' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXmlWithALengthAttribute() {
    JsValue result = XMLValidator.validate("<name length=\"1\"></name>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotValidateXmlWithRepeatedAttributes() {
    JsValue result = XMLValidator.validate("<name length=\"bar\" length=\"baz\"></name>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"Attribute 'length' is repeated.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateXmlWithATagAttributeSplittedOnMoreLines() {
    JsValue result = XMLValidator.validate("\n<name\nattribute1=\"attribute1\"\nattribute2=\"attribute2\"\n/>\n    ", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateXmlNotProperlyClosed() {
    JsValue result = XMLValidator.validate("\n<name\nattribute1=\"attribute1\"\nattribute2=\"attribute2\"\n></name\n    ", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Closing tag 'name' doesn't have proper closing.\", \"line\": 6}")));
  }

  @Test
  void shouldDetectErrorLineWhenHavingMultipleAttributes() {
    JsValue result = XMLValidator.validate("<urlset t\n        xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\"\n        xmlns:image=\"http://www.google.com/schemas/sitemap-image/1.1\" xsi:schemaLocation=\"http://www.sitemaps.org/schemas/sitemap/0.9 http://www.sitemaps.org/schemas/sitemap/0.9/sitemap.xsd http://www.google.com/schemas/sitemap-image/1.1 http://www.google.com/schemas/sitemap-image/1.1/sitemap-image.xsd\"\n        xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n    </urlset>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute 't' is not allowed.\", \"line\": 1}")));
  }

  @Test
  void shouldDetectErrorLineWhenHavingMultipleAttributes2() {
    JsValue result = XMLValidator.validate("<urlset\n        xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\"\n        xmlns:image=\"http://www.google.com/schemas/sitemap-image/1.1\" xsi:schemaLocation=\"http://www.sitemaps.org/schemas/sitemap/0.9 http://www.sitemaps.org/schemas/sitemap/0.9/sitemap.xsd http://www.google.com/schemas/sitemap-image/1.1 http://www.google.com/schemas/sitemap-image/1.1/sitemap-image.xsd\"\n        xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\"\n        t>\n    </urlset>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute 't' is not allowed.\", \"line\": 5, \"col\": 9}")));
  }

  @Test
  void shouldValidateValueWithAmpersand() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &amp; hyde</rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateValueWithAmpersand2() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &#123; hyde</rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateValueWithAmpersand3() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &#x1945abcdef; hyde</rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateValueWithAmpersand4() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &#x1ah; hyde</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateValueWithAmpersand5() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &#1a; hyde</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateValueWithAmpersand6() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &#123 hyde</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateValueWithAmpersand7() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &#1abcd hyde</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateValueWithAmpersand8() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll & hyde</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateValueWithAmpersand9() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &aa</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void shouldValidateValueWithAmpersand10() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &abcdefghij1234567890;</rootNode>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldValidateValueWithAmpersand11() {
    JsValue result = XMLValidator.validate("<rootNode>jekyll &abcdefghij1234567890a;</rootNode>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidChar\", \"msg\": \"char '&' is not expected.\", \"line\": 1}")));
  }

  @Test
  void whenRootNodesAreRepeated() {
    JsValue result = XMLValidator.validate("<xml></xml><xml></xml>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"Multiple possible root nodes found.\", \"line\": 1}")));
  }

  @Test
  void whenRootNodesAreDifferent() {
    JsValue result = XMLValidator.validate("<xml></xml><xml2></xml2>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"Multiple possible root nodes found.\", \"line\": 1}")));
  }

  @Test
  void whenRootNodesHaveMoreNestedTags() {
    JsValue result = XMLValidator.validate("<test>\n        <nested>\n        </nested>\n        </test>\n        <xml2>\n        </xml2>", JsValue.UNDEFINED);
    result = result.get("err");
    result.asObject().delete("col");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"Multiple possible root nodes found.\", \"line\": 5}")));
  }

  @Test
  void childTag() {
    JsValue result = XMLValidator.validate("<parent>\n                    <childA/>\n                    <childB>  <!-- error: should be self-closing -->\n                    <childC/>\n                  </parent>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'childB' (opened in line 3, col 21) instead of closing tag 'parent'.\", \"line\": 5, \"col\": 19}")));
  }

  @Test
  void rootTag() {
    JsValue result = XMLValidator.validate("             <!-- line 1 -->\n                               <!-- line 2 -->\n                    <parent>   <!-- line 3  error: not closed -->\n                      <childA/>\n                    <childB/>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Unclosed tag 'parent'.\", \"line\": 3, \"col\": 21}")));
  }

  @Test
  void incorrectCloseTag() {
    JsValue result = XMLValidator.validate("<parent>\n                    <child>\n                       <self/>\n                    </incorrect>\n                    <empty/>\n                  <parent>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'child' (opened in line 2, col 21) instead of closing tag 'incorrect'.\", \"line\": 4, \"col\": 21}")));
  }

  @Test
  void nestedIncorrectCloseTag() {
    JsValue result = XMLValidator.validate("<parent>\n                    <child>\n                       <self/>\n                       <self>\n                    </incorrect>\n                    <empty/>\n                  </parent>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'self' (opened in line 4, col 24) instead of closing tag 'incorrect'.\", \"line\": 5, \"col\": 21}")));
  }

  @Test
  void extraText() {
    JsValue result = XMLValidator.validate("<parent>\n                  </parent>extra", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidXml\", \"msg\": \"Extra text at the end\", \"line\": 2, \"col\": 28}")));
  }

  @Test
  void extraText2() {
    JsValue result = XMLValidator.validate("<parent><child attri= bute=\"true\" /></parent>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"Attribute 'attri' is without value.\", \"line\": 1, \"col\": 16}")));
  }

  @Test
  void unpairedTags() {
    JsValue result = XMLValidator.validate("<parent><extra></parent>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidTag\", \"msg\": \"Expected closing tag 'extra' (opened in line 1, col 9) instead of closing tag 'parent'.\", \"line\": 1, \"col\": 16}")));
  }

  @Test
  void markedUnpairedTags() {
    JsValue result = XMLValidator.validate("<parent><extra></parent>", Spec.json("{\"unpairedTags\": [\"extra\"]}"));
    assertTrue(Spec.is(result, true));
  }

  @Test
  void allowBooleanAttributesFalse() {
    JsValue result = XMLValidator.validate("<parent extra></parent>", JsValue.UNDEFINED);
    result = result.get("err");
    assertTrue(Spec.equal(result, Spec.json("{\"code\": \"InvalidAttr\", \"msg\": \"boolean attribute 'extra' is not allowed.\", \"line\": 1, \"col\": 9}")));
  }

  @Test
  void allowBooleanAttributesTrue() {
    JsValue result = XMLValidator.validate("<parent extra></parent>", Spec.json("{\"allowBooleanAttributes\": true}"));
    assertTrue(Spec.is(result, true));
  }
}
