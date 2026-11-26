// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's locale.ts and setLocale.ts: the messages the library reports, as one mutable object the
// setLocale operation merges into, section by section and message by message.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.NullPrototype;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.PrintValue;
import java.util.ArrayList;
import java.util.List;

/**
 * The library's default locale: the message of every built-in failure, as strings with placeholders or as
 * functions of the message parameters. The locale is a single global object, whose members setLocale
 * replaces and the command restores after each request.
 */
public final class Locale {
  private static final JsObject LOCALE = build();

  private Locale() {}

  /** The locale object itself, the sections the library's messages live in. */
  public static JsObject locale() {
    return LOCALE;
  }

  /** The message of a section and key, as the library reads it at the moment it builds a schema. */
  public static Object message(String section, String key) {
    JsObject sectionObject = (JsObject) Js.getMember(LOCALE, section);
    return Js.getMember(sectionObject, key);
  }

  /** The mixed section's message, which the base schema's builder methods default to. */
  public static Object mixed(String key) {
    return message("mixed", key);
  }

  /** The string section's message. */
  public static Object string(String key) {
    return message("string", key);
  }

  /** The number section's message. */
  public static Object number(String key) {
    return message("number", key);
  }

  /** The date section's message. */
  public static Object date(String key) {
    return message("date", key);
  }

  /** The object section's message. */
  public static Object object(String key) {
    return message("object", key);
  }

  /** The array section's message. */
  public static Object array(String key) {
    return message("array", key);
  }

  /** The boolean section's message. */
  public static Object boolean$(String key) {
    return message("boolean", key);
  }

  /** The tuple section's message. */
  public static Object tuple(String key) {
    return message("tuple", key);
  }

  /**
   * setLocale: the custom messages merged into the locale, section by section and message by message, as the
   * original's Object.assign of the custom onto the locale's sections does.
   */
  public static void setLocale(Object custom) {
    for (String type : Js.objectKeys(custom)) {
      Object section = Js.getMember(custom, type);
      Object target = Js.getMember(LOCALE, type);
      for (String method : Js.objectKeys(section)) {
        Js.setMember(target, method, Js.getMember(section, method));
      }
    }
  }

  /**
   * The locale's snapshot at startup: the sections and the messages the command restores after each request
   * that changed them.
   */
  public static List<Object> snapshot() {
    List<Object> sections = new ArrayList<>();
    for (String section : LOCALE.keys()) {
      JsObject saved = new JsObject();
      JsObject target = (JsObject) LOCALE.get(section);
      for (String key : target.keys()) {
        saved.set(key, target.get(key));
      }
      JsObject pair = new JsObject();
      pair.set("section", section);
      pair.set("saved", saved);
      sections.add(pair);
    }
    return sections;
  }

  /** The restoration of the locale to its snapshot: the changed messages back, the added ones deleted. */
  public static void restore(List<Object> snapshot) {
    for (Object entry : snapshot) {
      JsObject pair = (JsObject) entry;
      String section = (String) pair.get("section");
      JsObject saved = (JsObject) pair.get("saved");
      JsObject target = (JsObject) LOCALE.get(section);
      List<String> removed = new ArrayList<>();
      for (String key : target.keys()) {
        if (!saved.has(key)) {
          removed.add(key);
        }
      }
      for (String key : removed) {
        target.delete(key);
      }
      target.assign(saved);
    }
  }

  /** The locale object, which Object.create(null) gives no prototype. */
  private static final class NullProtoLocale extends JsObject implements NullPrototype {}

  private static JsObject build() {
    // mixed.notType, the type mismatch message, a function of the message parameters.
    JsFunction notType = JsFunction.named("notType", (self, args) -> {
      JsObject params = (JsObject) args.get(0);
      Object path = params.get("path");
      Object type = params.get("type");
      Object value = params.get("value");
      Object originalValue = params.get("originalValue");
      String castMsg = originalValue != null && originalValue != Undefined.VALUE
          && !Js.strictEquals(originalValue, value)
              ? " (cast from the value `" + PrintValue.printValue(originalValue, true) + "`)."
              : ".";
      if (!Js.strictEquals(type, "mixed")) {
        return Strings.jsToString(path) + " must be a `" + Strings.jsToString(type) + "` type, "
            + "but the final value was: `" + PrintValue.printValue(value, true) + "`" + castMsg;
      }
      return Strings.jsToString(path) + " must match the configured type. "
          + "The validated value was: `" + PrintValue.printValue(value, true) + "`" + castMsg;
    });

    // tuple.notType, the tuple mismatch message, a function of the value and the schema's spec.
    JsFunction tupleNotType = JsFunction.named("notType", (self, args) -> {
      JsObject params = (JsObject) args.get(0);
      Object path = params.get("path");
      Object value = params.get("value");
      Object spec = params.get("spec");
      Object types = Js.getMember(Js.getMember(spec, "types"), "length");
      double typeLen = Js.toNumber(types);
      if (value instanceof com.jquense.yup.js.JsArray array) {
        double valueLen = array.length();
        if (valueLen < typeLen) {
          return Strings.jsToString(path) + " tuple value has too few items, expected a length of "
              + com.jquense.yup.js.Num.toString(typeLen) + " but got "
              + com.jquense.yup.js.Num.toString(valueLen) + " for value: `"
              + PrintValue.printValue(value, true) + "`";
        }
        if (valueLen > typeLen) {
          return Strings.jsToString(path) + " tuple value has too many items, expected a length of "
              + com.jquense.yup.js.Num.toString(typeLen) + " but got "
              + com.jquense.yup.js.Num.toString(valueLen) + " for value: `"
              + PrintValue.printValue(value, true) + "`";
        }
      }
      return ValidationError.formatError(mixed("notType"), params);
    });

    JsObject mixed = new JsObject();
    mixed.set("default", "${path} is invalid");
    mixed.set("required", "${path} is a required field");
    mixed.set("defined", "${path} must be defined");
    mixed.set("notNull", "${path} cannot be null");
    mixed.set("oneOf", "${path} must be one of the following values: ${values}");
    mixed.set("notOneOf", "${path} must not be one of the following values: ${values}");
    mixed.set("notType", notType);

    JsObject string = new JsObject();
    string.set("length", "${path} must be exactly ${length} characters");
    string.set("min", "${path} must be at least ${min} characters");
    string.set("max", "${path} must be at most ${max} characters");
    string.set("matches", "${path} must match the following: \"${regex}\"");
    string.set("email", "${path} must be a valid email");
    string.set("url", "${path} must be a valid URL");
    string.set("uuid", "${path} must be a valid UUID");
    string.set("datetime", "${path} must be a valid ISO date-time");
    string.set("datetime_precision",
        "${path} must be a valid ISO date-time with a sub-second precision of exactly ${precision} digits");
    string.set("datetime_offset", "${path} must be a valid ISO date-time with UTC \"Z\" timezone");
    string.set("trim", "${path} must be a trimmed string");
    string.set("lowercase", "${path} must be a lowercase string");
    string.set("uppercase", "${path} must be a upper case string");

    JsObject number = new JsObject();
    number.set("min", "${path} must be greater than or equal to ${min}");
    number.set("max", "${path} must be less than or equal to ${max}");
    number.set("lessThan", "${path} must be less than ${less}");
    number.set("moreThan", "${path} must be greater than ${more}");
    number.set("positive", "${path} must be a positive number");
    number.set("negative", "${path} must be a negative number");
    number.set("integer", "${path} must be an integer");

    JsObject date = new JsObject();
    date.set("min", "${path} field must be later than ${min}");
    date.set("max", "${path} field must be at earlier than ${max}");

    JsObject object = new JsObject();
    object.set("noUnknown", "${path} field has unspecified keys: ${unknown}");
    object.set("exact", "${path} object contains unknown properties: ${properties}");

    JsObject array = new JsObject();
    array.set("min", "${path} field must have at least ${min} items");
    array.set("max", "${path} field must have less than or equal to ${max} items");
    array.set("length", "${path} must have ${length} items");

    JsObject bool = new JsObject();
    bool.set("isValue", "${path} field must be ${value}");

    JsObject tuple = new JsObject();
    tuple.set("notType", tupleNotType);

    // Object.assign(Object.create(null), {...}): the locale object has no prototype, so its inherited
    // members are undefined and setLocale's assignment to a section that is not one of its own fails on it
    JsObject locale = new NullProtoLocale();
    locale.set("mixed", mixed);
    locale.set("string", string);
    locale.set("number", number);
    locale.set("date", date);
    locale.set("object", object);
    locale.set("array", array);
    locale.set("boolean", bool);
    locale.set("tuple", tuple);
    return locale;
  }
}
