/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * The command-line front end of the fast-xml-parser Java port.
 */
package fxp.cli;

import fxp.deps.entities.EntityDecoder;
import fxp.deps.pathexpr.Expression;
import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSObject;
import fxp.js.regexp.JSRegExp;

/**
 * Copies an options value, turning the four JSON shapes the command understands into the values
 * the library needs: a function, a regular expression, a path expression and an entity decoder.
 *
 * <p>Any other value reaches the library as it is, so an option of the wrong type behaves, or
 * fails, exactly as it does in the library.</p>
 */
final class OptionReviver {

  private OptionReviver() {
  }

  /**
   * Revives one value and everything inside it.
   *
   * @param value the value as the request spells it
   * @param label the key of the member holding the value, which labels a logged callback
   * @param calls where callbacks log their calls
   * @return the revived value
   */
  static Object revive(Object value, String label, Callbacks.Log calls) {
    if (value instanceof JSArray array) {
      JSArray revived = new JSArray();
      for (Object member : array.items()) {
        revived.push(revive(member, label, calls));
      }
      return revived;
    }
    if (!Requests.isPlainObject(value)) {
      return value;
    }
    JSObject object = (JSObject) value;
    if (object.hasOwn("$fn")) {
      Object spec = object.get("$fn");
      Object callback = Callbacks.make(spec, label, calls);
      if (JS.truthy(JS.getProperty(spec, "log"))) {
        calls.enable();
      }
      return callback;
    }
    if (object.hasOwn("$regex")) {
      if (!(object.get("$regex") instanceof String source)) {
        throw RequestError.of("$regex source must be a string");
      }
      Object flags = object.hasOwn("$flags") ? object.get("$flags") : "";
      if (!(flags instanceof String flagText)) {
        throw RequestError.of("$flags must be a string");
      }
      return JSRegExp.create(source, flagText);
    }
    if (object.hasOwn("$expression")) {
      if (!(object.get("$expression") instanceof String pattern)) {
        throw RequestError.of("$expression must be a string");
      }
      return new Expression(pattern, object.get("$separator"));
    }
    if (object.hasOwn("$decoder")) {
      if (!Requests.isPlainObject(object.get("$decoder"))) {
        throw RequestError.of("$decoder must be an object");
      }
      EntityDecoder decoder = new EntityDecoder(revive(object.get("$decoder"), label, calls));
      if (object.hasOwn("$external")) {
        decoder.setExternalEntities(revive(object.get("$external"), label, calls));
      }
      return decoder;
    }
    JSObject revived = new JSObject();
    for (String key : object.keys()) {
      revived.put(key, revive(object.get(key), key, calls));
    }
    return revived;
  }
}
