// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's test/string.ts: the string schema's casts, transforms and built-in tests.
package com.jquense.yup;

import static com.jquense.yup.TestValues.arr;
import static com.jquense.yup.TestValues.assertValue;
import static com.jquense.yup.TestValues.cast;
import static com.jquense.yup.TestValues.castFails;
import static com.jquense.yup.TestValues.message;
import static com.jquense.yup.TestValues.messages;
import static com.jquense.yup.TestValues.num;
import static com.jquense.yup.TestValues.obj;
import static com.jquense.yup.TestValues.valid;
import static com.jquense.yup.TestValues.validateInvalid;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Undefined;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the string schema: the casts, the case and trim transforms, and the built-in tests. */
class StringSchemaTest {
  @Test
  void castsTheValuesToStrings() {
    StringSchema schema = new StringSchema();
    assertEquals("5", cast(schema, num(5)));
    assertEquals("3", cast(schema, "3"));
    assertEquals("", cast(schema, ""));
    assertEquals("true", cast(schema, Boolean.TRUE));
    assertEquals("false", cast(schema, Boolean.FALSE));
    assertEquals("0", cast(schema, num(0)));
    assertValue(null, cast(schema.nullable(Undefined.VALUE), null));
    // a value whose own toString member returns a string casts to that string
    JsObject withToString = obj();
    withToString.set("toString", JsFunction.named("toString", (self, args) -> "hey"));
    assertEquals("hey", cast(schema, withToString));
    castFails(schema, null);
    castFails(schema, obj());
    castFails(schema, arr());
  }

  @Test
  void ensureCastsMissingValuesToEmptyStrings() {
    StringSchema schema = new StringSchema().ensure();
    assertEquals("5", cast(schema, num(5)));
    assertEquals("3", cast(schema, "3"));
    assertEquals("", cast(schema, null));
    assertEquals("", cast(schema, Undefined.VALUE));
    assertEquals("", cast(schema.default$("foo"), null));
    assertEquals("foo", cast(schema.default$("foo"), Undefined.VALUE));
  }

  @Test
  void trimsTheValue() {
    assertEquals("3", cast(new StringSchema().trim(Undefined.VALUE), " 3  "));
  }

  @Test
  void lowercasesTheValue() {
    assertEquals("hello john", cast(new StringSchema().lowercase(Undefined.VALUE), "HellO JohN"));
  }

  @Test
  void uppercasesTheValue() {
    assertEquals("HELLO JOHN", cast(new StringSchema().uppercase(Undefined.VALUE), "HellO JohN"));
  }

  @Test
  void handlesNullsWithTheTransforms() {
    StringSchema schema = new StringSchema().nullable(Undefined.VALUE).trim(Undefined.VALUE)
        .lowercase(Undefined.VALUE);
    schema = schema.uppercase(Undefined.VALUE);
    assertValue(null, cast(schema, null));
  }

  @Test
  void handlesTheDefault() {
    assertEquals("my_value",
        new StringSchema().default$("my_value").required(Undefined.VALUE).getDefault(null));
  }

  @Test
  void typeChecks() {
    StringSchema inst = new StringSchema();
    assertTrue(inst.isType("5"));
    assertTrue(inst.isType(Boolean.FALSE) == false);
    assertFalse(inst.isType(null));
    assertTrue(inst.nullable(Undefined.VALUE).isType(null));
  }

  @Test
  void validates() {
    StringSchema inst = new StringSchema().required(Undefined.VALUE)
        .min(num(4), Undefined.VALUE).strict(Undefined.VALUE);
    assertFalse(valid(new StringSchema().strict(Undefined.VALUE), null));
    assertTrue(valid(new StringSchema().strict(Undefined.VALUE).nullable(Undefined.VALUE), null));
    assertTrue(valid(inst, "hello"));
    assertFalse(valid(inst, "hel"));
    // validate('') rejects with a ValidationError whose single message is a string
    ValidationError error = validateInvalid(inst, "");
    List<Object> errorMessages = messages(error);
    assertEquals(1, errorMessages.size());
    assertTrue(errorMessages.get(0) instanceof String, "message: " + message(error));
  }

  @Test
  void notRequiredAcceptsUndefinedAndEmpty() {
    StringSchema v = new StringSchema().required(Undefined.VALUE).notRequired();
    assertTrue(valid(v, Undefined.VALUE));
    assertTrue(valid(v, ""));
  }

  @Test
  void checksMatches() {
    StringSchema v = new StringSchema().matches(JsRegExp.create("(hi|bye)", null), "A message");
    assertTrue(valid(v, "hi"));
    assertFalse(valid(v, "nope"));
    assertTrue(valid(v, "bye"));
  }

  @Test
  void checksMatchesWithGlobalAndStickyFlags() {
    StringSchema v = new StringSchema().matches(JsRegExp.create("hi", "gy"), Undefined.VALUE);
    assertTrue(valid(v, "hi"));
    // the second validation shows the sticky flag does not advance the pattern's index between tests
    assertTrue(valid(v, "hi"));
  }

  @Test
  void matchesIncludesEmptyStrings() {
    StringSchema v = new StringSchema().matches(JsRegExp.create("(hi|bye)", null), Undefined.VALUE);
    assertFalse(valid(v, ""));
  }

  @Test
  void matchesExcludesEmptyStringsWhenTold() {
    StringSchema v = new StringSchema().matches(JsRegExp.create("(hi|bye)", null),
        JsObject.of("excludeEmptyString", Boolean.TRUE));
    assertTrue(valid(v, ""));
  }

  @Test
  void emailExcludesEmptyStrings() {
    StringSchema v = new StringSchema().email(Undefined.VALUE);
    assertTrue(valid(v, ""));
    assertTrue(valid(v, "me@example.com"));
    assertFalse(valid(v, "not-an-email"));
  }

  @Test
  void checksMin() {
    StringSchema v = new StringSchema().min(num(5), Undefined.VALUE);
    ObjectSchema withRef = new ObjectSchema(obj(
        "len", new NumberSchema(),
        "name", new StringSchema().min(new Reference("len", Undefined.VALUE), Undefined.VALUE)));
    assertTrue(valid(v, "hiiofff"));
    assertFalse(valid(v, "big"));
    assertTrue(valid(v, "noffasfasfasf saf"));
    assertFalse(valid(v, null));
    assertTrue(valid(v.nullable(Undefined.VALUE), null));
    assertFalse(valid(withRef, obj("len", num(10), "name", "john")));
  }

  @Test
  void checksMax() {
    StringSchema v = new StringSchema().max(num(5), Undefined.VALUE);
    ObjectSchema withRef = new ObjectSchema(obj(
        "len", new NumberSchema(),
        "name", new StringSchema().max(new Reference("len", Undefined.VALUE), Undefined.VALUE)));
    assertTrue(valid(v, "adgf"));
    assertFalse(valid(v, "bigdfdsfsdf"));
    assertTrue(valid(v, "no"));
    assertFalse(valid(v, null));
    assertTrue(valid(v.nullable(Undefined.VALUE), null));
    assertFalse(valid(withRef, obj("len", num(3), "name", "john")));
  }

  @Test
  void checksLength() {
    StringSchema v = new StringSchema().length(num(5), Undefined.VALUE);
    ObjectSchema withRef = new ObjectSchema(obj(
        "len", new NumberSchema(),
        "name", new StringSchema().length(new Reference("len", Undefined.VALUE), Undefined.VALUE)));
    assertTrue(valid(v, "exact"));
    assertFalse(valid(v, "sml"));
    assertFalse(valid(v, "biiiig"));
    assertFalse(valid(v, null));
    assertTrue(valid(v.nullable(Undefined.VALUE), null));
    assertFalse(valid(withRef, obj("len", num(5), "name", "foo")));
  }

  @Test
  void checksUrls() {
    StringSchema v = new StringSchema().url(Undefined.VALUE);
    assertTrue(valid(v, "//www.github.com/"));
    assertTrue(valid(v, "https://www.github.com/"));
    assertFalse(valid(v, "this is not a url"));
  }

  @Test
  void checksUuids() {
    StringSchema v = new StringSchema().uuid(Undefined.VALUE);
    assertTrue(valid(v, "0c40428c-d88d-4ff0-a5dc-a6755cb4f4d1"));
    assertTrue(valid(v, "42c4a747-3e3e-42be-af30-469cfb9c1913"));
    assertFalse(valid(v, "42c4a747-3e3e-zzzz-af30-469cfb9c1913"));
    assertFalse(valid(v, "this is not a uuid"));
    assertFalse(valid(v, ""));
  }

  @Test
  void checksDatetimes() {
    StringSchema v = new StringSchema().datetime(Undefined.VALUE);
    assertTrue(valid(v, "2023-01-09T12:34:56Z"));
    assertTrue(valid(v, "1977-00-28T12:34:56.0Z"));
    assertTrue(valid(v, "1900-10-29T12:34:56.00Z"));
    assertTrue(valid(v, "1000-11-30T12:34:56.000Z"));
    assertTrue(valid(v, "4444-12-31T12:34:56.0000Z"));
    // a time zone offset is not allowed by default
    assertFalse(valid(v, "2010-04-10T14:06:14+00:00"));
    assertFalse(valid(v, "2000-07-11T21:06:14+07:00"));
    assertFalse(valid(v, "1999-08-16T07:06:14-07:00"));
    assertFalse(valid(v, "this is not a datetime"));
    assertFalse(valid(v, "2023-08-16T12:34:56"));
    assertFalse(valid(v, "2023-08-1612:34:56Z"));
    assertFalse(valid(v, "1970-01-01 00:00:00Z"));
    assertFalse(valid(v, "1970-01-01T00:00:00,000Z"));
    assertFalse(valid(v, "1970-01-01T0000"));
    assertFalse(valid(v, "1970-01-01T00:00.000"));
    assertFalse(valid(v, "2023-01-09T12:34:56.Z"));
    assertFalse(valid(v, "2023-08-16"));
    assertFalse(valid(v, "1970-as-df"));
    assertFalse(valid(v, "19700101"));
    assertFalse(valid(v, "197001"));
  }

  @Test
  void supportsTheDatetimeAllowOffsetOption() {
    StringSchema v = new StringSchema().datetime(JsObject.of("allowOffset", Boolean.TRUE));
    assertTrue(valid(v, "2023-01-09T12:34:56Z"));
    assertTrue(valid(v, "2010-04-10T14:06:14+00:00"));
    assertTrue(valid(v, "2000-07-11T21:06:14+07:00"));
    assertTrue(valid(v, "1999-08-16T07:06:14-07:00"));
    assertTrue(valid(v, "1970-01-01T00:00:00+0630"));
  }

  @Test
  void supportsTheDatetimePrecisionOption() {
    StringSchema v = new StringSchema().datetime(JsObject.of("precision", num(4)));
    assertTrue(valid(v, "2023-01-09T12:34:56.0000Z"));
    assertFalse(valid(v, "2023-01-09T12:34:56.00000Z"));
    assertFalse(valid(v, "2023-01-09T12:34:56.000Z"));
    assertFalse(valid(v, "2023-01-09T12:34:56.00Z"));
    assertFalse(valid(v, "2023-01-09T12:34:56.0Z"));
    assertFalse(valid(v, "2023-01-09T12:34:56.Z"));
    assertFalse(valid(v, "2023-01-09T12:34:56Z"));
    assertFalse(valid(v, "2010-04-10T14:06:14.0000+00:00"));
  }

  @Test
  void datetimeUsesTheDefaultLocaleStringOnError() {
    StringSchema v = new StringSchema().datetime(Undefined.VALUE);
    assertEquals("this must be a valid ISO date-time", firstMessage(v, "asdf"));
  }

  @Test
  void datetimeUsesTheAllowOffsetLocaleStringWhenTheOffsetCausedTheError() {
    StringSchema v = new StringSchema().datetime(Undefined.VALUE);
    assertEquals("this must be a valid ISO date-time with UTC \"Z\" timezone",
        firstMessage(v, "2010-04-10T14:06:14+00:00"));
  }

  @Test
  void datetimeUsesThePrecisionLocaleStringWhenThePrecisionCausedTheError() {
    StringSchema v = new StringSchema().datetime(JsObject.of("precision", num(2)));
    assertEquals("this must be a valid ISO date-time with a sub-second precision of exactly 2 digits",
        firstMessage(v, "2023-01-09T12:34:56Z"));
  }

  @Test
  void datetimePrefersOptionsMessageOverAllDefaultErrorMessages() {
    StringSchema v = new StringSchema().datetime(JsObject.of("message", "hello"));
    assertEquals("hello", firstMessage(v, "asdf"));
    assertEquals("hello", firstMessage(v, "2010-04-10T14:06:14+00:00"));
    StringSchema withPrecision =
        new StringSchema().datetime(JsObject.of("message", "hello", "precision", num(2)));
    assertEquals("hello", firstMessage(withPrecision, "2023-01-09T12:34:56Z"));
  }

  @Test
  void validatesTransforms() {
    assertTrue(valid(new StringSchema().trim(Undefined.VALUE), " 3  "));
    assertTrue(valid(new StringSchema().lowercase(Undefined.VALUE), "HellO JohN"));
    assertTrue(valid(new StringSchema().uppercase(Undefined.VALUE), "HellO JohN"));
    // in strict mode no transform runs, so the trim test sees the padded value
    assertFalse(valid(new StringSchema().trim(Undefined.VALUE), " 3  ",
        optionsWith("strict", Boolean.TRUE)));
    assertFalse(valid(new StringSchema().lowercase(Undefined.VALUE), "HellO JohN",
        optionsWith("strict", Boolean.TRUE)));
    assertFalse(valid(new StringSchema().uppercase(Undefined.VALUE), "HellO JohN",
        optionsWith("strict", Boolean.TRUE)));
  }

  /** The first message of the ValidationError the synchronous validation throws for a value. */
  private static String firstMessage(StringSchema schema, Object value) {
    ValidationError error = TestValues.validateSyncInvalid(schema, value);
    assertEquals(1, messages(error).size());
    return message(error);
  }

  /** Options with one member set, the strict flag of the validations. */
  private static Types.InternalOptions optionsWith(String name, Object value) {
    Types.InternalOptions options = new Types.InternalOptions();
    options.strict = value;
    return options;
  }
}
