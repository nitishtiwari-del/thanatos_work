// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNumber;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.PrintValue;
import java.util.ArrayList;
import java.util.List;

/**
 * The library's messages, a plain object of a section per type. The values are strings, or the
 * functions a few of them are, and the whole object is the one global state the library mutates:
 * `setLocale` changes it and the command restores it after every request.
 */
public final class Locale {
  private Locale() {}

  /** The locale object, in the order the original builds it. */
  public static final JsObject LOCALE = build();

  /** setLocale(custom): the sections and methods of the custom locale replace the library's. */
  public static void setLocale(Object custom) {
    for (String type : keysOf(custom)) {
      Object section = Js.ownMember(custom, type);
      if (section == null || section == com.jquense.yup.js.JsNull.NULL) {
        throw JsError.typeError("Cannot convert undefined or null to object");
      }
      for (String method : keysOf(section)) {
        Object target = Js.ownMember(LOCALE, type);
        if (target instanceof JsObject object) {
          object.set(method, Js.ownMember(section, method));
        } else {
          throw JsError.typeError(cannotSet(target, method));
        }
      }
    }
  }

  private static List<String> keysOf(Object value) {
    if (value instanceof JsObject o) return o.keys();
    if (value instanceof JsArray a) return a.keys();
    if (value instanceof String s) {
      // Object.keys of a string carries its own enumerable members: the characters.
      List<String> keys = new ArrayList<>();
      for (int i = 0; i < s.length(); i++) keys.add(JsObject.keyOfIndex(i));
      return keys;
    }
    return new ArrayList<>();
  }

  /** The runtime's own error for writing a member onto a value that cannot take one. */
  private static String cannotSet(Object target, String member) {
    if (target == null) return "Cannot set properties of undefined (setting '" + member + "')";
    if (target == com.jquense.yup.js.JsNull.NULL) {
      return "Cannot set properties of null (setting '" + member + "')";
    }
    if (target instanceof String string) {
      return "Cannot create property '" + member + "' on string '" + string + "'";
    }
    if (target instanceof Double number) {
      return "Cannot create property '" + member + "' on number '" + JsNumber.toString(number) + "'";
    }
    if (target instanceof Boolean bool) {
      return "Cannot create property '" + member + "' on boolean '" + bool + "'";
    }
    return "Cannot create property '" + member + "' on " + PrintValue.printValue(target, false);
  }

  /** The sections of the locale, as the command's snapshot takes them. */
  public static List<String> snapshotKeys() {
    return LOCALE.keys();
  }

  /** A shallow copy of every section of the locale, as the command's snapshot takes them. */
  public static List<JsObject> snapshot() {
    List<JsObject> out = new ArrayList<>();
    for (String section : LOCALE.keys()) {
      out.add(((JsObject) LOCALE.get(section)).copy());
    }
    return out;
  }

  /** The message of a section and method, as the library reads it. */
  public static Object message(String section, String method) {
    Object target = Js.ownMember(LOCALE, section);
    return target instanceof JsObject o ? o.get(method) : null;
  }

  private static JsObject build() {
    JsObject mixed = new JsObject();
    mixed.set("default", "${path} is invalid");
    mixed.set("required", "${path} is a required field");
    mixed.set("defined", "${path} must be defined");
    mixed.set("notNull", "${path} cannot be null");
    mixed.set("oneOf", "${path} must be one of the following values: ${values}");
    mixed.set("notOneOf", "${path} must not be one of the following values: ${values}");
    mixed.set(
        "notType",
        new JsFunction("notType") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            JsObject params = args.length > 0 && args[0] instanceof JsObject o ? o : new JsObject();
            Object path = params.get("path");
            Object type = params.get("type");
            Object value = params.get("value");
            Object originalValue = params.get("originalValue");
            String castMsg =
                !com.jquense.yup.js.Js.nullish(originalValue)
                        && !com.jquense.yup.js.Js.strictEquals(originalValue, value)
                    ? " (cast from the value `" + PrintValue.printValue(originalValue, true) + "`)."
                    : ".";
            if (!"mixed".equals(type)) {
              return path
                  + " must be a `"
                  + type
                  + "` type, but the final value was: `"
                  + PrintValue.printValue(value, true)
                  + "`"
                  + castMsg;
            }
            return path
                + " must match the configured type. The validated value was: `"
                + PrintValue.printValue(value, true)
                + "`"
                + castMsg;
          }
        });

    JsObject string = new JsObject();
    string.set("length", "${path} must be exactly ${length} characters");
    string.set("min", "${path} must be at least ${min} characters");
    string.set("max", "${path} must be at most ${max} characters");
    string.set("matches", "${path} must match the following: \"${regex}\"");
    string.set("email", "${path} must be a valid email");
    string.set("url", "${path} must be a valid URL");
    string.set("uuid", "${path} must be a valid UUID");
    string.set("datetime", "${path} must be a valid ISO date-time");
    string.set(
        "datetime_precision",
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

    JsObject bool = new JsObject();
    bool.set("isValue", "${path} field must be ${value}");

    JsObject object = new JsObject();
    object.set("noUnknown", "${path} field has unspecified keys: ${unknown}");
    object.set("exact", "${path} object contains unknown properties: ${properties}");

    JsObject array = new JsObject();
    array.set("min", "${path} field must have at least ${min} items");
    array.set("max", "${path} field must have less than or equal to ${max} items");
    array.set("length", "${path} must have ${length} items");

    JsObject tuple = new JsObject();
    tuple.set(
        "notType",
        new JsFunction("notType") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            JsObject params = args.length > 0 && args[0] instanceof JsObject o ? o : new JsObject();
            Object path = params.get("path");
            Object value = params.get("value");
            Object spec = params.get("spec");
            JsObject specObject = spec instanceof JsObject o ? o : new JsObject();
            List<Object> types =
                specObject.get("types") instanceof JsArray a ? a.elements() : new ArrayList<>();
            double typeLen = types.size();
            if (value instanceof JsArray array) {
              if (array.size() < typeLen) {
                return path
                    + " tuple value has too few items, expected a length of "
                    + com.jquense.yup.js.JsNumber.toString(typeLen)
                    + " but got "
                    + com.jquense.yup.js.JsNumber.toString(array.size())
                    + " for value: `"
                    + PrintValue.printValue(value, true)
                    + "`";
              }
              if (array.size() > typeLen) {
                return path
                    + " tuple value has too many items, expected a length of "
                    + com.jquense.yup.js.JsNumber.toString(typeLen)
                    + " but got "
                    + com.jquense.yup.js.JsNumber.toString(array.size())
                    + " for value: `"
                    + PrintValue.printValue(value, true)
                    + "`";
              }
            }
            return ValidationError.formatError(mixed.get("notType"), params);
          }
        });

    JsObject locale = new JsObject();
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
