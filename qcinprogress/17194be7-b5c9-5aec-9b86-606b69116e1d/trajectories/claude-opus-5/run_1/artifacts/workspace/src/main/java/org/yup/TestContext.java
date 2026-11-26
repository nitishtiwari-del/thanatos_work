/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;

/** The {@code this} of a test function: {@code this.createError}, {@code this.schema} and so on. */
public final class TestContext extends JSObject {
  private final Schema schema;
  private final CreateValidation.ErrorFactory errorFactory;
  private final Options resolveOptions;

  TestContext(Object path, Object parent, Object type, Object from, Options options,
      Object originalValue, Schema schema, CreateValidation.ErrorFactory errorFactory,
      Options resolveOptions) {
    this.schema = schema;
    this.errorFactory = errorFactory;
    this.resolveOptions = resolveOptions;
    put("path", path);
    put("parent", parent);
    put("type", type);
    put("from", from);
    put("createError", JSFunction.of("createError",
        (self, args) -> errorFactory.create(JSFunction.arg(args, 0))));
    put("resolve", JSFunction.of("resolve", (self, args) ->
        CreateValidation.resolveMaybeRef(JSFunction.arg(args, 0), resolveOptions)));
    put("options", options);
    put("originalValue", originalValue);
    put("schema", schema);
  }

  /** {@code this.schema}. */
  public Schema schema() {
    return schema;
  }

  /** {@code this.resolve(value)}. */
  public Object resolve(Object value) {
    return CreateValidation.resolveMaybeRef(value, resolveOptions);
  }

  /** {@code this.createError()}. */
  public ValidationError createError(Object overrides) {
    return errorFactory.create(overrides);
  }

  /** {@code this.createError()} with no overrides. */
  public ValidationError createError() {
    return errorFactory.create(JSUndefined.VALUE);
  }
}
