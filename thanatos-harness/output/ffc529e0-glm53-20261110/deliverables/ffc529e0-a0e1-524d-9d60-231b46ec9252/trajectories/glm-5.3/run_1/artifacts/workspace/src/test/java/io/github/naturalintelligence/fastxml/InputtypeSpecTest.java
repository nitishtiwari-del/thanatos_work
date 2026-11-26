// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/inputType_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsBytes;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;
import org.junit.jupiter.api.Test;

/** The tests of spec/inputType_spec.js, ported one by one. */
class InputtypeSpecTest {

  private static final String CAFE_XML = "<root>caf\u00e9 \ud83e\uddea</root>";

  private static byte[] utf8(String text) {
    return text.getBytes(StandardCharsets.UTF_8);
  }

  @Test
  void shouldDecodeUtf8Uint8ArrayInput() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(JsBytes.of(utf8(CAFE_XML)), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": \"caf\\u00e9 \\ud83e\\uddea\"}")));
  }

  @Test
  void shouldDecodeOnlyTheSelectedUint8ArrayView() {
    byte[] bytes = utf8("junk<root>value</root>junk");
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(
        JsBytes.of(Arrays.copyOfRange(bytes, 4, bytes.length - 4)), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": \"value\"}")));
  }

  @Test
  void shouldPreserveUtf8BomOffsetsInCapturedMetadata() {
    String xmlData = "\uFEFF<root>value</root>";
    XMLParser parser = new XMLParser(Spec.json(
        "{\"preserveOrder\": true, \"captureMetaData\": true}"));
    JsValue result = parser.parse(JsBytes.of(utf8(xmlData)), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, parser.parse(JsValue.of(xmlData), JsValue.UNDEFINED)));
    JsValue metadata = result.asArray().at(0).asObject().getXmlMetadata();
    assertTrue(Spec.equal(metadata, Spec.json(
        "{\"startIndex\": 1, \"endIndex\": " + xmlData.length() + "}")));
  }

  @Test
  void shouldValidateDecodedUint8ArrayInput() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(JsBytes.of(utf8("<root>value</root>")), JsValue.TRUE);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": \"value\"}")));
  }

  @Test
  void shouldRejectInvalidXmlInUint8ArrayInputDuringValidation() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsError error = assertThrows(JsError.class, () -> parser.parse(
        JsBytes.of(utf8("<root>value</other>")), JsValue.TRUE));
    assertTrue(error.getMessageText().matches("Expected closing tag.*"),
        error.getMessageText());
  }

  @Test
  void shouldPreserveNodeOrderForUint8ArrayInput() {
    String xmlData = "<root><a>1</a><b>2</b><a>3</a></root>";
    XMLParser parser = new XMLParser(Spec.json("{\"preserveOrder\": true}"));
    JsValue result = parser.parse(JsBytes.of(utf8(xmlData)), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, parser.parse(JsValue.of(xmlData), JsValue.UNDEFINED)));
  }

  @Test
  void shouldParseUtf8BufferInput() {
    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(JsBytes.of(utf8(CAFE_XML)), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"root\": \"caf\\u00e9 \\ud83e\\uddea\"}")));
  }

  @Test
  void shouldParseWhenBufferIsGivenAsInput() throws Exception {
    Path sample = Path.of("spec", "assets", "mini-sample.xml");
    byte[] xmlData = Files.readAllBytes(sample);

    XMLParser parser = new XMLParser(JsValue.UNDEFINED);
    JsValue result = parser.parse(JsBytes.of(xmlData), JsValue.UNDEFINED);
    assertTrue(Spec.equal(result, Spec.json("{\"?xml\": \"\", \"any_name\": {\"person\": ["
        + "{\"phone\": [122233344550, 122233344551], \"name\": \"Jack\", \"age\": 33,"
        + " \"emptyNode\": \"\", \"booleanNode\": [false, true], \"selfclosing\": \"\"},"
        + "{\"phone\": [122233344553, 122233344554], \"name\": \"Boris\"}]}}")));
  }
}
