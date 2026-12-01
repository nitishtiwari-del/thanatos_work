/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Part of the port of src/xmlparser/OrderedObjParser.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.deps.entities.EntityDecoder;
import fxp.js.JS;
import fxp.js.JSFunction;

/**
 * The entity decoder the parser uses, which the {@code entityDecoder} option may replace with any
 * value.
 *
 * <p>When the option holds a decoder, its methods are called directly; when it holds something
 * else, the calls go through its properties, so that a value of the wrong shape fails exactly
 * where the library would fail.</p>
 */
final class EntityDecoderRef {

  private final EntityDecoder decoder;
  private final Object value;

  EntityDecoderRef(Object value) {
    this.value = value;
    this.decoder = value instanceof EntityDecoder typed ? typed : null;
  }

  void reset() {
    if (decoder != null) {
      decoder.reset();
      return;
    }
    JS.call(JS.getProperty(value, "reset"), "this.entityDecoder.reset");
  }

  void setXmlVersion(Object version) {
    if (decoder != null) {
      decoder.setXmlVersion(version);
      return;
    }
    JS.call(JS.getProperty(value, "setXmlVersion"), "this.entityDecoder.setXmlVersion", version);
  }

  void addInputEntities(Object entities) {
    if (decoder != null) {
      decoder.addInputEntities(entities);
      return;
    }
    JS.call(JS.getProperty(value, "addInputEntities"), "this.entityDecoder.addInputEntities",
        entities);
  }

  Object decode(Object text) {
    if (decoder != null) {
      return decoder.decode(text);
    }
    Object method = JS.getProperty(value, "decode");
    if (!(method instanceof JSFunction)) {
      throw JS.notAFunction("this.entityDecoder.decode");
    }
    return ((JSFunction) method).call(text);
  }
}
