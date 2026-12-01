// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/arrayMode_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/arrayMode_spec.js, ported one by one. */
class ArrayModeSpecTest {

  private static final String XML_DATA = "<report>\n"
      + "        <store>\n"
      + "            <region>US</region>\n"
      + "            <inventory>\n"
      + "                <item grade=\"A\">\n"
      + "                    <name>Banana</name>\n"
      + "                    <count>200</count>\n"
      + "                </item>\n"
      + "                <item grade=\"B\">\n"
      + "                    <name>Apple</name>\n"
      + "                    <count>100</count>\n"
      + "                </item>\n"
      + "            </inventory>\n"
      + "        </store>\n"
      + "        <store>\n"
      + "            <region>EU</region>\n"
      + "            <inventory>\n"
      + "                <item>\n"
      + "                    <name>Banana</name>\n"
      + "                    <count>100</count>\n"
      + "                </item>\n"
      + "            </inventory>\n"
      + "        </store>\n"
      + "    </report>";

  private static final String ALWAYS_ARRAY_ITEM = "report.store.inventory.item";

  /** The callback's argument, or undefined when the call passes fewer arguments. */
  private static JsValue arg(List<JsValue> args, int index) {
    return index < args.size() ? args.get(index) : JsValue.UNDEFINED;
  }

  /** A function making every tag of one path an array. */
  private static JsFunction selectingPaths() {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (ALWAYS_ARRAY_ITEM.equals(arg(args, 1).asString())) {
          return JsValue.TRUE;
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, jpath, isLeafNode) => { ... }";
      }
    };
  }

  /** A function making a leaf node an array, as the spec's third test does. */
  private static JsFunction leafNodesAsArrays() {
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (Spec.is(arg(args, 2), true)) {
          return JsValue.TRUE;
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, jpath, isLeafNode, isAttribute) => { ... }";
      }
    };
  }

  @Test
  void shouldParseAsArrayForSelectiveProperties() {
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false}");
    options.set("isArray", selectingPaths());

    JsValue result = new XMLParser(options).parse(JsValue.of(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"report\": {\"store\": ["
        + "{\"region\": \"US\", \"inventory\": {\"item\": ["
        + "{\"@_grade\": \"A\", \"name\": \"Banana\", \"count\": 200},"
        + "{\"@_grade\": \"B\", \"name\": \"Apple\", \"count\": 100}]}},"
        + "{\"region\": \"EU\", \"inventory\": {\"item\": ["
        + "{\"name\": \"Banana\", \"count\": 100}]}}]}}")));
  }

  @Test
  void shouldParseOnlyLeafNodesAsArrayButNotAttributesIfSet() {
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false}");
    options.set("isArray", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (Spec.is(arg(args, 2), true) && !Spec.is(arg(args, 3), true)) {
          return JsValue.TRUE;
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, jpath, isLeafNode, isAttribute) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"report\": {\"store\": ["
        + "{\"region\": [\"US\"], \"inventory\": {\"item\": ["
        + "{\"@_grade\": \"A\", \"name\": [\"Banana\"], \"count\": [200]},"
        + "{\"@_grade\": \"B\", \"name\": [\"Apple\"], \"count\": [100]}]}},"
        + "{\"region\": [\"EU\"], \"inventory\": {\"item\":"
        + " {\"name\": [\"Banana\"], \"count\": [100]}}}]}}")));
  }

  @Test
  void shouldParseOnlyLeafNodesAndAttributesAsArrayIfSet() {
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false}");
    options.set("isArray", leafNodesAsArrays());

    JsValue result = new XMLParser(options).parse(JsValue.of(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"report\": {\"store\": ["
        + "{\"region\": [\"US\"], \"inventory\": {\"item\": ["
        + "{\"@_grade\": [\"A\"], \"name\": [\"Banana\"], \"count\": [200]},"
        + "{\"@_grade\": [\"B\"], \"name\": [\"Apple\"], \"count\": [100]}]}},"
        + "{\"region\": [\"EU\"], \"inventory\": {\"item\":"
        + " {\"name\": [\"Banana\"], \"count\": [100]}}}]}}")));
  }

  @Test
  void shouldParseLeafTagsWithZeroOrFalseValueCorrectlyInArrayMode() {
    String xmlData = "\n"
        + "            <report>\n"
        + "                <value>0</value>\n"
        + "                <isNew>false</isNew>\n"
        + "                <isReport>true</isReport>\n"
        + "            </report>";
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false}");
    options.set("isArray", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (!arg(args, 2).truthy()) {
          return JsValue.TRUE;
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, jpath, isLeafNode, isAttribute) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json(
        "{\"report\": [{\"value\": 0, \"isNew\": false, \"isReport\": true}]}")));
  }

  @Test
  void shouldParseOnlyAttributesAsArrayIfSet() {
    JsObject options = (JsObject) Spec.json("{\"ignoreAttributes\": false}");
    options.set("isArray", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (Spec.is(arg(args, 3), true)) {
          return JsValue.TRUE;
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "(tagName, jpath, isLeafNode, isAttribute) => { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(JsValue.of(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"report\": {\"store\": ["
        + "{\"region\": \"US\", \"inventory\": {\"item\": ["
        + "{\"@_grade\": [\"A\"], \"name\": \"Banana\", \"count\": 200},"
        + "{\"@_grade\": [\"B\"], \"name\": \"Apple\", \"count\": 100}]}},"
        + "{\"region\": \"EU\", \"inventory\": {\"item\":"
        + " {\"name\": \"Banana\", \"count\": 100}}}]}}")));
  }
}
