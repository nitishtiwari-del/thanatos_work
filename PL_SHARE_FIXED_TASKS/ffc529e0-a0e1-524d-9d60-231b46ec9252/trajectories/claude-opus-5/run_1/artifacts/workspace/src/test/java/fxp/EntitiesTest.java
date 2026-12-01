/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 */
package fxp;

import static fxp.TestSupport.parse;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import fxp.js.JSError;
import fxp.js.JSJson;
import fxp.parser.XMLParser;
import org.junit.jupiter.api.Test;

/**
 * Tests of entity handling and DOCTYPE declarations, ported from {@code spec/entities_spec.js}
 * and {@code spec/entities_security_spec.js}.
 */
class EntitiesTest {

  @Test
  void replacesTheEntitiesXmlDefines() {
    assertEquals("{\"a\":\"&<>\\\"'\"}",
        parse("<a>&amp;&lt;&gt;&quot;&apos;</a>", null));
  }

  @Test
  void leavesAnUnknownEntityAlone() {
    assertEquals("{\"a\":\"&unknown;\"}", parse("<a>&unknown;</a>", null));
    assertEquals("{\"a\":\"&nbsp;\"}", parse("<a>&nbsp;</a>", null));
  }

  @Test
  void replacesTheHtmlEntitiesWhenAsked() {
    assertEquals("{\"a\":\"\u00a0\"}", parse("<a>&nbsp;</a>", "{\"htmlEntities\":true}"));
    assertEquals("{\"a\":\"\u00a9\u20ac\"}",
        parse("<a>&copy;&euro;</a>", "{\"htmlEntities\":true}"));
  }

  @Test
  void leavesNumericReferencesAloneUnlessTheyAreAllowed() {
    assertEquals("{\"a\":\"&#65;&#x42;\"}", parse("<a>&#65;&#x42;</a>", null));
    assertEquals("{\"a\":\"AB\"}", parse("<a>&#65;&#x42;</a>", "{\"htmlEntities\":true}"));
    assertEquals("{\"a\":\"\ud83d\ude00\"}",
        parse("<a>&#128512;</a>", "{\"htmlEntities\":true}"));
    assertEquals("{\"a\":\"&#x110000;\"}",
        parse("<a>&#x110000;</a>", "{\"htmlEntities\":true}"));
  }

  @Test
  void removesTheNumericReferencesXmlProhibits() {
    assertEquals("{\"a\":\"\"}", parse("<a>&#0;</a>", null));
    assertEquals("{\"a\":\"\"}", parse("<a>&#1;</a>", null));
    assertEquals("{\"a\":\"\"}", parse("<a>&#xD800;</a>", null));
    assertEquals("{\"a\":\"\\t\"}",
        parse("<a>&#9;</a>", "{\"trimValues\":false,\"htmlEntities\":true}"));
  }

  @Test
  void replacesTheEntitiesOfTheDoctype() {
    assertEquals("{\"a\":\"Jomo\"}",
        parse("<!DOCTYPE note [<!ENTITY nm \"Jomo\">]><a>&nm;</a>", null));
    assertEquals("{\"a\":{\"b\":\"v\",\"c\":\"w\"}}",
        parse("<!DOCTYPE a [<!ENTITY e \"v\"><!ENTITY f \"w\">]><a><b>&e;</b><c>&f;</c></a>",
            null));
  }

  @Test
  void skipsADoctypeEntityWhoseValueHoldsAnotherEntity() {
    assertEquals("{\"a\":\"&e;\"}",
        parse("<!DOCTYPE a [<!ENTITY e \"&amp;\">]><a>&e;</a>", null));
  }

  @Test
  void blocksADoctypeEntityWhoseValueIsUnsafe() {
    assertEquals("{\"a\":\"&e;\"}",
        parse("<!DOCTYPE a [<!ENTITY e \"<!--\">]><a>&e;</a>", null));
    assertEquals("{\"a\":\"&e;\"}",
        parse("<!DOCTYPE a [<!ENTITY e \"javascript:alert(1)\">]><a>&e;</a>", null));
  }

  @Test
  void refusesExternalAndParameterEntities() {
    JSError external = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e SYSTEM \"x\">]><a/>", null));
    assertEquals("External entities are not supported", external.getMessage());
    JSError parameter = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e %x;>]><a/>", null));
    assertEquals("Parameter entities are not supported", parameter.getMessage());
    JSError name = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY % e \"v\">]><a/>", null));
    assertEquals("Invalid entity name %", name.getMessage());
  }

  @Test
  void refusesMoreThanOneDoctype() {
    JSError error = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a><!DOCTYPE a><a/>", null));
    assertEquals("Multiple DOCTYPE declarations found.", error.getMessage());
  }

  @Test
  void refusesAnEntityNameThatIsNotAName() {
    JSError error = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY 1e \"v\">]><a/>", null));
    assertEquals("Invalid entity name 1e", error.getMessage());
  }

  @Test
  void refusesAnUnclosedDoctype() {
    JSError error = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e \"v\">", null));
    assertEquals("Unclosed DOCTYPE", error.getMessage());
  }

  @Test
  void enforcesTheEntityCountLimit() {
    JSError error = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e \"v\"><!ENTITY f \"w\">]><a/>",
            "{\"processEntities\":{\"maxEntityCount\":1}}"));
    assertEquals("Entity count (2) exceeds maximum allowed (1)", error.getMessage());
  }

  @Test
  void enforcesTheEntitySizeLimit() {
    JSError error = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e \"abcdef\">]><a/>",
            "{\"processEntities\":{\"maxEntitySize\":3}}"));
    assertEquals("Entity \"e\" size (6) exceeds maximum allowed size (3)", error.getMessage());
  }

  @Test
  void enforcesTheExpansionLimits() {
    JSError count = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e \"vvvv\">]><a>&e;&e;&e;</a>",
            "{\"processEntities\":{\"maxTotalExpansions\":2,\"appliesTo\":\"all\"}}"));
    assertEquals("[EntityReplacer] Entity expansion count limit exceeded: 3 > 2",
        count.getMessage());
    JSError length = assertThrows(JSError.class,
        () -> parse("<!DOCTYPE a [<!ENTITY e \"" + "v".repeat(40) + "\">]><a>&e;</a>",
            "{\"processEntities\":{\"maxExpandedLength\":5,\"appliesTo\":\"all\"}}"));
    assertEquals("[EntityReplacer] Expanded content length limit exceeded: 37 > 5",
        length.getMessage());
  }

  @Test
  void leavesEntitiesAloneWhenProcessingIsOff() {
    assertEquals("{\"a\":\"&amp;\"}", parse("<a>&amp;</a>", "{\"processEntities\":false}"));
    assertEquals("{\"a\":\"&amp;\"}",
        parse("<a>&amp;</a>", "{\"processEntities\":{\"enabled\":false}}"));
  }

  @Test
  void replacesOnlyTheEntitiesOfTheAllowedTags() {
    assertEquals("{\"a\":{\"b\":\"&\",\"c\":\"&amp;\"}}",
        parse("<a><b>&amp;</b><c>&amp;</c></a>",
            "{\"processEntities\":{\"allowedTags\":[\"b\"]}}"));
  }

  @Test
  void addsTheEntitiesTheCallerRegisters() {
    XMLParser parser = new XMLParser(null);
    parser.addEntity("x", "X");
    assertEquals("{\"a\":\"X\"}", JSJson.stringify(parser.parse("<a>&x;</a>", null), null, 0));
  }

  @Test
  void refusesAnEntityValueHoldingAnAmpersand() {
    XMLParser parser = new XMLParser(null);
    JSError error = assertThrows(JSError.class, () -> parser.addEntity("x", "&amp;"));
    assertEquals("Entity value can't have '&'", error.getMessage());
    JSError name = assertThrows(JSError.class, () -> parser.addEntity("x;", "X"));
    assertEquals("An entity must be set without '&' and ';'. Eg. use '#xD' for '&#xD;'",
        name.getMessage());
  }

  @Test
  void replacesTheEntitiesOfAnAttributeValue() {
    assertEquals("{\"a\":{\"@_b\":\"&<>\"}}",
        parse("<a b=\"&amp;&lt;&gt;\"/>", "{\"ignoreAttributes\":false}"));
  }
}
