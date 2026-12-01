// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/large_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import org.junit.jupiter.api.Test;

/** The test of spec/large_spec.js: the validation of the big XML asset. */
class LargeSpecTest {

  @Test
  void shouldValidateBigXmlFile() throws Exception {
    String xmlData = Files.readString(Path.of("spec", "assets", "large.xml"),
        StandardCharsets.UTF_8);
    assertTrue(Spec.is(XMLValidator.validate(xmlData, JsValue.UNDEFINED), true));
  }
}
