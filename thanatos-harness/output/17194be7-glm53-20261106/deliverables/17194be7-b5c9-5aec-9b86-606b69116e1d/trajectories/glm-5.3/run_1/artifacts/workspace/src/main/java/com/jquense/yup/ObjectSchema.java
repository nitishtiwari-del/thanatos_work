// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsJson;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.util.CaseUtil;
import com.jquense.yup.util.PropertyExpr;
import com.jquense.yup.util.SortFields;
import com.jquense.yup.util.SortByKeyOrder;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** The schema of an object: its fields, the order they depend on, and its unknown keys. */
public class ObjectSchema extends Schema {
  /** The fields of the shape, in the order they were given. */
  JsObject fields = new JsObject();

  private Comparator<Object> sortErrors = SortByKeyOrder.sortByKeyOrder(new ArrayList<>());
  private List<String> nodes = new ArrayList<>();
  private List<String[]> excludedEdges = new ArrayList<>();

  /** object(shape?). */
  public ObjectSchema(JsObject shape) {
    super(
        "object",
        value -> Js.isPlainObject(value) || value instanceof JsFunction,
        null);

    withMutation(
        schema -> {
          if (shape != null) {
            ((ObjectSchema) schema).shape(shape, null);
          }
          return null;
        });
  }

  @Override
  protected Schema newInstance() {
    return new ObjectSchema(null);
  }

  /** The fields of the shape, for the parts of the port that walk them. */
  public JsObject fields() {
    return fields;
  }

  /** The members the object schema adds to the base's, in the order its clone writes them. */
  @Override
  protected void ownExtraMembers(JsObject out) {
    out.set("fields", fields);
    JsArray nodesOut = new JsArray();
    for (String node : nodes) nodesOut.push(node);
    out.set("_nodes", nodesOut);
    JsArray edges = new JsArray();
    for (String[] edge : excludedEdges) {
      JsArray pair = new JsArray();
      pair.push(edge[0]);
      pair.push(edge[1]);
      edges.push(pair);
    }
    out.set("_excludedEdges", edges);
    out.set("_sortErrors", new com.jquense.yup.js.JsFunction("anonymous") {
      @Override
      public Object call(Object thisArg, Object[] args) {
        return null;
      }
    });
  }

  @Override
  protected void copyFrom(Schema schema) {
    super.copyFrom(schema);
    ObjectSchema other = (ObjectSchema) schema;
    fields = other.fields.copy();
    nodes = other.nodes;
    excludedEdges = other.excludedEdges;
    sortErrors = other.sortErrors;
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Casting

  @Override
  protected Object castInner(Object rawValue, JsObject options) {
    Object value = super.castInner(rawValue, options);

    // should ignore nulls here
    if (value == null) return getDefault(options);

    if (!typeCheck(value)) return value;

    JsObject valueObject = asObject(value);

    Object strip = Js.coalesce(options.get("stripUnknown"), spec.get("noUnknown"));

    List<String> props = new ArrayList<>(nodes);
    for (String key : keysOf(value)) {
      if (!nodes.contains(key)) props.add(key);
    }

    // is filled during the transform below
    JsObject intermediateValue = new JsObject();
    JsObject innerOptions = options.copy();
    innerOptions.set("parent", intermediateValue);
    innerOptions.set("__validating", Boolean.valueOf(options.has("__validating")
        ? Js.truthy(options.get("__validating"))
        : false));

    boolean isChanged = false;
    for (String prop : props) {
      Object field = fields.get(prop);
      boolean exists = hasMember(value, prop);

      if (Js.truthy(field)) {
        Object inputValue = Js.ownMember(value, prop);

        // safe to mutate since this is fired in sequence
        innerOptions.set(
            "path", (Js.truthy(options.get("path")) ? options.get("path") + "." : "") + prop);

        field =
            resolveField(
                field,
                JsObject.of(
                    "value",
                    inputValue,
                    "context",
                    options.get("context"),
                    "parent",
                    intermediateValue));

        Object fieldSpec = field instanceof Schema schema ? schema.spec.asObject() : null;
        Object strict = fieldSpec instanceof JsObject object ? object.get("strict") : null;
        Object fieldStrip = fieldSpec instanceof JsObject object ? object.get("strip") : null;

        if (Js.truthy(fieldStrip)) {
          isChanged = isChanged || hasMember(value, prop);
          continue;
        }

        Object fieldValue =
            !Js.truthy(options.get("__validating")) || !Js.truthy(strict)
                ? castField(field, Js.ownMember(value, prop), innerOptions)
                : Js.ownMember(value, prop);

        if (fieldValue != null) {
          intermediateValue.set(prop, fieldValue);
        }
      } else if (exists && !Js.truthy(strip)) {
        intermediateValue.set(prop, Js.ownMember(value, prop));
      }

      if (exists != hasMember(intermediateValue, prop)
          || !Js.strictEquals(intermediateValue.get(prop), Js.ownMember(value, prop))) {
        isChanged = true;
      }
    }

    return isChanged ? intermediateValue : value;
  }

  private static Object castField(Object field, Object value, JsObject innerOptions) {
    if (field instanceof Schema schema) return schema.cast(value, innerOptions);
    if (field instanceof Reference reference) return reference.cast(value, innerOptions);
    if (field instanceof Lazy) return ((Lazy) field).cast(value, innerOptions);
    throw JsError.typeError("field.cast is not a function");
  }

  /** The field's `resolve`, which every kind of field carries except whatever is not a field. */
  private static Object resolveField(Object field, JsObject options) {
    if (field instanceof Schema schema) return schema.resolve(options);
    if (field instanceof Reference) return field;
    if (field instanceof Lazy lazy) return lazy.resolve(options);
    throw JsError.typeError("field.resolve is not a function");
  }

  private static boolean hasMember(Object value, String key) {
    if (value instanceof JsObject object) return object.has(key);
    if (value instanceof JsArray array) {
      int index = JsObject.arrayIndex(key);
      if (index >= 0) return array.has(index);
      return array.extra(key) != null;
    }
    if (value instanceof JsFunction) return false;
    return false;
  }

  private static JsObject asObject(Object value) {
    return (JsObject) value;
  }

  private static List<String> keysOf(Object value) {
    if (value instanceof JsObject object) return object.keys();
    if (value instanceof JsArray array) return array.keys();
    if (value instanceof JsFunction) return new ArrayList<>();
    return new ArrayList<>();
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Validating

  @Override
  void validateInner(Object value, JsObject options, Panic panic, Next next) {
    Object from = options.has("from") ? options.get("from") : new JsArray();
    Object originalValue = options.has("originalValue") ? options.get("originalValue") : value;
    Object recursive = options.has("recursive") ? options.get("recursive") : spec.get("recursive");

    JsArray fromArray = new JsArray();
    JsObject entry = new JsObject();
    entry.set("schema", this);
    entry.set("value", originalValue);
    fromArray.push(entry);
    if (from instanceof JsArray array) {
      for (Object item : array.elements()) fromArray.push(item);
    }
    options.set("from", fromArray);
    // this flag is needed for handling `strict` correctly in the context of
    // validation vs just casting. e.g strict() on a field is only used when validating
    options.set("__validating", Boolean.TRUE);
    options.set("originalValue", originalValue);

    super.validateInner(
        value,
        options,
        panic,
        (objectErrors, validated) -> {
          if (!Js.truthy(recursive) || !Js.isPlainObject(validated)) {
            next.apply(objectErrors, validated);
            return;
          }

          Object original = Js.or(originalValue, validated);

          List<CreateValidation.Test> tests = new ArrayList<>();
          for (String key : nodes) {
            Object field = fields.get(key);
            if (!Js.truthy(field) || Reference.isRef(field)) {
              continue;
            }

            Schema.NestedTestConfig config = new Schema.NestedTestConfig();
            config.options = options;
            config.key = key;
            config.parent = validated;
            config.parentPath = options.get("path");
            config.originalParent = original;
            tests.add(asNestedTestOf(field, config));
          }

          runTests(
              tests,
              validated,
              original,
              options.get("path"),
              options,
              panic,
              (fieldErrors, inner) -> {
                List<Object> errors = new ArrayList<>(fieldErrors);
                errors.sort(sortErrors);
                errors.addAll(objectErrors);
                next.apply(errors, validated);
              });
        });
  }

  /** asNestedTest for a field, which may be a schema or a lazy schema. */
  private CreateValidation.Test asNestedTestOf(Object field, Schema.NestedTestConfig config) {
    if (field instanceof Schema schema) return schema.asNestedTest(config);
    if (field instanceof Lazy) return ((Lazy) field).asNestedTest(config);
    throw JsError.typeError("field.asNestedTest is not a function");
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The defaults

  @Override
  public Object getDefault(JsObject options) {
    // An object schema invents a default from its fields when it has none of its own.
    return super.getDefault(options);
  }

  @Override
  protected Object _getDefault(JsObject options) {
    if (spec.has("default")) {
      return super._getDefault(options);
    }

    // if there is no default set invent one
    if (nodes.isEmpty()) {
      return null;
    }

    JsObject dft = new JsObject();
    for (String key : nodes) {
      Object field = fields.get(key);

      JsObject innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.get("value"))) {
        innerOptions = innerOptions.copy();
        innerOptions.set("parent", innerOptions.get("value"));
        innerOptions.set("value", memberOfValue(innerOptions.get("value"), key));
      }

      dft.set(
          key,
          Js.truthy(field) && hasGetDefault(field)
              ? getDefaultOf(field, innerOptions)
              : null);
    }

    return dft;
  }

  /** field && 'getDefault' in field, as the original reads it before it calls the field's own. */
  private static boolean hasGetDefault(Object field) {
    if (field instanceof Schema) return true;
    if (field instanceof Lazy) return true;
    // The runtime refuses to search a primitive for a member, as the original's `in` asks it to.
    if (!Js.isObjectLike(field)) throw JsError.cannotUseIn("getDefault", field);
    return false;
  }

  private static Object getDefaultOf(Object field, JsObject options) {
    if (field instanceof Schema schema) return schema.getDefault(options);
    return ((Lazy) field).getDefault(options);
  }

  private static Object memberOfValue(Object value, String key) {
    return Js.ownMember(value, key);
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The fields

  /** setFields(shape, excludedEdges?). */
  private ObjectSchema setFields(JsObject shape, List<String[]> excluded) {
    ObjectSchema next = (ObjectSchema) clone();
    next.fields = shape;
    next.nodes = SortFields.sortFields(shape, excluded);
    next.sortErrors = SortByKeyOrder.sortByKeyOrder(shape.keys());
    // this carries over edges, which may not be what you want
    if (excluded != null) next.excludedEdges = excluded;
    return next;
  }

  /** shape(additions, excludes = []): the fields of the schema with the additions assigned in. */
  public ObjectSchema shape(Object additions, Object excludes) {
    return (ObjectSchema)
        clone()
            .withMutation(
                next -> {
                  ObjectSchema schema = (ObjectSchema) next;
                  List<String[]> edges = schema.excludedEdges;
                  List<Object> excludeList = excludes instanceof JsArray array
                      ? array.elements()
                      : new ArrayList<>();
                  if (!excludeList.isEmpty()) {
                    // A single pair arrives unwrapped, the original wraps it once.
                    if (!(excludeList.get(0) instanceof JsArray)) {
                      JsArray wrapped = new JsArray();
                      wrapped.push(excludeList.get(0));
                      wrapped.push(excludeList.get(1));
                      excludeList = new ArrayList<>();
                      excludeList.add(wrapped);
                    }
                    List<String[]> parsed = new ArrayList<>();
                    for (Object exclude : excludeList) {
                      JsArray pair = (JsArray) exclude;
                      parsed.add(
                          new String[] {
                            Js.stringify(pair.get(0)), Js.stringify(pair.get(1))
                          });
                    }
                    edges = new ArrayList<>(schema.excludedEdges);
                    edges.addAll(parsed);
                  }

                  // Object.assign(next.fields, additions), as the original merges the additions in:
                  // no value it cannot read members from carries any.
                  JsObject merged = schema.fields.copy();
                  assignInto(merged, additions);

                  // XXX: excludes here is wrong
                  return schema.setFields(merged, edges);
                });
  }

  /**
   * Object.assign(target, source): the source's own enumerable members, which only an object, an
   * array or a string carries.
   */
  private static void assignInto(JsObject target, Object source) {
    if (Js.nullish(source)) return;
    if (source instanceof JsObject object) {
      for (String key : object.keys()) target.set(key, object.get(key));
      return;
    }
    if (source instanceof JsArray array) {
      for (int i = 0; i < array.size(); i++) {
        if (array.has(i)) target.set(String.valueOf(i), array.get(i));
      }
      return;
    }
    if (source instanceof String string) {
      for (int i = 0; i < string.length(); i++) {
        target.set(String.valueOf(i), String.valueOf(string.charAt(i)));
      }
    }
    // A number, a boolean or a symbol carries no members for the assign to carry over.
  }

  /** partial(): every field optional. */
  public ObjectSchema partial() {
    JsObject partial = new JsObject();
    for (String key : fields.keys()) {
      Object schema = fields.get(key);
      partial.set(
          key, hasOptional(schema) ? optionalOf(schema) : schema);
    }
    return setFields(partial, null);
  }

  private static boolean hasOptional(Object value) {
    if (value instanceof Schema) return true;
    if (value instanceof Lazy) return true;
    return false;
  }

  private static Object optionalOf(Object value) {
    if (value instanceof Schema schema) return schema.optional();
    return ((Lazy) value).optional();
  }

  /** deepPartial(): every field, and every field of every field, optional. */
  public ObjectSchema deepPartial() {
    return (ObjectSchema) deepPartial(this);
  }

  private static Object deepPartial(Object schema) {
    if (schema instanceof ObjectSchema object && object.hasFields()) {
      JsObject partial = new JsObject();
      for (String key : object.fields.keys()) {
        partial.set(key, deepPartial(object.fields.get(key)));
      }
      return object.setFields(partial, null);
    }
    if (schema instanceof ArraySchema array) {
      ArraySchema nextArray = (ArraySchema) array.optional();
      if (nextArray.innerType() != null) {
        nextArray.setInnerType(deepPartial(nextArray.innerType()));
      }
      return nextArray;
    }
    if (schema instanceof TupleSchema tuple) {
      JsArray types = (JsArray) tuple.spec.get("types");
      JsArray nextTypes = new JsArray();
      for (Object type : types.elements()) nextTypes.push(deepPartial(type));
      return tuple.optional().clone(JsObject.of("types", nextTypes));
    }
    if (schema instanceof Schema || schema instanceof Lazy) {
      return optionalOf(schema);
    }
    return schema;
  }

  private boolean hasFields() {
    return true;
  }

  /** pick(keys): the fields the keys name, in the order the original's for..of walks them. */
  public ObjectSchema pick(Object keys) {
    // for (const key of keys): the error of a value that is not iterable comes first.
    List<Object> picked = new ArrayList<>(Js.iterate(keys, "keys"));

    JsObject shape = new JsObject();
    for (Object key : picked) {
      String name = Js.stringify(key);
      if (fields.has(name)) shape.set(name, fields.get(name));
    }

    List<String[]> remaining = new ArrayList<>();
    for (String[] edge : excludedEdges) {
      if (includes(picked, edge[0]) && includes(picked, edge[1])) remaining.add(edge);
    }

    return setFields(shape, remaining);
  }

  /** omit(keys): every field but the keys, as `keys.includes(key)` decides them. */
  public ObjectSchema omit(Object keys) {
    List<Object> remaining = new ArrayList<>();
    for (String key : fields.keys()) {
      if (includesKey(keys, key)) continue;
      remaining.add(key);
    }

    JsArray array = new JsArray();
    for (Object key : remaining) array.push(key);
    return pick(array);
  }

  /** keys.includes(key), as the runtime decides it: SameValueZero in an array, a substring in a string. */
  private static boolean includesKey(Object keys, Object key) {
    if (keys == null || keys == com.jquense.yup.js.JsNull.NULL) {
      throw JsError.cannotRead(keys, "includes");
    }
    if (keys instanceof JsArray array) {
      for (int i = 0; i < array.size(); i++) {
        if (ReferenceSet.sameValueZero(array.has(i) ? array.get(i) : null, key)) return true;
      }
      return false;
    }
    if (keys instanceof String string) return string.contains(Js.stringify(key));
    throw JsError.notAFunction("keys.includes");
  }
  /** from(from, to, alias?). */
  public ObjectSchema from(Object from, Object to, Object alias) {
    // The original reads the source path first, so a bad path reports before a missing target.
    PropertyExpr.Getter fromGetter = PropertyExpr.getter(from, true);

    return (ObjectSchema)
        transform(
            (schema, obj, originalValue) -> {
              if (!Js.truthy(obj)) return obj;
              JsObject newObj = (JsObject) obj;
              if (deepHas(obj, from)) {
                newObj = ((JsObject) obj).copy();
                if (!Js.truthy(alias)) newObj.delete((String) from);

                newObj.set((String) to, fromGetter.get(obj));
              }

              return newObj;
            });
  }

  /** deepHas(obj, p): whether the object has the member the path names. */
  static boolean deepHas(Object obj, Object p) {
    List<String> path = PropertyExpr.normalizePath(p);
    if (path.size() == 1) return hasMember(obj, path.get(0));
    String last = path.remove(path.size() - 1);
    Object parent = PropertyExpr.getter(PropertyExpr.join(path), true).get(obj);
    return Js.truthy(parent) && hasMember(parent, last);
  }

  /** json(): a JSON string becomes the value it names. */
  public ObjectSchema json() {
    return (ObjectSchema)
        transform(
            (schema, value, originalValue) -> {
              if (!(value instanceof String string)) {
                return value;
              }
              Object parsed = value;
              try {
                parsed = JsJson.parse(string);
              } catch (JsError err) {
                // The library swallows parse errors and hands the string back.
              }
              return schema.isType(parsed) ? parsed : value;
            });
  }

  /** exact(message?): the object must be exactly the shape, without stripping. */
  public ObjectSchema exact(Object message) {
    return (ObjectSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "exact",
                  Js.truthy(message) ? message : Locale.message("object", "exact"),
                  null,
                  null,
                  (context, value) -> {
                    if (Js.nullish(value)) return Boolean.TRUE;
                    List<String> unknownKeys = unknownKeys(context.schema, value);
                    return unknownKeys.isEmpty()
                        ? Boolean.TRUE
                        : context.createError.apply(
                            JsObject.of("params", JsObject.of("properties", String.join(", ", unknownKeys))));
                  },
                  Boolean.TRUE)
            });
  }

  /** stripUnknown(). */
  public ObjectSchema stripUnknown() {
    return (ObjectSchema) clone(JsObject.of("noUnknown", Boolean.TRUE));
  }

  /** noUnknown(noAllow = true, message = locale.noUnknown). */
  public ObjectSchema noUnknown(Object noAllow, Object message) {
    // the original's own default for a missing noAllow is true, and only a non-boolean moves the
    // message into it: the message keeps the locale's otherwise
    Object allow = noAllow == null ? Boolean.TRUE : noAllow;
    Object msg = message == null ? Locale.message("object", "noUnknown") : message;
    if (!(allow instanceof Boolean)) {
      msg = allow;
      allow = Boolean.TRUE;
    }

    Object disallow = allow;
    ObjectSchema next =
        (ObjectSchema)
            test(
                new Object[] {
                  StringSchema.testConfig(
                      "noUnknown",
                      msg,
                      null,
                      null,
                      (context, value) -> {
                        if (Js.nullish(value)) return Boolean.TRUE;
                        List<String> unknownKeys = unknownKeys(context.schema, value);
                        return !Js.truthy(disallow)
                            || unknownKeys.isEmpty()
                            ? Boolean.TRUE
                            : context.createError.apply(
                                JsObject.of("params", JsObject.of("unknown", String.join(", ", unknownKeys))));
                      },
                      Boolean.TRUE)
                });

    next.spec.set("noUnknown", allow);
    return next;
  }

  /** unknown(allow = true, message = locale.noUnknown). */
  public ObjectSchema unknown(Object allow, Object message) {
    Object msg = message == null ? Locale.message("object", "noUnknown") : message;
    return noUnknown(Js.truthy(allow) ? Boolean.FALSE : Boolean.TRUE, msg);
  }

  /** transformKeys(fn). */
  public ObjectSchema transformKeys(java.util.function.UnaryOperator<String> fn) {
    return (ObjectSchema)
        transform(
            (schema, obj, originalValue) -> {
              if (!Js.truthy(obj)) return obj;
              JsObject result = new JsObject();
              for (String key : keysOf(obj)) {
                result.set(fn.apply(key), Js.ownMember(obj, key));
              }
              return result;
            });
  }

  /** camelCase(). */
  public ObjectSchema camelCase() {
    return transformKeys(CaseUtil::camelCase);
  }

  /** snakeCase(). */
  public ObjectSchema snakeCase() {
    return transformKeys(CaseUtil::snakeCase);
  }

  /** constantCase(). */
  public ObjectSchema constantCase() {
    return transformKeys(key -> JsString.toUpperCase(CaseUtil.snakeCase(key)));
  }

  /** concat(schema). */
  @Override
  public Schema concat(Object schema) {
    Schema next = super.concat(schema);

    // The fields of the two shapes merge: the other schema's fields win.
    ObjectSchema combined = (ObjectSchema) next;
    ObjectSchema other = (ObjectSchema) schema;
    JsObject nextFields = combined.fields;
    for (String field : this.fields.keys()) {
      if (!nextFields.has(field)) {
        nextFields.set(field, this.fields.get(field));
      }
    }

    List<String[]> edges = new ArrayList<>(this.excludedEdges);
    edges.addAll(other.excludedEdges);

    return combined.withMutation(
        schemaInMutation -> {
          // XXX: excludes here is wrong
          return ((ObjectSchema) schemaInMutation).setFields(nextFields, edges);
        });
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Describing

  @Override
  public JsObject describe(JsObject options) {
    Schema next = options != null ? (Schema) resolve(options) : this;
    next = next.clone();
    ObjectSchema clone = (ObjectSchema) next;
    JsObject base = super.describe(options);
    JsObject describedFields = new JsObject();
    for (String key : clone.fields.keys()) {
      Object value = clone.fields.get(key);
      JsObject innerOptions = options;
      if (innerOptions != null && Js.truthy(innerOptions.get("value"))) {
        innerOptions = innerOptions.copy();
        innerOptions.set("parent", innerOptions.get("value"));
        innerOptions.set("value", memberOfValue(innerOptions.get("value"), key));
      }
      describedFields.set(key, describeField(value, innerOptions));
    }
    base.set("fields", describedFields);
    return base;
  }

  private static JsObject describeField(Object value, JsObject options) {
    if (value instanceof Schema schema) return schema.describe(options);
    if (value instanceof Lazy) return ((Lazy) value).describe(options);
    if (value instanceof Reference) return ((Reference) value).describe();
    // The original calls `value.describe(options)` on whatever the shape carries, and the
    // runtime reports the missing method with the receiver's own name.
    throw JsError.typeError("value.describe is not a function");
  }

  /** The keys of the value that no field of the shape names. */
  static List<String> unknownKeys(Object schema, Object value) {
    List<String> known = ((ObjectSchema) schema).fields.keys();
    List<String> out = new ArrayList<>();
    for (String key : keysOf(value)) {
      if (!known.contains(key)) out.add(key);
    }
    return out;
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("shape", (s, a) -> ((ObjectSchema) s).shape(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("pick", (s, a) -> ((ObjectSchema) s).pick(argOrNull(a, 0)));
    methods.put("omit", (s, a) -> ((ObjectSchema) s).omit(argOrNull(a, 0)));
    methods.put("partial", (s, a) -> ((ObjectSchema) s).partial());
    methods.put("deepPartial", (s, a) -> ((ObjectSchema) s).deepPartial());
    methods.put(
        "from",
        (s, a) ->
            ((ObjectSchema) s)
                .from(
                    a.length > 0 ? a[0] : null,
                    a.length > 1 ? a[1] : null,
                    a.length > 2 ? a[2] : null));
    methods.put("json", (s, a) -> ((ObjectSchema) s).json());
    methods.put("exact", (s, a) -> ((ObjectSchema) s).exact(argOrNull(a, 0)));
    methods.put("stripUnknown", (s, a) -> ((ObjectSchema) s).stripUnknown());
    methods.put("noUnknown", (s, a) -> ((ObjectSchema) s).noUnknown(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("unknown", (s, a) -> ((ObjectSchema) s).unknown(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("transformKeys", (s, a) -> ((ObjectSchema) s).transformKeys(asKeyFn(argOrNull(a, 0))));
    methods.put("camelCase", (s, a) -> ((ObjectSchema) s).camelCase());
    methods.put("snakeCase", (s, a) -> ((ObjectSchema) s).snakeCase());
    methods.put("constantCase", (s, a) -> ((ObjectSchema) s).constantCase());
    for (Map.Entry<String, Method> entry : methods.entrySet()) {
      register(ObjectSchema.class, entry.getKey(), entry.getValue());
    }
  }

  /** The key function a value stands for, as the original's transform calls it on every key. */
  private static java.util.function.UnaryOperator<String> asKeyFn(Object value) {
    if (value instanceof JsFunction function) {
      return key -> Js.stringify(function.call(null, new Object[] {key}));
    }
    if (value instanceof java.util.function.UnaryOperator) {
      @SuppressWarnings("unchecked")
      java.util.function.UnaryOperator<String> operator =
          (java.util.function.UnaryOperator<String>) value;
      return key -> Js.stringify(operator.apply(key));
    }
    // The original calls the value on every key of the object it casts; the error of a value that
    // is not a function happens there, so a schema that carries one still builds and describes.
    return key -> {
      throw JsError.notAFunction("fn");
    };
  }
}
