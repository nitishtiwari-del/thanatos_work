// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/x_cyrillic_2j_str_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import org.junit.jupiter.api.Test;

/** The tests of spec/x_cyrillic_2j_str_spec.js, ported one by one. */
class XCyrillic2JStrSpecTest {

  @Test
  void shouldParseXMLWithCyrillicCharactersToJSONString() {
    XMLParser parser = new XMLParser(Spec.json("{\"attributeNamePrefix\": \"@_\"}"));
    JsValue result = parser.parse(Spec.json("\"<\\u041a\\u043e\\u0440\\u043d\\u0435\\u0432\\u0430\\u044f\\u0417\\u0430\\u043f\\u0438\\u0441\\u044c><\\u0422\\u044d\\u0433>\\u0417\\u043d\\u0430\\u0447\\u0435\\u043d\\u0438\\u0435Value53456</\\u0422\\u044d\\u0433></\\u041a\\u043e\\u0440\\u043d\\u0435\\u0432\\u0430\\u044f\\u0417\\u0430\\u043f\\u0438\\u0441\\u044c>\""), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"\\u041a\\u043e\\u0440\\u043d\\u0435\\u0432\\u0430\\u044f\\u0417\\u0430\\u043f\\u0438\\u0441\\u044c\": {\"\\u0422\\u044d\\u0433\": \"\\u0417\\u043d\\u0430\\u0447\\u0435\\u043d\\u0438\\u0435Value53456\"}}")));
  }
}
