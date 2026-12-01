// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Ported from spec/validator_utf8_with_BOM_spec.js.

package io.github.naturalintelligence.fastxml;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;
import org.junit.jupiter.api.Test;

/** The tests of spec/validator_utf8_with_BOM_spec.js, ported one by one. */
class ValidatorUtf8WithBomSpecTest {

  @Test
  void shouldValidateXmlStringWithCyrillicCharacters() {
    JsValue result = XMLValidator.validate("\ufeff<?xml version=\"1.0\" encoding=\"utf-8\" ?><\u041a\u043e\u0440\u043d\u0435\u0432\u0430\u044f\u0417\u0430\u043f\u0438\u0441\u044c><\u0422\u044d\u0433>\u0417\u043d\u0430\u0447\u0435\u043d\u0438\u0435Value53456</\u0422\u044d\u0433></\u041a\u043e\u0440\u043d\u0435\u0432\u0430\u044f\u0417\u0430\u043f\u0438\u0441\u044c>", JsValue.UNDEFINED);
    assertTrue(Spec.is(result, true));
  }
}
