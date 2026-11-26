// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/transform_tagname_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/transform_tagname_spec.js, ported one by one. */
class TransformTagnameSpecTest {

  /** A function renaming the tags of the given map, leaving the others as they are. */
  private static JsFunction renamingWith(final JsObject tagMap) {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        String tagName = args.get(0).asString();
        JsValue mapped = tagMap.get(tagName);
        if (!mapped.isUndefined()) {
          return mapped;
        }
        return args.get(0);
      }

      @Override
      public String sourceText() {
        return "(tagName) => tagMap[tagName] ?? tagName";
      }
    };
  }

  @Test
  void shouldParseLowercaseTagNames() {
    String xmlData = "<?xml version='1.0'?>\n"
        + "          <root>\n"
        + "            <person>Person 1</person>\n"
        + "            <Person>Person 2</Person>\n"
        + "            <PERSON>Person 3</PERSON>\n"
        + "            <person>Person 4</person>\n"
        + "          </root>\n"
        + "        ";
    JsObject options = (JsObject) Spec.json("{\"ignoreDeclaration\": true}");
    options.set("transformTagName", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        return JsValue.of(args.get(0).asString().toLowerCase());
      }

      @Override
      public String sourceText() {
        return "(tagName) => tagName.toLowerCase()";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"person\":"
        + " [\"Person 1\", \"Person 2\", \"Person 3\", \"Person 4\"]}}")));
  }

  @Test
  void shouldParseTagNameWithAttributes() {
    String xmlData = "<?xml version=\"1.0\"?>\n"
        + "            <root>\n"
        + "                <ul>\n"
        + "                    <list-item/>\n"
        + "                    <list-item>foo</list-item>\n"
        + "                    <list-item checked>bar</list-item>\n"
        + "                    <list-item attr=\"value\">bar</list-item>\n"
        + "                </ul>\n"
        + "            </root>";
    JsObject options = (JsObject) Spec.json(
        "{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}");
    options.set("transformTagName", renamingWith(
        (JsObject) Spec.json("{\"list-item\": \"li\"}")));

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"@_version\": \"1.0\"},"
        + " \"root\": {\"ul\": {\"li\": [\"\", \"foo\","
        + " {\"#text\": \"bar\", \"@_checked\": true},"
        + " {\"#text\": \"bar\", \"@_attr\": \"value\"}]}}}")));
  }
}
