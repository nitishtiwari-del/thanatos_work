// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/valueProcessors_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.entities.EntityDecoder;
import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/valueProcessors_spec.js, ported one by one. */
class ValueProcessorsSpecTest {

  private static final String PERSON_XML = "<?xml version='1.0'?>\n"
      + "        <any_name>\n"
      + "            <person>\n"
      + "                start\n"
      + "                <name1>Jack 1</name1 >\n"
      + "                middle\n"
      + "                <name2>35</name2>\n"
      + "                end\n"
      + "            </person>\n"
      + "        </any_name>";

  /** A function returning the decoder's expansion of its second argument. */
  private static JsFunction decodeWith(final EntityDecoder decoder) {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return decoder.decode(args.get(1));
      }

      @Override
      public String sourceText() {
        return "(name, a) => decoder.decode(a)";
      }
    };
  }

  /** A function collecting every call's tag name and value into a map of lists. */
  private static JsFunction collectingInto(final JsObject resultMap) {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        String name = args.get(0).asString();
        JsValue value = args.get(1);
        if (resultMap.containsKey(name) && resultMap.get(name).truthy()) {
          resultMap.get(name).asArray().push(value);
        } else {
          JsArray values = new JsArray();
          values.push(value);
          resultMap.set(name, values);
        }
        return value;
      }

      @Override
      public String sourceText() {
        return "(name, val) => { ... }";
      }
    };
  }

  /** A function recording the five arguments of tagValueProcessor as one string. */
  private static JsFunction recordingCalls(final JsArray calls) {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        calls.push(JsValue.of(args.get(0).asString() + " " + args.get(1).asString() + " "
            + args.get(2).asString() + " " + args.get(3).toDisplayString() + " "
            + args.get(4).toDisplayString()));
        return args.get(1);
      }

      @Override
      public String sourceText() {
        return "(tagName, tagValue, jPath, hasAttributes, isLeafNode) => { ... }";
      }
    };
  }

  @Test
  void shouldDecodeHtmlEntitiesIfAllowed() {
    EntityDecoder decoder = new EntityDecoder(JsObject.ofEntries());
    JsObject options = (JsObject) Spec.json(
        "{\"parseTagValue\": false, \"decodeHTMLchar\": true}");
    options.set("tagValueProcessor", decodeWith(decoder));

    JsValue result = new XMLParser(options).parse(
        JsValue.of("<rootNode>       foo&ampbar&apos;        </rootNode>"),
        JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"rootNode\": \"foo&ampbar'\"}")));
  }

  @Test
  void shouldDecodeHtmlEntitiesChar() {
    EntityDecoder decoder = new EntityDecoder(JsObject.ofEntries());
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"\","
        + " \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"decodeHTMLchar\": true}");
    options.set("attributeValueProcessor", decodeWith(decoder));

    String xmlData = "<element id=\"7\" data=\"foo bar\" bug=\"foo&ampbar&apos;\"/>";
    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"element\": {\"id\": 7, \"data\": \"foo bar\","
        + " \"bug\": \"foo&ampbar'\"}}")));

    JsValue validated = XMLValidator.validate(xmlData, JsValue.UNDEFINED);
    assertTrue(Spec.is(validated, true));
  }

  @Test
  void tagValueProcessorShouldBeCalledWithValueAndTagName() {
    final JsObject resultMap = JsValue.nullProtoObject();
    JsObject options = JsValue.nullProtoObject();
    options.set("tagValueProcessor", collectingInto(resultMap));

    JsValue result = new XMLParser(options).parse(JsValue.of(PERSON_XML), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"any_name\": {\"person\":"
        + " {\"#text\": \"startmiddleend\", \"name1\": \"Jack 1\", \"name2\": 35}}}")));
    assertTrue(Spec.equal(resultMap, Spec.json("{\"person\": [\"start\", \"middle\", \"end\"],"
        + " \"name1\": [\"Jack 1\"], \"name2\": [\"35\"]}")));
  }

  @Test
  void resultShouldNotChangeParseValuesIfTagProcessorReturnsNothing() {
    JsObject options = JsValue.nullProtoObject();
    options.set("tagValueProcessor", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, val) => { }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(PERSON_XML), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"any_name\": {\"person\":"
        + " {\"name1\": \"Jack 1\", \"name2\": \"35\", \"#text\": \"startmiddleend\"}}}")));
  }

  @Test
  void resultShouldHaveConstantValueReturnedByTagProcessor() {
    JsObject options = JsValue.nullProtoObject();
    options.set("tagValueProcessor", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of("fxp");
      }

      @Override
      public String sourceText() {
        return "(tagName, val) => \"fxp\"";
      }
    });

    String xmlData = "<?xml version='1.0'?>\n"
        + "        <any_name>\n"
        + "            <person>\n"
        + "                <name1>Jack 1</name1 >\n"
        + "                <name2>35</name2>\n"
        + "            </person>\n"
        + "        </any_name>";
    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"any_name\": {\"person\":"
        + " {\"name1\": \"fxp\", \"name2\": \"fxp\"}}}")));
  }

  @Test
  void attributeParserShouldBeCalledWithAttributeNameAndValue() {
    final JsObject resultMap = JsValue.nullProtoObject();
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"\","
        + " \"ignoreAttributes\": false, \"parseAttributeValue\": true, \"decodeHTMLchar\": true}");
    options.set("attributeValueProcessor", collectingInto(resultMap));

    String xmlData = "<element id=\"7\" data=\"foo bar\" bug=\"foo n bar\"/>";
    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"element\": {\"id\": 7, \"data\": \"foo bar\","
        + " \"bug\": \"foo n bar\"}}")));
    assertTrue(Spec.equal(resultMap, Spec.json("{\"id\": [\"7\"], \"data\": [\"foo bar\"],"
        + " \"bug\": [\"foo n bar\"]}")));
  }

  @Test
  void shouldCallTagValueProcessorWithoutCdataWithCorrectParameters() {
    final JsArray calls = new JsArray();
    JsObject options = (JsObject) Spec.json(
        "{\"ignoreAttributes\": false, \"preserveOrder\": true}");
    options.set("tagValueProcessor", recordingCalls(calls));

    String xmlData = "\n"
        + "        <root a=\"nice\" checked>\n"
        + "          <a a=\"2\" >wow</a>\n"
        + "          <a a=\"2\" ><![CDATA[text]]>after </a>\n"
        + "          <a a=\"2\" >\n"
        + "            wow again\n"
        + "            <c a=\"2\" > unlimited </c>\n"
        + "          </a>\n"
        + "          <b a=\"2\" >wow phir se</b>\n"
        + "      </root>";
    new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(calls, Spec.json("[\"a wow root.a true true\","
        + " \"a text root.a false true\", \"a after root.a true false\","
        + " \"a wow again root.a true false\", \"c unlimited root.a.c true true\","
        + " \"b wow phir se root.b true true\"]")));
  }

  @Test
  void shouldCallTagValueProcessorForWhitespaceOnlyValuesButNotEmptyWhenTrimValuesFalse() {
    final JsArray calls = new JsArray();
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"preserveOrder\": true, \"cdataPropName\": \"#CDATA\", \"trimValues\": false}");
    options.set("tagValueProcessor", recordingCalls(calls));

    String xmlData = "<root a=\"nice\" checked>  <a a=\"2\" ></a></root>";
    new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(calls, Spec.json("[\"root    root true false\"]")));
  }

  @Test
  void shouldDecodeAmpersandAndApostrophe() {
    EntityDecoder decoder = new EntityDecoder(JsObject.ofEntries());
    assertEquals("foo&ampbar'", decoder.decode(JsValue.of("foo&ampbar&apos;")).asString());
  }
}
