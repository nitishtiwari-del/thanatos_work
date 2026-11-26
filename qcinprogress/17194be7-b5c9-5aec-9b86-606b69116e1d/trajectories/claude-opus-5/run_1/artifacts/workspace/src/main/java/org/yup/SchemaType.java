/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

/**
 * One of the schema constructors and factories yup exports, as {@code addMethod} sees it: its
 * prototype, and whether that prototype is a yup schema, which is what {@code addMethod} requires.
 */
public final class SchemaType {
  private final Proto proto;
  private final boolean prototypeIsSchema;

  public SchemaType(Proto proto, boolean prototypeIsSchema) {
    this.proto = proto;
    this.prototypeIsSchema = prototypeIsSchema;
  }

  public Proto proto() {
    return proto;
  }

  /** Whether {@code isSchema(type.prototype)} holds. */
  public boolean prototypeIsSchema() {
    return prototypeIsSchema;
  }
}
