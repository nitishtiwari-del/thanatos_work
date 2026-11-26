/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSMembers;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;
import org.yup.util.PrintValue;

/**
 * The error every failed validation produces. With {@code disableStack} it is not an
 * {@code instanceof Error} in JavaScript, which the command reports as a value rather than an
 * error; {@link #isNativeError} tells the two apart.
 */
public final class ValidationError extends JSError implements JSMembers {
  private static final long serialVersionUID = 1L;
  private static final JSRegExp INTERPOLATION = JSRegExp.of("\\$\\{\\s*(\\w+)\\s*\\}", "g");

  private Object value;
  private Object path;
  private Object type;
  private Object params = JSUndefined.VALUE;
  private final JSArray errors = new JSArray();
  private final JSArray inner = new JSArray();
  private final boolean nativeError;

  public ValidationError(Object errorOrErrors, Object value, Object path, Object type,
      Object disableStack) {
    super("ValidationError", JSUndefined.VALUE);
    this.nativeError = !JS.truthy(disableStack);
    this.value = value;
    this.path = path;
    this.type = type;

    for (Object item : toArray(errorOrErrors)) {
      if (isError(item)) {
        for (Object message : spread(JS.get(item, "errors"), "err.errors")) errors.push(message);
        Object itemInner = JS.get(item, "inner");
        if (JS.truthy(JS.get(itemInner, "length"))) {
          for (Object nested : spread(itemInner, "innerErrors")) inner.push(nested);
        } else {
          inner.push(item);
        }
      } else {
        errors.push(item);
      }
    }
    setJsMessage(errors.length() > 1 ? errors.length() + " errors occurred" : errors.get(0));
  }

  public ValidationError(Object errorOrErrors) {
    this(errorOrErrors, JSUndefined.VALUE, JSUndefined.VALUE, JSUndefined.VALUE,
        JSUndefined.VALUE);
  }

  /** {@code [].concat(value)}: one level of array flattening. */
  private static List<Object> toArray(Object value) {
    List<Object> out = new ArrayList<>();
    if (JS.nullish(value)) return out;
    if (value instanceof JSArray) {
      out.addAll(((JSArray) value).toList());
    } else {
      out.add(value);
    }
    return out;
  }

  /** The elements of a value the library spreads, with the error JavaScript throws otherwise. */
  private static List<Object> spread(Object value, String expression) {
    if (value instanceof JSArray) return ((JSArray) value).toList();
    if (value instanceof String) {
      List<Object> out = new ArrayList<>();
      ((String) value).codePoints().forEach(cp -> out.add(new String(Character.toChars(cp))));
      return out;
    }
    if (JS.nullish(value)) {
      throw JSError.typeError(expression + " is not iterable (cannot read property undefined)");
    }
    throw JSError.typeError(
        "Spread syntax requires ...iterable[Symbol.iterator] to be a function");
  }

  /** {@code ValidationError.isError(value)}. */
  public static boolean isError(Object value) {
    return JS.truthy(isErrorValue(value));
  }

  /** {@code err && err.name === 'ValidationError'}, which is what the export answers. */
  public static Object isErrorValue(Object value) {
    return JS.truthy(value) ? JS.strictEq(JS.get(value, "name"), "ValidationError") : value;
  }

  /** {@code ValidationError.formatError(message, params)}. */
  public static Object formatError(Object message, Object rawParams) {
    Object label = JS.get(rawParams, "label");
    Object path = JS.truthy(label) ? label
        : JS.truthy(JS.get(rawParams, "path")) ? JS.get(rawParams, "path") : "this";
    org.yup.js.JSObject params = new org.yup.js.JSObject();
    if (!JS.nullish(rawParams)) {
      for (String key : JS.keys(rawParams)) params.put(key, JS.get(rawParams, key));
    }
    params.put("path", path);
    params.put("originalPath", JS.get(rawParams, "path"));

    if (message instanceof String) {
      return INTERPOLATION.replace((String) message, JSFunction.of("", (self, args) -> {
        String key = JS.toStr(JSFunction.arg(args, 1));
        return PrintValue.printValue(params.get(key));
      }));
    }
    if (message instanceof JSFunction) {
      return ((JSFunction) message).call(JSUndefined.VALUE, params);
    }
    return message;
  }

  public Object value() {
    return value;
  }

  public void setValue(Object value) {
    this.value = value;
  }

  public Object path() {
    return path;
  }

  public Object type() {
    return type;
  }

  public Object params() {
    return params;
  }

  public void setParams(Object params) {
    this.params = params;
  }

  public JSArray errors() {
    return errors;
  }

  public JSArray inner() {
    return inner;
  }

  @Override
  public boolean isNativeError() {
    return nativeError;
  }

  @Override
  public Object getMember(String key) {
    switch (key) {
      case "name":
        return jsName();
      case "message":
        return jsMessage();
      case "value":
        return value;
      case "path":
        return path;
      case "type":
        return type;
      case "params":
        return params;
      case "errors":
        return errors;
      case "inner":
        return inner;
      default:
        return JSUndefined.VALUE;
    }
  }

  @Override
  public void setMember(String key, Object newValue) {
    switch (key) {
      case "value":
        value = newValue;
        break;
      case "path":
        path = newValue;
        break;
      case "type":
        type = newValue;
        break;
      case "params":
        params = newValue;
        break;
      default:
        break;
    }
  }

  @Override
  public List<String> ownKeys() {
    if (nativeError) {
      // The class fields come first, in the order they are declared, then name and message.
      return new ArrayList<>(java.util.Arrays.asList("value", "path", "type", "params", "errors",
          "inner", "name", "message"));
    }
    return new ArrayList<>(java.util.Arrays.asList("name", "message", "value", "path", "type",
        "params", "errors", "inner"));
  }
}
