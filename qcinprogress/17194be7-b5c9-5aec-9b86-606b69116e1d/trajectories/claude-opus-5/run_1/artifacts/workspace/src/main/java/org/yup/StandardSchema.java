/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 *
 * Copied from @standard-schema/spec to avoid having a dependency on it.
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;

/** The {@code ~standard} interface of a schema. */
public final class StandardSchema {
  private static final JSRegExp DIGITS = JSRegExp.of("^\\d+$", "");
  private static final JSRegExp QUOTES = JSRegExp.of("^\"|\"$", "g");

  private StandardSchema() {}

  /** {@code schema['~standard']}. */
  public static JSObject of(ISchema schema) {
    JSObject standard = new JSObject();
    standard.put("version", 1.0);
    standard.put("vendor", "yup");
    standard.put("validate", JSFunction.of("validate", (self, args) -> {
      Options options = Options.empty();
      options.put("abortEarly", Boolean.FALSE);
      return schema.validate(JSFunction.arg(args, 0), options).then(
          value -> JSObject.of("value", value),
          error -> {
            if (error instanceof ValidationError) {
              return JSObject.of("issues",
                  issuesFromValidationError(error, JSUndefined.VALUE));
            }
            throw Schema.toThrowable(error);
          });
    }));
    return standard;
  }

  /** {@code createStandardPath(path)}. */
  public static Object createStandardPath(Object rawPath) {
    if (!JS.truthy(rawPath) || !JS.truthy(JS.get(rawPath, "length"))) return JSUndefined.VALUE;
    String path = JS.toStr(rawPath);
    JSArray segments = new JSArray();
    StringBuilder current = new StringBuilder();
    boolean inBrackets = false;
    boolean inQuotes = false;

    for (int i = 0; i < path.length(); i++) {
      char c = path.charAt(i);
      if (c == '[' && !inQuotes) {
        if (current.length() > 0) {
          pushParts(segments, current.toString());
          current.setLength(0);
        }
        inBrackets = true;
        continue;
      }
      if (c == ']' && !inQuotes) {
        if (current.length() > 0) {
          String segment = current.toString();
          if (DIGITS.test(segment)) {
            segments.push(segment);
          } else {
            segments.push(QUOTES.replace(segment, JSFunction.of("", (s, a) -> "")));
          }
          current.setLength(0);
        }
        inBrackets = false;
        continue;
      }
      if (c == '"') {
        inQuotes = !inQuotes;
        continue;
      }
      if (c == '.' && !inBrackets && !inQuotes) {
        if (current.length() > 0) {
          segments.push(current.toString());
          current.setLength(0);
        }
        continue;
      }
      current.append(c);
    }
    if (current.length() > 0) pushParts(segments, current.toString());
    return segments;
  }

  private static void pushParts(JSArray segments, String text) {
    for (String part : text.split("\\.", -1)) {
      if (!part.isEmpty()) segments.push(part);
    }
  }

  /** {@code createStandardIssues(error, parentPath)}. */
  public static JSArray createStandardIssues(Object error, Object parentPath) {
    Object path = nestedPath(error, parentPath);
    JSArray issues = new JSArray();
    Object errors = JS.get(error, "errors");
    if (errors instanceof JSArray) {
      for (Object message : ((JSArray) errors).toList()) {
        issues.push(JSObject.of("message", message, "path", createStandardPath(path)));
      }
    }
    return issues;
  }

  /** {@code issuesFromValidationError(error, parentPath)}. */
  public static JSArray issuesFromValidationError(Object error, Object parentPath) {
    Object inner = JS.get(error, "inner");
    Object errors = JS.get(error, "errors");
    if (!JS.truthy(JS.optionalGet(inner, "length")) && JS.truthy(JS.get(errors, "length"))) {
      return createStandardIssues(error, parentPath);
    }
    Object path = nestedPath(error, parentPath);
    JSArray issues = new JSArray();
    if (inner instanceof JSArray) {
      for (Object item : ((JSArray) inner).toList()) {
        for (Object issue : issuesFromValidationError(item, path).toList()) issues.push(issue);
      }
    }
    return issues;
  }

  private static Object nestedPath(Object error, Object parentPath) {
    Object path = JS.get(error, "path");
    return JS.truthy(parentPath) ? JS.toStr(parentPath) + "." + JS.toStr(path) : path;
  }
}
