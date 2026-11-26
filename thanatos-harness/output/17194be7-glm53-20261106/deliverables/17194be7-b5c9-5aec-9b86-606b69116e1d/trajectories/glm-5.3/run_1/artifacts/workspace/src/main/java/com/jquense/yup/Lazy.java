// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Promise;

/**
 * A schema the value itself decides: the builder is called with the value and the options, and
 * the schema it returns is the one that applies.
 */
public final class Lazy {
  /** The type of a lazy schema, which reach and describe read. */
  public final String type = "lazy";

  private final JsFunction builder;

  private final LazySpec spec;

  /** The specification of a lazy schema, which only its metadata and optionality are. */
  static final class LazySpec {
    Object meta;
    boolean optional;

    LazySpec copy(Object specOptional, Object specMeta) {
      LazySpec next = new LazySpec();
      next.meta = meta;
      next.optional = optional;
      if (specMeta != null) next.meta = specMeta;
      if (specOptional instanceof Boolean b) next.optional = b;
      return next;
    }
  }

  /** lazy(builder). */
  public Lazy(JsFunction builder) {
    this.builder = builder;
    this.spec = new LazySpec();
  }

  /** clone(spec?): a copy of the schema with its specification replaced. */
  public Lazy clone(JsObject overrides) {
    Lazy next = new Lazy(builder);
    next.spec.optional = spec.optional;
    next.spec.meta = spec.meta;
    if (overrides != null) {
      if (overrides.has("optional")) {
        next.spec.optional = Js.truthy(overrides.get("optional"));
      }
      if (overrides.has("meta")) {
        next.spec.meta = overrides.get("meta");
      }
    }
    return next;
  }

  /** The builder the schema was built with, which meta hands its arguments to. */
  JsFunction builder() {
    return builder;
  }

  private Schema resolveInner(Object value, JsObject options) {
    if (builder == null) {
      // The original calls the builder without a check, as the runtime reports it.
      throw JsError.typeError("this.builder is not a function");
    }
    Object schema = builder.call(null, new Object[] {value, options == null ? new JsObject() : options});

    if (!Yup.isSchema(schema)) {
      throw JsError.typeError("lazy() functions must return a valid schema");
    }

    Schema resolved = schema instanceof Schema schemaType ? schemaType : ((Lazy) schema).resolveInner(value, options);
    if (spec.optional) {
      resolved = resolved.optional();
    }

    return (Schema) resolved.resolve(options);
  }

  /** The schema the options resolve to. */
  public Schema resolve(JsObject options) {
    return resolveInner(
        options == null ? null : options.get("value"), options);
  }

  /** meta(): the schema's metadata. */
  public Object meta() {
    return spec.meta;
  }

  /** meta(obj): the schema with the metadata merged in. */
  public Lazy meta(Object obj) {
    Lazy next = clone(null);
    Object meta = next.spec.meta;
    if (!(meta instanceof JsObject existing)) {
      meta = new JsObject();
    }
    JsObject.assign((JsObject) meta, obj);
    next.spec.meta = meta;
    return next;
  }

  /** optional(): the schema the builder returns, made optional. */
  public Lazy optional() {
    Lazy next = clone(JsObject.of("optional", Boolean.TRUE));
    return next;
  }

  /** cast(value, options?). */
  public Object cast(Object value, JsObject options) {
    return resolveInner(value, options).cast(value, options);
  }

  /** asNestedTest(config): the validation the inner schema runs for the member. */
  public CreateValidation.Test asNestedTest(Schema.NestedTestConfig config) {
    Object key = config.index != null ? config.index : config.key;
    Object value = com.jquense.yup.js.Js.ownMember(config.parent, key instanceof Double d
        ? JsObject.keyOfIndex((long) (double) d)
        : (String) key);

    JsObject resolveOptions = config.options.copy();
    resolveOptions.set("value", value);
    resolveOptions.set("parent", config.parent);

    return resolveInner(value, resolveOptions).asNestedTest(config);
  }

  /** validate(value, options?). */
  public Promise validate(Object value, JsObject options) {
    try {
      return resolveInner(value, options).validate(value, options);
    } catch (RuntimeException err) {
      if (ValidationError.isError(CreateValidation.thrown(err))) {
        return Promise.reject(err);
      }
      throw err;
    }
  }

  /** validateSync(value, options?). */
  public Object validateSync(Object value, JsObject options) {
    return resolveInner(value, options).validateSync(value, options);
  }

  /** validateAt(path, value, options?). */
  public Promise validateAt(String path, Object value, JsObject options) {
    try {
      return resolveInner(value, options).validateAt(path, value, options);
    } catch (RuntimeException err) {
      if (ValidationError.isError(CreateValidation.thrown(err))) {
        return Promise.reject(err);
      }
      throw err;
    }
  }

  /** validateSyncAt(path, value, options?). */
  public Object validateSyncAt(String path, Object value, JsObject options) {
    return resolveInner(value, options).validateSyncAt(path, value, options);
  }

  /** isValid(value, options?). */
  public Promise isValid(Object value, JsObject options) {
    try {
      return resolveInner(value, options).isValid(value, options);
    } catch (RuntimeException err) {
      if (ValidationError.isError(CreateValidation.thrown(err))) {
        return Promise.resolve(Boolean.FALSE);
      }
      throw err;
    }
  }

  /** isValidSync(value, options?). */
  public boolean isValidSync(Object value, JsObject options) {
    return resolveInner(value, options).isValidSync(value, options);
  }

  /** getDefault(options?). */
  public Object getDefault(JsObject options) {
    return resolveInner(options == null ? null : options.get("value"), options).getDefault(options);
  }

  /** describe(options?): the description of the schema, or of the schema it resolves to. */
  public JsObject describe(JsObject options) {
    if (options != null) {
      return resolve(options).describe(options);
    }
    JsObject description = new JsObject();
    description.set("type", "lazy");
    description.set("meta", spec.meta);
    description.set("label", null);
    return description;
  }

  /** The `~standard` props of the schema, as the standard-schema spec defines them. */
  public JsObject standardProps() {
    JsObject props = new JsObject();
    props.set("version", 1.0);
    props.set("vendor", "yup");
    props.set(
        "validate",
        new JsFunction("validate") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            Object value = args.length > 0 ? args[0] : null;
            return validate(value, JsObject.of("abortEarly", Boolean.FALSE))
                .then(
                    result -> {
                      JsObject out = new JsObject();
                      out.set("value", result);
                      return out;
                    },
                    err -> {
                      if (ValidationError.isError(err)) {
                        JsObject out = new JsObject();
                        out.set("issues", StandardSchema.issues(err));
                        return out;
                      }
                      throw Schema.rethrow(err);
                    });
          }
        });
    return props;
  }
}
