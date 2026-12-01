// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/stopNodes_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/stopNodes_spec.js, ported one by one. */
class StopnodesSpecTest {

  @Test
  void shouldSupportSingleStopNodeWithNamespaceAndRemoveNSPrefixSet() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"removeNSPrefix\": true, \"stopNodes\": [\"issue.fix1\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><namespace:fix1><p>p 1</p><div class=\\\"show\\\">div 1</div></namespace:fix1></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": \"<p>p 1</p><div class=\\\"show\\\">div 1</div>\"}}")));
  }

  @Test
  void shouldSupportSingleStopNodeWithNamespaceAndRemoveNSPrefixSet2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><namespace:fix1><p>p 1</p><div class=\"show\">div 1</div></namespace:fix1></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldSupportSingleStopNodeWithNamespace() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.namespace:fix1\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><namespace:fix1><p>p 1</p><div class=\\\"show\\\">div 1</div></namespace:fix1></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"namespace:fix1\": \"<p>p 1</p><div class=\\\"show\\\">div 1</div>\"}}")));
  }

  @Test
  void shouldSupportSingleStopNodeWithNamespace2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><namespace:fix1><p>p 1</p><div class=\"show\">div 1</div></namespace:fix1></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void test1aShouldSupportSingleStopNode() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.fix1\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><fix1><p>p 1</p><div class=\\\"show\\\">div 1</div></fix1></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": \"<p>p 1</p><div class=\\\"show\\\">div 1</div>\"}}")));
  }

  @Test
  void test1aShouldSupportSingleStopNode2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><fix1><p>p 1</p><div class=\"show\">div 1</div></fix1></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void test1b3ShouldSupportMoreThanOneStopNodesWithOrWithoutAttr() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.fix1\", \"issue.fix2\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><fix1 lang=\\\"en\\\"><p>p 1</p><div class=\\\"show\\\">div 1</div></fix1><fix2><p>p 2</p><div class=\\\"show\\\">div 2</div></fix2></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": {\"#text\": \"<p>p 1</p><div class=\\\"show\\\">div 1</div>\", \"lang\": \"en\"}, \"fix2\": \"<p>p 2</p><div class=\\\"show\\\">div 2</div>\"}}")));
  }

  @Test
  void test1b3ShouldSupportMoreThanOneStopNodesWithOrWithoutAttr2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><fix1 lang=\"en\"><p>p 1</p><div class=\"show\">div 1</div></fix1><fix2><p>p 2</p><div class=\"show\">div 2</div></fix2></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void test1cHaveTwoStopNodesOneWithinTheOther() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.fix1\", \"issue.fix2\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><fix1 lang=\\\"en\\\"><p>p 1</p><fix2><p>p 2</p><div class=\\\"show\\\">div 2</div></fix2><div class=\\\"show\\\">div 1</div></fix1></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": {\"#text\": \"<p>p 1</p><fix2><p>p 2</p><div class=\\\"show\\\">div 2</div></fix2><div class=\\\"show\\\">div 1</div>\", \"lang\": \"en\"}}}")));
  }

  @Test
  void test1cHaveTwoStopNodesOneWithinTheOther2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><fix1 lang=\"en\"><p>p 1</p><fix2><p>p 2</p><div class=\"show\">div 2</div></fix2><div class=\"show\">div 1</div></fix1></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void test2aStopNodeHasNothingInIt() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.fix1\", \"issue.fix2\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><fix1></fix1></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": \"\"}}")));
  }

  @Test
  void test2aStopNodeHasNothingInIt2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><fix1></fix1></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void test2bStopNodeIsSelfClosing() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.fix1\", \"issue.fix2\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><fix1/></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": \"\"}}")));
  }

  @Test
  void test2bStopNodeIsSelfClosing2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><fix1/></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void test5StopNodeAtRootLevel() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"stopNodes\": [\"fix1\", \"fix2\"]}"));
    JsValue result = parser.parse(Spec.json("\"<fix1><p>p 1</p><div class=\\\"show\\\">div 1</div></fix1>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"fix1\": \"<p>p 1</p><div class=\\\"show\\\">div 1</div>\"}")));
  }

  @Test
  void test5StopNodeAtRootLevel2() {
    JsValue result = XMLValidator.validate("<fix1><p>p 1</p><div class=\"show\">div 1</div></fix1>", Spec.json("{\"allowBooleanAttributes\": true}"));
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldSkipAllNodesOfGivenNameIrrespectiveOfTheirLevel() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"stopNodes\": [\"..fix1\", \"fix2\"]}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <root>\\n          <fix1>\\n            <p>p 1</p>\\n            <div class=\\\"show\\\">div 1</div>\\n          </fix1>\\n          <another>\\n            <fix1>\\n              <nested>str</nested>\\n            </fix1>\\n          </another>\\n        </root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"fix1\": \"\\n            <p>p 1</p>\\n            <div class=\\\"show\\\">div 1</div>\\n          \", \"another\": {\"fix1\": \"\\n              <nested>str</nested>\\n            \"}}}")));
  }

  @Test
  void shouldSkipAllNodesOfGivenNameIrrespectiveOfTheirLevel2() {
    JsValue result = XMLValidator.validate("\n        <root>\n          <fix1>\n            <p>p 1</p>\n            <div class=\"show\">div 1</div>\n          </fix1>\n          <another>\n            <fix1>\n              <nested>str</nested>\n            </fix1>\n          </another>\n        </root>", Spec.json("{\"allowBooleanAttributes\": true}"));
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldNotIncorrectlyCloseTheStopNodeIfTheSameTagNameAppearsInside() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"stopNodes\": [\"issue.fix1\"]}"));
    JsValue result = parser.parse(Spec.json("\"<issue><title>test 1</title><fix1><p>p 1</p><div class=\\\"show\\\">div 1</div><other><fix1>more</fix1></other></fix1><last>something</last></issue>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"issue\": {\"title\": \"test 1\", \"fix1\": \"<p>p 1</p><div class=\\\"show\\\">div 1</div><other><fix1>more</fix1></other>\", \"last\": \"something\"}}")));
  }

  @Test
  void shouldNotIncorrectlyCloseTheStopNodeIfTheSameTagNameAppearsInside2() {
    JsValue result = XMLValidator.validate("<issue><title>test 1</title><fix1><p>p 1</p><div class=\"show\">div 1</div><other><fix1>more</fix1></other></fix1><last>something</last></issue>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }

  @Test
  void shouldAllowCDATACommentOrAnyOtherSpecialTagInside() {
    XMLParser parser = new XMLParser(Spec.json("{\"stopNodes\": [\"*.b\"]}"));
    JsValue result = parser.parse(Spec.json("\"<a><b b=\\\"23\\\"><![CDATA[']]></b><b>'</b></a>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"a\": {\"b\": [\"<![CDATA[']]>\", \"'\"]}}")));
  }

  @Test
  void shouldAllowSelfClosingTagWithSameTagName() {
    XMLParser parser = new XMLParser(Spec.json("{\"stopNodes\": [\"b\"]}"));
    JsValue result = parser.parse(Spec.json("\"<b><b /></b>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"b\": \"<b />\"}")));
  }

  @Test
  void shouldParseAttributesCorrectlyForSelfClosingStopNode() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false, \"stopNodes\": [\"*.pre\", \"*.script\"]}"));
    JsValue result = parser.parse(Spec.json("\"<script/>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"script\": \"\"}")));
  }

  @Test
  void shouldParseAttributesCorrectlyForSelfClosingStopNode2() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false, \"stopNodes\": [\"*.pre\", \"*.script\"]}"));
    JsValue result = parser.parse(Spec.json("\"<script src=\\\"some.js\\\" />\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"script\": {\"@_src\": \"some.js\"}}")));
  }

  @Test
  void pR818ShouldParseStopNodeWhenNamespaceIsSetToBeRemoved() {
    XMLParser parser = new XMLParser(Spec.json("{\"stopNodes\": [\"root.ns::code\"], \"removeNSPrefix\": true}"));
    JsValue result = parser.parse(Spec.json("\"<root><ns:code>safe <ns:code>nested</ns:code> still raw</ns:code></root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"code\": \"safe <ns:code>nested</ns:code> still raw\"}}")));
  }

  @Test
  void shouldCallTagValueProcessorForStopNode() {
    String xmlData = "\n"
        + "      <products capture-installed=\"true\">\n"
        + "      <script/>\n"
        + "      <product>\n"
        + "      <pid>8</pid>\n"
        + "      <modelno>6273033</modelno>\n"
        + "      <name>\n"
        + "      <![CDATA[ Big Red Truck ]]>\n"
        + "      </name>\n"
        + "      <category>\n"
        + "      <![CDATA[ Toys]]>\n"
        + "      </category>\n"
        + "      <currency>USD</currency>\n"
        + "      <price><actualprice>19.20</actualprice></price>\n"
        + "    </product>\n"
        + "      ";
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": true,"
        + " \"stopNodes\": [\"products.product.price\"]}");
    options.set("tagValueProcessor", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (args.size() > 2 && args.get(2).asString().equals("products.product.price")) {
          return JsValue.of(args.get(1).asString().replaceAll(".*?([0-9]+\\.[0-9]+).*",
              "$1"));
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, tagValue, jPath, hasAttributes, isLeafNode) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"products\": {\"script\": \"\","
        + " \"product\": {\"pid\": \"8\", \"modelno\": \"6273033\","
        + " \"name\": \" Big Red Truck \", \"category\": \" Toys\","
        + " \"currency\": \"USD\", \"price\": \"<actualprice>19.20</actualprice>\"}}}")));
  }
}
