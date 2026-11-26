// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's mixed.ts and boolean.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import java.util.List;

/** mixed: the schema of any value, with the check of the options it is given. */
public class MixedSchema extends Schema {
  /** The check every mixed schema starts with, one function shared as the original's is. */
  private static final JsFunction RETURNS_TRUE = (self, args) -> Boolean.TRUE;

  public MixedSchema(Object spec) {
    super(typeOf(spec), checkOf(spec), specOptions(spec));
  }

  /** The options the base schema is built from: a check function, or the options' members on top. */
  private static JsObject specOptions(Object spec) {
    JsObject options = JsObject.of("type", "mixed", "check", RETURNS_TRUE);
    if (spec instanceof JsFunction) {
      options.set("check", spec);
      return options;
    }
    if (spec instanceof JsObject object) {
      for (String key : object.keys()) {
        options.set(key, object.get(key));
      }
    }
    return options;
  }

  /** The type the options name, which the original's spread of the spec can replace. */
  private static Object typeOf(Object spec) {
    if (spec instanceof JsFunction) {
      return "mixed";
    }
    if (spec instanceof JsObject object && object.has("type")) {
      return object.get("type");
    }
    return "mixed";
  }

  /** The check the options carry, called with the schema as the receiver, as the original calls it. */
  private static TypeCheck checkOf(Object spec) {
    Object check = spec instanceof JsFunction ? spec
        : spec instanceof JsObject object && object.has("check") ? object.get("check")
        : RETURNS_TRUE;
    return (self, value) -> Js.truthy(Js.callFunction(check, self, java.util.Arrays.asList(value), "check"));
  }

  @Override
  protected Schema blank() {
    return new MixedSchema(null);
  }

  // The shared builder methods, each answering the schema's own type, as the original's do.

  @Override
  public MixedSchema label(Object label) {
    return (MixedSchema) super.label(label);
  }

  @Override
  public MixedSchema meta(Object metadata) {
    return (MixedSchema) super.meta(metadata);
  }

  @Override
  public MixedSchema strict(Object isStrict) {
    return (MixedSchema) super.strict(isStrict);
  }

  @Override
  public MixedSchema optional(Object message) {
    return (MixedSchema) super.optional(message);
  }

  @Override
  public MixedSchema defined(Object message) {
    return (MixedSchema) super.defined(message);
  }

  @Override
  public MixedSchema nullable(Object message) {
    return (MixedSchema) super.nullable(message);
  }

  @Override
  public MixedSchema nonNullable(Object message) {
    return (MixedSchema) super.nonNullable(message);
  }

  @Override
  public MixedSchema required(Object message) {
    return (MixedSchema) super.required(message);
  }

  @Override
  public MixedSchema notRequired() {
    return (MixedSchema) super.notRequired();
  }

  @Override
  public MixedSchema default$(Object def) {
    return (MixedSchema) super.default$(def);
  }

  @Override
  public MixedSchema transform(JsFunction fn) {
    return (MixedSchema) super.transform(fn);
  }

  @Override
  public MixedSchema test(Validation.TestConfig opts) {
    return (MixedSchema) super.test(opts);
  }

  @Override
  public MixedSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (MixedSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public MixedSchema typeError(Object message) {
    return (MixedSchema) super.typeError(message);
  }

  @Override
  public MixedSchema oneOf(JsArray enums, Object message) {
    return (MixedSchema) super.oneOf(enums, message);
  }

  @Override
  public MixedSchema notOneOf(JsArray enums, Object message) {
    return (MixedSchema) super.notOneOf(enums, message);
  }

  @Override
  public MixedSchema strip(Object strip) {
    return (MixedSchema) super.strip(strip);
  }
}
