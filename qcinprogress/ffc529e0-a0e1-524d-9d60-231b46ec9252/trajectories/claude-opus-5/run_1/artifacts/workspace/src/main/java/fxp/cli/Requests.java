/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * The command-line front end of the fast-xml-parser Java port.
 */
package fxp.cli;

import fxp.builder.XMLBuilder;
import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSJson;
import fxp.js.JSNumber;
import fxp.js.JSObject;
import fxp.parser.XMLParser;
import fxp.validator.XMLValidator;

/**
 * What the command does with one request.
 */
final class Requests {

  private Requests() {
  }

  /**
   * Handles one request.
   *
   * @param request the request, which must be a JSON object
   * @return the response
   */
  static JSObject handle(Object request) {
    if (!isPlainObject(request)) {
      throw RequestError.of("a request must be a JSON object");
    }
    JSObject object = (JSObject) request;
    Callbacks.Log calls = new Callbacks.Log();
    Object op = object.get("op");
    if (JS.strictEquals(op, "parse")) {
      Object options = OptionReviver.revive(object.get("options"), "options", calls);
      Object input = parseInput(object);
      JSArray entities = entityList(object);
      XMLParser parser = new XMLParser(options);
      for (Object pair : entities.items()) {
        JSArray entity = (JSArray) pair;
        parser.addEntity(entity.get(0), entity.get(1));
      }
      JSObject response = new JSObject();
      response.put("result", parser.parse(input, object.get("validate")));
      return withCalls(response, calls);
    }
    if (JS.strictEquals(op, "validate")) {
      if (!(object.get("xml") instanceof String xml)) {
        throw RequestError.of("xml must be a string");
      }
      JSObject response = new JSObject();
      response.put("result", XMLValidator.validate(xml,
          OptionReviver.revive(object.get("options"), "options", calls)));
      return response;
    }
    if (JS.strictEquals(op, "build")) {
      XMLBuilder builder = new XMLBuilder(
          OptionReviver.revive(object.get("options"), "options", calls));
      JSObject response = new JSObject();
      response.put("result", builder.build(object.get("data")));
      return withCalls(response, calls);
    }
    if (JS.strictEquals(op, "cli")) {
      return FxparserCommand.run(object);
    }
    String printed = JSJson.stringify(op, null, 0);
    throw RequestError.of("unknown op: " + (printed == null ? "undefined" : printed));
  }

  /**
   * Tells whether a value is an object that is not an array, which is what the command calls an
   * object.
   *
   * @param value the value
   * @return true for an object other than an array
   */
  static boolean isPlainObject(Object value) {
    return JS.isObject(value) && !JS.isArray(value);
  }

  /**
   * Adds the logged calls to a response, when any callback logged.
   *
   * @param response the response so far
   * @param calls the logged calls
   * @return the response to write
   */
  private static JSObject withCalls(JSObject response, Callbacks.Log calls) {
    if (!calls.enabled()) {
      return response;
    }
    JSObject withCalls = new JSObject();
    for (String key : response.keys()) {
      withCalls.put(key, response.get(key));
    }
    withCalls.put("calls", calls.entries());
    return withCalls;
  }

  /**
   * The input of a parse request: the {@code xml} member, or the bytes of {@code bytes}.
   *
   * @param request the request
   * @return the value to parse
   */
  private static Object parseInput(JSObject request) {
    Object bytes = request.get("bytes");
    if (bytes == null) {
      return request.get("xml");
    }
    if (!(bytes instanceof JSArray array)) {
      throw RequestError.of("bytes must be an array of integers from 0 to 255");
    }
    byte[] decoded = new byte[array.length()];
    for (int i = 0; i < array.length(); i++) {
      Object item = array.get(i);
      if (!(item instanceof Double number) || !JSNumber.isInteger(number) || number < 0
          || number > 255) {
        throw RequestError.of("bytes must be an array of integers from 0 to 255");
      }
      decoded[i] = (byte) number.intValue();
    }
    return decoded;
  }

  /**
   * The entities of a parse request.
   *
   * @param request the request
   * @return the name and value pairs, empty when the request holds none
   */
  private static JSArray entityList(JSObject request) {
    Object entities = request.get("entities");
    if (entities == null) {
      return new JSArray();
    }
    if (!(entities instanceof JSArray array)) {
      throw RequestError.of("entities must be an array of [name, value] pairs");
    }
    for (Object pair : array.items()) {
      if (!(pair instanceof JSArray entity) || entity.length() != 2) {
        throw RequestError.of("entities must be an array of [name, value] pairs");
      }
    }
    return array;
  }
}
