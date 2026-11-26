// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import static com.jquense.yup.TestSupport.assertSameValue;
import static com.jquense.yup.TestSupport.await;
import static com.jquense.yup.TestSupport.awaitReason;
import static com.jquense.yup.TestSupport.branch;
import static com.jquense.yup.TestSupport.isOf;
import static com.jquense.yup.TestSupport.optionsOf;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Promise;
import org.junit.jupiter.api.Test;

/** The tests of the standard-schema interface, ported from test/standardSchema.ts. */
class StandardSchemaTest {

  /** The `~standard` props of a schema, whichever kind it is. */
  private static JsObject propsOf(Object schema) {
    return schema instanceof Schema s
        ? s.standardProps()
        : ((Lazy) schema).standardProps();
  }

  /** The `~standard.validate(value)` result, after the runtime's jobs settled. */
  private static JsObject standardValidate(Object schema, Object value) {
    JsObject props = propsOf(schema);
    JsFunction validate = (JsFunction) props.get("validate");
    return (JsObject) await((Promise) validate.call(schema, new Object[] {value}));
  }

  /** The validation error the schema's main API throws for a value, or null when it validates. */
  private static ValidationError mainErrorOf(Object schema, Object value) {
    try {
      Promise promise =
          schema instanceof Schema s
              ? s.validate(value, optionsOf("abortEarly", Boolean.FALSE))
              : ((Lazy) schema).validate(value, optionsOf("abortEarly", Boolean.FALSE));
      await(promise);
      return null;
    } catch (ValidationError err) {
      return err;
    }
  }

  /** The standard result and the error the main API throws, as the original's helper compares them. */
  private static JsObject consistency(Object schema, Object value) {
    JsObject standard = standardValidate(schema, value);
    ValidationError error = mainErrorOf(schema, value);
    JsObject out = new JsObject();
    out.set("standard", standard);
    out.set("main", error);

    // the issues and the inner errors carry the same messages, in the same number
    JsArray issues = (JsArray) standard.get("issues");
    assertEquals(error.inner().size(), issues == null ? 0 : issues.size());
    java.util.List<String> standardMessages = new java.util.ArrayList<>();
    java.util.List<String> mainMessages = new java.util.ArrayList<>();
    if (issues != null) {
      for (Object issue : issues.elements()) {
        standardMessages.add(String.valueOf(((JsObject) issue).get("message")));
      }
    }
    for (Object inner : error.inner()) {
      mainMessages.add(String.valueOf(((ValidationError) inner).getMessage()));
    }
    java.util.Collections.sort(standardMessages);
    java.util.Collections.sort(mainMessages);
    assertEquals(mainMessages, standardMessages);
    return out;
  }

  @Test
  void isCompatibleWithTheStandardSchema() {
    for (Object schema :
        new Object[] {
          Yup.string(),
          Yup.number(),
          Yup.array(null),
          Yup.bool(),
          Yup.object(null),
          Yup.date(),
          Yup.mixed(),
          Yup.tuple(JsArray.of(Yup.mixed())),
          Yup.lazy(
              new JsFunction("builder") {
                @Override
                public Object call(Object thisArg, Object[] args) {
                  return Yup.string();
                }
              })
        }) {
      JsObject props = propsOf(schema);
      assertEquals(1.0, props.get("version"));
      assertEquals("yup", props.get("vendor"));
      assertTrue(props.get("validate") instanceof JsFunction);
    }
  }

  @Test
  void issuePathsAreArraysOfPropertyPaths() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "obj",
                    Yup.object(null)
                        .shape(
                            optionsOf(
                                "foo", Yup.string().required(null),
                                "not.obj.nested", Yup.string().required(null)),
                            null)
                        .required(null),
                    "arr",
                    Yup.array(
                            Yup.object(null)
                                .shape(
                                    optionsOf(
                                        "foo", Yup.string().required(null),
                                        "not.array.nested", Yup.string().required(null)),
                                    null))
                        .required(null),
                    "not.a.field",
                    Yup.string().required(null)),
                null);
    JsObject testValue =
        optionsOf(
            "obj", optionsOf("foo", "", "not.obj.nested", ""),
            "arr", JsArray.of(optionsOf("foo", "", "not.array.nested", "")));

    JsObject result = consistency(schema, testValue);
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    java.util.List<String> paths = new java.util.ArrayList<>();
    for (Object issue : issues.elements()) {
      paths.add(joinDots((java.util.List<Object>) ((JsObject) issue).get("path")));
    }
    for (String expected :
        new String[] {
          "obj.foo", "obj.not.obj.nested", "arr.0.foo", "arr.0.not.array.nested", "not.a.field"
        }) {
      assertTrue(paths.contains(expected), expected + " in " + paths);
    }
  }

  @Test
  void clonesCorrectlyWhenUsingModifiers() {
    Schema schema = Yup.string().required(null);
    JsObject result = consistency(schema, "");
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    assertNull(((JsObject) issues.get(0)).get("path"));
  }

  @Test
  void worksCorrectlyWithLazySchemas() {
    boolean[] isNumber = {false};
    Lazy schema =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                if (isNumber[0]) return Yup.number().min(10.0, null);
                return Yup.string().required(null).min(12.0, null);
              }
            });
    JsObject first = consistency(schema, "");
    JsArray issues = (JsArray) ((JsObject) first.get("standard")).get("issues");
    for (Object issue : issues.elements()) assertNull(((JsObject) issue).get("path"));

    isNumber[0] = true;
    JsObject second = consistency(schema, 5.0);
    assertNull(((JsObject) ((JsArray) ((JsObject) second.get("standard")).get("issues")).get(0)).get("path"));
  }

  @Test
  void handlesBasicArrayValidation() {
    ArraySchema schema = Yup.array(Yup.string());
    JsObject valid = standardValidate(schema, JsArray.of("a", "b", "c"));
    assertNull(valid.get("issues"));
    assertSameValue(JsArray.of("a", "b", "c"), valid.get("value"), "the validated value");

    JsObject result = consistency(schema, JsArray.of("a", optionsOf("foo", "bar"), "c"));
    JsObject first = (JsObject) ((JsArray) ((JsObject) result.get("standard")).get("issues")).get(0);
    assertEquals(java.util.List.of("1"), first.get("path"));
    assertTrue(String.valueOf(first.get("message")).contains("must be a `string` type"));
  }

  @Test
  void handlesArrayLengthValidations() {
    ArraySchema schema = (ArraySchema) Yup.array(Yup.string()).min(2.0, null).max(4.0, null);
    consistency(schema, new JsArray());
    consistency(schema, JsArray.of("a", "b", "c", "d", "e"));
  }

  @Test
  void handlesRequiredArrayValidation() {
    Schema schema = Yup.array(Yup.string()).required(null);
    JsObject result = consistency(schema, null);
    assertNull(((JsObject) ((JsArray) ((JsObject) result.get("standard")).get("issues")).get(0)).get("path"));
  }

  @Test
  void arrayValidationProducesTheSameErrorsAsTheMainApi() {
    Schema schema = Yup.array(Yup.string().required(null)).min(2.0, null);
    consistency(schema, JsArray.of("valid", ""));
  }

  @Test
  void handlesBasicObjectValidation() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf("name", Yup.string().required(null), "age", Yup.number().min(0.0, null).required(null)),
                null);
    JsObject valid = standardValidate(schema, optionsOf("name", "John", "age", 25.0));
    assertNull(valid.get("issues"));
    assertSameValue(optionsOf("name", "John", "age", 25.0), valid.get("value"), "the validated value");

    JsObject result = consistency(schema, optionsOf("name", "", "age", -1.0));
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    assertTrue(issues.size() >= 2, String.valueOf(issues));
  }

  @Test
  void handlesNestedObjectValidation() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "user",
                    Yup.object(null)
                        .shape(
                            optionsOf(
                                "profile",
                                Yup.object(null)
                                    .shape(
                                        optionsOf(
                                            "name", Yup.string().required(null),
                                            "email", Yup.string().email(null)),
                                        null)),
                            null)),
                null);
    JsObject testValue =
        optionsOf("user", optionsOf("profile", optionsOf("name", "", "email", "invalid-email")));
    JsObject result = consistency(schema, testValue);
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    java.util.List<String> paths = new java.util.ArrayList<>();
    for (Object issue : issues.elements()) {
      paths.add(joinDots((java.util.List<Object>) ((JsObject) issue).get("path")));
    }
    assertTrue(paths.contains("user.profile.name"), String.valueOf(paths));
    assertTrue(paths.contains("user.profile.email"), String.valueOf(paths));
  }

  @Test
  void handlesObjectsWithArrayFields() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "tags", Yup.array(Yup.string().required(null)).min(1.0, null),
                    "metadata", Yup.object(null).shape(optionsOf("version", Yup.number().required(null)), null).required(null)),
                null);
    JsObject result = consistency(schema, optionsOf("tags", new JsArray(), "metadata", com.jquense.yup.js.JsNull.NULL));
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    java.util.List<String> joined = new java.util.ArrayList<>();
    for (Object issue : issues.elements()) {
      joined.add(((JsObject) issue).get("path") + ": " + ((JsObject) issue).get("message"));
    }
    assertTrue(joined.stream().anyMatch(line -> line.contains("at least 1")), String.valueOf(joined));
    assertTrue(joined.stream().anyMatch(line -> line.contains("required")), String.valueOf(joined));
  }

  @Test
  void objectValidationProducesTheSameErrorsAsTheMainApi() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "email", Yup.string().email(null).required(null),
                    "age", Yup.number().min(18.0, null).required(null),
                    "profile", Yup.object(null).shape(optionsOf("bio", Yup.string().max(100.0, null)), null)),
                null);
    String bio = "x".repeat(150);
    consistency(schema, optionsOf("email", "invalid-email", "age", 16.0, "profile", optionsOf("bio", bio)));
  }

  @Test
  void handlesConditionalLazySchemas() {
    Lazy schema =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                Object value = args.length > 0 ? args[0] : null;
                if (value instanceof String) return Yup.string().min(5.0, null);
                if (value instanceof Double) return Yup.number().max(100.0, null);
                return Yup.mixed().required(null);
              }
            });
    JsObject stringResult = consistency(schema, "abc");
    assertNull(((JsObject) ((JsArray) ((JsObject) stringResult.get("standard")).get("issues")).get(0)).get("path"));
    JsObject numberResult = consistency(schema, 150.0);
    assertNull(((JsObject) ((JsArray) ((JsObject) numberResult.get("standard")).get("issues")).get(0)).get("path"));
    JsObject valid = standardValidate(schema, "hello world");
    assertNull(valid.get("issues"));
  }

  @Test
  void handlesLazySchemasWithObjectValidation() {
    Lazy schema =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                Object value = args.length > 0 ? args[0] : null;
                Object type = value instanceof JsObject object ? object.get("type") : null;
                if ("user".equals(type)) {
                  return Yup.object(null)
                      .shape(
                          optionsOf(
                              "type", Yup.string().oneOf(JsArray.of("user"), null),
                              "name", Yup.string().required(null),
                              "email", Yup.string().email(null).required(null)),
                          null);
                }
                if ("admin".equals(type)) {
                  return Yup.object(null)
                      .shape(
                          optionsOf(
                              "type", Yup.string().oneOf(JsArray.of("admin"), null),
                              "name", Yup.string().required(null),
                              "permissions", Yup.array(Yup.string()).min(1.0, null)),
                          null);
                }
                return Yup.object(null).shape(optionsOf("type", Yup.string().required(null)), null);
              }
            });
    JsObject userResult =
        consistency(schema, optionsOf("type", "user", "name", "", "email", "invalid"));
    JsArray userIssues = (JsArray) ((JsObject) userResult.get("standard")).get("issues");
    assertTrue(userIssues.size() >= 2, String.valueOf(userIssues));

    JsObject adminResult =
        consistency(schema, optionsOf("type", "admin", "name", "Admin User", "permissions", new JsArray()));
    JsArray adminIssues = (JsArray) ((JsObject) adminResult.get("standard")).get("issues");
    assertEquals(1, adminIssues.size());
  }

  @Test
  void lazyValidationProducesTheSameErrorsAsTheMainApi() {
    Lazy schema =
        Yup.lazy(
            new JsFunction("builder") {
              @Override
              public Object call(Object thisArg, Object[] args) {
                Object value = args.length > 0 ? args[0] : null;
                if (value instanceof JsArray) return Yup.array(Yup.string().required(null)).min(2.0, null);
                return Yup.string().required(null).min(5.0, null);
              }
            });
    consistency(schema, JsArray.of("valid", ""));
  }

  @Test
  void handlesDeeplyNestedStructuresIdentically() {
    Schema email = Yup.string().email(null).required(null);
    Schema phone =
        Yup.string()
            .matches(
                new com.jquense.yup.js.regexp.JsRegExp("\\d{10}", ""),
                "Phone must be 10 digits");
    ObjectSchema contact = Yup.object(null).shape(optionsOf("email", email, "phone", phone), null);
    ObjectSchema profile =
        Yup.object(null)
            .shape(
                optionsOf(
                    "name", Yup.string().required(null).min(2.0, null),
                    "contact", contact),
                null);
    ObjectSchema user =
        Yup.object(null)
            .shape(
                optionsOf(
                    "id", Yup.number().positive(null).required(null),
                    "profile", profile,
                    "preferences", Yup.array(Yup.string()).max(5.0, null)),
                null);
    ObjectSchema metadata =
        Yup.object(null)
            .shape(
                optionsOf(
                    "version", Yup.string().required(null),
                    "tags", Yup.array(Yup.string().required(null)).min(1.0, null)),
                null);
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "users", Yup.array(user).min(1.0, null),
                    "metadata", metadata),
                null);

    JsObject testValue =
        optionsOf(
            "users",
            JsArray.of(
                optionsOf(
                    "id", -1.0,
                    "profile",
                    optionsOf(
                        "name", "A",
                        "contact", optionsOf("email", "invalid-email", "phone", "123")),
                    "preferences", JsArray.of("a", "b", "c", "d", "e", "f"))),
            "metadata", optionsOf("version", "", "tags", new JsArray()));
    JsObject result = consistency(schema, testValue);
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    java.util.List<String> paths = new java.util.ArrayList<>();
    for (Object issue : issues.elements()) {
      paths.add(joinDots((java.util.List<Object>) ((JsObject) issue).get("path")));
    }
    for (String expected :
        new String[] {
          "users.0.id",
          "users.0.profile.name",
          "users.0.profile.contact.email",
          "users.0.profile.contact.phone",
          "users.0.preferences",
          "metadata.version",
          "metadata.tags"
        }) {
      assertTrue(paths.contains(expected), expected + " in " + paths);
    }
  }

  /** The path as the original's own assertions join it, so the tests read as it does. */
  private static String joinDots(java.util.List<Object> path) {
    StringBuilder out = new StringBuilder();
    for (Object segment : path) {
      if (out.length() > 0) out.append('.');
      out.append(segment);
    }
    return out.toString();
  }

  @Test
  void handlesSuccessfulValidationIdentically() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "name", Yup.string().required(null),
                    "age", Yup.number().min(0.0, null).max(120.0, null),
                    "email", Yup.string().email(null),
                    "address",
                        Yup.object(null)
                            .shape(
                                optionsOf(
                                    "street", Yup.string(),
                                    "city", Yup.string().required(null),
                                    "zipCode",
                                        Yup.string().matches(
                                            new com.jquense.yup.js.regexp.JsRegExp("^\\d{5}$", ""), null)),
                                null),
                    "hobbies", Yup.array(Yup.string()).max(10.0, null)),
                null);
    JsObject validValue =
        optionsOf(
            "name", "John Doe",
            "age", 30.0,
            "email", "john@example.com",
            "address", optionsOf("street", "123 Main St", "city", "Anytown", "zipCode", "12345"),
            "hobbies", JsArray.of("reading", "swimming"));
    JsObject standard = standardValidate(schema, validValue);
    assertNull(standard.get("issues"));
    assertSameValue(await(schema.validate(validValue, null)), standard.get("value"), "the validated value");
  }

  @Test
  void producesIdenticalErrorMessagesForStringValidations() {
    Schema schema = Yup.string().required(null).min(5.0, null).max(10.0, null).email(null);
    consistency(schema, "abc");
  }

  @Test
  void producesIdenticalErrorMessagesForNumberValidations() {
    Schema schema = Yup.number().min(10.0, null).max(100.0, null).integer(null).required(null);
    consistency(schema, 5.5);
  }

  @Test
  void handlesTransformBehaviourConsistently() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "name", Yup.string().trim(null).lowercase(null),
                    "age", Yup.number(),
                    "active", Yup.bool()),
                null);
    JsObject testValue = optionsOf("name", "  JOHN DOE  ", "age", "25", "active", "true");
    JsObject standard = standardValidate(schema, testValue);
    assertNull(standard.get("issues"));
    assertSameValue(
        optionsOf("name", "john doe", "age", 25.0, "active", Boolean.TRUE),
        standard.get("value"),
        "the transformed value");
  }

  @Test
  void handlesBasicConditionalValidation() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "isMember", Yup.bool(),
                    "membershipId",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "isMember",
                                  optionsOf(
                                      "is", Boolean.TRUE,
                                      "then", branch(s -> ((Schema) s).required(null)),
                                      "otherwise", branch(s -> ((Schema) s).optional()))
                                })),
                null);
    JsObject result = consistency(schema, optionsOf("isMember", Boolean.TRUE, "membershipId", ""));
    JsArray issues = (JsArray) ((JsObject) result.get("standard")).get("issues");
    assertEquals(1, issues.size());
    assertTrue(String.valueOf(((JsObject) issues.get(0)).get("message")).contains("required"));

    JsObject nonMember =
        standardValidate(schema, optionsOf("isMember", Boolean.FALSE, "membershipId", ""));
    assertNull(nonMember.get("issues"));
  }

  @Test
  void handlesConditionalValidationWithAFunctionPredicate() {
    ObjectSchema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "age", Yup.number().required(null),
                    "parentalConsent",
                        Yup.bool()
                            .when(
                                new Object[] {
                                  "age",
                                  optionsOf(
                                      "is", isOf(values -> ((Number) values[0]).doubleValue() < 18),
                                      "then", branch(s -> ((Schema) s).required(null)),
                                      "otherwise", branch(s -> ((Schema) s).optional()))
                                })),
                null);
    JsObject young = consistency(schema, optionsOf("age", 16.0, "parentalConsent", null));
    JsArray issues = (JsArray) ((JsObject) young.get("standard")).get("issues");
    assertTrue(issues.size() >= 1, String.valueOf(issues));

    JsObject adult = standardValidate(schema, optionsOf("age", 25.0, "parentalConsent", null));
    assertNull(adult.get("issues"));
  }

  @Test
  void handlesStringSchemaConcatenation() {
    Schema schema = Yup.string().required(null).concat(Yup.string().min(3.0, null));
    consistency(schema, "ab");
  }

  @Test
  void handlesNumberSchemaConcatenation() {
    Schema schema = Yup.number().required(null).concat(Yup.number().min(10.0, null));
    consistency(schema, 5.0);
  }

  @Test
  void handlesObjectSchemaConcatenation() {
    ObjectSchema schema =
        (ObjectSchema)
            Yup.object(null)
                .shape(optionsOf("a", Yup.string()), null)
                .concat(Yup.object(null).shape(optionsOf("b", Yup.string().required(null)), null));
    consistency(schema, optionsOf("a", "x"));
  }

  @Test
  void handlesArraySchemaConcatenation() {
    ArraySchema schema =
        (ArraySchema) Yup.array(Yup.string()).concat(Yup.array(Yup.string()).min(2.0, null));
    consistency(schema, JsArray.of("a"));
  }

  @Test
  void handlesConcatWithConditionalValidation() {
    Schema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "email", Yup.string().email(null),
                    "confirm",
                        Yup.string()
                            .when(
                                new Object[] {
                                  "email",
                                  optionsOf(
                                      "is", isOf(values -> !String.valueOf(values[0]).isEmpty()),
                                      "then", branch(s -> ((Schema) s).required(null)))
                                })),
                null)
            .concat(Yup.object(null).shape(optionsOf("confirm", Yup.string().required(null)), null));
    consistency(schema, optionsOf("email", "test@example.com", "confirm", ""));
  }

  @Test
  void handlesMultipleConcatOperations() {
    Schema schema =
        Yup.string()
            .required(null)
            .concat(Yup.string().min(2.0, null))
            .concat(Yup.string().max(5.0, null));
    consistency(schema, "a");
  }

  @Test
  void handlesConcatWithMixedSchemaTypes() {
    Schema schema =
        Yup.object(null)
            .shape(
                optionsOf(
                    "value",
                    Yup.mixed()
                        .test(
                            new Object[] {
                              "custom",
                              "Value must be positive",
                              (CreateValidation.TestFunction)
                                  (context, value) ->
                                      !(value instanceof Double number) || number.doubleValue() > 0
                            })),
                null)
            .concat(Yup.object(null).shape(optionsOf("other", Yup.string()), null));
    consistency(schema, optionsOf("value", -5.0));
  }

  @Test
  void handlesConcatWithTransforms() {
    Schema schema =
        Yup.object(null)
            .shape(optionsOf("name", Yup.string().trim(null)), null)
            .concat(Yup.object(null).shape(optionsOf("name", Yup.string().lowercase(null)), null));
    JsObject standard = standardValidate(schema, optionsOf("name", "  JOHN  "));
    assertNull(standard.get("issues"));
    assertSameValue(optionsOf("name", "john"), standard.get("value"), "the transformed value");
  }
}
