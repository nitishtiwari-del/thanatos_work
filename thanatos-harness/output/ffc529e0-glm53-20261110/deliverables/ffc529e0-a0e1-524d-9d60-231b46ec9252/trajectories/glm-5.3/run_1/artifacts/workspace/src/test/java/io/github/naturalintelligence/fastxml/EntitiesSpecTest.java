// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/entities_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.entities.EntityDecoder;
import io.github.naturalintelligence.fastxml.js.JsEntityDecoder;
import io.github.naturalintelligence.fastxml.js.JsObject;
import org.junit.jupiter.api.Test;

/** The tests of spec/entities_spec.js, ported one by one. */
class EntitiesSpecTest {

  @Test
  void shouldParseAttributesWithValidNamesDefaultEntities() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false, \"processEntities\": {}}"));
    JsValue result = parser.parse(Spec.json("\"<a:root xmlns:a=\\\"urn:none\\\" xmlns:a-b=\\\"urn:none\\\">\\n        <a:a attr=\\\"2foo&ampbar&apos;\\\">1</a:a>\\n        <a:b>2</a:b>\\n        <a-b:b-a>2</a-b:b-a>\\n        <a:c>test&amp;\\r\\n\\u0442\\u0435\\u0441\\u0442&lt;\\r\\ntest</a:c>\\n        <a:el><![CDATA[<a>&lt;<a/>&lt;b&gt;2</b>]]]]>\\r\\n<![CDATA[]]]]><![CDATA[>&amp;]]>a</a:el>\\n        <c:string lang=\\\"ru\\\">    &#x441;&#x442;&#x440;&#x430;&#x445;&#x43e;&#x432;&#x430;&#x43d;&#x438;&#x44f;    \\u00bb &#x43e;&#x442; &#x441;&#x443;&#x43c;&#x43c;&#x44b;     &#x435;&#x433;&#x43e; &#x430;&#x43a;&#x442;&#x438;&#x432;&#x43e;&#x432;    </c:string>\\n    </a:root>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"a:root\": {\"@_xmlns:a\": \"urn:none\", \"@_xmlns:a-b\": \"urn:none\", \"a:a\": {\"#text\": 1, \"@_attr\": \"2foo&ampbar'\"}, \"a:b\": 2, \"a-b:b-a\": 2, \"a:c\": \"test&\\n\\u0442\\u0435\\u0441\\u0442<\\ntest\", \"a:el\": \"<a>&lt;<a/>&lt;b&gt;2</b>]]]]>&amp;a\", \"c:string\": {\"#text\": \"&#x441;&#x442;&#x440;&#x430;&#x445;&#x43e;&#x432;&#x430;&#x43d;&#x438;&#x44f;    \\u00bb &#x43e;&#x442; &#x441;&#x443;&#x43c;&#x43c;&#x44b;     &#x435;&#x433;&#x43e; &#x430;&#x43a;&#x442;&#x438;&#x432;&#x43e;&#x432;\", \"@_lang\": \"ru\"}}}")));
  }

  @Test
  void shouldParseXMLWithDOCTYPEWithoutInternalDTD() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version='1.0' standalone='no'?>\\n            <!DOCTYPE svg PUBLIC \\\"-//W3C//DTD SVG 1.1//EN\\\" \\\"http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd\\\" >\\n            <svg><metadata>test</metadata></svg>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"@_version\": \"1.0\", \"@_standalone\": \"no\"}, \"svg\": {\"metadata\": \"test\"}}")));
  }

  @Test
  void shouldParseXMLWithDOCTYPEWithoutInternalDTD2() {
    XMLParser parser = new XMLParser(Spec.json("{\"allowBooleanAttributes\": true, \"ignoreAttributes\": false}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version='1.0' standalone='no'?>\\n        <!DOCTYPE svg PUBLIC \\\"-//W3C//DTD SVG 1.1//EN\\\" \\\"http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd\\\" >\\n        <svg>\\n            <metadata>[test]</metadata>\\n        </svg>\""), Spec.json("true"));
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"@_version\": \"1.0\", \"@_standalone\": \"no\"}, \"svg\": {\"metadata\": \"[test]\"}}")));
  }

  @Test
  void shouldErrorForWhenAnyTagIsLeftToClose() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?><!DOCTYPE \""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Unclosed DOCTYPE", error.getMessageText());
  }

  @Test
  void shouldParseXMLWithDOCTYPEWithValidCommentExpressions() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\" standalone=\\\"yes\\\" ?><!--open the DOCTYPE declaration -  the open square bracket indicates an internal DTD--><!DOCTYPE foo [<!--define the internal DTD--><!ELEMENT foo EMPTY><!ELEMENT foo ANY><!--close the DOCTYPE declaration-->]><foo>Hello World.</foo>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"foo\": \"Hello World.\"}")));
  }

  @Test
  void shouldReadEntityValueBetweenCorrectMatchingQuoteChar() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(Spec.json("\"<!DOCTYPE x [ <!ENTITY x 'x\\\">]><!--'> ]>\\n                <X>\\n                    <Y/><![CDATA[--><X><Z/><!--]]>-->\\n                </X>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"X\": {\"Y\": \"\", \"#text\": \"--><X><Z/><!---->\"}}")));
  }

  @Test
  void shouldEscapeRegexCharFromEntityName() {
    XMLParser parser = new XMLParser(Spec.json("{}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?>\\n<!DOCTYPE foo [\\n  <!ENTITY l. \\\"<img src=x onerror=alert(1)>\\\">\\n]>\\n<root>\\n  <text>Hello &lt;b&gt;World&lt;/b&gt;</text>\\n</root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"root\": {\"text\": \"Hello <b>World</b>\"}}")));
  }

  @Test
  void shouldParseAttributesHavingInValue() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n\\n        <!DOCTYPE note [\\n        <!ENTITY nbsp \\\"&#xA0;\\\">\\n        <!ENTITY writer \\\"Writer: Donald Duck.\\\">\\n        <!ENTITY copyright \\\"Copyright: W3Schools.\\\">\\n        ]>\\n        \\n        <note>\\n            <to>Tove</to>\\n            <from>Jani</from>\\n            <heading>Reminder</heading>\\n            <body attr=\\\"&writer;\\\">Don't forget me this weekend!</body>\\n            <footer>&writer;&nbsp;&copyright;</footer>\\n        </note> \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\", \"encoding\": \"UTF-8\"}, \"note\": {\"to\": \"Tove\", \"from\": \"Jani\", \"heading\": \"Reminder\", \"body\": {\"#text\": \"Don't forget me this weekend!\", \"attr\": \"Writer: Donald Duck.\"}, \"footer\": \"Writer: Donald Duck.&nbsp;Copyright: W3Schools.\"}}")));
  }

  @Test
  void shouldParseDynamicEntity() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n\\n        <!DOCTYPE note [\\n        <!ENTITY nbsp \\\"writer;\\\">\\n        <!ENTITY writer \\\"Writer: Donald Duck.\\\">\\n        <!ENTITY copyright \\\"Copyright: W3Schools.\\\">\\n        ]>\\n        \\n        <note>\\n            <heading>Reminder</heading>\\n            <body attr=\\\"&writer;\\\">Don't forget me this weekend!</body>\\n            <footer>&writer;&&nbsp;&copyright;</footer>\\n        </note> \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\", \"encoding\": \"UTF-8\"}, \"note\": {\"heading\": \"Reminder\", \"body\": {\"#text\": \"Don't forget me this weekend!\", \"attr\": \"Writer: Donald Duck.\"}, \"footer\": \"Writer: Donald Duck.&writer;Copyright: W3Schools.\"}}")));
  }

  @Test
  void shouldAllowATTLISTNOTATION() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"<?xml version=\\\"1.0\\\"?>\\n        <!DOCTYPE code [\\n          <!ELEMENT code (#PCDATA)>\\n          <!NOTATION vrml PUBLIC \\\"VRML 1.0\\\">\\n          <!NOTATION vrml2 PUBLIC \\\"VRML 1.0\\\"   \\\"system\\\">\\n          <!ATTLIST code lang NOTATION (vrml) #REQUIRED>\\n        ]>\\n        <code lang=\\\"vrml\\\">Some VRML instructions</code>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\"}, \"code\": {\"lang\": \"vrml\", \"#text\": \"Some VRML instructions\"}}")));
  }

  @Test
  void shouldBuildByDecodingDefaultEntitiesInPreserveMode() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"@\", \"ignoreAttributes\": false, \"preserveOrder\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <note heading=\\\"Reminder &gt; &quot;Alert\\\">\\n            <body>\\n             3 &lt; 4\\n             <attr>Writer: Donald Duck.</attr>\\n            </body>\\n        </note>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("[{\"note\": [{\"body\": [{\"#text\": \"3 < 4\"}, {\"attr\": [{\"#text\": \"Writer: Donald Duck.\"}]}]}], \":@\": {\"@heading\": \"Reminder > \\\"Alert\"}}]")));
  }

  @Test
  void shouldParseHTMLEntitiesWhenHtmlEntitiesTrueButSingleParseOnly() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true, \"htmlEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n\\n        <!DOCTYPE note [\\n        <!ENTITY nbsp \\\"writer;\\\">\\n        <!ENTITY writer \\\"Writer: Donald Duck.\\\">\\n        <!ENTITY copyright \\\"Copyright: W3Schools.\\\">\\n        ]>\\n        \\n        <note>\\n            <heading>Reminder</heading>\\n            <body attr=\\\"&writer;\\\">Don't forget me this weekend!&reg;</body>\\n            <footer>&writer;&&nbsp;&copyright;&inr;</footer>\\n        </note> \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\", \"encoding\": \"UTF-8\"}, \"note\": {\"heading\": \"Reminder\", \"body\": {\"#text\": \"Don't forget me this weekend!\\u00ae\", \"attr\": \"Writer: Donald Duck.\"}, \"footer\": \"Writer: Donald Duck.&writer;Copyright: W3Schools.\\u20b9\"}}")));
  }

  @Test
  void shouldParseHTMLNumericEntitiesWhenHtmlEntitiesTrue() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true, \"htmlEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n        <note>\\n            <heading>Bear</heading>\\n            <body face=\\\"&#x295;&#x2022;&#x1D25;&#x2022;&#x294;\\\" smile=\\\"&#x1F60A;&#128523;\\\">Bears are called B&#228;ren in German!</body>\\n        </note> \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\", \"encoding\": \"UTF-8\"}, \"note\": {\"heading\": \"Bear\", \"body\": {\"#text\": \"Bears are called B\\u00e4ren in German!\", \"face\": \"\\u0295\\u2022\\u1d25\\u2022\\u0294\", \"smile\": \"\\ud83d\\ude0a\\ud83d\\ude0b\"}}}")));
  }

  @Test
  void shouldSkipHTMLNumericOrHexEntitiesWhenHtmlEntitiesTrueButEntityIsOutOfRange() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true, \"htmlEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"<root attr=\\\"&#9999999;\\\">&#xFFFFFF;</root>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": {\"#text\": \"&#xFFFFFF;\", \"attr\": \"&#9999999;\"}}")));
  }

  @Test
  void shouldThrowErrorIfAnEntityNameContainsSpecialChar() {
    XMLParser parser = new XMLParser(Spec.json("{\"processEntities\": true}"));
    JsError error = assertThrows(JsError.class, () -> parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n\\n        <!DOCTYPE note [\\n        <!ENTITY nj$ \\\"writer;\\\">\\n        <!ENTITY wr?er \\\"Writer: Donald Duck.\\\">\\n        ]>\""), JsValue.UNDEFINED));
    assertEquals("Error", error.getName());
    assertEquals("Invalid entity name nj$", error.getMessageText());
  }

  @Test
  void shouldAllowLocalisedEntityNames() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"\", \"ignoreAttributes\": false, \"processEntities\": true, \"htmlEntities\": true}"));
    JsValue result = parser.parse(Spec.json("\"\\n        <?xml version=\\\"1.0\\\" encoding=\\\"UTF-8\\\"?>\\n\\n        <!DOCTYPE note [\\n        <!ENTITY \\u1200\\u120e \\\"Amharic hello!\\\">\\n        <!ENTITY \\u0417\\u0434\\u0440\\u0430\\u0432\\u043e \\\"Macedonian hello.\\\">\\n        ]>\\n\\n        <note>\\n            <heading>Reminder</heading>\\n            <body attr=\\\"&\\u1200\\u120e;\\\">Don't forget me this weekend! &\\u0417\\u0434\\u0440\\u0430\\u0432\\u043e;</body>\\n        </note> \""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\", \"encoding\": \"UTF-8\"}, \"note\": {\"heading\": \"Reminder\", \"body\": {\"#text\": \"Don't forget me this weekend! Macedonian hello.\", \"attr\": \"Amharic hello!\"}}}")));
  }

  @Test
  void shouldThrowErrorWhenAnEntityValueHas() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.addEntity(Spec.json("\"#xD\""), Spec.json("\"&\\r\"")));
    assertEquals("Error", error.getName());
    assertEquals("Entity value can't have '&'", error.getMessageText());
  }

  @Test
  void shouldThrowErrorWhenAnEntityIdentifierHas() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.addEntity(Spec.json("\"&#xD\""), Spec.json("\"\\r\"")));
    assertEquals("Error", error.getName());
    assertEquals("An entity must be set without '&' and ';'. Eg. use '#xD' for '&#xD;'", error.getMessageText());
  }

  @Test
  void shouldThrowErrorWhenAnEntityIdentifierHas2() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.addEntity(Spec.json("\"#xD;\""), Spec.json("\"\\r\"")));
    assertEquals("Error", error.getName());
    assertEquals("An entity must be set without '&' and ';'. Eg. use '#xD' for '&#xD;'", error.getMessageText());
  }
  /** The COMMON_HTML named entities, as the @nodable/entities package exports them. */
  private static JsObject commonHtmlEntities() {
    JsObject named = JsValue.object();
    for (java.util.Map.Entry<String, String> entry
        : io.github.naturalintelligence.fastxml.entities.EntityMaps.commonHtml().entrySet()) {
      named.set(entry.getKey(), JsValue.of(entry.getValue()));
    }
    return named;
  }

  @Test
  void shouldDecodeXmlEntitiesOnly() {
    JsValue entityDecoder = JsEntityDecoder.of(new EntityDecoder(JsObject.ofEntries()));
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"\","
        + " \"ignoreAttributes\": false, \"processEntities\": true}");
    options.set("entityDecoder", entityDecoder);

    JsValue result = new XMLParser(options).parse(
        JsValue.of("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
            + "        <note>&unknown;&#xD;last &lt;&copy;</note> "), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\","
        + " \"encoding\": \"UTF-8\"}, \"note\": \"&unknown;\\rlast <&copy;\"}")));
  }

  @Test
  void shouldDecodeHtmlEntitiesWhenSetEvenHtmlEntitiesIsFalse() {
    JsObject decoderOptions = JsObject.ofEntries(
        "namedEntities", commonHtmlEntities());
    JsValue entityDecoder = JsEntityDecoder.of(new EntityDecoder(decoderOptions));
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"\","
        + " \"ignoreAttributes\": false, \"processEntities\": true,"
        + " \"htmlEntities\": false}");
    options.set("entityDecoder", entityDecoder);

    JsValue result = new XMLParser(options).parse(
        JsValue.of("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
            + "        <note>&unknown;&#xD;last &lt;&copy;</note> "), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\","
        + " \"encoding\": \"UTF-8\"}, \"note\": \"&unknown;\\rlast <\u00a9\"}")));
  }

  @Test
  void shouldLeaveNcrAsPerXmlVersion10() {
    JsObject ncr = JsObject.ofEntries("onNCR", JsValue.of("leave"));
    JsObject decoderOptions = JsObject.ofEntries(
        "namedEntities", commonHtmlEntities(), "ncr", ncr);
    JsValue entityDecoder = JsEntityDecoder.of(new EntityDecoder(decoderOptions));
    JsObject options = (JsObject) Spec.json("{\"attributeNamePrefix\": \"\","
        + " \"ignoreAttributes\": false, \"processEntities\": true,"
        + " \"htmlEntities\": false}");
    options.set("entityDecoder", entityDecoder);

    JsValue result = new XMLParser(options).parse(
        JsValue.of("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
            + "        <note>&unknown;'&#60;'</note> "), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": {\"version\": \"1.0\","
        + " \"encoding\": \"UTF-8\"}, \"note\": \"&unknown;'&#60;'\"}")));
  }

  @Test
  void shouldRemoveX1bNcrAsPerXmlVersion10WithDefaultConfig() {
    XMLParser parser = new XMLParser(Spec.json("{\"processEntities\": true}"));
    JsValue result = parser.parse(
        JsValue.of("<?xml version=\"1.0\" ?><root>&#x1B;&#27;</root>"),
        JsValue.UNDEFINED);
    assertEquals(0, result.get("root").get("length").toNumber(), 0.000001);
  }

  @Test
  void shouldLeaveX1bNcrAsPerXmlVersion11WithDefaultConfig() {
    XMLParser parser = new XMLParser(Spec.json("{\"processEntities\": true}"));
    JsValue result = parser.parse(
        JsValue.of("<?xml version=\"1.1\" ?><root>&#x1B;&#27;</root>"),
        JsValue.UNDEFINED);
    assertEquals(11, result.get("root").get("length").toNumber(), 0.000001);
  }
}
