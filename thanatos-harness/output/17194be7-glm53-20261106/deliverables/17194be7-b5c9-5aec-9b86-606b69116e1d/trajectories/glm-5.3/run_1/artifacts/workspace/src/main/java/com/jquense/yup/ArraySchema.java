// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsJson;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.PrintValue;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** The schema of an array: its element type, its length bounds, and its compacting. */
public class ArraySchema extends Schema {
  /** The schema of the elements, undefined when the array has no subtype. */
  private Object innerType;

  /** array(type?). */
  public ArraySchema(Object type) {
    super("array", value -> value instanceof JsArray, JsObject.of("types", type));
    innerType = type;
  }

  @Override
  protected Schema newInstance() {
    return new ArraySchema(null);
  }

  /** The schema of the elements, for the parts of the port that walk it. */
  public Object innerType() {
    return innerType;
  }

  /** The member the array schema adds to the base's: the schema of its elements. */
  @Override
  protected void ownExtraMembers(JsObject out) {
    out.set("innerType", innerType);
  }

  /** deepPartial hands the element schema back through this. */
  void setInnerType(Object innerType) {
    this.innerType = innerType;
  }

  @Override
  protected void copyFrom(Schema schema) {
    super.copyFrom(schema);
    innerType = ((ArraySchema) schema).innerType;
  }

  @Override
  protected Object castInner(Object rawValue, JsObject options) {
    Object value = super.castInner(rawValue, options);

    // should ignore nulls here
    if (!typeCheck(value) || innerType == null) {
      return value;
    }

    JsArray array = (JsArray) value;
    boolean isChanged = false;
    JsArray castArray = new JsArray();
    for (int idx = 0; idx < array.size(); idx++) {
      if (!array.has(idx)) {
        // The runtime's own map leaves the empty slots of an array alone.
        castArray.hole(castArray.size());
        continue;
      }
      JsObject innerOptions = options.copy();
      innerOptions.set("path", (Js.truthy(options.get("path")) ? options.get("path") : "") + "[" + idx + "]");
      Object castElement = castOf(innerType, array.get(idx), innerOptions);
      if (!Js.strictEquals(castElement, array.get(idx))) {
        isChanged = true;
      }
      castArray.push(castElement);
    }

    return isChanged ? castArray : value;
  }

  private static Object castOf(Object field, Object value, JsObject options) {
    if (field instanceof Schema schema) return schema.cast(value, options);
    if (field instanceof Lazy) return ((Lazy) field).cast(value, options);
    throw com.jquense.yup.js.JsError.typeError("this.innerType.cast is not a function");
  }

  @Override
  void validateInner(Object value, JsObject options, Panic panic, Next next) {
    Object recursive = Js.coalesce(options.get("recursive"), spec.get("recursive"));
    Object originalValue = options.has("originalValue") ? options.get("originalValue") : value;

    super.validateInner(
        value,
        options,
        panic,
        (arrayErrors, validated) -> {
          if (!Js.truthy(recursive) || innerType == null || !typeCheck(validated)) {
            next.apply(arrayErrors, validated);
            return;
          }

          Object original = Js.or(originalValue, validated);
          JsArray array = (JsArray) validated;

          // Ensure that the empty slots of a sparse array are validated too.
          List<CreateValidation.Test> tests = new ArrayList<>();
          for (int index = 0; index < array.size(); index++) {
            Schema.NestedTestConfig config = new Schema.NestedTestConfig();
            config.options = options;
            config.index = (double) index;
            config.parent = array;
            config.parentPath = options.get("path");
            config.originalParent = Js.coalesce(options.get("originalValue"), value);
            tests.add(asNestedTestOf(innerType, config));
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
                errors.addAll(arrayErrors);
                next.apply(errors, validated);
              });
        });
  }

  private static CreateValidation.Test asNestedTestOf(Object field, Schema.NestedTestConfig config) {
    if (field instanceof Schema schema) return schema.asNestedTest(config);
    return ((Lazy) field).asNestedTest(config);
  }

  /** json(): a JSON string becomes the value it names. */
  public ArraySchema json() {
    return (ArraySchema)
        transform(
            (schema, value, originalValue) -> {
              if (!(value instanceof String string)) {
                return value;
              }
              Object parsed = value;
              try {
                parsed = JsJson.parse(string);
              } catch (com.jquense.yup.js.JsError err) {
                // The library swallows parse errors and hands the string back.
              }
              return schema.isType(parsed) ? parsed : value;
            });
  }

  /** concat(schema). */
  @Override
  public Schema concat(Object schema) {
    ArraySchema next = (ArraySchema) super.concat(schema);

    next.innerType = this.innerType;

    ArraySchema other = (ArraySchema) schema;
    if (other.innerType != null) {
      // A lazy element type has no concat, which the original leaves broken.
      next.innerType =
          next.innerType != null ? concatOf(next.innerType, other.innerType) : other.innerType;
    }

    return next;
  }

  private static Object concatOf(Object inner, Object otherInner) {
    if (inner instanceof Schema schema) return schema.concat(otherInner);
    throw com.jquense.yup.js.JsError.typeError("next.innerType.concat is not a function");
  }

  /** of(schema). */
  public ArraySchema of(Object schema) {
    // FIXME: this should return a new instance of array without the default to be
    ArraySchema next = (ArraySchema) clone();

    if (!Yup.isSchema(schema)) {
      throw com.jquense.yup.js.JsError.typeError(
          "`array.of()` sub-schema must be a valid yup schema not: " + PrintValue.printValue(schema, false));
    }

    next.innerType = schema;

    JsObject spec = next.spec.asObject().copy();
    spec.set("types", schema);
    next.spec = new Spec(spec);

    return next;
  }

  /** length(length, message = locale.length). */
  public ArraySchema length(Object length, Object message) {
    return (ArraySchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "length",
                  message == null ? Locale.message("array", "length") : message,
                  JsObject.of("length", length),
                  Boolean.TRUE,
                  (context, value) ->
                      Js.strictEquals(lengthOf(value), context.resolve(length)),
                  Boolean.TRUE)
            });
  }

  /** min(min, message = locale.min). */
  public ArraySchema min(Object min, Object message) {
    return (ArraySchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "min",
                  message == null ? Locale.message("array", "min") : message,
                  JsObject.of("min", min),
                  Boolean.TRUE,
                  (context, value) -> Js.greaterOrEqual(lengthOf(value), context.resolve(min)),
                  Boolean.TRUE)
            });
  }

  /** max(max, message = locale.max). */
  public ArraySchema max(Object max, Object message) {
    return (ArraySchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "max",
                  message == null ? Locale.message("array", "max") : message,
                  JsObject.of("max", max),
                  Boolean.TRUE,
                  (context, value) -> Js.lessOrEqual(lengthOf(value), context.resolve(max)),
                  Boolean.TRUE)
            });
  }

  private static Object lengthOf(Object value) {
    return Js.ownMember(value, "length");
  }

  /** ensure(): a missing value becomes an array, a lone value becomes one. */
  public ArraySchema ensure() {
    return (ArraySchema)
        ((ArraySchema) default_(new Object[] {new SchemaFunction()}))
            .transform(
                (schema, val, original) -> {
                  // We don't want to return `null` for nullable schema
                  if (schema.typeCheck(val)) return val;
                  if (Js.nullish(original)) return new JsArray();
                  return new JsArray().concat(original);
                });
  }

  /** The default function of `ensure`, which returns a fresh array. */
  private static final class SchemaFunction extends com.jquense.yup.js.JsFunction {
    SchemaFunction() {
      super("");
    }

    @Override
    public Object call(Object thisArg, Object[] args) {
      return new JsArray();
    }
  }

  /** compact(rejector?): the values the rejector rejects are gone. */
  public ArraySchema compact(Object rejector) {
    return (ArraySchema)
        transform(
            (schema, values, originalValue) -> {
              // The transform runs on whatever the value is, and the runtime's own filter call
              // reports the values it cannot filter.
              if (values == com.jquense.yup.js.JsNull.NULL) return values;
              if (!(values instanceof JsArray)) {
                throw com.jquense.yup.js.JsError.typeError("values.filter is not a function");
              }
              JsArray array = (JsArray) values;
              // The runtime's own filter leaves the empty slots of an array out.
              JsArray filtered = new JsArray();
              for (int i = 0; i < array.size(); i++) {
                if (!array.has(i)) continue;
                Object item = array.get(i);
                boolean keep;
                if (rejector == null) {
                  keep = Js.truthy(item);
                } else {
                  Object result =
                      ((com.jquense.yup.js.JsFunction) rejector)
                          .call(null, new Object[] {item, (double) i, array});
                  keep = !Js.truthy(result);
                }
                if (keep) filtered.push(item);
              }
              return filtered;
            });
  }

  /** describe(options?). */
  @Override
  public JsObject describe(JsObject options) {
    Schema next = options != null ? (Schema) resolve(options) : this;
    next = next.clone();
    JsObject base = super.describe(options);
    if (((ArraySchema) next).innerType != null) {
      JsObject innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.get("value"))) {
        innerOptions = innerOptions.copy();
        innerOptions.set("parent", innerOptions.get("value"));
        innerOptions.set("value", elementOf(innerOptions.get("value"), 0));
      }
      base.set("innerType", describeOf(((ArraySchema) next).innerType, innerOptions));
    }
    return base;
  }

  private static Object elementOf(Object value, int index) {
    return Js.ownMember(value, JsObject.keyOfIndex(index));
  }

  private static JsObject describeOf(Object value, JsObject options) {
    if (value instanceof Schema schema) return schema.describe(options);
    return ((Lazy) value).describe(options);
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("of", (s, a) -> ((ArraySchema) s).of(argOrNull(a, 0)));
    methods.put("json", (s, a) -> ((ArraySchema) s).json());
    methods.put("length", (s, a) -> ((ArraySchema) s).length(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("min", (s, a) -> ((ArraySchema) s).min(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("max", (s, a) -> ((ArraySchema) s).max(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("ensure", (s, a) -> ((ArraySchema) s).ensure());
    methods.put("compact", (s, a) -> ((ArraySchema) s).compact(argOrNull(a, 0)));
    for (Map.Entry<String, Method> entry : methods.entrySet()) {
      register(ArraySchema.class, entry.getKey(), entry.getValue());
    }
  }
}
