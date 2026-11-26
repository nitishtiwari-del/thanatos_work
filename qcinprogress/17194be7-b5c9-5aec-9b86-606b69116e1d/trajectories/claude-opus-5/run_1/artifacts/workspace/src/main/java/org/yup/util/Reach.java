/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.util;

import org.yup.ISchema;
import org.yup.Options;
import org.yup.Reference;
import org.yup.Schema;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSUndefined;

/** Finds the schema at a path: {@code reach} and {@code getIn}. */
public final class Reach {
  private Reach() {}

  /** Where a path led: the schema there, and the value and key of its parent. */
  public static final class Found {
    public final Object schema;
    public final Object parent;
    public final Object parentPath;

    Found(Object schema, Object parent, Object parentPath) {
      this.schema = schema;
      this.parent = parent;
      this.parentPath = parentPath;
    }
  }

  /** The place the walk has reached. */
  private static final class Walk {
    Object schema;
    Object parent = JSUndefined.VALUE;
    Object lastPart = JSUndefined.VALUE;
    Object lastPartDebug = JSUndefined.VALUE;
    Object value;
    final Object context;

    Walk(Object schema, Object value, Object context) {
      this.schema = schema;
      this.value = value;
      this.context = context;
    }
  }

  /** {@code getIn(schema, path, value, context)}. */
  public static Found getIn(Object schema, Object rawPath, Object value, Object context) {
    if (!JS.truthy(rawPath)) return new Found(schema, JSUndefined.VALUE, rawPath);
    String path = JS.toStr(rawPath);
    Walk walk = new Walk(schema, value, context == JSUndefined.VALUE ? value : context);

    PropertyExpr.forEach(path, (rawPart, isBracket, isArray, index) -> {
      String part = isBracket ? rawPart.substring(1, rawPart.length() - 1) : rawPart;
      Options resolveOptions = Options.empty();
      resolveOptions.put("context", walk.context);
      resolveOptions.put("parent", walk.parent);
      resolveOptions.put("value", walk.value);
      walk.schema = resolve(walk.schema, resolveOptions);

      boolean isTuple = JS.strictEq(JS.get(walk.schema, "type"), "tuple");
      int idx = isArray ? (int) JS.toNumber(part) : 0;
      Object innerType = JS.get(walk.schema, "innerType");

      if (JS.truthy(innerType) || isTuple) {
        if (isTuple && !isArray) {
          throw JSError.error(
              "Yup.reach cannot implicitly index into a tuple type. the path part \""
                  + JS.toStr(walk.lastPartDebug) + "\" must contain an index to the tuple element,"
                  + " e.g. \"" + JS.toStr(walk.lastPartDebug) + "[0]\"");
        }
        if (JS.truthy(walk.value) && idx >= JS.toNumber(JS.get(walk.value, "length"))) {
          throw JSError.error("Yup.reach cannot resolve an array item at index: " + rawPart
              + ", in the path: " + path + ". because there is no value at that index. ");
        }
        walk.parent = walk.value;
        if (JS.truthy(walk.value)) walk.value = JS.get(walk.value, String.valueOf(idx));
        walk.schema = isTuple
            ? JS.get(JS.get(JS.get(walk.schema, "spec"), "types"), String.valueOf(idx))
            : innerType;
      }

      if (!isArray) {
        Object fields = JS.get(walk.schema, "fields");
        if (!JS.truthy(fields) || !JS.truthy(JS.get(fields, part))) {
          throw JSError.error("The schema does not contain the path: " + path + ". (failed at: "
              + JS.toStr(walk.lastPartDebug) + " which is a type: \""
              + JS.toStr(JS.get(walk.schema, "type")) + "\")");
        }
        walk.parent = walk.value;
        if (JS.truthy(walk.value)) walk.value = JS.get(walk.value, part);
        walk.schema = JS.get(fields, part);
      }

      walk.lastPart = part;
      walk.lastPartDebug = isBracket ? "[" + rawPart + "]" : "." + rawPart;
    });

    return new Found(walk.schema, walk.parent, walk.lastPart);
  }

  /** {@code reach(schema, path, value, context)}. */
  public static Object reach(Object schema, Object path, Object value, Object context) {
    return getIn(schema, path, value, context).schema;
  }

  /** {@code schema.resolve(options)} for a schema or a reference. */
  private static Object resolve(Object schema, Options options) {
    if (schema instanceof ISchema) return ((ISchema) schema).resolve(options);
    if (schema instanceof Reference) return schema;
    throw JSError.typeError("schema.resolve is not a function");
  }

  /** A schema the validation methods can be called on. */
  public static Schema asSchema(Object schema) {
    if (schema instanceof Schema) return (Schema) schema;
    throw JSError.typeError("schema[method] is not a function");
  }
}
