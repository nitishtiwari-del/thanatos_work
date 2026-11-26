// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.util;

import com.jquense.yup.Lazy;
import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.Yup;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsNumber;
import com.jquense.yup.js.JsObject;
import java.util.List;

/** The schema and the value a path names, the library's own reach and getIn. */
public final class Reach {
  private Reach() {}

  /** What a path names: the schema, the value it sits in, and the key it sits under. */
  public static final class Result {
    /** The schema the path names, which may be a reference or a lazy schema. */
    public final Object schema;

    /** The value the named one sits in, undefined at the root. */
    public final Object parent;

    /** The key the named one sits under, undefined at the root. */
    public final Object parentPath;

    Result(Object schema, Object parent, Object parentPath) {
      this.schema = schema;
      this.parent = parent;
      this.parentPath = parentPath;
    }
  }

  /** getIn(schema, path, value, context = value). */
  public static Result getIn(Object schema, String path, Object value, Object context) {
    // root path: ''
    if (path == null || path.isEmpty()) {
      return new Result(schema, null, path);
    }

    // the original's own default for the context is the value itself
    Walker walker = new Walker(schema, path, value, context == null ? value : context);
    PropertyExpr.forEach(path, walker::visit);
    return new Result(walker.schema, walker.parent, walker.lastPart);
  }

  /** reach(schema, path, value?, context?): the schema the path names. */
  public static Object reach(Object schema, String path, Object value, Object context) {
    return getIn(schema, path, value, context).schema;
  }

  /** The walk along the parts of a path, one step per part. */
  private static final class Walker {
    private Object schema;
    private final String path;
    private Object value;
    private final Object context;
    private Object parent;
    private Object lastPart;

    Walker(Object schema, String path, Object value, Object context) {
      this.schema = schema;
      this.path = path;
      this.value = value;
      this.context = context;
    }

    void visit(String part, boolean isBracket, boolean isArray, int index, List<String> parts) {
      String unquoted = isBracket ? part.substring(1, part.length() - 1) : part;
      String debug = debugPart(part, isBracket);
      String previousDebug = lastDebug();

      JsObject resolveOptions = new JsObject();
      resolveOptions.set("context", context);
      resolveOptions.set("parent", parent);
      resolveOptions.set("value", value);
      schema = resolve(schema, resolveOptions);

      boolean isTuple = "tuple".equals(typeOf(schema));
      double idx = isArray ? JsNumber.parseInt(unquoted, 10) : 0;

      if (innerType(schema) != null || isTuple) {
        if (isTuple && !isArray) {
          throw JsError.error(
              "Yup.reach cannot implicitly index into a tuple type. the path part \""
                  + previousDebug
                  + "\" must contain an index to the tuple element, e.g. \""
                  + previousDebug
                  + "[0]\"");
        }
        if (Js.truthy(value) && idx >= lengthOf(value)) {
          throw JsError.error(
              "Yup.reach cannot resolve an array item at index: "
                  + part
                  + ", in the path: "
                  + path
                  + ". because there is no value at that index. ");
        }
        parent = value;
        value = Js.truthy(value) ? memberOf(value, (int) idx) : value;
        schema =
            isTuple ? tupleTypeAt(schema, (int) idx) : innerType(schema);
      }

      // Sometimes the array index part of a path doesn't exist: "nested.arr.child".
      if (!isArray) {
        JsObject fields = fieldsOf(schema);
        if (fields == null || !fields.has(unquoted)) {
          throw JsError.error(
              "The schema does not contain the path: "
                  + path
                  + ". (failed at: "
                  + previousDebug
                  + " which is a type: \""
                  + typeOf(schema)
                  + "\")");
        }

        parent = value;
        value = Js.truthy(value) ? memberOf(value, unquoted) : value;
        schema = fields.get(unquoted);
      }

      lastPart = unquoted;
      lastDebug = debug;
    }

    private String lastDebug;

    private String lastDebug() {
      return lastDebug == null ? "undefined" : lastDebug;
    }

    private String debugPart(String part, boolean isBracket) {
      return isBracket ? "[" + part + "]" : "." + part;
    }
  }

  /** schema.resolve({context, parent, value}), for every schema-like value it may be. */
  private static Object resolve(Object schema, JsObject options) {
    if (schema instanceof Schema) return ((Schema) schema).resolve(options);
    if (schema instanceof Lazy) return ((Lazy) schema).resolve(options);
    if (schema instanceof Reference) return ((Reference) schema).resolve();
    throw JsError.typeError("schema.resolve is not a function");
  }

  /** schema.type, as reach reads it. */
  static String typeOf(Object schema) {
    if (schema instanceof Schema) return ((Schema) schema).type;
    if (schema instanceof Lazy) return "lazy";
    return null;
  }

  /** schema.innerType, as reach reads it. */
  private static Object innerType(Object schema) {
    if (schema instanceof com.jquense.yup.ArraySchema array) return array.innerType();
    return null;
  }

  /** The element schema of a tuple at an index. */
  private static Object tupleTypeAt(Object schema, int index) {
    if (schema instanceof com.jquense.yup.TupleSchema tuple) return tuple.typeAt(index);
    return null;
  }

  /** schema.fields, as reach reads it. */
  private static JsObject fieldsOf(Object schema) {
    if (schema instanceof com.jquense.yup.ObjectSchema object) return object.fields();
    return null;
  }

  /** value.length, as reach reads it. */
  private static double lengthOf(Object value) {
    Object length = Js.ownMember(value, "length");
    return length instanceof Double d ? d : Double.NaN;
  }

  /** value[key] or value[index], as reach reads it. */
  private static Object memberOf(Object value, int index) {
    return Js.ownMember(value, JsObject.keyOfIndex(index));
  }

  private static Object memberOf(Object value, String key) {
    return Js.ownMember(value, key);
  }
}
