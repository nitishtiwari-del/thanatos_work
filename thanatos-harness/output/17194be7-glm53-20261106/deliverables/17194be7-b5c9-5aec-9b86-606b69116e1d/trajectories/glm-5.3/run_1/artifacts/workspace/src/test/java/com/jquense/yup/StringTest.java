// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitRejection;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.regexp.JsRegExp;
import org.junit.jupiter.api.Test;

/** The tests of the string schema, ported from test/string.ts. */
class StringTest {

  @Test
  void castsTheValuesAStringAccepts() {
    StringSchema schema = Yup.string();
    assertEquals("5", schema.cast(5.0, null));
    assertEquals("3", schema.cast("3", null));
    assertEquals("", schema.cast("", null));
    assertEquals("true", schema.cast(Boolean.TRUE, null));
    assertEquals("false", schema.cast(Boolean.FALSE, null));
    assertEquals("0", schema.cast(0.0, null));
    assertEquals(JsNull.NULL, schema.nullable().cast(JsNull.NULL, null));
    // a value whose toString is itself
    assertEquals("hey", schema.cast(JsObject.of("toString", toStringFn()), null));
    assertThrows(RuntimeException.class, () -> schema.cast(JsNull.NULL, null));
    assertThrows(RuntimeException.class, () -> schema.cast(new JsObject(), null));
    assertThrows(RuntimeException.class, () -> schema.cast(new com.jquense.yup.js.JsArray(), null));
  }

  private static com.jquense.yup.js.JsFunction toStringFn() {
    return new com.jquense.yup.js.JsFunction("toString") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return "hey";
      }
    };
  }

  @Test
  void ensureCastsMissingValuesToTheEmptyString() {
    StringSchema schema = Yup.string().ensure();
    assertEquals("5", schema.cast(5.0, null));
    assertEquals("3", schema.cast("3", null));
    assertEquals("", schema.cast(JsNull.NULL, null));
    assertEquals("", schema.cast(null, null));
    StringSchema withDefault = (StringSchema) schema.default_(new Object[] {"foo"});
    assertEquals("", withDefault.cast(JsNull.NULL, null));
    assertEquals("foo", withDefault.cast(null, null));
  }

  @Test
  void trims() {
    assertEquals("3", Yup.string().trim(null).cast(" 3  ", null));
  }

  @Test
  void transformsToLowerCase() {
    assertEquals("hello john", Yup.string().lowercase(null).cast("HellO JohN", null));
  }

  @Test
  void transformsToUpperCase() {
    assertEquals("HELLO JOHN", Yup.string().uppercase(null).cast("HellO JohN", null));
  }

  @Test
  void handlesNulls() {
    StringSchema inst =
        ((StringSchema) Yup.string().nullable()).trim(null).lowercase(null).uppercase(null);
    assertEquals(JsNull.NULL, inst.cast(JsNull.NULL, null));
  }

  @Test
  void handlesDefault() {
    Schema inst =
        (Schema) ((Schema) Yup.string().default_(new Object[] {"my_value"})).required(null);
    assertEquals("my_value", inst.getDefault(null));
  }

  @Test
  void typeChecks() {
    StringSchema inst = Yup.string();
    assertEquals(true, inst.isType("5"));
    assertEquals(false, inst.isType(Boolean.FALSE));
    assertEquals(false, inst.isType(JsNull.NULL));
    assertEquals(true, inst.nullable().isType(JsNull.NULL));
  }

  @Test
  void validatesCorrectly() {
    Schema inst = Yup.string().required(null).min(4.0, null).strict();
    assertEquals(Boolean.FALSE, await(Yup.string().strict().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(Yup.string().strict().nullable().isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(inst.isValid("hello", null)));
    assertEquals(Boolean.FALSE, await(inst.isValid("hel", null)));
    ValidationError err = awaitRejection(inst.validate("", null));
    assertFalse(err.errors().isEmpty());
    assertTrue(err.errors().get(0) instanceof String);
  }

  @Test
  void handlesNotRequiredCorrectly() {
    Schema v = Yup.string().required(null).notRequired();
    assertEquals(Boolean.TRUE, await(v.isValid(null, null)));
    assertEquals(Boolean.TRUE, await(v.isValid("", null)));
  }

  @Test
  void checksMatchesCorrectly() {
    Schema v = Yup.string().matches(new JsRegExp("(hi|bye)", ""), "A message");
    assertEquals(Boolean.TRUE, await(v.isValid("hi", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("nope", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("bye", null)));
  }

  @Test
  void checksMatchesCorrectlyWithGlobalAndStickyFlags() {
    Schema v = Yup.string().matches(new JsRegExp("hi", "gy"), null);
    assertEquals(Boolean.TRUE, await(v.isValid("hi", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("hi", null)));
  }

  @Test
  void matchesIncludesEmptyStrings() {
    Schema v = Yup.string().matches(new JsRegExp("(hi|bye)", ""), null);
    assertEquals(Boolean.FALSE, await(v.isValid("", null)));
  }

  @Test
  void matchesExcludesEmptyStrings() {
    Schema v =
        Yup.string().matches(new JsRegExp("(hi|bye)", ""), optionsOf("excludeEmptyString", Boolean.TRUE));
    assertEquals(Boolean.TRUE, await(v.isValid("", null)));
  }

  @Test
  void emailExcludesEmptyStrings() {
    Schema v = Yup.string().email(null);
    assertEquals(Boolean.TRUE, await(v.isValid("", null)));
  }

  @Test
  void checksMinCorrectly() {
    Schema v = Yup.string().min(5.0, null);
    ObjectSchema obj =
        Yup.object(null)
            .shape(
                optionsOf(
                    "len", Yup.number(),
                    "name", Yup.string().min(Yup.ref("len", null), null)),
                null);
    assertEquals(Boolean.TRUE, await(v.isValid("hiiofff", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("big", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("noffasfasfasf saf", null)));
    assertEquals(Boolean.FALSE, await(v.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(v.nullable().isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.FALSE, await(obj.isValid(optionsOf("len", 10.0, "name", "john"), null)));
  }

  @Test
  void checksMaxCorrectly() {
    Schema v = Yup.string().max(5.0, null);
    ObjectSchema obj =
        Yup.object(null)
            .shape(
                optionsOf(
                    "len", Yup.number(),
                    "name", Yup.string().max(Yup.ref("len", null), null)),
                null);
    assertEquals(Boolean.TRUE, await(v.isValid("adgf", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("bigdfdsfsdf", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("no", null)));
    assertEquals(Boolean.FALSE, await(v.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(v.nullable().isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.FALSE, await(obj.isValid(optionsOf("len", 3.0, "name", "john"), null)));
  }

  @Test
  void checksLengthCorrectly() {
    Schema v = Yup.string().length(5.0, null);
    ObjectSchema obj =
        Yup.object(null)
            .shape(
                optionsOf(
                    "len", Yup.number(),
                    "name", Yup.string().length(Yup.ref("len", null), null)),
                null);
    assertEquals(Boolean.TRUE, await(v.isValid("exact", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("sml", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("biiiig", null)));
    assertEquals(Boolean.FALSE, await(v.isValid(JsNull.NULL, null)));
    assertEquals(Boolean.TRUE, await(v.nullable().isValid(JsNull.NULL, null)));
    assertEquals(
        Boolean.FALSE, await(obj.isValid(optionsOf("len", 5.0, "name", "foo"), null)));
  }

  @Test
  void checksUrlCorrectly() {
    Schema v = Yup.string().url(null);
    assertEquals(Boolean.TRUE, await(v.isValid("//www.github.com/", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("https://www.github.com/", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("this is not a url", null)));
  }

  @Test
  void checksUuidCorrectly() {
    Schema v = Yup.string().uuid(null);
    assertEquals(Boolean.TRUE, await(v.isValid("0c40428c-d88d-4ff0-a5dc-a6755cb4f4d1", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("42c4a747-3e3e-42be-af30-469cfb9c1913", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("42c4a747-3e3e-42be-af30-469cfb9c1913".replace("be", "zz"), null)));
    assertEquals(Boolean.FALSE, await(v.isValid("this is not a uuid", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("", null)));
  }

  @Test
  void checksDatetimeCorrectly() {
    Schema v = Yup.string().datetime(null);
    assertEquals(Boolean.TRUE, await(v.isValid("2023-01-09T12:34:56Z", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("1977-00-28T12:34:56.0Z", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("1900-10-29T12:34:56.00Z", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("1000-11-30T12:34:56.000Z", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("4444-12-31T12:34:56.0000Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2010-04-10T14:06:14+00:00", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2000-07-11T21:06:14+07:00", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("1999-08-16T07:06:14-07:00", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("this is not a datetime", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-08-16T12:34:56", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-08-1612:34:56Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("1970-01-01 00:00:00Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("1970-01-01T00:00:00,000Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("1970-01-01T0000", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("1970-01-01T00:00.000", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56.Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-08-16", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("1970-as-df", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("19700101", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("197001", null)));
  }

  @Test
  void supportsDatetimeAllowOffset() {
    Schema v = Yup.string().datetime(optionsOf("allowOffset", Boolean.TRUE));
    assertEquals(Boolean.TRUE, await(v.isValid("2023-01-09T12:34:56Z", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("2010-04-10T14:06:14+00:00", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("2000-07-11T21:06:14+07:00", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("1999-08-16T07:06:14-07:00", null)));
    assertEquals(Boolean.TRUE, await(v.isValid("1970-01-01T00:00:00+0630", null)));
  }

  @Test
  void supportsDatetimePrecision() {
    Schema v = Yup.string().datetime(optionsOf("precision", 4.0));
    assertEquals(Boolean.TRUE, await(v.isValid("2023-01-09T12:34:56.0000Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56.00000Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56.000Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56.00Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56.0Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56.Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2023-01-09T12:34:56Z", null)));
    assertEquals(Boolean.FALSE, await(v.isValid("2010-04-10T14:06:14.0000+00:00", null)));
  }

  @Test
  void usesTheDefaultLocaleStringOnDatetimeErrors() {
    Schema v = Yup.string().datetime(null);
    assertEquals("this must be a valid ISO date-time", errorString(v, "asdf"));
  }

  @Test
  void usesTheAllowOffsetLocaleStringWhenTheOffsetCausedTheError() {
    Schema v = Yup.string().datetime(null);
    assertEquals(
        "this must be a valid ISO date-time with UTC \"Z\" timezone",
        errorString(v, "2010-04-10T14:06:14+00:00"));
  }

  @Test
  void usesThePrecisionLocaleStringWhenThePrecisionCausedTheError() {
    Schema v = Yup.string().datetime(optionsOf("precision", 2.0));
    assertEquals(
        "this must be a valid ISO date-time with a sub-second precision of exactly 2 digits",
        errorString(v, "2023-01-09T12:34:56Z"));
  }

  @Test
  void prefersTheMessageOptionOverAllDefaultErrorMessages() {
    Schema v = Yup.string().datetime(optionsOf("message", "hello"));
    assertEquals("hello", errorString(v, "asdf"));
    assertEquals("hello", errorString(v, "2010-04-10T14:06:14+00:00"));
    Schema precise = Yup.string().datetime(optionsOf("message", "hello", "precision", 2.0));
    assertEquals("hello", errorString(precise, "2023-01-09T12:34:56Z"));
  }

  /** The first message of the error a synchronous validation throws. */
  private static String errorString(Schema schema, Object value) {
    try {
      schema.validateSync(value, null);
    } catch (ValidationError err) {
      return String.valueOf(err.errors().get(0));
    }
    throw new AssertionError("the validation should have thrown");
  }

  @Test
  void validatesTransforms() {
    assertEquals(Boolean.TRUE, await(Yup.string().trim(null).isValid(" 3  ", null)));
    assertEquals(Boolean.TRUE, await(Yup.string().lowercase(null).isValid("HellO JohN", null)));
    assertEquals(Boolean.TRUE, await(Yup.string().uppercase(null).isValid("HellO JohN", null)));
    assertEquals(
        Boolean.FALSE,
        await(Yup.string().trim(null).isValid(" 3  ", optionsOf("strict", Boolean.TRUE))));
    assertEquals(
        Boolean.FALSE,
        await(Yup.string().lowercase(null).isValid("HellO JohN", optionsOf("strict", Boolean.TRUE))));
    assertEquals(
        Boolean.FALSE,
        await(Yup.string().uppercase(null).isValid("HellO JohN", optionsOf("strict", Boolean.TRUE))));
  }
}
