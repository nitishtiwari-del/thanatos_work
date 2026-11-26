// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsObject;
import java.util.ArrayList;
import java.util.List;

/** The schema of a tuple: a fixed number of element schemas, one for each position. */
public class TupleSchema extends Schema {
  /** tuple(schemas). */
  public TupleSchema(Object types) {
    super("tuple", null, JsObject.of("types", types));

    withMutation(
        schema -> {
          schema.typeError(Locale.message("tuple", "notType"));
          return null;
        });
  }

  @Override
  protected Schema newInstance() {
    return new TupleSchema(null);
  }

  /** The element schemas, for the parts of the port that walk them. */
  public JsArray types() {
    return (JsArray) spec.get("types");
  }

  /** The element schema at an index, for the reach of a path. */
  public Object typeAt(int index) {
    JsArray types = types();
    if (types == null || index < 0 || index >= types.size()) return null;
    return types.get(index);
  }

  /** The length the value must have, for the check of the type. */
  private double typeCount() {
    JsArray types = types();
    return types == null ? Double.NaN : types.size();
  }

  @Override
  public boolean typeCheck(Object value) {
    JsArray types = types();
    if (types == null) {
      // The original reads `types.length` without a check, as the runtime reports it.
      throw com.jquense.yup.js.JsError.typeError(
          "Cannot read properties of undefined (reading 'length')");
    }
    return value instanceof JsArray array && array.size() == types.size();
  }

  @Override
  protected Object castInner(Object inputValue, JsObject options) {
    JsArray types = types();
    Object value = super.castInner(inputValue, options);

    if (!typeCheck(value)) {
      return value;
    }

    JsArray array = (JsArray) value;
    boolean isChanged = false;
    JsArray castArray = new JsArray();
    for (int idx = 0; idx < types.size(); idx++) {
      JsObject innerOptions = options.copy();
      innerOptions.set(
          "path", (Js.truthy(options.get("path")) ? options.get("path") : "") + "[" + idx + "]");
      Object castElement = ((Schema) types.get(idx)).cast(elementOf(value, idx), innerOptions);
      if (!Js.strictEquals(castElement, elementOf(value, idx))) isChanged = true;
      castArray.push(castElement);
    }

    return isChanged ? castArray : value;
  }

  private static Object elementOf(Object value, int index) {
    return Js.ownMember(value, JsObject.keyOfIndex(index));
  }

  @Override
  void validateInner(Object value, JsObject options, Panic panic, Next next) {
    JsArray itemTypes = types();

    super.validateInner(
        value,
        options,
        panic,
        (tupleErrors, validated) -> {
          // intentionally not respecting recursive
          if (!typeCheck(validated)) {
            next.apply(tupleErrors, validated);
            return;
          }

          List<CreateValidation.Test> tests = new ArrayList<>();
          for (int index = 0; index < itemTypes.size(); index++) {
            Schema.NestedTestConfig config = new Schema.NestedTestConfig();
            config.options = options;
            config.index = (double) index;
            config.parent = validated;
            config.parentPath = options.get("path");
            config.originalParent = Js.coalesce(options.get("originalValue"), value);
            tests.add(((Schema) itemTypes.get(index)).asNestedTest(config));
          }

          runTests(
              tests,
              validated,
              Js.coalesce(options.get("originalValue"), value),
              options.get("path"),
              options,
              panic,
              (innerTypeErrors, inner) -> {
                List<Object> errors = new ArrayList<>(innerTypeErrors);
                errors.addAll(tupleErrors);
                next.apply(errors, validated);
              });
        });
  }

  @Override
  public JsObject describe(JsObject options) {
    Schema next = options != null ? (Schema) resolve(options) : this;
    next = next.clone();
    JsObject base = super.describe(options);
    JsArray types = ((TupleSchema) next).types();
    JsArray inner = new JsArray();
    for (int index = 0; index < types.size(); index++) {
      JsObject innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.get("value"))) {
        innerOptions = innerOptions.copy();
        innerOptions.set("parent", innerOptions.get("value"));
        innerOptions.set(
            "value", Js.ownMember(innerOptions.get("value"), JsObject.keyOfIndex(index)));
      }
      inner.push(describeOf(types.get(index), innerOptions));
    }
    base.set("innerType", inner);
    return base;
  }

  private static JsObject describeOf(Object value, JsObject options) {
    if (value instanceof Schema schema) return schema.describe(options);
    return ((Lazy) value).describe(options);
  }
}
