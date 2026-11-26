// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// The command's front end: it reads one JSON request per line, hands it to the ported
// library with its options and callbacks revived, and writes one JSON response per line.

package io.github.naturalintelligence.fastxml.command;

import io.github.naturalintelligence.fastxml.builder.XMLBuilder;
import io.github.naturalintelligence.fastxml.entities.EntityDecoder;
import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsBytes;
import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsFunction;
import io.github.naturalintelligence.fastxml.js.JsEntityDecoder;
import io.github.naturalintelligence.fastxml.js.JsMatcherView;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsExpression;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsStrings;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.json.JsonStringify;
import io.github.naturalintelligence.fastxml.parser.XMLParser;
import io.github.naturalintelligence.fastxml.pathmatcher.Expression;
import io.github.naturalintelligence.fastxml.pathmatcher.MatcherView;
import io.github.naturalintelligence.fastxml.cli.FxpCli;
import io.github.naturalintelligence.fastxml.validator.XMLValidator;

import java.util.ArrayList;
import java.util.List;

/**
 * Handles one request of the command: the operation it asks for, with the options
 * revived and the callbacks the request describes.
 */
final class FrontEnd {

  private FrontEnd() {
  }

  /** The calls a request's callbacks log, and whether any of them logs. */
  private static final class Calls {
    boolean enabled;
    final JsArray log = JsValue.array();
  }

  /** The error the front end throws for a request it cannot accept. */
  private static JsError requestError(String message) {
    return new JsError("RequestError", message);
  }

  /** Returns true when the value is a JSON object, as the front end's isObject does. */
  private static boolean isPlainObject(JsValue value) {
    return value != null && !value.isNull() && value.isObject() && !value.isArray();
  }

  /** Returns true when the value is a path matcher or the read-only view of one. */
  private static boolean isPathMatcher(JsValue value) {
    return value != null && value.isMatcher();
  }

  /** Describes a value the way the front end describes the arguments of a callback. */
  private static JsValue describe(JsValue value) {
    if (value == null || value.isUndefined()) {
      JsObject described = JsValue.object();
      described.set("$undefined", JsValue.TRUE);
      return described;
    }
    if (isPathMatcher(value)) {
      MatcherView view = ((JsMatcherView) value).view();
      JsObject matcher = JsValue.object();
      matcher.set("path", JsValue.of(view.toString()));
      matcher.set("tag", view.getCurrentTag());
      matcher.set("namespace", view.getCurrentNamespace() == null
          ? JsValue.UNDEFINED : JsValue.of(view.getCurrentNamespace()));
      matcher.set("depth", JsValue.of(view.getDepth()));
      matcher.set("position", JsValue.of(view.getPosition()));
      matcher.set("counter", JsValue.of(view.getCounter()));
      JsObject described = JsValue.object();
      described.set("$matcher", matcher);
      return described;
    }
    if (value.isArray()) {
      JsArray described = JsValue.array();
      for (int i = 0; i < value.asArray().size(); i++) {
        described.push(describe(value.asArray().at(i)));
      }
      return described;
    }
    if (!value.isNull() && value.isObject()) {
      JsObject described = JsValue.object();
      for (String key : value.asObject().keys()) {
        described.set(key, describe(value.asObject().value(key)));
      }
      return described;
    }
    return value;
  }

  /** Evaluates the result value of a callback rule for one call with its arguments. */
  private static JsValue evaluate(JsValue result, List<JsValue> args) {
    if (result.isArray()) {
      JsArray evaluated = JsValue.array();
      for (int i = 0; i < result.asArray().size(); i++) {
        evaluated.push(evaluate(result.asArray().at(i), args));
      }
      return evaluated;
    }
    if (!isPlainObject(result)) {
      return result;
    }
    JsObject object = result.asObject();
    if (object.containsKey("$arg")) {
      return argumentAt(object.value("$arg"), args);
    }
    if (object.containsKey("$undefined")) {
      return JsValue.UNDEFINED;
    }
    if (object.containsKey("$throw")) {
      JsValue thrown = object.value("$throw");
      if (thrown.isUndefined()) {
        throw JsError.error("");
      }
      throw JsError.error(thrown.toDisplayString());
    }
    if (object.containsKey("$concat")) {
      String text = "";
      JsValue parts = object.value("$concat");
      for (int i = 0; i < parts.length(); i++) {
        JsValue part = evaluate(parts.getElement(i), args);
        text = text + JsStrings.toString(part);
      }
      return JsValue.of(text);
    }
    if (object.containsKey("$lower")) {
      return JsValue.of(JsStrings.toLowerCase(
          JsStrings.toString(argumentAt(object.value("$lower"), args))));
    }
    if (object.containsKey("$upper")) {
      return JsValue.of(JsStrings.toUpperCase(
          JsStrings.toString(argumentAt(object.value("$upper"), args))));
    }
    if (object.containsKey("$set") || object.containsKey("$delete")) {
      JsValue targetValue = argumentAt(object.containsKey("$on")
          ? object.value("$on") : JsValue.of(2), args);
      JsValue set = object.value("$set");
      if (set != null && !set.isUndefined() && !set.isNull()) {
        for (String key : keysOf(set)) {
          targetValue.setStrict(key, evaluate(propertyOf(set, key), args));
        }
      }
      JsValue deleteKeys = object.value("$delete");
      if (deleteKeys != null && (deleteKeys.isArray() || deleteKeys.isString())) {
        int count = deleteKeys.isArray() ? deleteKeys.asArray().size()
            : deleteKeys.asString().length();
        for (int i = 0; i < count; i++) {
          JsValue key = deleteKeys.isArray()
              ? deleteKeys.asArray().at(i) : JsValue.of(String.valueOf(
                  deleteKeys.asString().charAt(i)));
          targetValue.deleteStrict(key.toDisplayString());
        }
      }
      return object.containsKey("$return")
          ? evaluate(object.value("$return"), args) : JsValue.UNDEFINED;
    }
    JsObject evaluated = JsValue.object();
    for (String key : object.keys()) {
      evaluated.set(key, evaluate(object.value(key), args));
    }
    return evaluated;
  }

  /** Returns the argument the index picks, as a member access on the arguments does. */
  private static JsValue argumentAt(JsValue index, List<JsValue> args) {
    if (index.isNumber()) {
      double number = index.asNumber();
      int position = (int) number;
      return position >= 0 && position < args.size() && position == number
          ? args.get(position) : JsValue.UNDEFINED;
    }
    if (index.isString()) {
      String name = index.asString();
      if ("length".equals(name)) {
        return JsValue.of(args.size());
      }
      int position = canonicalIndex(name);
      return position >= 0 && position < args.size() ? args.get(position) : JsValue.UNDEFINED;
    }
    return JsValue.UNDEFINED;
  }

  /** Returns the index a canonical integer string names, or -1 when it names none. */
  private static int canonicalIndex(String name) {
    if (name.isEmpty() || name.length() > 10) {
      return -1;
    }
    for (int i = 0; i < name.length(); i++) {
      char unit = name.charAt(i);
      if (unit < '0' || unit > '9') {
        return -1;
      }
    }
    if (name.length() > 1 && name.charAt(0) == '0') {
      return -1;
    }
    return Integer.parseInt(name);
  }

  /** Returns the argument at the position, or undefined when there is none. */
  private static JsValue argumentOf(List<JsValue> args, int position) {
    return position >= 0 && position < args.size() ? args.get(position) : JsValue.UNDEFINED;
  }

  /** Returns the destructured element at the position of an entry, as a pattern is read. */
  private static JsValue elementOf(JsValue entry, int position) {
    if (entry.isArray()) {
      return position < entry.asArray().size() ? entry.asArray().at(position) : JsValue.UNDEFINED;
    }
    if (entry.isString()) {
      String text = entry.asString();
      return position < text.length()
          ? JsValue.of(String.valueOf(text.charAt(position))) : JsValue.UNDEFINED;
    }
    return JsValue.UNDEFINED;
  }

  /** Returns the keys the runtime's Object.entries gives for the value. */
  private static List<String> keysOf(JsValue value) {
    List<String> keys = new ArrayList<>();
    if (value.isString()) {
      for (int i = 0; i < value.asString().length(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isArray()) {
      for (int i = 0; i < value.asArray().size(); i++) {
        keys.add(Integer.toString(i));
      }
      return keys;
    }
    if (value.isObject()) {
      keys.addAll(value.asObject().keys());
    }
    return keys;
  }

  /** Returns the property of a value, as a member access does. */
  private static JsValue propertyOf(JsValue value, String name) {
    if (value == null || value.isUndefined() || value.isNull()) {
      return JsValue.UNDEFINED;
    }
    return value.get(name);
  }

  /** Builds the callback a $fn spec describes. */
  private static JsFunction makeCallback(JsValue spec, String label, Calls calls) {
    if (!isPlainObject(spec)) {
      throw requestError("$fn must be an object");
    }
    JsObject specObject = spec.asObject();
    JsValue pathArg = specObject.containsKey("pathArg")
        ? specObject.value("pathArg") : JsValue.of(1);
    boolean log = specObject.value("log").truthy();
    return new JsFunction() {
      @Override
      public JsValue call(List<JsValue> args) {
        if (log) {
          JsArray entry = JsValue.array();
          entry.push(JsValue.of(label));
          for (JsValue argument : args) {
            entry.push(describe(argument));
          }
          calls.log.push(entry);
        }
        JsValue path = argumentAt(pathArg, args);
        String pathKey = null;
        if (path.isString()) {
          pathKey = path.asString();
        } else if (FrontEnd.isPathMatcher(path)) {
          pathKey = ((JsMatcherView) path).view().toString();
        }
        if (pathKey != null && FrontEnd.isPlainObject(specObject.value("byPath"))
            && specObject.value("byPath").asObject().containsKey(pathKey)) {
          return evaluate(specObject.value("byPath").asObject().value(pathKey), args);
        }
        if (FrontEnd.isPathMatcher(path) && specObject.value("byExpr").isArray()) {
          for (int i = 0; i < specObject.value("byExpr").asArray().size(); i++) {
            JsValue entry = specObject.value("byExpr").asArray().at(i);
            if (!entry.isArray() && !entry.isString()) {
              throw JsError.typeError(".for is not iterable");
            }
            JsValue pattern = elementOf(entry, 0);
            JsValue result = elementOf(entry, 1);
            boolean matches = ((JsMatcherView) path).view().matches(new Expression(pattern));
            if (matches) {
              return evaluate(result, args);
            }
          }
        }
        if (FrontEnd.isPlainObject(specObject.value("byName"))) {
          String name = argumentAt(JsValue.of(0), args).toDisplayString();
          if (specObject.value("byName").asObject().containsKey(name)) {
            return evaluate(specObject.value("byName").asObject().value(name), args);
          }
        }
        if (specObject.containsKey("else")) {
          return evaluate(specObject.value("else"), args);
        }
        return JsValue.UNDEFINED;
      }

      @Override
      public String sourceText() {
        return "function (...args) { [callback for " + label + "] }";
      }
    };
  }

  /** Revives the special JSON shapes of the options value and everything inside it. */
  private static JsValue revive(JsValue value, String label, Calls calls) {
    if (value.isArray()) {
      JsArray revived = JsValue.array();
      for (int i = 0; i < value.asArray().size(); i++) {
        revived.push(revive(value.asArray().at(i), label, calls));
      }
      return revived;
    }
    if (!isPlainObject(value)) {
      return value;
    }
    JsObject object = value.asObject();
    if (object.containsKey("$fn")) {
      JsValue spec = object.value("$fn");
      JsFunction callback = makeCallback(spec, label, calls);
      if (spec.asObject().value("log").truthy()) {
        calls.enabled = true;
      }
      return callback;
    }
    if (object.containsKey("$regex")) {
      JsValue source = object.value("$regex");
      if (!source.isString()) {
        throw requestError("$regex source must be a string");
      }
      JsValue flags = object.containsKey("$flags") ? object.value("$flags")
          : JsValue.of("");
      if (!flags.isString()) {
        throw requestError("$flags must be a string");
      }
      return JsRegExp.create(source.asString(), flags.asString());
    }
    if (object.containsKey("$expression")) {
      JsValue pattern = object.value("$expression");
      if (!pattern.isString()) {
        throw requestError("$expression must be a string");
      }
      JsObject options = JsValue.object();
      options.set("separator", object.containsKey("$separator")
          ? object.value("$separator") : JsValue.UNDEFINED);
      return JsExpression.of(new Expression(pattern, options));
    }
    if (object.containsKey("$decoder")) {
      JsValue decoderOptions = object.value("$decoder");
      if (!isPlainObject(decoderOptions)) {
        throw requestError("$decoder must be an object");
      }
      JsValue revived = revive(decoderOptions, label, calls);
      JsEntityDecoder decoder = JsEntityDecoder.of(new EntityDecoder(
          revived.isObject() && !revived.isArray() ? revived.asObject() : JsValue.object()));
      if (object.containsKey("$external")) {
        decoder.decoder().setExternalEntities(revive(object.value("$external"), label, calls));
      }
      return decoder;
    }
    JsObject revived = JsValue.object();
    for (String key : object.keys()) {
      revived.set(key, revive(object.value(key), key, calls));
    }
    return revived;
  }

  /** Returns the response with the calls the request's callbacks logged, when any did. */
  private static JsValue withCalls(JsObject response, Calls calls) {
    if (!calls.enabled) {
      return response;
    }
    JsObject extended = JsValue.object();
    for (String key : response.keys()) {
      extended.set(key, response.value(key));
    }
    extended.set("calls", calls.log);
    return extended;
  }

  /** Returns the input the parse operation parses: the xml member, or the bytes. */
  private static JsValue parseInput(JsObject request) {
    JsValue bytes = request.value("bytes");
    if (bytes.isUndefined()) {
      return request.value("xml");
    }
    boolean valid = bytes.isArray();
    if (valid) {
      for (int i = 0; i < bytes.asArray().size(); i++) {
        JsValue element = bytes.asArray().at(i);
        if (!element.isNumber() || element.asNumber() != Math.floor(element.asNumber())
            || element.asNumber() < 0 || element.asNumber() > 255) {
          valid = false;
          break;
        }
      }
    }
    if (!valid) {
      throw requestError("bytes must be an array of integers from 0 to 255");
    }
    byte[] data = new byte[bytes.asArray().size()];
    for (int i = 0; i < data.length; i++) {
      data[i] = (byte) (int) bytes.asArray().at(i).asNumber();
    }
    return JsBytes.of(data);
  }

  /** Returns the entity pairs the parse operation adds to the parser. */
  private static List<JsValue> entityList(JsObject request) {
    JsValue entities = request.value("entities");
    if (entities.isUndefined()) {
      return List.of();
    }
    if (entities.isArray()) {
      boolean valid = true;
      for (int i = 0; i < entities.asArray().size(); i++) {
        JsValue pair = entities.asArray().at(i);
        if (!pair.isArray() || pair.asArray().size() != 2) {
          valid = false;
          break;
        }
      }
      if (valid) {
        return entities.elementList();
      }
    }
    throw requestError("entities must be an array of [name, value] pairs");
  }

  /** Runs the deprecated fxparser command for the request. */
  private static JsValue runCli(JsObject request) {
    JsValue args = request.value("args").isUndefined() ? JsValue.array() : request.value("args");
    if (!args.isArray()) {
      throw requestError("args must be an array of strings");
    }
    for (int i = 0; i < args.asArray().size(); i++) {
      if (!args.asArray().at(i).isString()) {
        throw requestError("args must be an array of strings");
      }
    }
    JsValue input = request.value("input");
    if (!input.isString()) {
      throw requestError("input must be a string");
    }
    String[] arguments = new String[args.asArray().size()];
    for (int i = 0; i < arguments.length; i++) {
      arguments[i] = args.asArray().at(i).asString();
    }
    try {
      return FxpCli.run(arguments, input.asString()).asResponse();
    } catch (IllegalArgumentException error) {
      throw requestError(error.getMessage());
    }
  }

  /** Handles one request, returning the response the command writes for it. */
  static JsValue handle(JsValue request) {
    if (!isPlainObject(request)) {
      throw requestError("a request must be a JSON object");
    }
    JsObject requestObject = request.asObject();
    JsValue op = requestObject.value("op");
    String operation = op.isString() ? op.asString() : null;
    if ("parse".equals(operation)) {
      Calls calls = new Calls();
      JsValue options = revive(requestObject.value("options"), "options", calls);
      JsValue input = parseInput(requestObject);
      List<JsValue> entities = entityList(requestObject);
      XMLParser parser = new XMLParser(options);
      for (JsValue pair : entities) {
        parser.addEntity(pair.asArray().at(0), pair.asArray().at(1));
      }
      JsObject response = JsValue.object();
      response.set("result",
          parser.parse(input, requestObject.value("validate")));
      return withCalls(response, calls);
    }
    if ("validate".equals(operation)) {
      JsValue xml = requestObject.value("xml");
      if (!xml.isString()) {
        throw requestError("xml must be a string");
      }
      Calls calls = new Calls();
      JsObject response = JsValue.object();
      response.set("result", XMLValidator.validate(xml.asString(),
          revive(requestObject.value("options"), "options", calls)));
      return response;
    }
    if ("build".equals(operation)) {
      Calls calls = new Calls();
      XMLBuilder builder = new XMLBuilder(
          revive(requestObject.value("options"), "options", calls));
      JsObject response = JsValue.object();
      response.set("result", builder.build(requestObject.value("data")));
      return withCalls(response, calls);
    }
    if ("cli".equals(operation)) {
      return runCli(requestObject);
    }
    String stringified = JsonStringify.stringifyOrUndefined(op, 0);
    throw requestError("unknown op: " + (stringified == null ? "undefined" : stringified));
  }
}
