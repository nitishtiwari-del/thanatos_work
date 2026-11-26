// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;

/**
 * A validation error, as the library builds it: the errors it carries, the value it rejected, its path and
 * type, and the inner errors of nested schemas. It is also a JavaScript error value, and the stackless variant
 * the {@code disableStackTrace} option produces, which is not an {@code Error} instance.
 */
public class ValidationError extends RuntimeException
    implements com.jquense.yup.js.HasOwnKeys, com.jquense.yup.js.ErrorToString {
  private static final JsRegExp STR_REG = JsRegExp.create("\\$\\{\\s*(\\w+)\\s*\\}", "g");

  private final boolean stackless;
  private final Object message;

  private Object value;
  private Object path;
  private Object type;
  private Object params = Undefined.VALUE;

  private List<Object> errors = new ArrayList<>();
  private List<Object> inner = new ArrayList<>();

  /**
   * The error of errors: the messages and inner errors of the validation errors it collects, or the single
   * message it is given, with the message the count of errors spells when there is more than one.
   */
  public ValidationError(Object errorOrErrors, Object value, Object path, Object type, Object disableStack) {
    this(collect(errorOrErrors), value, path, type, disableStack);
  }

  /** The collected errors and inner errors of the constructor's error or errors. */
  private static final class Collected {
    final List<Object> errors = new ArrayList<>();
    final List<Object> inner = new ArrayList<>();
    final Object message;
    final int count;

    Collected() {
      this.count = 0;
      this.message = null;
    }

    Collected(List<Object> errors, List<Object> inner) {
      this.errors.addAll(errors);
      this.inner.addAll(inner);
      this.count = this.errors.size();
      this.message = this.errors.size() > 1 ? this.errors.size() + " errors occurred" : first();
    }

    private Object first() {
      return errors.isEmpty() ? Undefined.VALUE : errors.get(0);
    }
  }

  private static Collected collect(Object errorOrErrors) {
    Collected collected = new Collected();
    for (Object err : com.jquense.yup.util.JsValues.toArray(errorOrErrors)) {
      if (isError(err)) {
        Collected nested = new Collected(((ValidationError) err).errors, ((ValidationError) err).inner);
        collected.errors.addAll(nested.errors);
        List<Object> innerErrors = ((ValidationError) err).inner.isEmpty() ? java.util.Arrays.asList((Object) err)
            : ((ValidationError) err).inner;
        collected.inner.addAll(innerErrors);
      } else {
        collected.errors.add(err);
      }
    }
    return new Collected(collected.errors, collected.inner);
  }

  private ValidationError(Collected collected, Object value, Object path, Object type, Object disableStack) {
    super(Strings.jsToString(collected.message));
    this.message = collected.message;
    this.stackless = com.jquense.yup.util.JsValues.isAbsent(disableStack) ? false
        : com.jquense.yup.js.Js.truthy(disableStack);
    this.value = value;
    this.path = path;
    this.type = type;
    this.errors.addAll(collected.errors);
    this.inner.addAll(collected.inner);
  }

  public static ValidationError of(Object errorOrErrors, Object value, Object path, Object type, Object disableStack) {
    return new ValidationError(errorOrErrors, value, path, type, disableStack);
  }

  /** The stackless variant, which the encoding marks as not a native error. */
  public boolean isStackless() {
    return stackless;
  }

  /** The error's message, which is whatever the errors carried, not necessarily a string. */
  public Object message() {
    return message;
  }

  @Override
  public String errorName() {
    return "ValidationError";
  }

  @Override
  public Object errorRawMessage() {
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

  /** The errors of this error, an array of its messages, possibly holding non-strings. */
  public List<Object> errors() {
    return errors;
  }

  /** The inner errors, the nested schemas' errors, or this error itself when it has none. */
  public List<Object> inner() {
    return inner;
  }

  /** The error's own members, as the runtime reads them: everything a validation error carries. */
  @Override
  public List<String> keys() {
    return List.of("name", "message", "value", "path", "type", "params", "errors", "inner");
  }

  @Override
  public Object own(String key) {
    return switch (key) {
      case "name" -> "ValidationError";
      case "message" -> message();
      case "value" -> value;
      case "path" -> path;
      case "type" -> type;
      case "params" -> params;
      case "errors" -> errorsArray();
      case "inner" -> innerArray();
      default -> Undefined.VALUE;
    };
  }

  /**
   * formatError: the message of a message and its parameters, with {@code ${name}} placeholders replaced by the
   * printed parameters, and a message function called with the parameters.
   */
  public static Object formatError(Object message, Object params) {
    Object label = Js.getMember(params, "label");
    Object path = Js.getMember(params, "path");
    // const path = params.label || params.path || 'this';
    Object labelOrPath = com.jquense.yup.js.Js.truthy(label) ? label : path;
    Object finalPath = com.jquense.yup.js.Js.truthy(labelOrPath) ? labelOrPath : "this";

    JsObject next = com.jquense.yup.util.JsValues.spreadObject(params);
    next.set("path", finalPath);
    next.set("originalPath", path);

    if (message instanceof String s) {
      return STR_REG.replace(s, (self, args) -> com.jquense.yup.util.PrintValue.printValue(
          next.getOrUndefined(Js.toString(args.get(1))), false));
    }
    if (message instanceof com.jquense.yup.js.JsFunction fn) {
      return fn.call(Undefined.VALUE, List.of(next));
    }
    return message;
  }

  /**
   * isError, the value the original's check answers: the value itself when it is falsy, otherwise whether its
   * name is "ValidationError".
   */
  public static Object isErrorRaw(Object err) {
    if (err == null || err == Undefined.VALUE) {
      return err;
    }
    if (!com.jquense.yup.js.Js.truthy(err)) {
      return err;
    }
    return nameIsValidationError(err) ? Boolean.TRUE : Boolean.FALSE;
  }

  /** isError: whether the value is a validation error, as the original's name check decides. */
  public static boolean isError(Object err) {
    Object raw = isErrorRaw(err);
    return raw == Boolean.TRUE;
  }

  /** The name of a value as the original's error check reads it. */
  private static boolean nameIsValidationError(Object err) {
    Object name = err instanceof ValidationError
        ? "ValidationError"
        : Js.getMember(err, "name");
    return "ValidationError".equals(name);
  }

  /** The inner errors of a value, as the standard schema issues are built from them. */
  public static List<Object> innerOf(Object err) {
    if (err instanceof ValidationError e) {
      return e.inner;
    }
    return new ArrayList<>();
  }

  /** The errors of a value, the messages it carries. */
  public static List<Object> errorsOf(Object err) {
    if (err instanceof ValidationError e) {
      return e.errors;
    }
    return new ArrayList<>();
  }

  /** The throw of this error, as JavaScript throws it. */
  public JsThrow thrown() {
    return JsThrow.of(this);
  }

  /** The value of the errors as the constructor stored them, for the response encoding. */
  public JsArray errorsArray() {
    JsArray array = new JsArray();
    for (Object error : errors) {
      array.push(error);
    }
    return array;
  }

  public JsArray innerArray() {
    JsArray array = new JsArray();
    for (Object error : inner) {
      array.push(error);
    }
    return array;
  }

  @Override
  public String toString() {
    return "[object Error]";
  }
}
