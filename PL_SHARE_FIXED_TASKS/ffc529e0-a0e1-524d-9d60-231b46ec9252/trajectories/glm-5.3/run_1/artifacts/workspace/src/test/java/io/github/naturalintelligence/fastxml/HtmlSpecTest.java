// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/html_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import io.github.naturalintelligence.fastxml.builder.XMLBuilder;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import org.junit.jupiter.api.Test;

/** The tests of spec/html_spec.js, ported one by one. */
class HtmlSpecTest {

  @Test
  void shouldThrowErrorForHtmlEntities() {
    XMLParser parser = new XMLParser(Spec.json("{\"htmlEntities\": true, \"processEntities\": {\"enabled\": true, \"maxTotalExpansions\": 20}}"));
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<root>&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;&#65;</root>\""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("[EntityReplacer] Entity expansion count limit exceeded: 21 > 20", error.getMessageText());
  }

  @Test
  void shouldParseHtmlWithBasicEntitiesPreScriptBr() {
    String html = "\n"
        + "        <html lang=\"en\">\n"
        + "            <head>\n"
        + "                <script>\n"
        + "                    window.dataLayer = window.dataLayer || [];\n"
        + "                    function gtag(){dataLayer.push(arguments);}\n"
        + "                    gtag('js', new Date());\n"
        + "\n"
        + "                    gtag('config', 'UA-80202630-2');\n"
        + "                </script>\n"
        + "\n"
        + "                <title>Fast XML Parser</title>\n"
        + "                <meta charset=\"UTF-8\">\n"
        + "                <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n"
        + "                <link rel=\"stylesheet\" href=\"static/css/bootstrap.min.css\">\n"
        + "                <link rel=\"stylesheet\" href=\"static/css/jquery-confirm.min.css\">\n"
        + "                <link rel=\"stylesheet\" type=\"text/css\" href=\"style.css\">\n"
        + "\n"
        + "                <script src=\"static/js/jquery-3.2.1.min.js\"></script>\n"
        + "                <style>\n"
        + "                    .CodeMirror{\n"
        + "                        height: 100%;\n"
        + "                        width: 100%;\n"
        + "                    }\n"
        + "                </style>\n"
        + "            </head>\n"
        + "            <body role=\"document\" style=\"background-color: #2c3e50;\">\n"
        + "            <h1>Heading</h1>\n"
        + "            <hr>\n"
        + "            <h2>&inr;</h2>\n"
        + "                <pre>\n"
        + "                    <h1>Heading</h1>\n"
        + "                    <hr>\n"
        + "                    <h2>&inr;</h2>\n"
        + "                </pre>\n"
        + "                <script>\n"
        + "                  let highlightedLine = null;\n"
        + "                  let editor;\n"
        + "                    <!-- this should not be parsed separately -->\n"
        + "                  function updateLength(){\n"
        + "                      const xmlData = editor.getValue();\n"
        + "                      $(\"#lengthxml\")[0].innerText = xmlData.replace(/>\\s*</g, \"><\").length;\n"
        + "                  }\n"
        + "                </script>\n"
        + "            </body>\n"
        + "        </html>";
    JsObject parsingOptions = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"preserveOrder\": true, \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"],"
        + " \"stopNodes\": [\"..pre\", \"..script\"], \"processEntities\": true,"
        + " \"htmlEntities\": true}");
    JsValue result = new XMLParser(parsingOptions).parse(JsValue.of(html), JsValue.UNDEFINED);

    JsObject builderOptions = (JsObject) Spec.json("{\"ignoreAttributes\": false,"
        + " \"format\": true, \"preserveOrder\": true, \"suppressEmptyNode\": false,"
        + " \"unpairedTags\": [\"hr\", \"br\", \"link\", \"meta\"],"
        + " \"stopNodes\": [\"*.pre\", \"*.script\"]}");
    String output = new XMLBuilder(builderOptions).build(result).asString();
    output = output.replace("₹", "&inr;");
    assertEquals(html.replaceAll("\\s+", ""), output.replaceAll("\\s+", ""));
  }
}
