/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;

/** {@code tuple()}: an array of a fixed length, one schema per position. */
public final class TupleSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  public TupleSchema(Object schemas) {
    super("tuple", (schema, value) -> {
      Object types = schema.spec().types();
      return JS.isArray(value)
          && JS.strictEq((double) ((JSArray) value).length(), JS.get(types, "length"));
    }, JSObject.of("types", schemas));
    withMutation(schema -> {
      typeError(Locale.TUPLE.get("notType"));
      return null;
    });
  }

  private TupleSchema(boolean shell) {
    super();
  }

  @Override
  protected Object castInternal(Object rawValue, Options givenOptions) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object types = spec.types();
    Object value = super.castInternal(rawValue, options);
    if (!typeCheck.test(this, value)) return value;

    JSArray array = (JSArray) value;
    boolean changed = false;
    JSArray castArray = new JSArray();
    JSArray typeList = (JSArray) types;
    for (int index = 0; index < typeList.length(); index++) {
      Object type = typeList.get(index);
      Object item = array.get(index);
      Options itemOptions = Options.from(options);
      itemOptions.put("path", options.pathText() + "[" + index + "]");
      Object castElement = castElement(type, item, itemOptions);
      if (!JS.strictEq(castElement, item)) changed = true;
      castArray.push(castElement);
    }
    return changed ? castArray : value;
  }

  private static Object castElement(Object schema, Object value, Options options) {
    if (schema instanceof ISchema) return ((ISchema) schema).cast(value, options);
    throw JSError.typeError("type.cast is not a function");
  }

  @Override
  protected void validateInternal(Object rawValue, Options givenOptions, PanicWithValue panic,
      NextWithValue next) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object types = spec.types();

    super.validateInternal(rawValue, options, panic, (tupleErrors, value) -> {
      // The elements are validated whatever `recursive` says.
      if (!typeCheck.test(this, value)) {
        next.call(tupleErrors, value);
        return;
      }
      Object originalParent =
          JS.nullish(options.originalValue()) ? rawValue : options.originalValue();
      List<Test> tests = new ArrayList<>();
      JSArray typeList = (JSArray) types;
      for (int index = 0; index < typeList.length(); index++) {
        tests.add(nestedTest(typeList.get(index), new ISchema.NestedTestConfig(options, value,
            originalParent, options.path(), JSUndefined.VALUE, (double) index)));
      }
      runTests(new TestRun(tests, options.path(), options, originalParent, value), panic,
          (innerErrors, ignored) -> {
            List<ValidationError> merged = new ArrayList<>(innerErrors);
            merged.addAll(tupleErrors);
            next.call(merged, value);
          });
    });
  }

  private static Test nestedTest(Object schema, ISchema.NestedTestConfig config) {
    if (schema instanceof ISchema) return ((ISchema) schema).asNestedTest(config);
    throw JSError.typeError("itemSchema.asNestedTest is not a function");
  }

  @Override
  public Object describe(Options options) {
    TupleSchema next = (TupleSchema) (options != null ? resolve(options) : this).clone();
    JSObject base = (JSObject) super.describe(options);
    JSArray described = new JSArray();
    Object types = next.spec.types();
    if (types instanceof JSArray) {
      JSArray typeList = (JSArray) types;
      for (int index = 0; index < typeList.length(); index++) {
        Options innerOptions = options;
        if (options != null && JS.truthy(options.value())) {
          innerOptions = Options.from(options);
          innerOptions.put("parent", options.value());
          innerOptions.put("value", JS.get(options.value(), String.valueOf(index)));
        }
        described.push(describeOf(typeList.get(index), innerOptions));
      }
    } else {
      throw JSError.typeError("next.spec.types.map is not a function");
    }
    base.put("innerType", described);
    return base;
  }

  private static Object describeOf(Object schema, Options options) {
    if (schema instanceof ISchema) return ((ISchema) schema).describe(options);
    throw JSError.typeError("schema.describe is not a function");
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(tuple, ...)} extends. */
  public static Proto tupleProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new TupleSchema(true);
  }
}
