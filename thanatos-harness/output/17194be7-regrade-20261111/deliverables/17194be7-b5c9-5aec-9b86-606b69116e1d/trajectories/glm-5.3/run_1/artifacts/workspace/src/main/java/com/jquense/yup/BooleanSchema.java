// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's boolean.ts.
package com.jquense.yup;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;

/** boolean: the schema of true and false, with the strings and numbers the coercion accepts. */
public class BooleanSchema extends Schema {
  private static final JsRegExp TRUE_VALUES = JsRegExp.create("^(true|1)$", "i");
  private static final JsRegExp FALSE_VALUES = JsRegExp.create("^(false|0)$", "i");

  public BooleanSchema() {
    super("boolean", (self, v) -> v instanceof Boolean, null);

    withMutation(schema -> {
      schema.transform((self, args) -> {
        Schema ctx = (Schema) self;
        Object value = args.get(0);
        if (ctx.spec.flag("coerce") && !ctx.isType(value)) {
          String strValue = Strings.jsToString(value);
          if (TRUE_VALUES.test(strValue)) {
            return Boolean.TRUE;
          }
          if (FALSE_VALUES.test(strValue)) {
            return Boolean.FALSE;
          }
        }
        return value;
      });
      return null;
    });
  }

  /**
   * The override the original carries: it always forwards one argument, so the no-argument form of the
   * base's {@code default}, which answers the current default, is never reached from a boolean schema.
   */
  @Override
  public BooleanSchema default$(Object def) {
    return (BooleanSchema) super.default$(def);
  }

  private static boolean isBooleanValue(Object v) {
    return v instanceof Boolean;
  }

  @Override
  protected Schema blank() {
    return new BooleanSchema();
  }

  /** isTrue: the schema that only accepts true. */
  public BooleanSchema isTrue(Object message) {
    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message == Undefined.VALUE ? Locale.boolean$("isValue") : message;
    config.name = "is-value";
    config.exclusive = true;
    config.params = JsObject.of("value", "true");
    config.test = (self, args) -> JsValues.isAbsent(args.get(0)) || args.get(0) == Boolean.TRUE;
    return (BooleanSchema) test(config);
  }

  /** isFalse: the schema that only accepts false. */
  public BooleanSchema isFalse(Object message) {
    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message == Undefined.VALUE ? Locale.boolean$("isValue") : message;
    config.name = "is-value";
    config.exclusive = true;
    config.params = JsObject.of("value", "false");
    config.test = (self, args) -> JsValues.isAbsent(args.get(0)) || args.get(0) == Boolean.FALSE;
    return (BooleanSchema) test(config);
  }

  // The shared builder methods, each answering the schema's own type, as the original's do.

  @Override
  public BooleanSchema label(Object label) {
    return (BooleanSchema) super.label(label);
  }

  @Override
  public BooleanSchema meta(Object metadata) {
    return (BooleanSchema) super.meta(metadata);
  }

  @Override
  public BooleanSchema strict(Object isStrict) {
    return (BooleanSchema) super.strict(isStrict);
  }

  @Override
  public BooleanSchema optional(Object message) {
    return (BooleanSchema) super.optional(message);
  }

  @Override
  public BooleanSchema defined(Object message) {
    return (BooleanSchema) super.defined(message);
  }

  @Override
  public BooleanSchema nullable(Object message) {
    return (BooleanSchema) super.nullable(message);
  }

  @Override
  public BooleanSchema nonNullable(Object message) {
    return (BooleanSchema) super.nonNullable(message);
  }

  @Override
  public BooleanSchema required(Object message) {
    return (BooleanSchema) super.required(message);
  }

  @Override
  public BooleanSchema notRequired() {
    return (BooleanSchema) super.notRequired();
  }

  @Override
  public BooleanSchema transform(JsFunction fn) {
    return (BooleanSchema) super.transform(fn);
  }

  @Override
  public BooleanSchema test(Validation.TestConfig opts) {
    return (BooleanSchema) super.test(opts);
  }

  @Override
  public BooleanSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (BooleanSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public BooleanSchema typeError(Object message) {
    return (BooleanSchema) super.typeError(message);
  }

  @Override
  public BooleanSchema oneOf(JsArray enums, Object message) {
    return (BooleanSchema) super.oneOf(enums, message);
  }

  @Override
  public BooleanSchema notOneOf(JsArray enums, Object message) {
    return (BooleanSchema) super.notOneOf(enums, message);
  }

  @Override
  public BooleanSchema strip(Object strip) {
    return (BooleanSchema) super.strip(strip);
  }
}
