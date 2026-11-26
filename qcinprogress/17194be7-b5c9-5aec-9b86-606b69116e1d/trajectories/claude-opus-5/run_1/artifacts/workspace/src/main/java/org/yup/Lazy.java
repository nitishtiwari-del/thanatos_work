/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSMembers;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.JSUndefined;

/** {@code lazy()}: a schema chosen when the value is known. */
public final class Lazy implements ISchema, JSMembers {
  private static final Proto PROTO = new Proto(null);

  private final Object builder;
  private JSObject spec;

  public Lazy(Object builder) {
    this.builder = builder;
    this.spec = JSObject.of("meta", JSUndefined.VALUE, "optional", Boolean.FALSE);
  }

  @Override
  public Object typeValue() {
    return "lazy";
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype of the lazy schemas. */
  public static Proto lazyProto() {
    return PROTO;
  }

  public JSObject spec() {
    return spec;
  }

  /** {@code lazy.clone(spec)}. */
  public Lazy clone(JSObject overrides) {
    Lazy next = new Lazy(builder);
    JSObject merged = new JSObject();
    merged.putAll(spec);
    if (overrides != null) merged.putAll(overrides);
    next.spec = merged;
    return next;
  }

  /** The schema the builder returns for a value. */
  private Schema resolveFor(Object value, Options options) {
    Options resolveOptions = options == null ? Options.empty() : options;
    Object schema = JS.call(builder, "this.builder", JSUndefined.VALUE, value, resolveOptions);
    if (!Yup.isSchema(schema)) {
      throw JSError.typeError("lazy() functions must return a valid schema");
    }
    if (!(schema instanceof ISchema)) {
      throw JSError.typeError("schema.optional is not a function");
    }
    ISchema resolved = (ISchema) schema;
    if (JS.truthy(spec.get("optional"))) {
      resolved = (ISchema) optionalOf(resolved);
    }
    return resolved.resolve(resolveOptions);
  }

  private static Object optionalOf(ISchema schema) {
    if (schema instanceof Schema) return ((Schema) schema).optional();
    if (schema instanceof Lazy) return ((Lazy) schema).optional();
    throw JSError.typeError("schema.optional is not a function");
  }

  /** {@code lazy.optional()}. */
  public Lazy optional() {
    JSObject override = new JSObject();
    override.put("optional", Boolean.TRUE);
    return clone(override);
  }

  @Override
  public Schema resolve(Options options) {
    Options resolveOptions = options == null ? Options.empty() : options;
    return resolveFor(resolveOptions.value(), resolveOptions);
  }

  @Override
  public Object cast(Object value, Options options) {
    return resolveFor(value, options).cast(value, options);
  }

  @Override
  public Test asNestedTest(NestedTestConfig config) {
    Object key = JS.nullish(config.index) ? config.key : config.index;
    Object value = JS.get(config.parent, JS.toStr(key));
    Options options = Options.from(config.options);
    options.put("value", value);
    options.put("parent", config.parent);
    return resolveFor(value, options).asNestedTest(config);
  }

  @Override
  public JSPromise validate(Object value, Options options) {
    return catchValidationError(() -> resolveFor(value, options).validate(value, options));
  }

  @Override
  public Object validateSync(Object value, Options options) {
    return resolveFor(value, options).validateSync(value, options);
  }

  @Override
  public JSPromise validateAt(Object path, Object value, Options options) {
    return catchValidationError(() ->
        resolveFor(value, options).validateAt(path, value, options));
  }

  @Override
  public Object validateSyncAt(Object path, Object value, Options options) {
    return resolveFor(value, options).validateSyncAt(path, value, options);
  }

  @Override
  public JSPromise isValid(Object value, Options options) {
    try {
      return resolveFor(value, options).isValid(value, options);
    } catch (RuntimeException error) {
      if (ValidationError.isError(error)) return JSPromise.resolved(Boolean.FALSE);
      throw error;
    }
  }

  @Override
  public Object isValidSync(Object value, Options options) {
    return resolveFor(value, options).isValidSync(value, options);
  }

  /** Turns a thrown validation error into a rejected promise. */
  private static JSPromise catchValidationError(java.util.function.Supplier<JSPromise> run) {
    try {
      return run.get();
    } catch (RuntimeException error) {
      if (ValidationError.isError(error)) return JSPromise.rejected(error);
      throw error;
    }
  }

  @Override
  public Object describe(Options options) {
    if (options != null) return resolve(options).describe(options);
    return JSObject.of("type", "lazy", "meta", spec.get("meta"), "label", JSUndefined.VALUE);
  }

  /** {@code lazy.meta()} and {@code lazy.meta(obj)}. */
  public Object meta(Object... args) {
    if (args.length == 0) return spec.get("meta");
    Lazy next = clone(null);
    Object current = next.spec.get("meta");
    Object target = JS.truthy(current) ? current : new JSObject();
    Object addition = args[0];
    if (!JS.nullish(addition)) {
      for (String key : JS.keys(addition)) JS.set(target, key, JS.get(addition, key));
    }
    next.spec.put("meta", target);
    return next;
  }

  @Override
  public Object metaOf() {
    return spec.get("meta");
  }

  @Override
  public JSObject standard() {
    return StandardSchema.of(this);
  }

  @Override
  public Object getMember(String key) {
    switch (key) {
      case "type":
        return "lazy";
      case "spec":
        return spec;
      case "builder":
        return builder;
      case "_resolve":
        return org.yup.js.JSFunction.of("_resolve",
            (self, args) -> resolveFor(org.yup.js.JSFunction.arg(args, 0), null));
      case "__isYupSchema__":
        return Boolean.TRUE;
      default:
        org.yup.js.JSFunction method = proto().lookup(key);
        return method == null ? JSUndefined.VALUE : method;
    }
  }

  @Override
  public boolean hasMember(String key) {
    return ownKeys().contains(key) || proto().has(key);
  }

  @Override
  public java.util.List<String> ownKeys() {
    return new java.util.ArrayList<>(
        java.util.Arrays.asList("builder", "type", "__isYupSchema__", "spec", "_resolve"));
  }
}
