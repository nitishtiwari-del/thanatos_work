// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's array.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import com.jquense.yup.util.PrintValue;
import java.util.ArrayList;
import java.util.List;
import java.util.function.BiConsumer;

/**
 * array: the schema of arrays, with the element schema it casts and validates each item against, the length
 * tests, and the ensure, compact and json helpers.
 */
public class ArraySchema extends Schema {
  /** The schema of the elements, or null for a schema without one: the raw value the call gave. */
  public Object innerType;

  public ArraySchema(Object type) {
    super("array", (self, v) -> v instanceof JsArray, JsObject.of("types", type));
    this.innerType = type;
  }

  @Override
  protected Schema blank() {
    return new ArraySchema(null);
  }

  @Override
  public Schema clone(JsObject specOverride) {
    ArraySchema next = (ArraySchema) super.clone(specOverride);
    next.innerType = this.innerType;
    return next;
  }

  /** The inner type's cast, with the runtime's error when the value it names is not a schema. */
  private Object innerCast(Object element, Types.InternalOptions elementOptions, String site) {
    if (innerType instanceof Ischema schema) {
      return schema.cast(element, elementOptions);
    }
    Object castMember = Js.getMember(innerType, "cast");
    if (castMember instanceof JsFunction fn) {
      return Js.callFunction(fn, innerType, java.util.Arrays.asList(element, elementOptions), site);
    }
    throw JsThrow.typeError(site + " is not a function");
  }

  /** The cast of the array, with every element cast by the inner schema at its index path. */
  @Override
  protected Object castInternal(Object value, Types.InternalOptions options) {
    Object castValue = super.castInternal(value, options);

    // should ignore nulls here
    if (!typeCheck(castValue) || !Js.truthy(innerType)) {
      return castValue;
    }

    JsArray array = (JsArray) castValue;
    boolean isChanged = false;
    JsArray castArray = new JsArray(array.length());
    for (int idx = 0; idx < array.length(); idx++) {
      // Array.prototype.map keeps the empty slots of the input array.
      if (!array.hasIndex(idx)) {
        continue;
      }
      Object element = array.get(idx);
      Types.InternalOptions elementOptions = options == null
          ? new Types.InternalOptions()
          : options.copy();
      elementOptions.path = (options != null && Js.truthy(options.path)
          ? Strings.jsToString(options.path) : "") + "[" + idx + "]";
      Object castElement = innerCast(element, elementOptions, "this.innerType.cast");
      if (!Js.strictEquals(castElement, element)) {
        isChanged = true;
      }
      castArray.set(idx, castElement);
    }

    return isChanged ? castArray : castValue;
  }

  /** The validation of the array, with every element validated as a nested test when the schema recurses. */
  @Override
  protected void validateInternal(Object value, Types.InternalOptions options, Types.SchemaPanic panic,
      BiConsumer<List<ValidationError>, Object> next) {
    Object inner = innerType;
    boolean recursive = options != null && options.recursive != Undefined.VALUE
        ? Js.truthy(options.recursive)
        : spec.flag("recursive");
    Object originalValue = options != null && Js.isNotNull(options.originalValue)
        ? options.originalValue
        : value;

    super.validateInternal(value, options, panic, (arrayErrors, castValue) -> {
      if (!recursive || !Js.truthy(inner) || !(castValue instanceof JsArray array)) {
        next.accept(arrayErrors, castValue);
        return;
      }

      Object theOriginalValue = Js.truthy(originalValue) ? originalValue : castValue;

      // #950 Ensure that sparse array empty slots are validated
      List<Validation> tests = new ArrayList<>(array.length());
      for (int index = 0; index < array.length(); index++) {
        if (!(inner instanceof Ischema schema)) {
          throw JsThrow.typeError("innerType.asNestedTest is not a function");
        }
        tests.add(schema.asNestedTest(null, (double) index, array,
            options == null ? Undefined.VALUE : options.path,
            options != null && Js.isNotNull(options.originalValue) ? options.originalValue : value,
            options));
      }

      runTests(new Types.TestOptions(castValue, options == null ? Undefined.VALUE : options.path, options,
          options != null && Js.isNotNull(options.originalValue) ? options.originalValue : value, this),
          tests, panic,
          (innerTypeErrors, validated) -> {
            List<ValidationError> all = new ArrayList<>(innerTypeErrors);
            all.addAll(arrayErrors);
            next.accept(all, validated);
          });
    });
  }

  /** Parse an input JSON string to an array. */
  public ArraySchema json() {
    return (ArraySchema) transform((self, args) -> JsValues.parseJson(args.get(0), (Schema) self));
  }

  /** concat: the merge of this array schema with another, the inner schemas concatenated. */
  @Override
  public Schema concat(Object other) {
    Schema next = super.concat(other);
    if (next instanceof ArraySchema array && other instanceof ArraySchema arrayOther) {
      array.innerType = this.innerType;
      if (Js.truthy(arrayOther.innerType)) {
        // Lazy does not have concat and will break, as the original's comment says.
        if (array.innerType instanceof Schema schema) {
          array.innerType = schema.concat(arrayOther.innerType);
        } else {
          array.innerType = Js.callFunction(Js.getMember(array.innerType, "concat"), array.innerType,
              List.of(arrayOther.innerType), "next.innerType.concat");
        }
      }
    }
    return next;
  }

  /** of: the schema of arrays of values the given schema accepts. */
  public ArraySchema of(Object schema) {
    ArraySchema next = (ArraySchema) clone();
    if (!JsValues.isSchema(schema)) {
      throw JsThrow.typeError("`array.of()` sub-schema must be a valid yup schema not: "
          + PrintValue.printValue(schema, false));
    }

    next.innerType = schema;
    next.spec.set("types", schema);
    return next;
  }

  /** length: the schema of arrays of exactly the given length. */
  public ArraySchema length(Object length, Object message) {
    return (ArraySchema) test(testConfig(message == Undefined.VALUE ? Locale.array("length") : message,
        "length", true, JsObject.of("length", length), true,
        (self, args) -> Js.strictEquals(Js.getMember(args.get(0), "length"),
            ((Types.TestContext) self).resolve(length))));
  }

  /** min: the schema of arrays of at least the given length. */
  public ArraySchema min(Object min, Object message) {
    return (ArraySchema) test(testConfig(Js.truthy(message) ? message : Locale.array("min"),
        "min", true, JsObject.of("min", min), true,
        (self, args) -> Js.isGreaterThanOrEqual(Js.getMember(args.get(0), "length"),
            ((Types.TestContext) self).resolve(min))));
  }

  /** max: the schema of arrays of at most the given length. */
  public ArraySchema max(Object max, Object message) {
    return (ArraySchema) test(testConfig(Js.truthy(message) ? message : Locale.array("max"),
        "max", true, JsObject.of("max", max), true,
        (self, args) -> Js.isLessThanOrEqual(Js.getMember(args.get(0), "length"),
            ((Types.TestContext) self).resolve(max))));
  }

  /** ensure: the schema that answers a list for every input, with an empty list for a missing one. */
  public ArraySchema ensure() {
    return (ArraySchema) default$((JsFunction) (self, args) -> new JsArray())
        .transform((self, args) -> {
          Object value = args.get(0);
          // We don't want to return `null` for nullable schema
          if (typeCheck(value)) {
            return value;
          }
          Object original = args.get(1);
          if (original == null || original == Undefined.VALUE) {
            return new JsArray();
          }
          // [].concat(original): a list that already is one keeps its elements, everything else wraps.
          if (original instanceof JsArray array) {
            JsArray out = new JsArray();
            for (int i = 0; i < array.length(); i++) {
              out.push(array.get(i));
            }
            return out;
          }
          return JsArray.of(original);
        });
  }

  /** compact: the transform that drops the elements the rejector refuses, the falsy ones when it is absent. */
  public ArraySchema compact(Object rejector) {
    return (ArraySchema) transform((self, args) -> {
      Object values = args.get(0);
      if (values == null || values == Undefined.VALUE) {
        return values;
      }
      // `values.filter(...)`: the runtime's TypeError for a value that is not an array.
      if (!(values instanceof JsArray array)) {
        throw JsThrow.notAFunction("values.filter");
      }
      JsArray out = new JsArray();
      for (int i = 0; i < array.length(); i++) {
        // Array.prototype.filter skips the empty slots of the input array.
        if (!array.hasIndex(i)) {
          continue;
        }
        Object element = array.get(i);
        // The filter's predicate is the keep condition: `!!v` without a rejector, else the negated call.
        boolean keep;
        if (rejector == null || rejector == Undefined.VALUE) {
          keep = Js.truthy(element);
        } else {
          keep = !Js.truthy(Js.callFunction(rejector, self,
              java.util.Arrays.asList(element, (double) i, array), "rejector"));
        }
        if (keep) {
          out.push(element);
        }
      }
      return out;
    });
  }

  /** The schema's description, with the inner schema's description as the innerType member. */
  @Override
  public JsObject describe(Types.InternalOptions options) {
    ArraySchema next = Js.truthy(options) ? (ArraySchema) resolve(options) : this;
    JsObject base = super.describe(options);
    if (Js.truthy(next.innerType)) {
      Types.InternalOptions innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.value)) {
        innerOptions = innerOptions.copy();
        innerOptions.parent = innerOptions.value;
        innerOptions.value = Js.getMember(innerOptions.value, "0");
        innerOptions.valueSet = true;
      }
      base.set("innerType", innerDescribe(next.innerType, innerOptions));
    }
    return base;
  }

  /** The inner type's description, with the runtime's error when the value it names is not a schema. */
  private static Object innerDescribe(Object innerType, Types.InternalOptions innerOptions) {
    if (innerType instanceof Ischema schema) {
      return schema.describe(innerOptions);
    }
    Object describeMember = Js.getMember(innerType, "describe");
    if (describeMember instanceof JsFunction fn) {
      return Js.callFunction(fn, innerType, List.of(innerOptions), "next.innerType.describe");
    }
    throw JsThrow.typeError("next.innerType.describe is not a function");
  }

  private static Validation.TestConfig testConfig(Object message, Object name, boolean exclusive,
      Object params, boolean skipAbsent, JsFunction test) {
    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message;
    config.name = name;
    config.exclusive = exclusive;
    config.params = params;
    config.skipAbsent = skipAbsent;
    config.test = test;
    return config;
  }

  // The shared builder methods, each answering the schema's own type, as the original's do.

  @Override
  public ArraySchema label(Object label) {
    return (ArraySchema) super.label(label);
  }

  @Override
  public ArraySchema meta(Object metadata) {
    return (ArraySchema) super.meta(metadata);
  }

  @Override
  public ArraySchema strict(Object isStrict) {
    return (ArraySchema) super.strict(isStrict);
  }

  @Override
  public ArraySchema optional(Object message) {
    return (ArraySchema) super.optional(message);
  }

  @Override
  public ArraySchema defined(Object message) {
    return (ArraySchema) super.defined(message);
  }

  @Override
  public ArraySchema nullable(Object message) {
    return (ArraySchema) super.nullable(message);
  }

  @Override
  public ArraySchema nonNullable(Object message) {
    return (ArraySchema) super.nonNullable(message);
  }

  @Override
  public ArraySchema required(Object message) {
    return (ArraySchema) super.required(message);
  }

  @Override
  public ArraySchema notRequired() {
    return (ArraySchema) super.notRequired();
  }

  @Override
  public ArraySchema default$(Object def) {
    return (ArraySchema) super.default$(def);
  }

  @Override
  public ArraySchema transform(JsFunction fn) {
    return (ArraySchema) super.transform(fn);
  }

  @Override
  public ArraySchema test(Validation.TestConfig opts) {
    return (ArraySchema) super.test(opts);
  }

  @Override
  public ArraySchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (ArraySchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public ArraySchema typeError(Object message) {
    return (ArraySchema) super.typeError(message);
  }

  @Override
  public ArraySchema oneOf(JsArray enums, Object message) {
    return (ArraySchema) super.oneOf(enums, message);
  }

  @Override
  public ArraySchema notOneOf(JsArray enums, Object message) {
    return (ArraySchema) super.notOneOf(enums, message);
  }

  @Override
  public ArraySchema strip(Object strip) {
    return (ArraySchema) super.strip(strip);
  }
}
