/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/xmlbuilder/json2xml.js of fast-xml-parser, which re-exports the builder of the
 * fast-xml-builder package.
 */
package fxp.builder;

import fxp.deps.xmlbuilder.Builder;

/**
 * The builder the library exports: XML text from JavaScript values.
 */
public final class XMLBuilder {

  private final Builder builder;

  /**
   * Creates a builder.
   *
   * @param options the options, which may be any value
   */
  public XMLBuilder(Object options) {
    this.builder = new Builder(options);
  }

  /**
   * Builds the XML text of a value.
   *
   * @param data the value to build from
   * @return the XML text
   */
  public Object build(Object data) {
    return builder.build(data);
  }
}
