// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's object.ts.
package com.jquense.yup;

import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import com.jquense.yup.util.PropertyExpr;
import com.jquense.yup.util.TinyCase;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.function.BiConsumer;
import java.util.function.BiFunction;
import java.util.function.Function;

/**
 * object: the schema of records, with the field schemas it casts and validates in dependency order, the
 * unknown-key tests, and the key transforms.
 */
public class ObjectSchema extends Schema {
  /** The field schemas and references, in the order they were added. */
  public Map<String, Object> fields = new LinkedHashMap<>();

  /** The fields in the order they are validated, dependencies first. */
  public List<String> nodes = new ArrayList<>();

  private List<String[]> excludedEdges = new ArrayList<>();

  private BiFunction<Object, Object, Integer> sortErrors = JsValues.sortByKeyOrder(List.of());

  public ObjectSchema(Object shape) {
    super("object", (self, v) -> Js.objectTag(v).equals("[object Object]")
        || v instanceof JsFunction, null);

    withMutation(schema -> {
      if (shape != null && shape != Undefined.VALUE) {
        ((ObjectSchema) schema).shapeInternal(asShape(shape), null);
      }
      return null;
    });
  }

  @Override
  protected Schema blank() {
    return new ObjectSchema(null);
  }

  /** A shape as the original's records are read: every own member, in insertion order. */
  private static Map<String, Object> asShape(Object shape) {
    Map<String, Object> out = new LinkedHashMap<>();
    for (String key : Js.objectKeys(shape)) {
      out.put(key, Js.getMember(shape, key));
    }
    return out;
  }

  /** The cast of the object: every field by its schema, the unknown keys dropped when stripping. */
  @Override
  protected Object castInternal(Object value, Types.InternalOptions options) {
    Object castValue = super.castInternal(value, options);

    // should ignore nulls here
    if (castValue == Undefined.VALUE) {
      return getDefault(options);
    }

    if (!typeCheck(castValue)) {
      return castValue;
    }

    Types.InternalOptions opts = options == null ? new Types.InternalOptions() : options;
    boolean strip = opts.stripUnknown != Undefined.VALUE
        ? Js.truthy(opts.stripUnknown)
        : spec.flag("noUnknown");

    List<String> props = new ArrayList<>(nodes);
    for (String key : Js.objectKeys(castValue)) {
      if (!nodes.contains(key)) {
        props.add(key);
      }
    }

    JsObject intermediate = new JsObject();
    Types.InternalOptions innerOptions = opts.copy();
    innerOptions.parent = intermediate;
    innerOptions.validating = opts.validating;

    boolean isChanged = false;
    for (String prop : props) {
      Object field = fields.get(prop);
      boolean exists = in(castValue, prop);

      if (field != null && field != Undefined.VALUE) {
        Object inputValue = Js.getMember(castValue, prop);

        // safe to mutate since this is fired in sequence
        innerOptions.path = (Js.truthy(opts.path) ? Strings.jsToString(opts.path) + "." : "") + prop;

        Object resolved = resolveField(field, resolveForField(inputValue, opts, intermediate));

        SchemaSpec fieldSpec = resolved instanceof Schema schema ? schema.spec : null;
        boolean strict = fieldSpec != null && fieldSpec.flag("strict");

        if (fieldSpec != null && fieldSpec.flag("strip")) {
          isChanged = isChanged || exists;
          continue;
        }

        Object fieldValue = !opts.validating || !strict
            ? castField(resolved, inputValue, innerOptions)
            : inputValue;

        if (fieldValue != Undefined.VALUE) {
          intermediate.set(prop, fieldValue);
        }
      } else if (exists && !strip) {
        intermediate.set(prop, Js.getMember(castValue, prop));
      }

      if (exists != in(intermediate, prop)
          || !Js.strictEquals(Js.getMember(intermediate, prop), Js.getMember(castValue, prop))) {
        isChanged = true;
      }
    }

    return isChanged ? intermediate : castValue;
  }

  /** The resolve options a field is resolved with: the input value, the context and the intermediate object. */
  private static Types.InternalOptions resolveForField(Object inputValue, Types.InternalOptions options,
      Object intermediate) {
    Types.InternalOptions out = options.copy();
    out.value = inputValue;
    out.valueSet = true;
    out.parent = intermediate;
    return out;
  }

  /** The cast of a field, which for a reference reads the value it points at. */
  private static Object castField(Object field, Object inputValue, Types.InternalOptions innerOptions) {
    if (field instanceof Schema schema) {
      return schema.cast(inputValue, innerOptions);
    }
    return ((Reference) field).cast(inputValue, innerOptions);
  }

  /**
   * The field as the original resolves it: a schema's conditions, a lazy schema's builder, and a reference
   * itself.
   */
  private static Object resolveField(Object field, Types.InternalOptions options) {
    if (field instanceof Schema schema) {
      return schema.resolve(options);
    }
    if (field instanceof LazySchema lazy) {
      return lazy.resolve(options);
    }
    return field;
  }

  /** The {@code in} operator: the membership of an object, and the runtime's TypeError for other primitives. */
  private static boolean in(Object value, String key) {
    if (value instanceof JsObject object) {
      return object.has(key);
    }
    if (value instanceof HasOwnKeys has) {
      return Js.hasOwn(has, key);
    }
    if (value instanceof String || value instanceof Double || value instanceof Boolean
        || value instanceof com.jquense.yup.js.JsSymbol || value instanceof com.jquense.yup.js.JsBigInt
        || value == null || value == Undefined.VALUE) {
      throw com.jquense.yup.js.JsThrow.typeError(
          "Cannot use 'in' operator to search for '" + key + "' in " + Strings.jsToString(value));
    }
    return false;
  }

  /** The validation of the object: every field validated as a nested test, its errors sorted by key order. */
  @Override
  protected void validateInternal(Object value, Types.InternalOptions options, Types.SchemaPanic panic,
      BiConsumer<List<ValidationError>, Object> next) {
    Types.InternalOptions opts = options == null ? new Types.InternalOptions() : options;
    List<Object> from = opts.from == null ? new ArrayList<>() : opts.from;
    Object originalValue = opts.originalValue == Undefined.VALUE ? value : opts.originalValue;
    boolean recursive = opts.recursive == Undefined.VALUE
        ? spec.flag("recursive")
        : Js.truthy(opts.recursive);

    List<Object> nextFrom = new ArrayList<>();
    nextFrom.add(JsObject.of("schema", this, "value", originalValue));
    nextFrom.addAll(from);
    opts.from = nextFrom;
    // this flag is needed for handling `strict` correctly in the context of validation vs just casting.
    opts.validating = true;
    opts.originalValue = originalValue;

    super.validateInternal(value, opts, panic, (objectErrors, castValue) -> {
      if (!recursive || !Js.objectTag(castValue).equals("[object Object]")) {
        next.accept(objectErrors, castValue);
        return;
      }

      Object theOriginalValue = Js.truthy(originalValue) ? originalValue : castValue;

      List<Validation> tests = new ArrayList<>();
      for (String key : nodes) {
        Object field = fields.get(key);
        if (field == null || Reference.isRef(field)) {
          continue;
        }
        tests.add(((Ischema) field).asNestedTest(key, null, castValue, opts.path, theOriginalValue, opts));
      }

      runTests(new Types.TestOptions(castValue, opts.path, opts, theOriginalValue, this), tests, panic,
          (fieldErrors, validated) -> {
            List<ValidationError> sorted = new ArrayList<>(fieldErrors);
            sorted.sort((a, b) -> sortErrors.apply(a, b));
            List<ValidationError> all = new ArrayList<>(sorted);
            all.addAll(objectErrors);
            next.accept(all, validated);
          });
    });
  }

  @Override
  public Schema clone(JsObject specOverride) {
    // `{ ...this.fields }`: read the fields before the assignment, because a mutation's clone is this itself.
    Map<String, Object> copied = new LinkedHashMap<>();
    if (fields != null) {
      copied.putAll(fields);
    }
    ObjectSchema next = (ObjectSchema) super.clone(specOverride);
    next.fields = copied;
    next.nodes = nodes;
    next.excludedEdges = excludedEdges;
    next.sortErrors = sortErrors;
    return next;
  }

  /** concat: the merge of this object schema with another, the fields merged and the order kept. */
  @Override
  public Schema concat(Object other) {
    Schema combined = super.concat(other);
    if (!(combined instanceof ObjectSchema next) || !(other instanceof ObjectSchema objectOther)) {
      return combined;
    }

    for (Map.Entry<String, Object> entry : this.fields.entrySet()) {
      // `target === undefined`: a field the other schema does not have, so this one's field survives.
      Object target = next.fields.containsKey(entry.getKey()) ? next.fields.get(entry.getKey()) : Undefined.VALUE;
      next.fields.put(entry.getKey(), target == Undefined.VALUE ? entry.getValue() : target);
    }

    List<String[]> edges = new ArrayList<>(this.excludedEdges);
    edges.addAll(objectOther.excludedEdges);
    List<String[]> allEdges = edges;
    return (Schema) combined.withMutation(s -> ((ObjectSchema) s).setFields(next.fields, allEdges));
  }

  /** The default of an object schema without one: one invented from the fields' defaults. */
  @Override
  protected Object defaultInternal(Types.InternalOptions options) {
    if (spec.has("default")) {
      return super.defaultInternal(options);
    }

    // if there is no default set invent one
    if (nodes.isEmpty()) {
      return Undefined.VALUE;
    }

    JsObject dft = new JsObject();
    for (String key : nodes) {
      Object field = fields.get(key);

      Types.InternalOptions innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.value)) {
        innerOptions = innerOptions.copy();
        innerOptions.parent = innerOptions.value;
        innerOptions.value = Js.getMember(innerOptions.value, key);
        innerOptions.valueSet = true;
      }

      dft.set(key, field instanceof Schema schema ? schema.getDefault(innerOptions) : Undefined.VALUE);
    }

    return dft;
  }

  /** The fields of the schema replaced, with the validation order and the error sort recomputed. */
  private ObjectSchema setFields(Map<String, Object> shape, List<String[]> edges) {
    ObjectSchema next = (ObjectSchema) clone();
    // `{ ...this.fields, ...shape }`: the runtime's own key order, array index keys first.
    Map<String, Object> ordered = new LinkedHashMap<>();
    for (String key : Js.ownKeyOrder(new ArrayList<>(shape.keySet()))) {
      ordered.put(key, shape.get(key));
    }
    next.fields = ordered;
    next.nodes = JsValues.sortFields(ordered, edges);
    next.sortErrors = JsValues.sortByKeyOrder(new ArrayList<>(ordered.keySet()));
    // XXX: this carries over edges which may not be what you want
    if (edges != null) {
      next.excludedEdges = edges;
    }
    return next;
  }

  /** shape: the schema with the given fields added to its own. */
  public ObjectSchema shape(Object additions, Object excludes) {
    ObjectSchema next = (ObjectSchema) clone();
    return (ObjectSchema) next.withMutation(schema -> {
      ObjectSchema target = (ObjectSchema) schema;
      List<String[]> edges = target.excludedEdges;
      List<String[]> given = pairs(excludes);
      if (!given.isEmpty()) {
        edges = new ArrayList<>(target.excludedEdges);
        edges.addAll(given);
      }

      Map<String, Object> merged = new LinkedHashMap<>(target.fields);
      merged.putAll(asShape(additions));
      return target.setFields(merged, edges);
    });
  }

  /** The excludes of a shape call: an array of pairs, or a single pair the whole argument holds. */
  private static List<String[]> pairs(Object excludes) {
    List<String[]> out = new ArrayList<>();
    if (excludes == null || excludes == Undefined.VALUE) {
      return out;
    }
    List<Object> entries = JsValues.toArray(excludes);
    if (entries.isEmpty()) {
      return out;
    }
    if (entries.get(0) instanceof JsArray) {
      for (Object entry : entries) {
        out.add(pair(entry));
      }
      return out;
    }
    out.add(pair(excludes));
    return out;
  }

  private static String[] pair(Object entry) {
    List<Object> items = JsValues.toArray(entry);
    return new String[] {Strings.jsToString(items.get(0)), Strings.jsToString(items.get(1))};
  }

  /** The fields the constructor is given, added to the blank schema it runs on. */
  private ObjectSchema shapeInternal(Map<String, Object> additions, List<String[]> excludes) {
    Map<String, Object> merged = new LinkedHashMap<>(fields);
    merged.putAll(additions);
    List<String[]> edges = excludedEdges;
    if (excludes != null) {
      edges = new ArrayList<>(excludedEdges);
      edges.addAll(excludes);
    }
    return setFields(merged, edges);
  }

  /** partial: the schema with every field optional. */
  public ObjectSchema partial() {
    Map<String, Object> partial = new LinkedHashMap<>();
    for (Map.Entry<String, Object> entry : fields.entrySet()) {
      Object schema = entry.getValue();
      partial.put(entry.getKey(), schema instanceof Schema field ? field.optional(Undefined.VALUE) : schema);
    }
    return setFields(partial, null);
  }

  /** deepPartial: the schema with every field, at every depth, optional. */
  public ObjectSchema deepPartial() {
    return (ObjectSchema) deepPartialValue(this);
  }

  private static Ischema deepPartialValue(Object schema) {
    if (schema instanceof ObjectSchema object) {
      Map<String, Object> partial = new LinkedHashMap<>();
      for (Map.Entry<String, Object> entry : object.fields.entrySet()) {
        partial.put(entry.getKey(), deepPartialValue(entry.getValue()));
      }
      return object.setFields(partial, null);
    }
    if (schema instanceof ArraySchema array) {
      Schema nextArray = (Schema) array.optional(Undefined.VALUE);
      if (nextArray instanceof ArraySchema withInner && withInner.innerType != null) {
        withInner.innerType = deepPartialValue(withInner.innerType);
      }
      return nextArray;
    }
    if (schema instanceof TupleSchema tuple) {
      List<Object> deepTypes = new ArrayList<>();
      for (Ischema item : tuple.types()) {
        deepTypes.add(deepPartialValue(item));
      }
      return tuple.optional(Undefined.VALUE).clone(JsObject.of("types", JsArray.of(deepTypes.toArray())));
    }
    if (schema instanceof Schema other) {
      return other.optional(Undefined.VALUE);
    }
    return (Ischema) schema;
  }

  /** pick: the schema with only the given fields. */
  public ObjectSchema pick(Object keys) {
    Map<String, Object> picked = new LinkedHashMap<>();
    for (Object key : iterateKeys(keys)) {
      // `this.fields[key]`: a property read of the key's own form, kept only when it names a field
      String name = Strings.jsToString(key);
      if (fields.containsKey(name)) {
        picked.put(name, fields.get(name));
      }
    }

    List<String[]> kept = new ArrayList<>();
    for (String[] edge : excludedEdges) {
      if (includesKey(keys, edge[0]) && includesKey(keys, edge[1])) {
        kept.add(edge);
      }
    }
    return setFields(picked, kept);
  }

  /** omit: the schema without the given fields. */
  public ObjectSchema omit(Object keys) {
    List<String> remaining = new ArrayList<>();
    for (String key : fields.keySet()) {
      if (!includesKey(keys, key)) {
        remaining.add(key);
      }
    }
    JsArray kept = new JsArray();
    for (String key : remaining) {
      kept.push(key);
    }
    return pick(kept);
  }

  /**
   * The keys {@code for (const key of keys)} yields: the elements of an array, with its empty slots as
   * undefined, and the code points of a string. Every other value is not iterable.
   */
  private static List<Object> iterateKeys(Object keys) {
    if (keys instanceof JsArray array) {
      List<Object> out = new ArrayList<>();
      for (int i = 0; i < array.length(); i++) {
        out.add(array.hasIndex(i) ? array.get(i) : Undefined.VALUE);
      }
      return out;
    }
    if (keys instanceof String text) {
      List<Object> out = new ArrayList<>();
      int i = 0;
      while (i < text.length()) {
        int end = i + 1;
        // a surrogate pair is one code point, which the iteration yields as one key
        if (end < text.length() && Character.isHighSurrogate(text.charAt(i))
            && Character.isLowSurrogate(text.charAt(end))) {
          end++;
        }
        out.add(text.substring(i, end));
        i = end;
      }
      return out;
    }
    throw JsThrow.typeError("keys is not iterable");
  }

  /** {@code keys.includes(key)}: the arrays' SameValueZero search or the strings' substring one. */
  private static boolean includesKey(Object keys, Object key) {
    return Js.truthy(Js.callFunction(Js.getMember(keys, "includes"), keys, java.util.List.of(key),
        "keys.includes"));
  }

  /** from: the transform that moves a member of the input to a field of the schema. */
  public ObjectSchema from(Object from, Object to, Object alias) {
    // `getter(from, true)`: property-expr splits the path eagerly, which fails for a value that is not a string
    Function<Object, Object> fromGetter = PropertyExpr.safeGetter(from);

    return (ObjectSchema) transform((self, args) -> {
      Object obj = args.get(0);
      if (obj == null || obj == Undefined.VALUE) {
        return obj;
      }
      if (!deepHas(obj, from)) {
        return obj;
      }
      JsObject newObj = JsObject.spread(obj);
      // `newObj[from]`: a property key the runtime writes with the value's own form
      String fromKey = Strings.jsToString(from);
      if (!Js.truthy(alias)) {
        newObj.delete(fromKey);
      }
      newObj.set(Strings.jsToString(to), fromGetter.apply(obj));
      return newObj;
    });
  }

  private static boolean deepHas(Object obj, Object path) {
    List<String> parts = PropertyExpr.normalizePath(path);
    if (parts.size() == 1) {
      return in(obj, parts.get(0));
    }
    String last = parts.remove(parts.size() - 1);
    Object parent = PropertyExpr.safeGetter(PropertyExpr.join(parts)).apply(obj);
    return Js.truthy(parent) && in(parent, last);
  }

  /** Parse an input JSON string to an object. */
  public ObjectSchema json() {
    return (ObjectSchema) transform((self, args) -> JsValues.parseJson(args.get(0), (Schema) self));
  }

  /**
   * Similar to {@code noUnknown} but only validates that an object is the right shape without stripping the
   * unknown keys.
   */
  public ObjectSchema exact(Object message) {
    return (ObjectSchema) test(testConfig(Js.truthy(message) ? message : Locale.object("exact"),
        "exact", true, Undefined.VALUE, false,
        (self, args) -> {
          Object value = args.get(0);
          if (value == null || value == Undefined.VALUE) {
            return Boolean.TRUE;
          }
          List<String> unknownKeys = unknownKeys(((Types.TestContext) self).schema, value);
          if (unknownKeys.isEmpty()) {
            return Boolean.TRUE;
          }
          return ((Types.TestContext) self).createError(JsObject.of("params",
              JsObject.of("properties", String.join(", ", unknownKeys))));
        }));
  }

  /** stripUnknown: the schema that drops unknown keys when casting. */
  public ObjectSchema stripUnknown() {
    return (ObjectSchema) clone(JsObject.of("noUnknown", Boolean.TRUE));
  }

  /** noUnknown: the schema that refuses unknown keys, with the message the original reports. */
  public ObjectSchema noUnknown(Object noAllow, Object message) {
    boolean allow = true;
    if (noAllow == Undefined.VALUE) {
      allow = true;
    } else if (noAllow instanceof Boolean bool) {
      allow = bool;
    } else {
      message = noAllow;
    }
    Object theMessage = message == Undefined.VALUE ? Locale.object("noUnknown") : message;
    final boolean noAllowFlag = allow;

    Schema next = test(testConfig(theMessage, "noUnknown", true, Undefined.VALUE, false,
        (self, args) -> {
          Object value = args.get(0);
          if (value == null || value == Undefined.VALUE) {
            return Boolean.TRUE;
          }
          if (!noAllowFlag) {
            return Boolean.TRUE;
          }
          List<String> unknownKeys = unknownKeys(((Types.TestContext) self).schema, value);
          if (unknownKeys.isEmpty()) {
            return Boolean.TRUE;
          }
          return ((Types.TestContext) self).createError(JsObject.of("params",
              JsObject.of("unknown", String.join(", ", unknownKeys))));
        }));

    ((ObjectSchema) next).spec.set("noUnknown", allow ? Boolean.TRUE : Boolean.FALSE);

    return (ObjectSchema) next;
  }

  /** unknown: the schema that allows unknown keys when the flag is set. */
  public ObjectSchema unknown(Object allow, Object message) {
    // unknown(allow = true): an absent allow allows the unknown keys, as the default parameter does.
    boolean allowUnknown = allow == Undefined.VALUE || Js.truthy(allow);
    return noUnknown(allowUnknown ? Boolean.FALSE : Boolean.TRUE, message);
  }

  /** The keys the value has that the schema does not describe. */
  private static List<String> unknownKeys(Schema schema, Object value) {
    List<String> known = new ArrayList<>();
    if (schema instanceof ObjectSchema object) {
      known.addAll(object.fields.keySet());
    }
    List<String> unknown = new ArrayList<>();
    for (String key : Js.objectKeys(value)) {
      if (!known.contains(key)) {
        unknown.add(key);
      }
    }
    return unknown;
  }

  /** transformKeys: the schema that renames every key with the given function. */
  public ObjectSchema transformKeys(Object fn) {
    return (ObjectSchema) transform((self, args) -> {
      Object obj = args.get(0);
      if (obj == null || obj == Undefined.VALUE) {
        return obj;
      }
      JsObject result = new JsObject();
      for (String key : Js.objectKeys(obj)) {
        // `result[fn(key)] = obj[key]`: the call of every key, which fails only when it reaches a value
        Object renamed = Js.callFunction(fn, Undefined.VALUE, java.util.List.of(key), "fn");
        result.set(Strings.jsToString(renamed), Js.getMember(obj, key));
      }
      return result;
    });
  }

  /** camelCase: the schema with its keys renamed to camel case. */
  public ObjectSchema camelCase() {
    return transformKeys(camelCaser());
  }

  /** snakeCase: the schema with its keys renamed to snake case. */
  public ObjectSchema snakeCase() {
    return transformKeys(snakeCaser());
  }

  /** constantCase: the schema with its keys renamed to upper snake case. */
  public ObjectSchema constantCase() {
    return transformKeys((JsFunction) (self, args) ->
        Strings.toUpperCase(TinyCase.snakeCase(Strings.jsToString(args.get(0)))));
  }

  /** The camelCase of tiny-case, as a function of the key it takes. */
  private static JsFunction camelCaser() {
    return (self, args) -> TinyCase.camelCase(Strings.jsToString(args.get(0)));
  }

  /** The snakeCase of tiny-case, as a function of the key it takes. */
  private static JsFunction snakeCaser() {
    return (self, args) -> TinyCase.snakeCase(Strings.jsToString(args.get(0)));
  }

  /** The schema's description, with the fields' descriptions as the fields member. */
  @Override
  public JsObject describe(Types.InternalOptions options) {
    ObjectSchema next = options != null ? (ObjectSchema) resolve(options) : this;
    JsObject base = super.describe(options);
    JsObject described = new JsObject();
    for (Map.Entry<String, Object> entry : next.fields.entrySet()) {
      Types.InternalOptions innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.value)) {
        innerOptions = innerOptions.copy();
        innerOptions.parent = innerOptions.value;
        innerOptions.value = Js.getMember(innerOptions.value, entry.getKey());
        innerOptions.valueSet = true;
      }
      described.set(entry.getKey(), fieldDescribe(entry.getValue(), innerOptions));
    }
    base.set("fields", described);
    return base;
  }

  /**
   * The field's description: the schema's or the reference's, or the runtime's error when the field is a value
   * that has no describe member, as the original's unchecked call does.
   */
  private static Object fieldDescribe(Object field, Types.InternalOptions innerOptions) {
    if (field instanceof Schema schema) {
      return schema.describe(innerOptions);
    }
    if (field instanceof Reference reference) {
      return reference.describe();
    }
    Object describeMember = Js.getMember(field, "describe");
    if (describeMember instanceof JsFunction fn) {
      return Js.callFunction(fn, field, java.util.Arrays.asList(innerOptions), "value.describe");
    }
    throw JsThrow.typeError("value.describe is not a function");
  }

  /** The fields as the runtime reads them, an object of the field schemas in insertion order. */
  public Object fieldsObject() {
    JsObject out = new JsObject();
    for (Map.Entry<String, Object> entry : fields.entrySet()) {
      out.set(entry.getKey(), entry.getValue());
    }
    return out;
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
  public ObjectSchema label(Object label) {
    return (ObjectSchema) super.label(label);
  }

  @Override
  public ObjectSchema meta(Object metadata) {
    return (ObjectSchema) super.meta(metadata);
  }

  @Override
  public ObjectSchema strict(Object isStrict) {
    return (ObjectSchema) super.strict(isStrict);
  }

  @Override
  public ObjectSchema optional(Object message) {
    return (ObjectSchema) super.optional(message);
  }

  @Override
  public ObjectSchema defined(Object message) {
    return (ObjectSchema) super.defined(message);
  }

  @Override
  public ObjectSchema nullable(Object message) {
    return (ObjectSchema) super.nullable(message);
  }

  @Override
  public ObjectSchema nonNullable(Object message) {
    return (ObjectSchema) super.nonNullable(message);
  }

  @Override
  public ObjectSchema required(Object message) {
    return (ObjectSchema) super.required(message);
  }

  @Override
  public ObjectSchema notRequired() {
    return (ObjectSchema) super.notRequired();
  }

  @Override
  public ObjectSchema default$(Object def) {
    return (ObjectSchema) super.default$(def);
  }

  @Override
  public ObjectSchema transform(JsFunction fn) {
    return (ObjectSchema) super.transform(fn);
  }

  @Override
  public ObjectSchema test(Validation.TestConfig opts) {
    return (ObjectSchema) super.test(opts);
  }

  @Override
  public ObjectSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (ObjectSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public ObjectSchema typeError(Object message) {
    return (ObjectSchema) super.typeError(message);
  }

  @Override
  public ObjectSchema oneOf(JsArray enums, Object message) {
    return (ObjectSchema) super.oneOf(enums, message);
  }

  @Override
  public ObjectSchema notOneOf(JsArray enums, Object message) {
    return (ObjectSchema) super.notOneOf(enums, message);
  }

  @Override
  public ObjectSchema strip(Object strip) {
    return (ObjectSchema) super.strip(strip);
  }
}
