// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import java.util.ArrayList;
import java.util.List;

/**
 * A condition of a schema: the values of its references decide which schema the condition builds
 * in the place of the one it was given.
 */
public class Condition {
  /** The builder of the condition: the values, the schema and the options in. */
  public interface Builder {
    Object apply(List<Object> values, Schema base, JsObject options);
  }

  /** The references the condition reads. */
  public final List<Reference> refs;

  private final Builder fn;

  public Condition(List<Reference> refs, Builder builder) {
    this.refs = refs;
    this.fn = builder;
  }

  /** Condition.fromOptions(refs, config): the `is`, `then` and `otherwise` form of a condition. */
  public static Condition fromOptions(List<Reference> refs, Object config) {
    // The original reads `then` on the config first, as the runtime reads every member of it.
    Object then = Js.get(config, "then");
    Object otherwise = Js.get(config, "otherwise");
    if (!Js.truthy(then) && !Js.truthy(otherwise)) {
      throw JsError.typeError("either `then:` or `otherwise:` is required for `when()` conditions");
    }
    Object is = Js.get(config, "is");

    Builder check =
        is instanceof JsFunction function
            ? (values, base, options) -> function.call(null, values.toArray())
            : (values, base, options) -> {
              for (Object value : values) {
                if (!Js.strictEquals(value, is)) return Boolean.FALSE;
              }
              return Boolean.TRUE;
            };

    return new Condition(
        refs,
        (values, schema, options) -> {
          Object branch = Js.truthy(check.apply(values, schema, options)) ? then : otherwise;
          if (branch == null || branch == com.jquense.yup.js.JsNull.NULL) return schema;
          if (!(branch instanceof JsFunction function)) {
            throw JsError.typeError("branch is not a function");
          }
          return Js.coalesce(function.call(null, new Object[] {schema}), schema);
        });
  }

  /** The schema the condition builds for the options, resolved. */
  public Schema resolve(Schema base, JsObject options) {
    List<Object> values = new ArrayList<>();
    for (Reference ref : refs) {
      values.add(
          ref.getValue(
              options == null ? null : options.get("value"),
              options == null ? null : options.get("parent"),
              options == null ? null : options.get("context")));
    }

    Object schema = fn.apply(values, base, options);

    if (schema == null || schema == base) return base;
    if (!Yup.isSchema(schema)) {
      throw JsError.typeError("conditions must return a schema object");
    }
    // the branch may return a lazy schema, whose own resolve builds the schema it names
    if (schema instanceof Schema resolved) return (Schema) resolved.resolve(options);
    return ((Lazy) schema).resolve(options);
  }

  /** An array of values, as the builder receives them. */
  public static JsArray values(List<Object> values) {
    JsArray array = new JsArray();
    for (Object value : values) array.push(value);
    return array;
  }
}
