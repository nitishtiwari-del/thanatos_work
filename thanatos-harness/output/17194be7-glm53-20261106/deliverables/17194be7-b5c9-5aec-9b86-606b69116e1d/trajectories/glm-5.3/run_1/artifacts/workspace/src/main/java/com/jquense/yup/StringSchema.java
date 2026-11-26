// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.js.regexp.JsRegExp;
import com.jquense.yup.util.ParseIsoDate;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.List;

/** The schema of a string, with its length, pattern, form and case tests. */
public class StringSchema extends Schema {
  // Taken from the HTML spec: https://html.spec.whatwg.org/multipage/input.html#valid-e-mail-address
  private static final String EMAIL =
      "^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?"
          + "(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$";

  private static final String URL =
      "^((https?|ftp):)?\\/\\/(((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:)*@)?"
          + "(((\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\."
          + "(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5]))"
          + "|((([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])*"
          + "([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])))\\.)+"
          + "(([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])*"
          + "([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])))\\.?)"
          + "(:\\d*)?)(\\/((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)+"
          + "(\\/(([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)*)*)?)?"
          + "(\\?((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)|[\\uE000-\\uF8FF]|\\/|\\?)*)?"
          + "(\\#((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)|\\/|\\?)*)?$";

  private static final String UUID =
      "^(?:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"
          + "|00000000-0000-0000-0000-000000000000)$";

  private static final String ISO_DATE_TIME =
      "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}(\\.\\d+)?(([+-]\\d{2}(:?\\d{2})?)|Z)$";

  /** string(): the schema of a string. */
  public StringSchema() {
    super("string", value -> value instanceof String, null);

    withMutation(
        schema -> {
          schema.transform((self, value, originalValue) -> {
            if (!Js.truthy(self.spec().get("coerce")) || self.isType(value)) return value;

            // don't ever convert arrays
            if (value instanceof JsArray) return value;

            Object strValue = Js.callToStringIfAny(value);

            // no one wants plain objects converted to [Object object]
            if ("[object Object]".equals(strValue)) return value;

            return strValue;
          });
          return null;
        });
  }

  @Override
  protected Schema newInstance() {
    return new StringSchema();
  }

  /** required(message?), the string's own: an empty string is missing too. */
  @Override
  public StringSchema required(Object message) {
    Object msg = message == null ? Locale.message("mixed", "required") : message;
    return (StringSchema) super.required(message).withMutation(schema -> schema.test(
            new Object[] {
              testConfig(
                  "required",
                  msg,
                  null,
                  Boolean.TRUE,
                  (context, value) -> Js.truthy(Js.ownMember(value, "length")))
            }));
  }

  /** notRequired(), the string's own: the required test goes away with it. */
  @Override
  public StringSchema notRequired() {
    return (StringSchema)
        super.notRequired()
            .withMutation(
                schema -> {
                  List<CreateValidation.Test> kept = new ArrayList<>();
                  for (CreateValidation.Test test : schema.tests) {
                    if (!"required".equals(nameOf(test))) kept.add(test);
                  }
                  schema.tests = kept;
                  return schema;
                });
  }

  private static Object nameOf(CreateValidation.Test test) {
    Object name = test.config().name;
    return name;
  }

  /** length(length, message = locale.length). */
  public StringSchema length(Object length, Object message) {
    return (StringSchema)
        test(
            new Object[] {
              testConfig(
                  "length",
                  message == null ? Locale.message("string", "length") : message,
                  JsObject.of("length", length),
                  Boolean.TRUE,
                  (context, value) ->
                      Js.strictEquals(Js.ownMember(value, "length"), context.resolve(length)),
                  Boolean.TRUE)
            });
  }

  /** min(min, message = locale.min). */
  public StringSchema min(Object min, Object message) {
    return (StringSchema)
        test(
            new Object[] {
              testConfig(
                  "min",
                  message == null ? Locale.message("string", "min") : message,
                  JsObject.of("min", min),
                  Boolean.TRUE,
                  (context, value) ->
                      Js.greaterOrEqual(Js.ownMember(value, "length"), context.resolve(min)),
                  Boolean.TRUE)
            });
  }

  /** max(max, message = locale.max). */
  public StringSchema max(Object max, Object message) {
    return (StringSchema)
        test(
            new Object[] {
              testConfig(
                  "max",
                  message == null ? Locale.message("string", "max") : message,
                  JsObject.of("max", max),
                  Boolean.TRUE,
                  (context, value) ->
                      Js.lessOrEqual(Js.ownMember(value, "length"), context.resolve(max)),
                  Boolean.TRUE)
            });
  }

  /** matches(regex, options?): a test that searches the value for the pattern. */
  public StringSchema matches(Object regex, Object options) {
    boolean excludeEmptyString = false;
    Object message = null;
    Object name = null;

    if (Js.truthy(options)) {
      if (options instanceof JsObject object) {
        if (object.has("excludeEmptyString")) {
          excludeEmptyString = Js.truthy(object.get("excludeEmptyString"));
        }
        message = object.get("message");
        name = object.get("name");
      } else {
        message = options;
      }
    }

    final boolean exclude = excludeEmptyString;
    return (StringSchema)
        test(
            new Object[] {
              testConfig(
                  Js.truthy(name) ? name : "matches",
                  Js.truthy(message) ? message : Locale.message("string", "matches"),
                  JsObject.of("regex", regex),
                  Boolean.TRUE,
                  (context, value) -> {
                    if ("".equals(value) && exclude) return Boolean.TRUE;
                    if (!(value instanceof String string)) {
                      throw com.jquense.yup.js.JsError.typeError("value.search is not a function");
                    }
                    return searchPattern(regex).search(string) != -1;
                  },
                  null)
            });
  }

  /**
   * The pattern `String.prototype.search` searches with, as the runtime makes it from its argument:
   * a RegExp as it is, undefined as the empty pattern, any other value as its own string.
   */
  static JsRegExp searchPattern(Object regex) {
    if (regex instanceof JsRegExp pattern) return pattern;
    if (regex == null) return new JsRegExp("", "");
    return new JsRegExp(JsString.toStringJs(regex), "");
  }

  /** email(message = locale.email). */
  public StringSchema email(Object message) {
    return matches(new JsRegExp(EMAIL, ""),
        JsObject.of("name", "email", "message", message == null ? Locale.message("string", "email") : message,
            "excludeEmptyString", Boolean.TRUE));
  }

  /** url(message = locale.url). */
  public StringSchema url(Object message) {
    return matches(new JsRegExp(URL, "i"),
        JsObject.of("name", "url", "message", message == null ? Locale.message("string", "url") : message,
            "excludeEmptyString", Boolean.TRUE));
  }

  /** uuid(message = locale.uuid). */
  public StringSchema uuid(Object message) {
    return matches(new JsRegExp(UUID, "i"),
        JsObject.of("name", "uuid", "message", message == null ? Locale.message("string", "uuid") : message,
            "excludeEmptyString", Boolean.FALSE));
  }

  /** datetime(options?). */
  public StringSchema datetime(Object options) {
    Object message = "";
    Object allowOffset = null;
    Object precision = null;

    if (Js.truthy(options)) {
      if (options instanceof JsObject object) {
        message = object.has("message") && object.get("message") != null ? object.get("message") : "";
        allowOffset = object.has("allowOffset") ? object.get("allowOffset") : Boolean.FALSE;
        precision = object.has("precision") ? object.get("precision") : null;
      } else {
        message = options;
      }
    }

    final Object offset = allowOffset;
    final Object digits = precision;
    Object msg = Js.truthy(message) ? message : Locale.message("string", "datetime");

    return (StringSchema) matches(
            new JsRegExp(ISO_DATE_TIME, ""),
            JsObject.of("name", "datetime", "message", msg, "excludeEmptyString", Boolean.TRUE))
        .test(
            new Object[] {
              testConfig(
                  "datetime_offset",
                  Js.truthy(message) ? message : Locale.message("string", "datetime_offset"),
                  JsObject.of("allowOffset", allowOffset),
                  Boolean.TRUE,
                  (context, value) -> {
                    if (!Js.truthy(value) || Js.truthy(offset)) return Boolean.TRUE;
                    ParseIsoDate.Struct struct =
                        value instanceof String string ? ParseIsoDate.parseDateStruct(string) : null;
                    if (struct == null) return Boolean.FALSE;
                    return Js.truthy(struct.z) ? Boolean.TRUE : Boolean.FALSE;
                  },
                  null)
            })
        .test(
            new Object[] {
              testConfig(
                  "datetime_precision",
                  Js.truthy(message) ? message : Locale.message("string", "datetime_precision"),
                  JsObject.of("precision", precision),
                  Boolean.TRUE,
                  (context, value) -> {
                    if (!Js.truthy(value) || Js.nullish(digits)) return Boolean.TRUE;
                    ParseIsoDate.Struct struct =
                        value instanceof String string ? ParseIsoDate.parseDateStruct(string) : null;
                    if (struct == null) return Boolean.FALSE;
                    return Js.strictEquals(struct.precision, digits);
                  },
                  null)
            });
  }

  //-- transforms --

  /** ensure(): an absent value becomes the empty string. */
  public StringSchema ensure() {
    return (StringSchema)
        ((StringSchema) default_(new Object[] {""}))
            .transform(
                (schema, value, originalValue) ->
                    value == com.jquense.yup.js.JsNull.NULL ? "" : value);
  }

  /** trim(message = locale.trim). */
  public StringSchema trim(Object message) {
    return (StringSchema)
        transform(StringSchema::trimValue)
            .test(
                new Object[] {
                  testConfig(
                      "trim",
                      message == null ? Locale.message("string", "trim") : message,
                      null,
                      null,
                      (context, value) ->
                          Js.isAbsent(value) || value.equals(JsString.trim((String) value)))
                });
  }

  /** The runtime's `!isAbsent(value) ? value.toLowerCase() : value`. */
  private static Object toLowerCaseValue(Schema schema, Object value, Object originalValue) {
    return caseValue(value, "toLowerCase", JsString::toLowerCase);
  }

  /** The runtime's `!isAbsent(value) ? value.toUpperCase() : value`. */
  private static Object toUpperCaseValue(Schema schema, Object value, Object originalValue) {
    return caseValue(value, "toUpperCase", JsString::toUpperCase);
  }

  /** The value's case method, as the runtime reports it when the value has none. */
  private static Object caseValue(Object value, String method, java.util.function.UnaryOperator<String> fn) {
    if (Js.isAbsent(value)) return value;
    if (!(value instanceof String string)) {
      throw com.jquense.yup.js.JsError.typeError("value." + method + " is not a function");
    }
    return fn.apply(string);
  }

  /** The runtime's `val != null ? val.trim() : val`. */
  private static Object trimValue(Schema schema, Object value, Object originalValue) {
    if (Js.nullish(value)) return value;
    if (!(value instanceof String string)) {
      throw com.jquense.yup.js.JsError.typeError("val.trim is not a function");
    }
    return JsString.trim(string);
  }

  /** lowercase(message = locale.lowercase). */
  public StringSchema lowercase(Object message) {
    return (StringSchema)
        transform(StringSchema::toLowerCaseValue)
            .test(
                new Object[] {
                  testConfig(
                      "string_case",
                      message == null ? Locale.message("string", "lowercase") : message,
                      null,
                      Boolean.TRUE,
                      (context, value) ->
                          Js.isAbsent(value) || value.equals(JsString.toLowerCase((String) value)),
                      Boolean.TRUE)
                });
  }

  /** uppercase(message = locale.uppercase). */
  public StringSchema uppercase(Object message) {
    return (StringSchema)
        transform(StringSchema::toUpperCaseValue)
            .test(
                new Object[] {
                  testConfig(
                      "string_case",
                      message == null ? Locale.message("string", "uppercase") : message,
                      null,
                      Boolean.TRUE,
                      (context, value) ->
                          Js.isAbsent(value) || value.equals(JsString.toUpperCase((String) value)),
                      Boolean.TRUE)
                });
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The helpers the tests share


  /** The configuration of a test, in the shape the base schema's `test` reads. */
  static JsObject testConfig(
      Object name,
      Object message,
      Object params,
      Object skipAbsent,
      CreateValidation.TestFunction test) {
    return testConfig(name, message, params, skipAbsent, test, null);
  }

  static JsObject testConfig(
      Object name,
      Object message,
      Object params,
      Object skipAbsent,
      CreateValidation.TestFunction test,
      Object exclusive) {
    JsObject config = new JsObject();
    config.set("name", name);
    config.set("message", message);
    if (params != null) config.set("params", params);
    if (skipAbsent != null) config.set("skipAbsent", skipAbsent);
    config.set("test", test);
    if (exclusive != null) config.set("exclusive", exclusive);
    return config;
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("length", (s, a) -> ((StringSchema) s).length(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("min", (s, a) -> ((StringSchema) s).min(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("max", (s, a) -> ((StringSchema) s).max(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("matches", (s, a) -> ((StringSchema) s).matches(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("email", (s, a) -> ((StringSchema) s).email(argOrNull(a, 0)));
    methods.put("url", (s, a) -> ((StringSchema) s).url(argOrNull(a, 0)));
    methods.put("uuid", (s, a) -> ((StringSchema) s).uuid(argOrNull(a, 0)));
    methods.put("datetime", (s, a) -> ((StringSchema) s).datetime(argOrNull(a, 0)));
    methods.put("ensure", (s, a) -> ((StringSchema) s).ensure());
    methods.put("trim", (s, a) -> ((StringSchema) s).trim(argOrNull(a, 0)));
    methods.put("lowercase", (s, a) -> ((StringSchema) s).lowercase(argOrNull(a, 0)));
    methods.put("uppercase", (s, a) -> ((StringSchema) s).uppercase(argOrNull(a, 0)));
    for (Map.Entry<String, Method> entry : methods.entrySet()) {
      register(StringSchema.class, entry.getKey(), entry.getValue());
    }
  }

  private static JsRegExp asRegex(Object value) {
    return (JsRegExp) value;
  }
}
