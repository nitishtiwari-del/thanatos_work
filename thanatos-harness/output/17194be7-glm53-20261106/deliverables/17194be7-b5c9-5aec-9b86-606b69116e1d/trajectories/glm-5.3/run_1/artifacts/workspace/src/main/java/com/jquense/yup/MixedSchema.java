// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

/** The schema every other schema builds on: it accepts any value at all. */
public class MixedSchema extends Schema {
  /** mixed(): the schema of any value. */
  public MixedSchema() {
    super("mixed", value -> true, null);
  }

  @Override
  protected Schema newInstance() {
    return new MixedSchema();
  }

  /** The mixed type's check is the original's `returnsTrue`, and keeps its name. */
  @Override
  protected String checkName() {
    return "returnsTrue";
  }
}
