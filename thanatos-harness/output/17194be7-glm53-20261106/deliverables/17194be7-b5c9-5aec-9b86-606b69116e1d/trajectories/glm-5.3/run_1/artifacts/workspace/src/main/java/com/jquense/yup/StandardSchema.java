// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Copied from the @standard-schema spec, as the original copied it, to avoid having a dependency
// on it: https://github.com/standard-schema/standard-schema/blob/main/packages/spec/src/index.ts
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsObject;
import java.util.ArrayList;
import java.util.List;

/** The issues of a validation error, in the shape the standard-schema spec defines. */
public final class StandardSchema {
  private StandardSchema() {}

  /** createStandardPath(path): the segments of an error's path, undefined for an empty one. */
  public static List<Object> createStandardPath(Object path) {
    if (!(path instanceof String string) || string.isEmpty()) return null;

    List<Object> segments = new ArrayList<>();
    StringBuilder currentSegment = new StringBuilder();
    boolean inBrackets = false;
    boolean inQuotes = false;

    for (int i = 0; i < string.length(); i++) {
      char character = string.charAt(i);

      if (character == '[' && !inQuotes) {
        // When entering brackets, push any accumulated segment after splitting on dots.
        if (currentSegment.length() > 0) {
          for (String part : splitOnDots(currentSegment.toString())) {
            segments.add(part);
          }
          currentSegment.setLength(0);
        }
        inBrackets = true;
        continue;
      }

      if (character == ']' && !inQuotes) {
        if (currentSegment.length() > 0) {
          // Numeric indices are their own segment; quoted names lose their quotes.
          if (currentSegment.toString().matches("^\\d+$")) {
            segments.add(currentSegment.toString());
          } else {
            segments.add(currentSegment.toString().replaceAll("^\"|\"$", ""));
          }
          currentSegment.setLength(0);
        }
        inBrackets = false;
        continue;
      }

      if (character == '"') {
        // Toggle quote state for handling quoted property names.
        inQuotes = !inQuotes;
        continue;
      }

      if (character == '.' && !inBrackets && !inQuotes) {
        if (currentSegment.length() > 0) {
          segments.add(currentSegment.toString());
          currentSegment.setLength(0);
        }
        continue;
      }

      currentSegment.append(character);
    }

    if (currentSegment.length() > 0) {
      for (String part : splitOnDots(currentSegment.toString())) {
        segments.add(part);
      }
    }

    return segments;
  }

  private static List<String> splitOnDots(String segment) {
    List<String> parts = new ArrayList<>();
    for (String part : segment.split("\\.", -1)) {
      if (!part.isEmpty()) parts.add(part);
    }
    return parts;
  }

  /** createStandardIssues(error, parentPath?): an issue per message of the error. */
  public static List<Object> createStandardIssues(ValidationLike error, Object parentPath) {
    Object path =
        Js.truthy(parentPath)
            ? Js.stringify(parentPath) + "." + Js.stringify(error.path())
            : error.path();

    List<Object> issues = new ArrayList<>();
    for (Object message : error.errors()) {
      JsObject issue = new JsObject();
      issue.set("message", message);
      issue.set("path", createStandardPath(path));
      issues.add(issue);
    }
    return issues;
  }

  /** issuesFromValidationError(error, parentPath?): the issues of an error and its inner ones. */
  public static List<Object> issuesFromValidationError(ValidationLike error, Object parentPath) {
    if ((error.inner() == null || error.inner().isEmpty()) && !error.errors().isEmpty()) {
      return createStandardIssues(error, parentPath);
    }

    Object path =
        Js.truthy(parentPath)
            ? Js.stringify(parentPath) + "." + Js.stringify(error.path())
            : error.path();

    List<Object> issues = new ArrayList<>();
    for (Object inner : error.inner()) {
      issues.addAll(
          inner instanceof ValidationLike like
              ? issuesFromValidationError(like, path)
              : new ArrayList<>());
    }
    return issues;
  }

  /** The issues of an error, which the standard props' validate returns on failure. */
  public static JsArray issues(Object error) {
    JsArray out = new JsArray();
    for (Object issue : issuesFromValidationError((ValidationLike) error, null)) {
      out.push(issue);
    }
    return out;
  }
}
