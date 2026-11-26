// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsNull;
import org.junit.jupiter.api.Test;

/** The tests of the validation error, ported from test/ValidationError.ts. */
class ValidationErrorTest {

  @Test
  void insertsTheParamsIntoTheMessage() {
    Object str = ValidationError.formatError("Some message ${param}", optionsOf("param", "here"));
    assertTrue(String.valueOf(str).contains("here"), String.valueOf(str));
  }

  @Test
  void autoIncludesALabelOrPathParamAsThePathParam() {
    Object str = ValidationError.formatError("${path} goes here", optionsOf("label", "label"));
    assertTrue(String.valueOf(str).contains("label"), String.valueOf(str));
  }

  @Test
  void usesThisWhenNeitherALabelNorAPathParamIsProvided() {
    Object str = ValidationError.formatError("${path} goes here", new com.jquense.yup.js.JsObject());
    assertTrue(String.valueOf(str).contains("this"), String.valueOf(str));
  }

  @Test
  void includesUndefinedInTheMessageWhenItIsProvidedAsAParam() {
    Object str = ValidationError.formatError("${path} value is ${min}", optionsOf("min", null));
    assertTrue(String.valueOf(str).contains("undefined"), String.valueOf(str));
  }

  @Test
  void includesNullInTheMessageWhenItIsProvidedAsAParam() {
    Object str = ValidationError.formatError("${path} value is ${min}", optionsOf("min", JsNull.NULL));
    assertTrue(String.valueOf(str).contains("null"), String.valueOf(str));
  }

  @Test
  void includesNaNInTheMessageWhenItIsProvidedAsAParam() {
    Object str = ValidationError.formatError("${path} value is ${min}", optionsOf("min", Double.NaN));
    assertTrue(String.valueOf(str).contains("NaN"), String.valueOf(str));
  }

  @Test
  void includesZeroInTheMessageWhenItIsProvidedAsAParam() {
    Object str = ValidationError.formatError("${path} value is ${min}", optionsOf("min", 0.0));
    assertTrue(String.valueOf(str).contains("0"), String.valueOf(str));
  }

  @Test
  void disablesStacks() {
    Object disabled = ValidationError.create("error", 1.0, "field", "type", Boolean.TRUE);
    assertEquals("NoStack", disabled.getClass().getSimpleName());
    assertTrue(disabled instanceof ValidationError.NoStack);
    assertTrue(ValidationError.isError(disabled));
  }
}
