// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/ValidationError.ts: the messages formatError builds from the parameters.
package com.jquense.yup;

import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.Undefined;
import org.junit.jupiter.api.Test;

/** The tests of the validation error: the message interpolation and the stackless variant. */
class ValidationErrorTest {
  /** formatError's message, which the strings the tests give it answer as strings. */
  private static String format(Object message, Object params) {
    Object formatted = ValidationError.formatError(message, params);
    assertTrue(formatted instanceof String, () -> "formatError answered " + formatted);
    return (String) formatted;
  }

  @Test
  void insertsTheParamsIntoTheMessage() {
    String str = format("Some message ${param}", obj("param", "here"));
    assertTrue(str.contains("here"), str);
  }

  @Test
  void autoIncludesAParamNamedLabelOrPathAsThePathParam() {
    String str = format("${path} goes here", obj("label", "label"));
    assertTrue(str.contains("label"), str);
  }

  @Test
  void usesThisWhenNeitherALabelNorAPathIsGiven() {
    String str = format("${path} goes here", obj());
    assertTrue(str.contains("this"), str);
  }

  @Test
  void printsUndefinedInTheMessage() {
    String str = format("${path} value is ${min}", obj("min", Undefined.VALUE));
    assertTrue(str.contains("undefined"), str);
  }

  @Test
  void printsNullInTheMessage() {
    String str = format("${path} value is ${min}", obj("min", null));
    assertTrue(str.contains("null"), str);
  }

  @Test
  void printsNaNInTheMessage() {
    String str = format("${path} value is ${min}", obj("min", num(Double.NaN)));
    assertTrue(str.contains("NaN"), str);
  }

  @Test
  void printsZeroInTheMessage() {
    String str = format("${path} value is ${min}", obj("min", num(0)));
    assertTrue(str.contains("0"), str);
  }

  @Test
  void disablesTheStacks() {
    ValidationError disabled = ValidationError.of("error", num(1), "field", "type", Boolean.TRUE);
    // the original's constructor.name: the stackless variant the library builds for a stackless schema
    assertTrue(disabled.isStackless());
    assertTrue(com.jquense.yup.js.Js.objectTag(disabled).equals("[object Error]"));
  }
}
