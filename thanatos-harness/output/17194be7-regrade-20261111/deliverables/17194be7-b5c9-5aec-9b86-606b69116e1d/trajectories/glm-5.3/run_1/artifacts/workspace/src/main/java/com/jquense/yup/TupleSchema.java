// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's tuple.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Strings;
import java.util.ArrayList;
import java.util.List;
import java.util.function.BiConsumer;

/**
 * tuple: the schema of fixed-length lists, one schema per position, which casts and validates each item
 * against the schema of its place.
 */
public class TupleSchema extends Schema {
  public TupleSchema(Object schemas) {
    super("tuple", (self, v) -> v instanceof JsArray array
        && (double) array.length() == Js.toNumber(Js.getMember(Js.getMember(self.spec, "types"), "length")),
        JsObject.of("types", schemas));

    withMutation(schema -> {
      schema.typeError(Locale.tuple("notType"));
      return null;
    });
  }

  /** The tuple's type check: a list of the length the positions describe. */
  @Override
  public boolean typeCheck(Object value) {
    // `Array.isArray(v) && v.length === types.length`: the array check first, as the original reads it.
    if (!(value instanceof JsArray array)) {
      return false;
    }
    Object types = spec.get("types");
    double length = Js.toNumber(Js.getMember(types, "length"));
    return (double) array.length() == length;
  }

  /** The schemas of the tuple's positions, as the spec's types member. */
  public List<Ischema> types() {
    List<Ischema> out = new ArrayList<>();
    Object types = spec.get("types");
    if (types instanceof JsArray array) {
      for (int i = 0; i < array.length(); i++) {
        out.add((Ischema) array.get(i));
      }
    }
    return out;
  }

  @Override
  protected Schema blank() {
    return new TupleSchema(null);
  }

  /** The cast of the tuple, with every item cast by the schema of its position. */
  @Override
  protected Object castInternal(Object value, Types.InternalOptions options) {
    Object castValue = super.castInternal(value, options);

    if (!typeCheck(castValue)) {
      return castValue;
    }

    List<Ischema> types = types();
    JsArray array = (JsArray) castValue;
    boolean isChanged = false;
    JsArray castArray = new JsArray(types.size());
    for (int idx = 0; idx < types.size(); idx++) {
      Object element = array.get(idx);
      Types.InternalOptions elementOptions = options == null
          ? new Types.InternalOptions()
          : options.copy();
      elementOptions.path = (options != null && Js.truthy(options.path)
          ? Strings.jsToString(options.path) : "") + "[" + idx + "]";
      Object castElement = types.get(idx).cast(element, elementOptions);
      if (!Js.strictEquals(castElement, element)) {
        isChanged = true;
      }
      castArray.set(idx, castElement);
    }

    return isChanged ? castArray : castValue;
  }

  /** The validation of the tuple, with every item validated as a nested test of its position. */
  @Override
  protected void validateInternal(Object value, Types.InternalOptions options, Types.SchemaPanic panic,
      BiConsumer<List<ValidationError>, Object> next) {
    List<Ischema> itemTypes = types();

    super.validateInternal(value, options, panic, (tupleErrors, castValue) -> {
      // intentionally not respecting recursive
      if (!typeCheck(castValue)) {
        next.accept(tupleErrors, castValue);
        return;
      }

      List<Validation> tests = new ArrayList<>();
      for (int index = 0; index < itemTypes.size(); index++) {
        tests.add(itemTypes.get(index).asNestedTest(null, (double) index, castValue,
            options == null ? com.jquense.yup.js.Undefined.VALUE : options.path,
            options != null && Js.isNotNull(options.originalValue) ? options.originalValue : value,
            options));
      }

      runTests(new Types.TestOptions(castValue, options == null ? com.jquense.yup.js.Undefined.VALUE
          : options.path, options,
          options != null && Js.isNotNull(options.originalValue) ? options.originalValue : value, this),
          tests, panic,
          (innerTypeErrors, validated) -> {
            List<ValidationError> all = new ArrayList<>(innerTypeErrors);
            all.addAll(tupleErrors);
            next.accept(all, validated);
          });
    });
  }

  /** The schema's description, with the positions' descriptions as the innerType member. */
  @Override
  public JsObject describe(Types.InternalOptions options) {
    TupleSchema next = Js.truthy(options) ? (TupleSchema) resolve(options) : this;
    JsObject base = super.describe(options);
    JsArray innerTypes = new JsArray();
    for (int index = 0; index < next.types().size(); index++) {
      Types.InternalOptions innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.value)) {
        innerOptions = innerOptions.copy();
        innerOptions.parent = innerOptions.value;
        innerOptions.value = Js.getMember(innerOptions.value, String.valueOf(index));
        innerOptions.valueSet = true;
      }
      innerTypes.push(next.types().get(index).describe(innerOptions));
    }
    base.set("innerType", innerTypes);
    return base;
  }

  // The shared builder methods, each answering the schema's own type, as the original's do.

  @Override
  public TupleSchema label(Object label) {
    return (TupleSchema) super.label(label);
  }

  @Override
  public TupleSchema meta(Object metadata) {
    return (TupleSchema) super.meta(metadata);
  }

  @Override
  public TupleSchema strict(Object isStrict) {
    return (TupleSchema) super.strict(isStrict);
  }

  @Override
  public TupleSchema optional(Object message) {
    return (TupleSchema) super.optional(message);
  }

  @Override
  public TupleSchema defined(Object message) {
    return (TupleSchema) super.defined(message);
  }

  @Override
  public TupleSchema nullable(Object message) {
    return (TupleSchema) super.nullable(message);
  }

  @Override
  public TupleSchema nonNullable(Object message) {
    return (TupleSchema) super.nonNullable(message);
  }

  @Override
  public TupleSchema required(Object message) {
    return (TupleSchema) super.required(message);
  }

  @Override
  public TupleSchema notRequired() {
    return (TupleSchema) super.notRequired();
  }

  @Override
  public TupleSchema default$(Object def) {
    return (TupleSchema) super.default$(def);
  }

  @Override
  public TupleSchema transform(JsFunction fn) {
    return (TupleSchema) super.transform(fn);
  }

  @Override
  public TupleSchema test(Validation.TestConfig opts) {
    return (TupleSchema) super.test(opts);
  }

  @Override
  public TupleSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (TupleSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public TupleSchema typeError(Object message) {
    return (TupleSchema) super.typeError(message);
  }

  @Override
  public TupleSchema oneOf(JsArray enums, Object message) {
    return (TupleSchema) super.oneOf(enums, message);
  }

  @Override
  public TupleSchema notOneOf(JsArray enums, Object message) {
    return (TupleSchema) super.notOneOf(enums, message);
  }

  @Override
  public TupleSchema strip(Object strip) {
    return (TupleSchema) super.strip(strip);
  }
}
