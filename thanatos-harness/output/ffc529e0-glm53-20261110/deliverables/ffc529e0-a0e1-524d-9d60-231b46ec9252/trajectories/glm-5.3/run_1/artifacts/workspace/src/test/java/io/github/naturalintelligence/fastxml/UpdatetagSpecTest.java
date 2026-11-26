// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/updateTag_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsNumbers;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of spec/updateTag_spec.js, ported one by one. */
class UpdatetagSpecTest {

  private static final String XML_DATA = "<root>\n"
      + "            <a keep=\"me\" skip=\"me\"></a>\n"
      + "            <a skip=\"me\"></a>\n"
      + "            <a need=\"friend\"></a>\n"
      + "            <a camel=\"case\" MakeMe=\"lower\"></a>\n"
      + "            <b change=\"val\"></b>\n"
      + "        </root>";

  private static JsValue text(String value) {
    return JsValue.of(value);
  }

  @Test
  void shouldDeleteJoinUpdateAttributeNameAndValue() {
    JsObject options = (JsObject) Spec.json(
        "{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true}");
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        JsValue tagName = args.get(0);
        JsObject attrs = args.get(2).asObject();
        if (attrs.containsKey("skip")) {
          attrs.delete("skip");
        }
        if (attrs.containsKey("camel")) {
          attrs.set("Camel", attrs.get("camel"));
          attrs.delete("camel");
        }
        if (attrs.containsKey("need")) {
          attrs.set("friend", text("me"));
        }
        if (attrs.containsKey("MakeMe")) {
          attrs.set("makeme", attrs.get("MakeMe"));
          attrs.delete("MakeMe");
        }
        if (attrs.containsKey("change")) {
          attrs.set("change", JsValue.of(attrs.get("change").asString().toUpperCase()));
        }
        return tagName;
      }

      @Override
      public String sourceText() {
        return "updateTag(tagName, jPath, attrs) { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(text(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"a\": [{\"keep\": \"me\"}, \"\","
        + " {\"need\": \"friend\", \"friend\": \"me\"},"
        + " {\"Camel\": \"case\", \"makeme\": \"lower\"}],"
        + " \"b\": {\"change\": \"VAL\"}}}")));

    JsValue validated = XMLValidator.validate(XML_DATA, JsValue.UNDEFINED);
    assertTrue(Spec.is(validated, true));
  }

  @Test
  void shouldDeleteAllTheAttributes() {
    JsObject options = (JsObject) Spec.json(
        "{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"parseAttributeValue\": true}");
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        JsValue tagName = args.get(0);
        JsObject attrs = args.get(2).asObject();
        for (String key : List.copyOf(attrs.keys())) {
          if (attrs.hasProperty(key)) {
            attrs.delete(key);
          }
        }
        return tagName;
      }

      @Override
      public String sourceText() {
        return "updateTag(tagName, jPath, attrs) { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(text(XML_DATA), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json(
        "{\"root\": {\"a\": [\"\", \"\", \"\", \"\"], \"b\": \"\"}}")));

    JsValue validated = XMLValidator.validate(XML_DATA, JsValue.UNDEFINED);
    assertTrue(Spec.is(validated, true));
  }

  @Test
  void shouldSkipATagOrModifyTagName() {
    String xmlData = "<html>\n"
        + "        <header></header>\n"
        + "        <body>\n"
        + "            <h1 class=\"highlight\" >Post title</h1>\n"
        + "            <content>\n"
        + "                <img width=\"200\" height=\"500\">\n"
        + "                <p>some text</p>\n"
        + "                <img width=\"200\" height=\"200\">\n"
        + "                <p join=\"a\" all=\"b\" in=\"c\" one=\"d\" >some text 2</p>\n"
        + "                <img width=\"500\" height=\"500\">\n"
        + "            </content>\n"
        + "            <script></script>\n"
        + "            <lorem/>\n"
        + "            <ipsum/>\n"
        + "        </body>\n"
        + "    </html>";
    JsObject options = (JsObject) Spec.json(
        "{\"ignoreAttributes\": false, \"attributeNamePrefix\": \"\", \"unpairedTags\": [\"img\"]}");
    options.set("updateTag", new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        JsValue tagName = args.get(0);
        String name = tagName.asString();
        JsObject attrs = args.get(2).asObject();
        if (name.equals("h1") && attrs.containsKey("class")
            && attrs.get("class").asString().indexOf("highlight") > -1) {
          attrs.set("class", text(attrs.get("class").asString() + " underline"));
        } else if (attrs.containsKey("join")) {
          StringBuilder joined = new StringBuilder();
          for (String attribute : List.copyOf(attrs.keys())) {
            joined.append(attrs.get(attribute).asString());
            attrs.delete(attribute);
          }
          attrs.set("joint", text(joined.toString()));
        }
        if (name.equals("script")) {
          return JsValue.of(false);
        }
        if (name.equals("img")) {
          if (JsNumbers.toNumber(attrs.get("width")) > 200
              || JsNumbers.toNumber(attrs.get("height")) > 200) {
            return JsValue.of(false);
          }
        } else if (name.equals("content")) {
          return text("div");
        } else if (name.equals("lorem")) {
          return JsValue.of(false);
        } else if (args.get(1).asString().equals("html.body.ipsum")) {
          return JsValue.of(false);
        }
        return tagName;
      }

      @Override
      public String sourceText() {
        return "function (tagname, jPath, attrs) { ... }";
      }
    });

    JsValue result = new XMLParser(options).parse(text(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"html\": {\"header\": \"\", \"body\": {"
        + "\"h1\": {\"#text\": \"Post title\", \"class\": \"highlight underline\"},"
        + "\"div\": {\"p\": [\"some text\", {\"#text\": \"some text 2\", \"joint\": \"abcd\"}],"
        + " \"img\": {\"width\": \"200\", \"height\": \"200\"}}}}}")));
  }
}
