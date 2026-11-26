// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's util/reach.ts.
package com.jquense.yup.util;

import com.jquense.yup.ArraySchema;
import com.jquense.yup.Ischema;
import com.jquense.yup.ObjectSchema;
import com.jquense.yup.Schema;
import com.jquense.yup.TupleSchema;
import com.jquense.yup.Types;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;

/**
 * reach: the schema a path points into, with the parent the path's last part is read from, as getIn walks the
 * path a part at a time, resolving the schema, stepping through arrays and tuples and reading object fields.
 */
public final class Reach {
  private Reach() {}

  /** The result of a walk: the schema, the parent value and the part the parent is read at. */
  public record In(Object schema, Object parent, String parentPath) {}

  /** getIn: the walk of the path through the schema and the value. */
  public static In getIn(Object schema, String path, Object value, Object context) {
    if (path == null || path.isEmpty()) {
      return new In(schema, Undefined.VALUE, path == null ? "" : path);
    }

    Object[] current = {schema};
    // `let parent`: the walk's parent starts undefined, and stays so when no part is stepped through.
    Object[] parent = {Undefined.VALUE};
    Object[] currentValue = {value};
    String[] lastPart = {null};
    String[] lastPartDebug = {"undefined"};

    PropertyExpr.forEach(path, (part, parts) -> {
      boolean isBracket = part.isBracket();
      boolean isArray = part.isArray();
      String name = isBracket ? part.part().substring(1, part.part().length() - 1) : part.part();

      Object stepped = current[0];
      // `schema.resolve({ context, parent, value })`: the walk resolves the schema at every part, and stops
      // with the runtime's error when the path stepped into a value that is not a schema.
      if (stepped instanceof Ischema ischema) {
        current[0] = ischema.resolve(resolveOptions(context, parent[0], currentValue[0]));
      } else {
        throw JsThrow.typeError("schema.resolve is not a function");
      }

      Object resolved = current[0];
      boolean isTuple = Js.strictEquals(schemaTypeMember(resolved), "tuple");
      double idx = isArray ? Js.toNumber(name) : 0;

      if (Js.truthy(innerTypeMember(resolved)) || isTuple) {
        if (isTuple && !isArray) {
          throw JsThrow.plainError("Yup.reach cannot implicitly index into a tuple type. "
              + "the path part \"" + lastPartDebug[0] + "\" must contain an index to the tuple element, "
              + "e.g. \"" + lastPartDebug[0] + "[0]\"");
        }
        Object arrayValue = currentValue[0];
        if (Js.truthy(arrayValue) && arrayValue instanceof JsArray jsArray && idx >= jsArray.length()) {
          throw JsThrow.plainError("Yup.reach cannot resolve an array item at index: " + part.part()
              + ", in the path: " + path + ". because there is no value at that index. ");
        }
        parent[0] = currentValue[0];
        currentValue[0] = Js.truthy(currentValue[0])
            ? Js.getMember(currentValue[0], com.jquense.yup.js.Num.toString(idx))
            : currentValue[0];
        current[0] = isTuple ? tupleType(resolved, (int) idx) : innerTypeMember(resolved);
      }

      // sometimes the array index part of a path doesn't exist: "nested.arr.child" in these cases the current
      // part is the next schema and should be processed in this iteration. For cases where the index signature
      // is included this check will fail and we'll handle the `child` part on the next iteration like normal.
      if (!isArray) {
        // `schema.fields[part]`: the fields member the schema has, an object for an object schema.
        Object fields = current[0] instanceof ObjectSchema object ? object.fieldsObject()
            : current[0] instanceof HasOwnKeys has ? has.own("fields") : Undefined.VALUE;
        if (!Js.truthy(fields) || !Js.truthy(Js.getMember(fields, name))) {
          throw JsThrow.plainError("The schema does not contain the path: " + path + ". "
              + "(failed at: " + lastPartDebug[0] + " which is a type: \"" + schemaTypeName(current[0])
              + "\")");
        }

        parent[0] = currentValue[0];
        currentValue[0] = Js.truthy(currentValue[0])
            ? Js.getMember(currentValue[0], name)
            : currentValue[0];
        current[0] = Js.getMember(fields, name);
      }

      lastPart[0] = name;
      lastPartDebug[0] = isBracket ? "[" + part.part() + "]" : "." + part.part();
    });

    return new In(current[0], parent[0], lastPart[0]);
  }

  /** reach: the schema the path points into. */
  public static Object reach(Object schema, String path, Object value, Object context) {
    return getIn(schema, path, value, context).schema();
  }

  private static Object tupleType(Object tuple, int idx) {
    java.util.List<Ischema> types = ((TupleSchema) tuple).types();
    return idx >= 0 && idx < types.size() ? types.get(idx) : Undefined.VALUE;
  }

  /** The schema's type member, as the walk reads it. */
  private static Object schemaTypeMember(Object schema) {
    return schema instanceof Ischema ischema ? ischema.schemaType() : Undefined.VALUE;
  }

  /** The schema's inner type member, as the walk reads it. */
  private static Object innerTypeMember(Object schema) {
    return schema instanceof ArraySchema array ? array.innerType
        : schema instanceof HasOwnKeys has ? has.own("innerType") : Undefined.VALUE;
  }

  private static Types.InternalOptions resolveOptions(Object context, Object parent, Object value) {
    Types.InternalOptions options = new Types.InternalOptions();
    options.context = context;
    options.parent = parent;
    options.value = value;
    options.valueSet = true;
    return options;
  }

  /** The type name the original's error prints for the schema a walk stops at. */
  private static String schemaTypeName(Object schema) {
    Object name = schema instanceof Schema sch ? sch.type
        : schema instanceof Ischema other ? other.schemaType()
        : Undefined.VALUE;
    return com.jquense.yup.js.Strings.jsToString(name);
  }
}
