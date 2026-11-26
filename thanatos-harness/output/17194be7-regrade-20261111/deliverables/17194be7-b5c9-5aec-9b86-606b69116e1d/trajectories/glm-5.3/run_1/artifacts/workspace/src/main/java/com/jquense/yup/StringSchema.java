// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's string.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import com.jquense.yup.util.ParseIsoDate;
import java.util.ArrayList;
import java.util.List;

/** string: the schema of strings, with the email, URL, UUID and date-time tests and the case transforms. */
public class StringSchema extends Schema {
  // Taken from the HTML spec, as the original's comment says.
  private static final JsRegExp R_EMAIL = JsRegExp.create(
      "^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?"
          + "(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$", "");

  private static final JsRegExp R_URL = JsRegExp.create(
      "^((https?|ftp):)?//(((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])"
          + "|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:)*@)?"
          + "(((\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\."
          + "(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5])\\.(\\d|[1-9]\\d|1\\d\\d|2[0-4]\\d|25[0-5]))"
          + "|((([a-z]|\\d|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])|(([a-z]|\\d"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])([a-z]|\\d|-|\\.|_|~"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])*([a-z]|\\d"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])))\\.)"
          + "+(([a-z]|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])|(([a-z]"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])([a-z]|\\d|-|\\.|_|~"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])*([a-z]"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])))\\.?)(:\\d*)?)"
          + "(\\/((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])|(%[\\da-f]{2})"
          + "|[!\\$&'\\(\\)\\*\\+,;=]|:|@)+(\\/(([a-z]|\\d|-|\\.|_|~"
          + "|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])|(%[\\da-f]{2})|[!\\$&'\\(\\)\\*\\+,;=]|:|@)*)*)?)?"
          + "(\\?((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])|(%[\\da-f]{2})"
          + "|[!\\$&'\\(\\)\\*\\+,;=]|:|@)|[\\uE000-\\uF8FF]|\\/|\\?)*)?"
          + "(\\#((([a-z]|\\d|-|\\.|_|~|[\\u00A0-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFEF])|(%[\\da-f]{2})"
          + "|[!\\$&'\\(\\)\\*\\+,;=]|:|@)|\\/|\\?)*)?$", "i");

  private static final JsRegExp R_UUID = JsRegExp.create(
      "^(?:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"
          + "|00000000-0000-0000-0000-000000000000)$", "i");

  private static final String YEAR_MONTH_DAY = "^\\d{4}-\\d{2}-\\d{2}";
  private static final String HOUR_MINUTE_SECOND = "\\d{2}:\\d{2}:\\d{2}";
  private static final String Z_OR_OFFSET = "(([+-]\\d{2}(:?\\d{2})?)|Z)";

  private static final JsRegExp R_ISO_DATE_TIME = JsRegExp.create(
      YEAR_MONTH_DAY + "T" + HOUR_MINUTE_SECOND + "(\\.\\d+)?" + Z_OR_OFFSET + "$", "");

  private static final String OBJ_STRING_TAG = "[object Object]";

  public StringSchema() {
    super("string", (self, v) -> v instanceof String, null);

    withMutation(schema -> {
      schema.transform((self, args) -> {
        Schema ctx = (Schema) self;
        Object value = args.get(0);
        if (!ctx.spec.flag("coerce") || ctx.isType(value)) {
          return value;
        }
        // don't ever convert arrays
        if (value instanceof com.jquense.yup.js.JsArray) {
          return value;
        }
        // `value != null && value.toString ? value.toString() : value`
        Object strValue = value;
        if (Js.isNotNull(value)) {
          Object toStringMember = Js.getMember(value, "toString");
          if (Js.truthy(toStringMember)) {
            strValue = Js.callFunction(toStringMember, value, java.util.List.of(), "value.toString");
          }
        }
        // no one wants plain objects converted to [Object object]
        if (Js.strictEquals(strValue, OBJ_STRING_TAG)) {
          return value;
        }
        return strValue;
      });
      return null;
    });
  }

  @Override
  protected Schema blank() {
    return new StringSchema();
  }

  /** required: the schema that requires a non-empty string. */
  @Override
  public StringSchema required(Object message) {
    Schema base = super.required(message);
    return (StringSchema) base.withMutation(schema -> schema.test(testConfig(
        Js.truthy(message) ? message : Locale.mixed("required"), "required", false, Undefined.VALUE, true,
        (self, args) -> Js.truthy(Js.getMember(args.get(0), "length")))));
  }

  @Override
  public StringSchema notRequired() {
    Schema base = super.notRequired();
    return (StringSchema) base.withMutation(schema -> {
      List<Validation> kept = new ArrayList<>();
      for (Validation test : schema.tests) {
        if (!Js.strictEquals(test.options.name, "required")) {
          kept.add(test);
        }
      }
      schema.tests = kept;
      return schema;
    });
  }

  /** length: the schema of strings of exactly the given length. */
  public StringSchema length(Object length, Object message) {
    Validation.TestConfig config = testConfig(
        message == Undefined.VALUE ? Locale.string("length") : message, "length", true,
        JsObject.of("length", length), true,
        (self, args) -> Js.strictEquals(Js.getMember(args.get(0), "length"),
            ((Types.TestContext) self).resolve(length)));
    return (StringSchema) test(config);
  }

  /** min: the schema of strings of at least the given length. */
  public StringSchema min(Object min, Object message) {
    Validation.TestConfig config = testConfig(
        message == Undefined.VALUE ? Locale.string("min") : message, "min", true,
        JsObject.of("min", min), true,
        (self, args) -> Js.isGreaterThanOrEqual(Js.getMember(args.get(0), "length"),
            ((Types.TestContext) self).resolve(min)));
    return (StringSchema) test(config);
  }

  /** max: the schema of strings of at most the given length. */
  public StringSchema max(Object max, Object message) {
    Validation.TestConfig config = testConfig(
        message == Undefined.VALUE ? Locale.string("max") : message, "max", true,
        JsObject.of("max", max), true,
        (self, args) -> Js.isLessThanOrEqual(Js.getMember(args.get(0), "length"),
            ((Types.TestContext) self).resolve(max)));
    return (StringSchema) test(config);
  }

  /** matches: the schema of strings the regular expression matches. */
  public StringSchema matches(Object regex, Object options) {
    boolean excludeEmptyString = false;
    Object message = Undefined.VALUE;
    Object name = Undefined.VALUE;

    if (Js.truthy(options)) {
      if (options instanceof com.jquense.yup.js.HasOwnKeys) {
        excludeEmptyString = Js.truthy(Js.getMember(options, "excludeEmptyString"));
        message = Js.getMember(options, "message");
        name = Js.getMember(options, "name");
      } else {
        message = options;
      }
    }

    Object theName = Js.truthy(name) ? name : "matches";
    Object theMessage = Js.truthy(message) ? message : Locale.string("matches");
    final boolean excludeEmpty = excludeEmptyString;
    Validation.TestConfig config = testConfig(
        theMessage, theName, false, JsObject.of("regex", regex), true,
        (self, args) -> {
          Object value = args.get(0);
          if (Js.strictEquals(value, "") && excludeEmpty) {
            return Boolean.TRUE;
          }
          return search(value, regex);
        });
    return (StringSchema) test(config);
  }

  /**
   * The value's {@code String.prototype.search} with the pattern: the index of its first match, or -1, with the
   * runtime's TypeError when the value is not a string and its runtime's coercion of a non-RegExp pattern.
   */
  private static boolean search(Object value, Object regex) {
    Object searchMember = value instanceof String ? (Object) new JsFunction() {
          @Override
          public Object call(Object self, List<Object> args) {
            JsRegExp pattern = asRegExp(args.get(0));
            return (double) (pattern.search((String) self));
          }
        } : Js.getMember(value, "search");
    double result = Js.toNumber(Js.callFunction(searchMember, value, java.util.Arrays.asList(regex), "value.search"));
    return result != -1.0;
  }

  /** The pattern of a search or test call: a RegExp itself, or the RegExp the value's string form builds. */
  private static JsRegExp asRegExp(Object pattern) {
    if (pattern instanceof JsRegExp regexp) {
      return regexp;
    }
    return JsRegExp.create(Strings.jsToString(pattern), "");
  }

  /** email: the schema of valid email addresses. */
  public StringSchema email(Object message) {
    return matches(R_EMAIL, JsObject.of(
        "name", "email",
        "message", message == Undefined.VALUE ? Locale.string("email") : message,
        "excludeEmptyString", Boolean.TRUE));
  }

  /** url: the schema of valid URLs. */
  public StringSchema url(Object message) {
    return matches(R_URL, JsObject.of(
        "name", "url",
        "message", message == Undefined.VALUE ? Locale.string("url") : message,
        "excludeEmptyString", Boolean.TRUE));
  }

  /** uuid: the schema of valid UUIDs. */
  public StringSchema uuid(Object message) {
    return matches(R_UUID, JsObject.of(
        "name", "uuid",
        "message", message == Undefined.VALUE ? Locale.string("uuid") : message,
        "excludeEmptyString", Boolean.FALSE));
  }

  /** datetime: the schema of valid ISO date-times, with the offset and precision options. */
  public StringSchema datetime(Object options) {
    Object message = "";
    Object allowOffset = Undefined.VALUE;
    Object precision = Undefined.VALUE;

    if (Js.truthy(options)) {
      if (options instanceof com.jquense.yup.js.HasOwnKeys) {
        Object optionsMessage = Js.getMember(options, "message");
        message = optionsMessage == Undefined.VALUE ? "" : optionsMessage;
        Object offset = Js.getMember(options, "allowOffset");
        allowOffset = offset == Undefined.VALUE ? Boolean.FALSE : offset;
        precision = Js.getMember(options, "precision");
      } else {
        message = options;
      }
    }

    StringSchema next = matches(R_ISO_DATE_TIME, JsObject.of(
        "name", "datetime",
        "message", Js.truthy(message) ? message : Locale.string("datetime"),
        "excludeEmptyString", Boolean.TRUE));

    final Object theAllowOffset = allowOffset;
    next = (StringSchema) next.test(testConfig(
        Js.truthy(message) ? message : Locale.string("datetime_offset"),
        "datetime_offset", false, JsObject.of("allowOffset", allowOffset), true,
        (self, args) -> {
          Object value = args.get(0);
          if (!Js.truthy(value) || Js.truthy(theAllowOffset)) {
            return Boolean.TRUE;
          }
          ParseIsoDate.DateStruct struct = ParseIsoDate.parseDateStruct(Strings.jsToString(value));
          return struct == null ? Boolean.FALSE : Js.truthy(struct.z());
        }));

    final Object thePrecision = precision;
    return (StringSchema) next.test(testConfig(
        Js.truthy(message) ? message : Locale.string("datetime_precision"),
        "datetime_precision", false, JsObject.of("precision", precision), true,
        (self, args) -> {
          Object value = args.get(0);
          if (!Js.truthy(value) || thePrecision == Undefined.VALUE) {
            return Boolean.TRUE;
          }
          ParseIsoDate.DateStruct struct = ParseIsoDate.parseDateStruct(Strings.jsToString(value));
          if (struct == null) {
            return Boolean.FALSE;
          }
          return Js.strictEquals(struct.precision(), thePrecision);
        }));
  }

  /** ensure: the schema that casts null to the empty string. */
  public StringSchema ensure() {
    return (StringSchema) default$("").transform((self, args) ->
        args.get(0) == null ? "" : args.get(0));
  }

  /** trim: the schema whose value is trimmed. */
  public StringSchema trim(Object message) {
    return (StringSchema) transform(
        (self, args) -> args.get(0) == null || args.get(0) == Undefined.VALUE
            ? args.get(0) : Strings.trimMember(args.get(0)))
            .test(testConfig(
                message == Undefined.VALUE ? Locale.string("trim") : message, "trim", false, Undefined.VALUE, false,
                (self, args) -> {
                  Object value = args.get(0);
                  return JsValues.isAbsent(value)
                      || com.jquense.yup.js.Js.strictEquals(Strings.trimMember(value), value);
                }));
  }

  /** lowercase: the schema whose value is lowercased. */
  public StringSchema lowercase(Object message) {
    return (StringSchema) transform(
        (self, args) -> {
          Object value = args.get(0);
          return JsValues.isAbsent(value) ? value : Strings.toLowerCaseMember(value);
        })
            .test(testConfig(
                message == Undefined.VALUE ? Locale.string("lowercase") : message, "string_case", true, Undefined.VALUE,
                true,
                (self, args) -> {
                  Object value = args.get(0);
                  return JsValues.isAbsent(value)
                      || com.jquense.yup.js.Js.strictEquals(Strings.toLowerCaseMember(value), value);
                }));
  }

  /** uppercase: the schema whose value is uppercased. */
  public StringSchema uppercase(Object message) {
    return (StringSchema) transform(
        (self, args) -> {
          Object value = args.get(0);
          return JsValues.isAbsent(value) ? value : Strings.toUpperCaseMember(value);
        })
            .test(testConfig(
                message == Undefined.VALUE ? Locale.string("uppercase") : message, "string_case", true, Undefined.VALUE,
                true,
                (self, args) -> {
                  Object value = args.get(0);
                  return JsValues.isAbsent(value)
                      || com.jquense.yup.js.Js.strictEquals(Strings.toUpperCaseMember(value), value);
                }));
  }

  private static Validation.TestConfig testConfig(Object message, Object name, boolean exclusive,
      Object params, boolean skipAbsent, JsFunction test) {
    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message;
    config.name = name;
    config.exclusive = exclusive;
    config.params = params;
    config.skipAbsent = skipAbsent;
    config.test = test;
    return config;
  }

  // The shared builder methods, each answering the schema's own type, as the original's do.

  @Override
  public StringSchema label(Object label) {
    return (StringSchema) super.label(label);
  }

  @Override
  public StringSchema meta(Object metadata) {
    return (StringSchema) super.meta(metadata);
  }

  @Override
  public StringSchema strict(Object isStrict) {
    return (StringSchema) super.strict(isStrict);
  }

  @Override
  public StringSchema optional(Object message) {
    return (StringSchema) super.optional(message);
  }

  @Override
  public StringSchema defined(Object message) {
    return (StringSchema) super.defined(message);
  }

  @Override
  public StringSchema nullable(Object message) {
    return (StringSchema) super.nullable(message);
  }

  @Override
  public StringSchema nonNullable(Object message) {
    return (StringSchema) super.nonNullable(message);
  }

  @Override
  public StringSchema default$(Object def) {
    return (StringSchema) super.default$(def);
  }

  @Override
  public StringSchema transform(JsFunction fn) {
    return (StringSchema) super.transform(fn);
  }

  @Override
  public StringSchema test(Validation.TestConfig opts) {
    return (StringSchema) super.test(opts);
  }

  @Override
  public StringSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (StringSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public StringSchema typeError(Object message) {
    return (StringSchema) super.typeError(message);
  }

  @Override
  public StringSchema oneOf(JsArray enums, Object message) {
    return (StringSchema) super.oneOf(enums, message);
  }

  @Override
  public StringSchema notOneOf(JsArray enums, Object message) {
    return (StringSchema) super.notOneOf(enums, message);
  }

  @Override
  public StringSchema strip(Object strip) {
    return (StringSchema) super.strip(strip);
  }
}
