// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's standardSchema.ts, which is itself copied from @standard-schema/spec.
package com.jquense.yup;

import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;

/** The standard-schema issues of a validation error, with the paths the standard schema form spells. */
public final class StandardSchema {
  private static final JsRegExp DIGITS = JsRegExp.create("^\\d+$", "");

  private StandardSchema() {}

  /** createStandardPath: the path of an issue, split into the standard schema's segments. */
  public static Object createStandardPath(Object path) {
    if (!(path instanceof String s) || s.isEmpty()) {
      return Undefined.VALUE;
    }

    List<String> segments = new ArrayList<>();
    StringBuilder currentSegment = new StringBuilder();
    boolean inBrackets = false;
    boolean inQuotes = false;

    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
      if (c == '[' && !inQuotes) {
        if (currentSegment.length() > 0) {
          addDotSeparated(segments, currentSegment.toString());
          currentSegment.setLength(0);
        }
        inBrackets = true;
        continue;
      }
      if (c == ']' && !inQuotes) {
        if (currentSegment.length() > 0) {
          String segment = currentSegment.toString();
          if (DIGITS.test(segment)) {
            segments.add(segment);
          } else {
            String stripped = segment;
            if (stripped.startsWith("\"")) {
              stripped = stripped.substring(1);
            }
            if (stripped.endsWith("\"")) {
              stripped = stripped.substring(0, stripped.length() - 1);
            }
            segments.add(stripped);
          }
          currentSegment.setLength(0);
        }
        inBrackets = false;
        continue;
      }
      if (c == '"') {
        inQuotes = !inQuotes;
        continue;
      }
      if (c == '.' && !inBrackets && !inQuotes) {
        if (currentSegment.length() > 0) {
          addDotSeparated(segments, currentSegment.toString());
          currentSegment.setLength(0);
        }
        continue;
      }
      currentSegment.append(c);
    }

    if (currentSegment.length() > 0) {
      addDotSeparated(segments, currentSegment.toString());
    }

    JsArray out = new JsArray();
    for (String segment : segments) {
      out.push(segment);
    }
    return out;
  }

  private static void addDotSeparated(List<String> segments, String segment) {
    for (String part : Strings.split(segment, ".")) {
      if (!part.isEmpty()) {
        segments.add(part);
      }
    }
  }

  /** createStandardIssues: the issues of an error's messages, each with the split path. */
  public static JsArray createStandardIssues(ValidationError error, Object parentPath) {
    Object path = parentPath != null && parentPath != Undefined.VALUE
        ? Strings.jsToString(parentPath) + "." + Strings.jsToString(error.path())
        : error.path();

    JsArray issues = new JsArray();
    for (Object err : error.errors()) {
      JsObject issue = new JsObject();
      issue.set("message", err);
      issue.set("path", createStandardPath(path));
      issues.push(issue);
    }
    return issues;
  }

  /** issuesFromValidationError: the error's inner issues, or its own when it has none. */
  public static JsArray issuesFromValidationError(ValidationError error, Object parentPath) {
    if ((error.inner() == null || error.inner().isEmpty()) && !error.errors().isEmpty()) {
      return createStandardIssues(error, parentPath);
    }

    Object path = parentPath != null && parentPath != Undefined.VALUE
        ? Strings.jsToString(parentPath) + "." + Strings.jsToString(error.path())
        : error.path();

    JsArray issues = new JsArray();
    for (Object err : error.inner()) {
      if (err instanceof ValidationError inner) {
        JsArray nested = issuesFromValidationError(inner, path);
        for (int i = 0; i < nested.length(); i++) {
          issues.push(nested.get(i));
        }
      }
    }
    return issues;
  }
}
