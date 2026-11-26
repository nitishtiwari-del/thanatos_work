// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's Lazy.ts.
package com.jquense.yup;

import com.jquense.yup.js.EventLoop;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsPromise;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import com.jquense.yup.util.Reach;
import java.util.List;

/**
 * lazy: the schema that builds the schema it validates with from the value, by the builder function it wraps.
 * It is a schema of its own kind, without the tests and transforms the other kinds carry.
 */
public class LazySchema implements Ischema, com.jquense.yup.js.HasOwnKeys {
  /** The builder the schema is resolved by, called with the value and the options. */
  private final JsFunction builder;

  /** The lazy schema's spec: its metadata and its optionality. */
  public final JsObject spec;

  public LazySchema(JsFunction builder) {
    this.builder = builder;
    this.spec = JsObject.of("meta", Undefined.VALUE, "optional", Boolean.FALSE);
  }

  /** The lazy schema's builder, which the runtime reads when it resolves one. */
  public JsFunction builder() {
    return builder;
  }

  /** The clone of the lazy schema, with the spec members of the override on top. */
  public LazySchema clone(JsObject specOverride) {
    LazySchema next = new LazySchema(builder);
    next.spec.assign(spec);
    // the original spreads an undefined override as nothing, as meta's clone does
    if (specOverride != null) {
      next.spec.assign(specOverride);
    }
    return next;
  }

  /** The schema the builder answers for the value, optional when the lazy schema is. */
  private Schema resolveInternal(Object value, Types.InternalOptions options) {
    Types.InternalOptions opts = options == null ? new Types.InternalOptions() : options;
    Object built = builder.call(this, java.util.Arrays.asList(value, opts));
    if (!JsValues.isSchema(built)) {
      throw JsThrow.typeError("lazy() functions must return a valid schema");
    }
    Schema schema = (Schema) built;
    if (Js.truthy(spec.get("optional"))) {
      schema = schema.optional(Undefined.VALUE);
    }
    return schema.resolve(opts);
  }

  /** optional: the lazy schema whose resolved schemas are optional. */
  public LazySchema optional() {
    return clone(JsObject.of("optional", Boolean.TRUE));
  }

  /** The lazy schema's own metadata, or the lazy schema with the metadata members merged in. */
  public Object meta() {
    return spec.get("meta");
  }

  public LazySchema meta(Object metadata) {
    LazySchema next = clone(null);
    // The clone's spec shares the original's meta object, so the merge the original does in place.
    Object existing = next.spec.get("meta");
    JsObject target = existing instanceof JsObject metaObject ? metaObject : new JsObject();
    target.assignValue(metadata);
    next.spec.set("meta", target);
    return next;
  }

  @Override
  public String schemaType() {
    return "lazy";
  }

  @Override
  public Schema resolve(Types.InternalOptions options) {
    return resolveInternal(options == null ? Undefined.VALUE : options.value, options);
  }

  @Override
  public Object cast(Object value, Types.InternalOptions options) {
    return resolveInternal(value, options).cast(value, options);
  }

  @Override
  public Validation asNestedTest(Object key, Double index, Object parent, Object parentPath,
      Object originalParent, Types.InternalOptions options) {
    // `parent[index ?? key]`
    Object k = index != null ? index : key;
    Object value = Js.getMember(parent, Js.toString(k));

    Types.InternalOptions innerOptions = (options == null ? new Types.InternalOptions() : options).copy();
    innerOptions.value = value;
    innerOptions.valueSet = true;
    innerOptions.parent = parent;

    return resolveInternal(value, innerOptions).asNestedTest(key, index, parent, parentPath,
        originalParent, options);
  }

  @Override
  public JsPromise validate(Object value, Types.InternalOptions options) {
    return (JsPromise) catchValidationError(() -> resolveInternal(value, options).validate(value, options));
  }

  @Override
  public Object validateSync(Object value, Types.InternalOptions options) {
    return resolveInternal(value, options).validateSync(value, options);
  }

  @Override
  public JsPromise validateAt(String path, Object value, Types.InternalOptions options) {
    return (JsPromise) catchValidationError(
        () -> resolveInternal(value, options).validateAt(path, value, options));
  }

  @Override
  public Object validateSyncAt(String path, Object value, Types.InternalOptions options) {
    return resolveInternal(value, options).validateSyncAt(path, value, options);
  }

  @Override
  public JsPromise isValid(Object value, Types.InternalOptions options) {
    try {
      return resolveInternal(value, options).isValid(value, options);
    } catch (RuntimeException e) {
      if (ValidationError.isError(JsThrow.of(e).value())) {
        return JsPromise.resolved(EventLoop.global(), Boolean.FALSE);
      }
      throw e;
    }
  }

  @Override
  public boolean isValidSync(Object value, Types.InternalOptions options) {
    return resolveInternal(value, options).isValidSync(value, options);
  }

  @Override
  public JsObject describe(Types.InternalOptions options) {
    if (options != null) {
      return resolve(options).describe(options);
    }
    return JsObject.of("type", "lazy", "meta", spec.get("meta"), "label", Undefined.VALUE);
  }

  @Override
  public JsObject standardProps() {
    LazySchema schema = this;
    JsObject standard = new JsObject();
    standard.set("version", 1.0);
    standard.set("vendor", "yup");
    standard.set("validate", (JsFunction) (self, args) -> {
      Object value = args.get(0);
      return schema.validate(value, withAbortEarly(false)).then(result -> {
        JsObject out = new JsObject();
        out.set("value", result);
        return out;
      }, err -> {
        if (err instanceof ValidationError) {
          JsObject out = new JsObject();
          out.set("issues", StandardSchema.issuesFromValidationError((ValidationError) err, null));
          return out;
        }
        throw new JsThrow(err);
      });
    });
    return standard;
  }

  private static Types.InternalOptions withAbortEarly(boolean abortEarly) {
    Types.InternalOptions options = new Types.InternalOptions();
    options.abortEarly = abortEarly ? Boolean.TRUE : Boolean.FALSE;
    return options;
  }

  /**
   * The rejection of a validation error the resolution throws, as the original's catchValidationError turns
   * one into; every other error it rethrows.
   */
  private static Object catchValidationError(java.util.function.Supplier<Object> fn) {
    try {
      return fn.get();
    } catch (RuntimeException e) {
      Object thrown = JsThrow.of(e).value();
      if (ValidationError.isError(thrown)) {
        return JsPromise.rejected(EventLoop.global(), thrown);
      }
      throw e;
    }
  }

  /** The lazy schema's own members, as the runtime reads them, in the order its class fields define them. */
  @Override
  public List<String> keys() {
    return List.of("builder", "type", "__isYupSchema__", "spec", "_resolve");
  }

  @Override
  public Object own(String key) {
    return switch (key) {
      case "builder" -> builder;
      case "type" -> "lazy";
      case "__isYupSchema__" -> Boolean.TRUE;
      case "spec" -> spec;
      case "_resolve" -> (JsFunction) (self, args) -> {
        Object value = args.isEmpty() ? Undefined.VALUE : args.get(0);
        Types.InternalOptions options = args.size() > 1 && args.get(1) instanceof Types.InternalOptions o
            ? o : new Types.InternalOptions();
        return resolveInternal(value, options);
      };
      default -> Undefined.VALUE;
    };
  }

  @Override
  public String toString() {
    return "[object Object]";
  }
}
