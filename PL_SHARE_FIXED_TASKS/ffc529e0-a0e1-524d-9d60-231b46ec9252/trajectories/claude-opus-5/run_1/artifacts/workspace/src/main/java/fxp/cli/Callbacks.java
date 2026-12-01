/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * The command-line front end of the fast-xml-parser Java port.
 */
package fxp.cli;

import fxp.deps.pathexpr.Expression;
import fxp.deps.pathexpr.Matcher;
import fxp.deps.pathexpr.MatcherView;
import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSFunction;
import fxp.js.JSNull;
import fxp.js.JSObject;
import fxp.js.JSString;

/**
 * The small callback language the command understands.
 *
 * <p>A {@code $fn} specification says how a callback picks its result from the arguments of the
 * call: {@code byPath}, {@code byExpr} and {@code byName} choose a result, and the result itself
 * is an expression over the arguments, which {@link #evaluate} works out at call time.</p>
 */
final class Callbacks {

  /** The calls a request's callbacks logged. */
  static final class Log {

    private boolean enabled;
    private final JSArray entries = new JSArray();

    boolean enabled() {
      return enabled;
    }

    void enable() {
      enabled = true;
    }

    JSArray entries() {
      return entries;
    }
  }

  private Callbacks() {
  }

  /**
   * Builds a callback from its specification.
   *
   * @param spec the specification
   * @param label the key of the option the callback belongs to
   * @param calls where to log the calls
   * @return the callback
   */
  static JSFunction make(Object spec, String label, Log calls) {
    if (!Requests.isPlainObject(spec)) {
      throw RequestError.of("$fn must be an object");
    }
    JSObject specification = (JSObject) spec;
    Object pathArg = specification.hasOwn("pathArg") ? specification.get("pathArg") : 1.0;
    return args -> {
      if (JS.truthy(specification.get("log"))) {
        JSArray entry = new JSArray();
        entry.push(label);
        for (Object arg : args) {
          entry.push(describe(arg));
        }
        calls.entries().push(entry);
      }
      Object path = argument(args, pathArg);
      String pathKey = path instanceof String text ? text
          : isMatcher(path) ? path.toString() : null;
      Object byPath = specification.get("byPath");
      if (pathKey != null && Requests.isPlainObject(byPath)
          && ((JSObject) byPath).hasOwn(pathKey)) {
        return evaluate(((JSObject) byPath).get(pathKey), args);
      }
      Object byExpr = specification.get("byExpr");
      if (isMatcher(path) && JS.isArray(byExpr)) {
        for (Object item : ((JSArray) byExpr).items()) {
          Object pattern = element(item, 0);
          Object result = element(item, 1);
          if (matches(path, new Expression(pattern, null))) {
            return evaluate(result, args);
          }
        }
      }
      Object byName = specification.get("byName");
      if (Requests.isPlainObject(byName)
          && ((JSObject) byName).hasOwn(JS.toStr(JSFunction.arg(args, 0)))) {
        return evaluate(((JSObject) byName).get(JS.toStr(JSFunction.arg(args, 0))), args);
      }
      return specification.hasOwn("else") ? evaluate(specification.get("else"), args) : null;
    };
  }

  private static boolean matches(Object path, Expression expression) {
    if (path instanceof Matcher matcher) {
      return matcher.matches(expression);
    }
    return ((MatcherView) path).matches(expression);
  }

  /**
   * Tells whether a value is a path matcher or its read-only view.
   *
   * @param value the value
   * @return true when a callback may ask it about the current path
   */
  static boolean isMatcher(Object value) {
    return value instanceof Matcher || value instanceof MatcherView;
  }

  /**
   * Reads one argument of a call by an index that may be any value.
   *
   * @param args the arguments
   * @param index the index
   * @return the argument, or null when there is none there
   */
  private static Object argument(Object[] args, Object index) {
    String key = JS.toStr(index);
    if (index instanceof Double number && number == Math.floor(number) && !Double.isInfinite(number)
        && number >= 0 && number < args.length) {
      return args[(int) number.doubleValue()];
    }
    try {
      int parsed = Integer.parseInt(key);
      return parsed >= 0 && parsed < args.length ? args[parsed] : null;
    } catch (NumberFormatException notAnIndex) {
      return null;
    }
  }

  /**
   * Reads one element of a value being destructured, as {@code [a, b] = value} does.
   *
   * @param value the value
   * @param index which element to read
   * @return the element
   */
  private static Object element(Object value, int index) {
    if (value instanceof JSArray array) {
      return array.get(index);
    }
    if (value instanceof String text) {
      return index < text.length() ? text.substring(index, index + 1) : null;
    }
    throw JSError.typeError(describeForIteration(value)
        + " is not iterable (cannot read property Symbol(Symbol.iterator))");
  }

  private static String describeForIteration(Object value) {
    if (value instanceof Double || value instanceof Boolean) {
      return JS.typeOf(value) + " " + JS.toStr(value);
    }
    if (value == null) {
      return "undefined";
    }
    if (value == JSNull.NULL) {
      return "null";
    }
    return JS.typeOf(value);
  }

  /**
   * Describes a value as it is at the time of a call, for the response's call log.
   *
   * @param value the value
   * @return its description
   */
  static Object describe(Object value) {
    if (value == null) {
      JSObject undefined = new JSObject();
      undefined.put("$undefined", Boolean.TRUE);
      return undefined;
    }
    if (isMatcher(value)) {
      JSObject state = new JSObject();
      state.put("path", value.toString());
      if (value instanceof Matcher matcher) {
        state.put("tag", matcher.getCurrentTag());
        state.put("namespace", matcher.getCurrentNamespace());
        state.put("depth", (double) matcher.getDepth());
        state.put("position", matcher.getPosition());
        state.put("counter", matcher.getCounter());
      } else {
        MatcherView view = (MatcherView) value;
        state.put("tag", view.getCurrentTag());
        state.put("namespace", view.getCurrentNamespace());
        state.put("depth", (double) view.getDepth());
        state.put("position", view.getPosition());
        state.put("counter", view.getCounter());
      }
      JSObject described = new JSObject();
      described.put("$matcher", state);
      return described;
    }
    if (value instanceof JSArray array) {
      JSArray described = new JSArray();
      for (Object item : array.items()) {
        described.push(describe(item));
      }
      return described;
    }
    if (JS.isObject(value)) {
      JSObject described = new JSObject();
      for (String key : JS.keys(value)) {
        described.put(key, describe(JS.getProperty(value, key)));
      }
      return described;
    }
    return value;
  }

  /**
   * Works out the value of a callback result for one call.
   *
   * @param result the result expression
   * @param args the arguments of the call
   * @return the value
   */
  static Object evaluate(Object result, Object[] args) {
    if (result instanceof JSArray array) {
      JSArray values = new JSArray();
      for (Object item : array.items()) {
        values.push(evaluate(item, args));
      }
      return values;
    }
    if (!Requests.isPlainObject(result)) {
      return result;
    }
    JSObject expression = (JSObject) result;
    if (expression.hasOwn("$arg")) {
      return argument(args, expression.get("$arg"));
    }
    if (expression.hasOwn("$undefined")) {
      return null;
    }
    if (expression.hasOwn("$throw")) {
      Object message = expression.get("$throw");
      throw JSError.error(message == null ? "" : JS.toStr(message));
    }
    if (expression.hasOwn("$concat")) {
      Object text = "";
      for (Object part : iterate(expression.get("$concat"))) {
        text = JS.add(text, evaluate(part, args));
      }
      return text;
    }
    if (expression.hasOwn("$lower")) {
      return JSString.toLowerCase(JS.toStr(argument(args, expression.get("$lower"))));
    }
    if (expression.hasOwn("$upper")) {
      return JSString.toUpperCase(JS.toStr(argument(args, expression.get("$upper"))));
    }
    if (expression.hasOwn("$set") || expression.hasOwn("$delete")) {
      Object target = argument(args, expression.hasOwn("$on") ? expression.get("$on") : 2.0);
      Object set = expression.get("$set");
      if (set != null && set != JSNull.NULL) {
        for (String key : JS.keys(set)) {
          Object member = evaluate(JS.getProperty(set, key), args);
          if (target instanceof JSObject holder) {
            holder.put(key, member);
          } else if (target instanceof JSArray array && JSObject.isArrayIndex(key)) {
            array.set(Integer.parseInt(key), member);
          } else if (target == null || target == JSNull.NULL) {
            throw JSError.typeError("Cannot set properties of "
                + (target == JSNull.NULL ? "null" : "undefined") + " (setting '" + key + "')");
          } else if (!(target instanceof JSArray)) {
            throw JSError.typeError("Cannot create property '" + key + "' on "
                + JS.typeOf(target) + " '" + JS.toStr(target) + "'");
          }
        }
      }
      Object remove = expression.get("$delete");
      if (remove != null && remove != JSNull.NULL) {
        for (Object key : iterate(remove)) {
          if (target == null || target == JSNull.NULL) {
            throw JSError.typeError("Cannot convert undefined or null to object");
          }
          if (target instanceof JSObject holder) {
            holder.delete(JS.toStr(key));
          }
        }
      }
      return evaluate(expression.hasOwn("$return") ? expression.get("$return") : undefinedMarker(),
          args);
    }
    JSObject values = new JSObject();
    for (String key : expression.keys()) {
      values.put(key, evaluate(expression.get(key), args));
    }
    return values;
  }

  private static JSObject undefinedMarker() {
    JSObject marker = new JSObject();
    marker.put("$undefined", Boolean.TRUE);
    return marker;
  }

  /**
   * The elements of a value a {@code for ... of} loop would walk through.
   *
   * @param value the value
   * @return its elements
   */
  private static Iterable<Object> iterate(Object value) {
    if (value instanceof JSArray array) {
      return array.items();
    }
    if (value instanceof String text) {
      JSArray units = new JSArray();
      int index = 0;
      while (index < text.length()) {
        int codePoint = text.codePointAt(index);
        units.push(new String(Character.toChars(codePoint)));
        index += Character.charCount(codePoint);
      }
      return units.items();
    }
    throw JSError.typeError(describeForIteration(value)
        + " is not iterable (cannot read property Symbol(Symbol.iterator))");
  }
}
