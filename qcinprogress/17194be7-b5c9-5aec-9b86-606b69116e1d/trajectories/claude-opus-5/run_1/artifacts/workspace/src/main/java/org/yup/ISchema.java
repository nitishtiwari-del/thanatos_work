/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JSObject;
import org.yup.js.JSPromise;

/** What every schema can do, whether it is a {@link Schema} or a {@link Lazy}. */
public interface ISchema {
  /** {@code schema.type}, which the mixed factory lets a caller choose. */
  Object typeValue();

  /** The type as the messages of the command show it. */
  default String typeName() {
    return org.yup.js.JS.toStr(typeValue());
  }

  /** The methods of this kind of schema. */
  Proto proto();

  /** {@code schema.resolve(options)}. */
  Schema resolve(Options options);

  /** {@code schema.cast(value, options)}. */
  Object cast(Object value, Options options);

  /** {@code schema.describe(options)}; null options stands for no argument at all. */
  Object describe(Options options);

  /** {@code schema.asNestedTest(config)}. */
  Test asNestedTest(NestedTestConfig config);

  /** {@code schema.validate(value, options)}. */
  JSPromise validate(Object value, Options options);

  /** {@code schema.validateSync(value, options)}. */
  Object validateSync(Object value, Options options);

  /** {@code schema.validateAt(path, value, options)}. */
  JSPromise validateAt(Object path, Object value, Options options);

  /** {@code schema.validateSyncAt(path, value, options)}. */
  Object validateSyncAt(Object path, Object value, Options options);

  /** {@code schema.isValid(value, options)}. */
  JSPromise isValid(Object value, Options options);

  /** {@code schema.isValidSync(value, options)}. */
  Object isValidSync(Object value, Options options);

  /** {@code schema.meta()}: the metadata of the schema. */
  Object metaOf();

  /** {@code schema['~standard']}. */
  JSObject standard();

  /** What a nested field or element validation needs to know about its place. */
  final class NestedTestConfig {
    public final Options options;
    public final Object parent;
    public final Object originalParent;
    public final Object parentPath;
    public final Object key;
    public final Object index;

    public NestedTestConfig(Options options, Object parent, Object originalParent,
        Object parentPath, Object key, Object index) {
      this.options = options;
      this.parent = parent;
      this.originalParent = originalParent;
      this.parentPath = parentPath;
      this.key = key;
      this.index = index;
    }
  }
}
