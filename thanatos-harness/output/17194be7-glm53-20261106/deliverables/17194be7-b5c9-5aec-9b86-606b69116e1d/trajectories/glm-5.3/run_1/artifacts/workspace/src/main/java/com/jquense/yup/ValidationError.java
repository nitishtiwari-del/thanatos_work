// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.PrintValue;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * A validation error: the messages of a failed validation, with the value, the path, the type and
 * the parameters of the message.
 *
 * <p>The library has two shapes of it, exactly as the original has: a real error, which carries a
 * stack, and the plain object it returns instead when the stack is disabled. Both are validation
 * errors to {@code instanceof ValidationError} and to {@link #isError}, and only the real one is
 * an error to {@code instanceof Error}.
 */
public class ValidationError extends JsError implements ValidationLike {
  private static final Pattern STR_REG = Pattern.compile("\\$\\{\\s*(\\w+)\\s*}");

  /** The stack-less shape: a plain object with the same members, which is no error to the runtime. */
  public static final class NoStack implements ValidationLike {
    Object message;
    Object value;

    /** The value the error is about, which the validation flow replaces with the parsed value. */
    public void setValue(Object value) {
      this.value = value;
    }

    /** The parameters of the message, which the test sets as it builds the error. */
    public void setParams(Object params) {
      this.params = params;
    }

    Object path;
    Object type;
    Object params;
    final List<Object> errors = new ArrayList<>();
    final List<Object> inner = new ArrayList<>();

    @Override
    public Object nameValue() {
      return "ValidationError";
    }

    @Override
    public Object messageValue() {
      return message;
    }

    @Override
    public Object value() {
      return value;
    }

    @Override
    public Object path() {
      return path;
    }

    @Override
    public Object type() {
      return type;
    }

    @Override
    public Object params() {
      return params;
    }

    @Override
    public List<Object> errors() {
      return errors;
    }

    @Override
    public List<Object> inner() {
      return inner;
    }
  }

  private Object message;
  private Object value;
  private Object path;
  private Object type;
  private Object params;
  private final List<Object> errors = new ArrayList<>();
  private final List<Object> inner = new ArrayList<>();

  private ValidationError(Object message) {
    super("ValidationError", message == null ? null : String.valueOf(message));
  }

  /** new ValidationError(errors, value, field, type, disableStack). */
  public static Object create(
      Object errorOrErrors, Object value, Object field, Object type, Object disableStack) {
    NoStack noStack = new NoStack();
    noStack.value = value;
    noStack.path = field;
    noStack.type = type;
    fill(noStack, errorOrErrors);

    if (Js.truthy(disableStack)) return noStack;

    ValidationError error = new ValidationError(noStack.message);
    error.value = noStack.value;
    error.path = noStack.path;
    error.type = noStack.type;
    error.params = noStack.params;
    error.message = noStack.message;
    error.errors.addAll(noStack.errors);
    error.inner.addAll(noStack.inner);
    return error;
  }

  private static void fill(NoStack error, Object errorOrErrors) {
    for (Object err : toArray(errorOrErrors)) {
      if (isError(err)) {
        ValidationLike like = (ValidationLike) err;
        error.errors.addAll(like.errors());
        error.inner.addAll(like.inner().isEmpty() ? List.of(err) : like.inner());
      } else {
        error.errors.add(err);
      }
    }
    error.message =
        error.errors.size() > 1 ? error.errors.size() + " errors occurred"
            : error.errors.isEmpty() ? null : error.errors.get(0);
  }

  /** toArray(value): nothing for absent values, the elements of an array, one item otherwise. */
  public static List<Object> toArray(Object value) {
    if (value == null || value == JsNull.NULL) return new ArrayList<>();
    List<Object> out = new ArrayList<>();
    if (value instanceof JsArray array) {
      for (int i = 0; i < array.size(); i++) out.add(array.has(i) ? array.get(i) : null);
      return out;
    }
    // The port's validation flow passes the errors it collected as a list.
    if (value instanceof List<?> list) {
      out.addAll(list);
      return out;
    }
    out.add(value);
    return out;
  }

  /** ValidationError.formatError(message, params): the message with its parameters filled in. */
  public static Object formatError(Object message, Object params) {
    // Attempt to make the path more friendly for error message interpolation.
    Object path = Js.or(Js.or(Js.get(params, "label"), Js.get(params, "path")), "this");
    JsObject replaced = params instanceof JsObject object ? object.copy() : new JsObject();
    replaced.set("path", path);
    replaced.set("originalPath", params instanceof JsObject object ? object.get("path") : null);

    if (message instanceof String string) {
      Matcher matcher = STR_REG.matcher(string);
      StringBuilder out = new StringBuilder();
      int last = 0;
      while (matcher.find()) {
        out.append(string, last, matcher.start());
        out.append(PrintValue.printValue(replaced.get(matcher.group(1)), false));
        last = matcher.end();
      }
      out.append(string.substring(last));
      return out.toString();
    }
    if (message instanceof JsFunction function) {
      return function.call(null, new Object[] {replaced});
    }
    return message;
  }

  /** ValidationError.isError(err): anything whose name is "ValidationError". */
  public static boolean isError(Object err) {
    if (!Js.truthy(err)) return false;
    if (err instanceof ValidationLike like) return "ValidationError".equals(like.nameValue());
    return "ValidationError".equals(Js.get(err, "name"));
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The members of the real error

  @Override
  public String errorName() {
    return "ValidationError";
  }

  @Override
  public Object nameValue() {
    return "ValidationError";
  }

  @Override
  public Object messageValue() {
    return message;
  }

  @Override
  public Object value() {
    return value;
  }

  /** The value the error is about, which the validation flow replaces with the parsed value. */
  public void setValue(Object value) {
    this.value = value;
  }

  /** The parameters of the message, which the test sets as it builds the error. */
  public void setParams(Object params) {
    this.params = params;
  }

  @Override
  public Object path() {
    return path;
  }

  @Override
  public Object type() {
    return type;
  }

  @Override
  public Object params() {
    return params;
  }

  @Override
  public List<Object> errors() {
    return errors;
  }

  @Override
  public List<Object> inner() {
    return inner;
  }
}
