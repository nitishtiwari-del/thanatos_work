// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's number.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Num;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import java.util.List;

/**
 * number: the schema of numbers, with the coercion transform the original installs and the range, comparison
 * and integer tests.
 */
public class NumberSchema extends Schema {
  public NumberSchema() {
    super("number", (self, v) -> v instanceof Double value && !value.isNaN(), null);

    withMutation(schema -> {
      schema.transform((self, args) -> {
        Schema ctx = (Schema) self;
        Object value = args.get(0);
        if (!ctx.spec.flag("coerce")) {
          return value;
        }

        Object parsed = value;
        if (value instanceof String str) {
          String stripped = removeRegexWhitespace(str);
          if (stripped.isEmpty()) {
            return Double.NaN;
          }
          // don't use parseFloat to avoid positives on alpha-numeric strings
          parsed = Num.toNumber(stripped);
        }

        // null -> NaN isn't useful; treat all nulls as null and let it fail on nullability vs TypeErrors.
        if (ctx.isType(parsed) || parsed == null) {
          return parsed;
        }

        return Num.parseFloat(Js.toString(parsed));
      });
      return null;
    });
  }

  /** The runtime's \s character class, which a string's number form is stripped of. */
  private static String removeRegexWhitespace(String value) {
    StringBuilder out = new StringBuilder(value.length());
    for (int i = 0; i < value.length(); i++) {
      char unit = value.charAt(i);
      if (!isRegexWhitespace(unit)) {
        out.append(unit);
      }
    }
    return out.toString();
  }

  private static boolean isRegexWhitespace(char unit) {
    switch (unit) {
      case '\t':
      case '\n':
      case 0x0B:
      case '\f':
      case '\r':
      case ' ':
      case 0x00A0:
      case 0x1680:
      case 0x2028:
      case 0x2029:
      case 0x202F:
      case 0x205F:
      case 0x3000:
      case 0xFEFF:
        return true;
      default:
        return unit >= 0x2000 && unit <= 0x200A;
    }
  }

  @Override
  protected Schema blank() {
    return new NumberSchema();
  }

  /** min: the schema of numbers at or above the bound. */
  public NumberSchema min(Object min, Object message) {
    return (NumberSchema) test(testConfig(message == Undefined.VALUE ? Locale.number("min") : message,
        "min", true, JsObject.of("min", min), true,
        (self, args) -> Js.isGreaterThanOrEqual(args.get(0), ((Types.TestContext) self).resolve(min))));
  }

  /** max: the schema of numbers at or below the bound. */
  public NumberSchema max(Object max, Object message) {
    return (NumberSchema) test(testConfig(message == Undefined.VALUE ? Locale.number("max") : message,
        "max", true, JsObject.of("max", max), true,
        (self, args) -> Js.isLessThanOrEqual(args.get(0), ((Types.TestContext) self).resolve(max))));
  }

  /** lessThan: the schema of numbers strictly below the bound. */
  public NumberSchema lessThan(Object less, Object message) {
    return (NumberSchema) test(testConfig(message == Undefined.VALUE ? Locale.number("lessThan") : message,
        "max", true, JsObject.of("less", less), true,
        (self, args) -> Js.isLessThan(args.get(0), ((Types.TestContext) self).resolve(less))));
  }

  /** moreThan: the schema of numbers strictly above the bound. */
  public NumberSchema moreThan(Object more, Object message) {
    return (NumberSchema) test(testConfig(message == Undefined.VALUE ? Locale.number("moreThan") : message,
        "min", true, JsObject.of("more", more), true,
        (self, args) -> Js.isGreaterThan(args.get(0), ((Types.TestContext) self).resolve(more))));
  }

  /** positive: the schema of numbers above zero. */
  public NumberSchema positive(Object message) {
    return moreThan(0.0, message == Undefined.VALUE ? Locale.number("positive") : message);
  }

  /** negative: the schema of numbers below zero. */
  public NumberSchema negative(Object message) {
    return lessThan(0.0, message == Undefined.VALUE ? Locale.number("negative") : message);
  }

  /** integer: the schema of numbers without a fraction. */
  public NumberSchema integer(Object message) {
    return (NumberSchema) test(testConfig(message == Undefined.VALUE ? Locale.number("integer") : message,
        "integer", false, Undefined.VALUE, true,
        (self, args) -> args.get(0) instanceof Double value && Num.isInteger(value)));
  }

  /** truncate: the transform that cuts the fraction off the number. */
  public NumberSchema truncate() {
    return (NumberSchema) transform((self, args) -> {
      Object value = args.get(0);
      return !JsValues.isAbsent(value) ? Js.toInt32(Js.toNumber(value)) : value;
    });
  }

  /** round: the transform that rounds by the named method of the runtime's Math. */
  public NumberSchema round(Object method) {
    // `method?.toLowerCase() || 'round'`, the call throwing as the runtime does when it is not a function
    String normalized = "round";
    if (Js.isNotNull(method)) {
      Object lowered = Js.callFunction(Js.getMember(method, "toLowerCase"), method, java.util.List.of(),
          "method?.toLowerCase");
      normalized = Js.truthy(lowered) ? Strings.jsToString(lowered) : "round";
    }

    // this exists for symmetry with the new Math.trunc
    if (normalized.equals("trunc")) {
      return truncate();
    }

    if (!List.of("ceil", "floor", "round", "trunc").contains(normalized)) {
      throw JsThrow.typeError("Only valid options for round() are: ceil, floor, round, trunc");
    }

    String kind = normalized;
    return (NumberSchema) transform((self, args) -> {
      Object value = args.get(0);
      if (JsValues.isAbsent(value)) {
        return value;
      }
      double number = Js.toNumber(value);
      double result = switch (kind) {
        case "ceil" -> Math.ceil(number);
        case "floor" -> Math.floor(number);
        default -> Num.mathRound(number);
      };
      return result;
    });
  }

  private static Validation.TestConfig testConfig(Object message, Object name, boolean exclusive,
      Object params, boolean skipAbsent, com.jquense.yup.js.JsFunction test) {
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
  public NumberSchema label(Object label) {
    return (NumberSchema) super.label(label);
  }

  @Override
  public NumberSchema meta(Object metadata) {
    return (NumberSchema) super.meta(metadata);
  }

  @Override
  public NumberSchema strict(Object isStrict) {
    return (NumberSchema) super.strict(isStrict);
  }

  @Override
  public NumberSchema optional(Object message) {
    return (NumberSchema) super.optional(message);
  }

  @Override
  public NumberSchema defined(Object message) {
    return (NumberSchema) super.defined(message);
  }

  @Override
  public NumberSchema nullable(Object message) {
    return (NumberSchema) super.nullable(message);
  }

  @Override
  public NumberSchema nonNullable(Object message) {
    return (NumberSchema) super.nonNullable(message);
  }

  @Override
  public NumberSchema required(Object message) {
    return (NumberSchema) super.required(message);
  }

  @Override
  public NumberSchema notRequired() {
    return (NumberSchema) super.notRequired();
  }

  @Override
  public NumberSchema default$(Object def) {
    return (NumberSchema) super.default$(def);
  }

  @Override
  public NumberSchema transform(JsFunction fn) {
    return (NumberSchema) super.transform(fn);
  }

  @Override
  public NumberSchema test(Validation.TestConfig opts) {
    return (NumberSchema) super.test(opts);
  }

  @Override
  public NumberSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (NumberSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public NumberSchema typeError(Object message) {
    return (NumberSchema) super.typeError(message);
  }

  @Override
  public NumberSchema oneOf(JsArray enums, Object message) {
    return (NumberSchema) super.oneOf(enums, message);
  }

  @Override
  public NumberSchema notOneOf(JsArray enums, Object message) {
    return (NumberSchema) super.notOneOf(enums, message);
  }

  @Override
  public NumberSchema strip(Object strip) {
    return (NumberSchema) super.strip(strip);
  }
}
