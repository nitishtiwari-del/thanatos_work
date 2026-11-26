// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's ISchema, the shape every schema kind shares.
package com.jquense.yup;

import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsPromise;

/**
 * The schema interface the library's consumers hold: every schema kind, the lazy wrapper included. The
 * builder methods the kinds add are not part of it; they are called on the concrete classes.
 */
public interface Ischema {
  /** The type name of the schema, as reach and the descriptions print it. */
  Object schemaType();

  /** The schema's metadata, or the schema with the metadata members merged in. */
  Object meta(Object metadata);

  /** The schema with its conditions resolved for the options. */
  Schema resolve(Types.InternalOptions options);

  /** cast: the value cast to the schema's type. */
  Object cast(Object value, Types.InternalOptions options);

  /** validate: the value validated, rejecting with the validation error of the failed tests. */
  JsPromise validate(Object value, Types.InternalOptions options);

  /** validateSync: the value validated in one pass, throwing the validation error of the failed tests. */
  Object validateSync(Object value, Types.InternalOptions options);

  /** validateAt: the member the path points into, validated. */
  JsPromise validateAt(String path, Object value, Types.InternalOptions options);

  /** validateSyncAt: the member the path points into, validated in one pass. */
  Object validateSyncAt(String path, Object value, Types.InternalOptions options);

  /** isValid: whether the value validates, with validation errors answered as false. */
  JsPromise isValid(Object value, Types.InternalOptions options);

  /** isValidSync: whether the value validates in one pass. */
  boolean isValidSync(Object value, Types.InternalOptions options);

  /** The test a nested schema runs as: the member of the parent it validates. */
  Validation asNestedTest(Object key, Double index, Object parent, Object parentPath, Object originalParent,
      Types.InternalOptions options);

  /** describe: the schema's description, the factories' descriptions of the shared members. */
  JsObject describe(Types.InternalOptions options);

  /** The schema's standard-schema properties, as the standardValidate operation reads them. */
  JsObject standardProps();
}
