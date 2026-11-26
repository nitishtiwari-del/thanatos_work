// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/transform_attributes_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/transform_attributes_spec.js, ported one by one. */
class TransformAttributesSpecTest {

  private static JsFunction lowerCasing() {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of(args.get(0).asString().toLowerCase());
      }

      @Override
      public String sourceText() {
        return "(name) => name.toLowerCase()";
      }
    };
  }

  @Test
  void shouldTransformAttributeNames() {
    String xmlData = "<?xml version='1.0'?>\n"
        + "          <root>\n"
        + "            <person title=\"1\">Person 1</person>\n"
        + "            <person tITle=\"2\">Person 2</Person>\n"
        + "            <person hello:TItle=\"3\">Person 3</PERSON>\n"
        + "            <person hElLO:TITLE=\"4\">Person 4</person>\n"
        + "          </root>\n"
        + "        ";
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"ignoreDeclaration\": true, \"attributeNamePrefix\": \"\","
        + " \"attributesGroupName\": \"attributes\"}");
    options.set("transformTagName", lowerCasing());
    options.set("transformAttributeName", lowerCasing());

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"person\": ["
        + "{\"attributes\": {\"title\": \"1\"}, \"#text\": \"Person 1\"},"
        + "{\"attributes\": {\"title\": \"2\"}, \"#text\": \"Person 2\"},"
        + "{\"attributes\": {\"hello:title\": \"3\"}, \"#text\": \"Person 3\"},"
        + "{\"attributes\": {\"hello:title\": \"4\"}, \"#text\": \"Person 4\"}]}}")));
  }
}
