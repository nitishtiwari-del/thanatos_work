// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/pathExpression_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.builder.XMLBuilder;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import org.junit.jupiter.api.Test;

/** The tests of spec/pathExpression_spec.js, ported one by one. */
class PathexpressionSpecTest {

  @Test
  void shouldAutoConvertOldTagSyntaxToTagInStopNodes() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"stopNodes\": [\"*.script\", \"*.style\"]}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <html>\\n          <body>\\n            <script>alert('test');</script>\\n            <style>.test { color: red; }</style>\\n          </body>\\n        </html>\""), JsValue.UNDEFINED);
    result = result.get("html");
    result = result.get("body");
    result = result.get("script");
    assertTrue(result.asString().contains(Spec.json("\"alert('test');\"").asString()));
  }

  @Test
  void shouldAutoConvertOldTagSyntaxToTagInStopNodes2() {
    XMLParser parser = new XMLParser(Spec.json("{\"ignoreAttributes\": false, \"stopNodes\": [\"*.script\", \"*.style\"]}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <html>\\n          <body>\\n            <script>alert('test');</script>\\n            <style>.test { color: red; }</style>\\n          </body>\\n        </html>\""), JsValue.UNDEFINED);
    result = result.get("html");
    result = result.get("body");
    result = result.get("style");
    assertTrue(result.asString().contains(Spec.json("\"color: red\"").asString()));
  }

  @Test
  void shouldParseHTMLWithScriptAndStyleAsStopNodes() {
    JsValue result = new XMLBuilder(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true, \"suppressEmptyNode\": false, \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"], \"stopNodes\": [\"..pre\", \"..script\", \"..style\"]}")).build(Spec.json("[{\"html\": [{\"head\": [{\"script\": [{\"#text\": \"\\n              window.dataLayer = window.dataLayer || [];\\n              function gtag(){dataLayer.push(arguments);}\\n            \"}]}, {\"style\": [{\"#text\": \"\\n              .CodeMirror{\\n                height: 100%;\\n                width: 100%;\\n              }\\n            \"}]}]}, {\"body\": [{\"h1\": [{\"#text\": \"Heading\"}]}, {\"hr\": []}, {\"pre\": [{\"#text\": \"\\n              <h1>Nested</h1>\\n            \"}]}]}], \":@\": {\"@_lang\": \"en\"}}]"));
    assertTrue(result.asString().contains(Spec.json("\"window.dataLayer\"").asString()));
  }

  @Test
  void shouldParseHTMLWithScriptAndStyleAsStopNodes2() {
    JsValue result = new XMLBuilder(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true, \"suppressEmptyNode\": false, \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"], \"stopNodes\": [\"..pre\", \"..script\", \"..style\"]}")).build(Spec.json("[{\"html\": [{\"head\": [{\"script\": [{\"#text\": \"\\n              window.dataLayer = window.dataLayer || [];\\n              function gtag(){dataLayer.push(arguments);}\\n            \"}]}, {\"style\": [{\"#text\": \"\\n              .CodeMirror{\\n                height: 100%;\\n                width: 100%;\\n              }\\n            \"}]}]}, {\"body\": [{\"h1\": [{\"#text\": \"Heading\"}]}, {\"hr\": []}, {\"pre\": [{\"#text\": \"\\n              <h1>Nested</h1>\\n            \"}]}]}], \":@\": {\"@_lang\": \"en\"}}]"));
    assertTrue(result.asString().contains(Spec.json("\".CodeMirror\"").asString()));
  }

  @Test
  void shouldParseHTMLWithScriptAndStyleAsStopNodes3() {
    JsValue result = new XMLBuilder(Spec.json("{\"ignoreAttributes\": false, \"format\": true, \"preserveOrder\": true, \"suppressEmptyNode\": false, \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"], \"stopNodes\": [\"..pre\", \"..script\", \"..style\"]}")).build(Spec.json("[{\"html\": [{\"head\": [{\"script\": [{\"#text\": \"\\n              window.dataLayer = window.dataLayer || [];\\n              function gtag(){dataLayer.push(arguments);}\\n            \"}]}, {\"style\": [{\"#text\": \"\\n              .CodeMirror{\\n                height: 100%;\\n                width: 100%;\\n              }\\n            \"}]}]}, {\"body\": [{\"h1\": [{\"#text\": \"Heading\"}]}, {\"hr\": []}, {\"pre\": [{\"#text\": \"\\n              <h1>Nested</h1>\\n            \"}]}]}], \":@\": {\"@_lang\": \"en\"}}]"));
    assertTrue(result.asString().contains(Spec.json("\"<h1>Nested</h1>\"").asString()));
  }

  @Test
  void shouldHandleEmptyStopNodesArray() {
    XMLParser parser = new XMLParser(Spec.json("{\"stopNodes\": []}"));
    JsValue result = parser.parse(Spec.json("\"<root><script>content</script></root>\""), JsValue.UNDEFINED);
    result = result.get("root");
    result = result.get("script");
    assertTrue(JsValue.strictEquals(result, Spec.json("\"content\"")));
  }

  @Test
  void shouldHandleSelfClosingStopNodes() {
    XMLParser parser = new XMLParser(Spec.json("{\"stopNodes\": [\"..b\"]}"));
    JsValue result = parser.parse(Spec.json("\"<root><b><b /></b></root>\""), JsValue.UNDEFINED);
    result = result.get("root");
    result = result.get("b");
    assertTrue(result.asString().contains(Spec.json("\"<b />\"").asString()));
  }

  @Test
  void shouldHandleNestedStopNodes() {
    XMLParser parser = new XMLParser(Spec.json("{\"stopNodes\": [\"..script\"]}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <root>\\n          <outer>\\n            <script><inner>content</inner></script>\\n          </outer>\\n        </root>\""), JsValue.UNDEFINED);
    result = result.get("root");
    result = result.get("outer");
    result = result.get("script");
    assertTrue(result.asString().contains(Spec.json("\"<inner>content</inner>\"").asString()));
  }
}
