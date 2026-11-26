// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import java.util.ArrayList;
import java.util.List;

/**
 * A condition of a schema: the references it reads, and the builder that maps the schema and the values it
 * resolved to the schema the condition produces.
 */
public final class Condition {
  private final List<Reference> refs;
  private final JsFunction builder;

  public Condition(List<Reference> refs, JsFunction builder) {
    this.refs = refs;
    this.builder = builder;
  }

  /** Condition.fromOptions: the condition of an is/then/otherwise configuration. */
  public static Condition fromOptions(List<Reference> refs, Object config) {
    Object then = Js.getMember(config, "then");
    Object otherwise = Js.getMember(config, "otherwise");
    if (!Js.truthy(then) && !Js.truthy(otherwise)) {
      throw JsThrow.typeError("either `then:` or `otherwise:` is required for `when()` conditions");
    }

    Object is = Js.getMember(config, "is");

    // check: the is function itself, or every value equal to the is value.
    JsFunction check = is instanceof JsFunction fn ? fn
        : (self, args) -> {
          for (Object value : args) {
            if (!Js.strictEquals(value, is)) {
              return Boolean.FALSE;
            }
          }
          return Boolean.TRUE;
        };

    return new Condition(refs, (self, args) -> {
      // (values, schema, options) => branch?.(schema) ?? schema
      JsArray values = (JsArray) args.get(0);
      Object schema = args.get(1);
      List<Object> valueList = new ArrayList<>();
      for (int i = 0; i < values.length(); i++) {
        valueList.add(values.get(i));
      }
      Object branch = Js.truthy(check.call(Undefined.VALUE, valueList)) ? then : otherwise;
      if (branch == null || branch == Undefined.VALUE) {
        return schema;
      }
      Object branchResult = Js.callFunction(branch, Undefined.VALUE, java.util.Arrays.asList(schema), "branch");
      return branchResult == null || branchResult == Undefined.VALUE ? schema : branchResult;
    });
  }

  /** resolve: the schema the condition produces for the base schema and the options. */
  public Schema resolve(Schema base, Types.InternalOptions options) {
    Object value = options == null ? Undefined.VALUE : options.value;
    Object parent = options == null ? Undefined.VALUE : options.parent;
    Object context = options == null ? Undefined.VALUE : options.context;
    List<Object> values = new ArrayList<>(refs.size());
    for (Reference ref : refs) {
      values.add(ref.getValue(value, parent, context));
    }

    Object schema = builder.call(Undefined.VALUE, List.of(JsArray.of(values.toArray()), base,
        options == null ? Undefined.VALUE : options));

    if (schema == Undefined.VALUE || schema == base) {
      return base;
    }
    if (!JsValues.isSchema(schema)) {
      throw JsThrow.typeError("conditions must return a schema object");
    }
    return ((Ischema) schema).resolve(options);
  }
}
