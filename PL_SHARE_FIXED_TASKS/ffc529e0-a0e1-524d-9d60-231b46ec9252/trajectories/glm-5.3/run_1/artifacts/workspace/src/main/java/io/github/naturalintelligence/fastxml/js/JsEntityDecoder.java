// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import io.github.naturalintelligence.fastxml.entities.EntityDecoder;

/** An entity decoder, as the front end revives it from its options. */
public final class JsEntityDecoder extends JsHost {

  private final EntityDecoder decoder;

  private JsEntityDecoder(EntityDecoder decoder) {
    this.decoder = decoder;
  }

  /** Creates the value holding the given decoder. */
  public static JsEntityDecoder of(EntityDecoder decoder) {
    return new JsEntityDecoder(decoder);
  }

  /** Returns the wrapped decoder. */
  public EntityDecoder decoder() {
    return decoder;
  }

  @Override
  public String toDisplayString() {
    return "[object Object]";
  }
}
