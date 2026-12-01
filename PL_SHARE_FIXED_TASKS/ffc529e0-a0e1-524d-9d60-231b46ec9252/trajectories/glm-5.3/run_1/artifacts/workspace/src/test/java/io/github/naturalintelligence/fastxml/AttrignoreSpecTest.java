// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/attrIgnore_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/attrIgnore_spec.js, ported one by one. */
class AttrignoreSpecTest {

  private static final String XML_DATA = "\n"
      + "<tag\n"
      + "    ns:attr1=\"a1-value\"\n"
      + "    ns:attr2=\"a2-value\"\n"
      + "    ns2:attr3=\"a3-value\"\n"
      + "    ns2:attr4=\"a4-value\">\n"
      + "        value\n"
      + "</tag>";

  @Test
  void mustIgnoreParsingAttributesByArrayOfStrings() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"$\","
        + " \"ignoreAttributes\": [\"ns:attr1\", \"ns:attr2\"], \"parseAttributeValue\": true}"));
    JsValue result = parser.parse(JsValue.of(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"#text\": \"value\","
        + " \"$ns2:attr3\": \"a3-value\", \"$ns2:attr4\": \"a4-value\"}}")));

    JsValue validated = XMLValidator.validate(XML_DATA, JsValue.UNDEFINED);
    assertTrue(Spec.is(validated, true));
  }

  @Test
  void mustIgnoreParsingAttributesByArrayOfRegExp() {
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"$\","
        + " \"parseAttributeValue\": true}");
    JsArray ignored = new JsArray();
    ignored.push(JsRegExp.create("^ns2:", ""));
    options.set("ignoreAttributes", ignored);

    JsValue result = new XMLParser(options).parse(JsValue.of(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"#text\": \"value\","
        + " \"$ns:attr1\": \"a1-value\", \"$ns:attr2\": \"a2-value\"}}")));

    JsValue validated = XMLValidator.validate(XML_DATA, JsValue.UNDEFINED);
    assertTrue(Spec.is(validated, true));
  }

  @Test
  void mustIgnoreParsingAttributesViaCallbackFn() {
    String xmlData = "\n"
        + "        <tag\n"
        + "            ns:attr1=\"a1-value\"\n"
        + "            ns:attr2=\"a2-value\"\n"
        + "            ns2:attr3=\"a3-value\"\n"
        + "            ns2:attr4=\"a4-value\">\n"
        + "            <tag2\n"
        + "                ns:attr1=\"a1-value\"\n"
        + "                ns:attr2=\"a2-value\"\n"
        + "                ns2:attr3=\"a3-value\"\n"
        + "                ns2:attr4=\"a4-value\">\n"
        + "                value\n"
        + "            </tag2>\n"
        + "        </tag>";
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"$\","
        + " \"parseAttributeValue\": true}");
    options.set("ignoreAttributes", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of(args.get(0).asString().startsWith("ns:")
            || args.get(1).asString().equals("tag.tag2"));
      }

      @Override
      public String sourceText() {
        return "(aName, jPath) => aName.startsWith('ns:') || jPath === 'tag.tag2'";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"tag\": {\"$ns2:attr3\": \"a3-value\","
        + " \"$ns2:attr4\": \"a4-value\", \"tag2\": \"value\"}}")));

    JsValue validated = XMLValidator.validate(xmlData, JsValue.UNDEFINED);
    assertTrue(Spec.is(validated, true));
  }
}
