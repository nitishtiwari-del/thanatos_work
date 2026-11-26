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
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;
import org.yup.util.ParseJson;
import org.yup.util.PrintValue;

/** {@code array()}: arrays, and the schema of their elements. */
public final class ArraySchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  /** The schema of the elements, or undefined when the array has no element schema. */
  private Object innerType = JSUndefined.VALUE;

  public ArraySchema(Object type) {
    super("array", (schema, value) -> JS.isArray(value), JSObject.of("types", type));
    this.innerType = type;
  }

  public ArraySchema() {
    this(JSUndefined.VALUE);
  }

  private ArraySchema(boolean shell) {
    super();
  }

  public Object innerType() {
    return innerType;
  }

  /** Replaces the element schema in place, as {@code deepPartial} does. */
  void setInnerType(Object schema) {
    this.innerType = schema;
  }

  @Override
  protected Object castInternal(Object rawValue, Options givenOptions) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object value = super.castInternal(rawValue, options);
    if (!typeCheck.test(this, value) || !JS.truthy(innerType)) return value;

    JSArray array = (JSArray) value;
    boolean changed = false;
    // Array.prototype.map leaves the empty slots of a sparse array alone.
    JSArray castArray = new JSArray(array.length());
    for (int index = 0; index < array.length(); index++) {
      if (!array.hasIndex(index)) continue;
      Object item = array.get(index);
      Options itemOptions = Options.from(options);
      itemOptions.put("path", options.pathText() + "[" + index + "]");
      Object castElement = castElement(innerType, item, itemOptions);
      if (!JS.strictEq(castElement, item)) changed = true;
      castArray.set(index, castElement);
    }
    return changed ? castArray : value;
  }

  private static Object castElement(Object schema, Object value, Options options) {
    if (schema instanceof ISchema) return ((ISchema) schema).cast(value, options);
    throw JSError.typeError("this.innerType.cast is not a function");
  }

  @Override
  protected void validateInternal(Object rawValue, Options givenOptions, PanicWithValue panic,
      NextWithValue next) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object recursive = JS.nullish(options.recursive()) ? spec.recursive() : options.recursive();

    super.validateInternal(rawValue, options, panic, (arrayErrors, value) -> {
      if (!JS.truthy(recursive) || !JS.truthy(innerType) || !typeCheck.test(this, value)) {
        next.call(arrayErrors, value);
        return;
      }
      Object originalParent =
          JS.nullish(options.originalValue()) ? rawValue : options.originalValue();
      JSArray array = (JSArray) value;
      List<Test> tests = new ArrayList<>();
      for (int index = 0; index < array.length(); index++) {
        tests.add(nestedTest(innerType, new ISchema.NestedTestConfig(options, value, originalParent,
            options.path(), JSUndefined.VALUE, (double) index)));
      }
      runTests(new TestRun(tests, options.path(), options, originalParent, value), panic,
          (innerErrors, ignored) -> {
            List<ValidationError> merged = new ArrayList<>(innerErrors);
            merged.addAll(arrayErrors);
            next.call(merged, value);
          });
    });
  }

  private static Test nestedTest(Object schema, ISchema.NestedTestConfig config) {
    if (schema instanceof ISchema) return ((ISchema) schema).asNestedTest(config);
    throw JSError.typeError("innerType.asNestedTest is not a function");
  }

  @Override
  public ArraySchema clone(JSObject specOverrides) {
    ArraySchema next = (ArraySchema) super.clone(specOverrides);
    next.innerType = innerType;
    return next;
  }

  /** {@code array().json()}. */
  public Schema json() {
    return transform(ParseJson.TRANSFORM);
  }

  @Override
  public Schema concat(Object other) {
    ArraySchema next = (ArraySchema) super.concat(other);
    next.innerType = innerType;
    Object otherInner = JS.optionalGet(other, "innerType");
    if (JS.truthy(otherInner)) {
      next.innerType = JS.truthy(next.innerType)
          ? concatInner(next.innerType, otherInner) : otherInner;
    }
    return next;
  }

  private static Object concatInner(Object left, Object right) {
    if (left instanceof Schema) return ((Schema) left).concat(right);
    throw JSError.typeError("next.innerType.concat is not a function");
  }

  /** {@code array().of(schema)}. */
  public Schema of(Object schema) {
    ArraySchema next = (ArraySchema) clone();
    if (!Yup.isSchema(schema)) {
      throw JSError.typeError("`array.of()` sub-schema must be a valid yup schema not: "
          + PrintValue.printValue(schema));
    }
    next.innerType = schema;
    Spec spec = new Spec();
    spec.putAll(next.spec);
    spec.put("types", schema);
    next.spec = spec;
    return next;
  }

  /** {@code array().length(length, message)}. */
  public Schema length(Object... args) {
    Object length = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.ARRAY.get("length");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "length",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("length", length),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          return JS.strictEq(JS.get(value, "length"), ctx.resolve(length));
        })).raw());
  }

  /** {@code array().min(min, message)}. */
  public Schema min(Object... args) {
    Object min = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object given = args.length > 1 ? args[1] : JSUndefined.VALUE;
    Object message = JS.truthy(given) ? given : Locale.ARRAY.get("min");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "min",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("min", min),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          return JS.ge(JS.get(value, "length"), ctx.resolve(min));
        })).raw());
  }

  /** {@code array().max(max, message)}. */
  public Schema max(Object... args) {
    Object max = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object given = args.length > 1 ? args[1] : JSUndefined.VALUE;
    Object message = JS.truthy(given) ? given : Locale.ARRAY.get("max");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "max",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("max", max),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          return JS.le(JS.get(value, "length"), ctx.resolve(max));
        })).raw());
  }

  /** {@code array().ensure()}. */
  public Schema ensure() {
    Schema withDefault = (Schema) defaultMethod(JSFunction.of("", (self, args) -> new JSArray()));
    return withDefault.transform(JSFunction.of("", (self, args) -> {
      Object value = JSFunction.arg(args, 0);
      Object original = JSFunction.arg(args, 1);
      if (typeCheck.test(this, value)) return value;
      if (JS.nullish(original)) return new JSArray();
      JSArray out = new JSArray();
      if (original instanceof JSArray) {
        out.pushAll((JSArray) original);
      } else {
        out.push(original);
      }
      return out;
    }));
  }

  /** {@code array().compact(rejector)}. */
  public Schema compact(Object... args) {
    Object rejector = args.length > 0 ? args[0] : JSUndefined.VALUE;
    return transform(JSFunction.of("", (self, callArgs) -> {
      Object values = JSFunction.arg(callArgs, 0);
      if (JS.nullish(values)) return values;
      if (!(values instanceof JSArray)) {
        throw JSError.typeError("values.filter is not a function");
      }
      JSArray array = (JSArray) values;
      JSArray out = new JSArray();
      for (int index = 0; index < array.length(); index++) {
        Object item = array.get(index);
        boolean keep = JS.truthy(rejector)
            ? !JS.truthy(JS.call(rejector, "rejector", JSUndefined.VALUE, item, (double) index,
                array))
            : JS.truthy(item);
        if (keep) out.push(item);
      }
      return out;
    }));
  }

  @Override
  public Object describe(Options options) {
    ArraySchema next = (ArraySchema) (options != null ? resolve(options) : this).clone();
    JSObject base = (JSObject) super.describe(options);
    if (JS.truthy(next.innerType)) {
      Options innerOptions = options;
      if (options != null && JS.truthy(options.value())) {
        innerOptions = Options.from(options);
        innerOptions.put("parent", options.value());
        innerOptions.put("value", JS.get(options.value(), "0"));
      }
      base.put("innerType", describeOf(next.innerType, innerOptions));
    }
    return base;
  }

  private static Object describeOf(Object schema, Options options) {
    if (schema instanceof ISchema) return ((ISchema) schema).describe(options);
    throw JSError.typeError("next.innerType.describe is not a function");
  }

  @Override
  public Object getMember(String key) {
    if (key.equals("innerType")) return innerType;
    return super.getMember(key);
  }

  @Override
  public List<String> ownKeys() {
    List<String> keys = super.ownKeys();
    keys.add("innerType");
    return keys;
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(array, ...)} extends. */
  public static Proto arrayProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new ArraySchema(true);
  }
}
