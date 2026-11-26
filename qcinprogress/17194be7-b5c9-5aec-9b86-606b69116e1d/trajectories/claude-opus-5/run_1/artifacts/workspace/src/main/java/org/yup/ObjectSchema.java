/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;
import org.yup.util.ParseJson;
import org.yup.util.PropertyExpr;
import org.yup.util.Sorting;
import org.yup.util.TinyCase;

/** {@code object()}: objects with a schema per field. */
public final class ObjectSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  private JSObject fields = new JSObject();
  private List<String> nodes = new ArrayList<>();
  private List<Object> excludedEdges = new ArrayList<>();
  private Comparator<ValidationError> sortErrors = Sorting.byKeyOrder(new ArrayList<>());

  public ObjectSchema(Object shape) {
    super("object", (schema, value) -> JS.isPlainObject(value) || value instanceof JSFunction,
        null);
    withMutation(schema -> {
      if (JS.truthy(shape)) shape(shape);
      return null;
    });
  }

  public ObjectSchema() {
    this(JSUndefined.VALUE);
  }

  private ObjectSchema(boolean shell) {
    super();
  }

  public JSObject fields() {
    return fields;
  }

  /** The field names, in the order the schema casts and validates them. */
  public List<String> nodes() {
    return nodes;
  }

  @Override
  protected Object castInternal(Object rawValue, Options givenOptions) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object value = super.castInternal(rawValue, options);

    if (value == JSUndefined.VALUE) return getDefault(options);
    if (!typeCheck.test(this, value)) return value;

    Object strip = JS.nullish(options.stripUnknown()) ? spec.get("noUnknown")
        : options.stripUnknown();

    List<String> props = new ArrayList<>(nodes);
    for (String key : JS.keys(value)) {
      if (!nodes.contains(key)) props.add(key);
    }

    JSObject intermediateValue = new JSObject();
    Options innerOptions = Options.from(options);
    innerOptions.put("parent", intermediateValue);
    innerOptions.put("__validating",
        JS.truthy(options.validating()) ? Boolean.TRUE : Boolean.FALSE);

    boolean isChanged = false;
    for (String prop : props) {
      Object field = fields.get(prop);
      boolean exists = JS.hasOwn(value, prop);

      if (JS.truthy(field)) {
        Object inputValue = JS.get(value, prop);
        innerOptions.put("path", (JS.truthy(options.path()) ? JS.toStr(options.path()) + "." : "")
            + prop);
        Options fieldResolveOptions = Options.empty();
        fieldResolveOptions.put("value", inputValue);
        fieldResolveOptions.put("context", options.context());
        fieldResolveOptions.put("parent", intermediateValue);
        field = resolveField(field, fieldResolveOptions);

        Spec fieldSpec = field instanceof Schema ? ((Schema) field).spec() : null;
        Object strict = fieldSpec == null ? JSUndefined.VALUE : fieldSpec.strict();
        if (fieldSpec != null && fieldSpec.strip()) {
          isChanged = isChanged || JS.hasOwn(value, prop);
          continue;
        }
        Object fieldValue = !options.validating() || !JS.truthy(strict)
            ? castField(field, JS.get(value, prop), innerOptions)
            : JS.get(value, prop);
        if (fieldValue != JSUndefined.VALUE) intermediateValue.put(prop, fieldValue);
      } else if (exists && !JS.truthy(strip)) {
        intermediateValue.put(prop, JS.get(value, prop));
      }

      boolean kept = JS.propertyIn(intermediateValue, prop);
      if (exists != kept || !JS.strictEq(intermediateValue.get(prop), JS.get(value, prop))) {
        isChanged = true;
      }
    }

    return isChanged ? intermediateValue : value;
  }

  private static Object resolveField(Object field, Options options) {
    if (field instanceof ISchema) return ((ISchema) field).resolve(options);
    if (field instanceof Reference) return field;
    throw JSError.typeError("field.resolve is not a function");
  }

  private static Object castField(Object field, Object value, Options options) {
    if (field instanceof ISchema) return ((ISchema) field).cast(value, options);
    if (field instanceof Reference) return ((Reference) field).cast(value, options);
    throw JSError.typeError("field.cast is not a function");
  }

  @Override
  protected void validateInternal(Object rawValue, Options givenOptions, PanicWithValue panic,
      NextWithValue next) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object from = options.from() == JSUndefined.VALUE ? new JSArray() : options.from();
    Object originalValue =
        options.originalValue() == JSUndefined.VALUE ? rawValue : options.originalValue();
    Object recursive =
        options.recursive() == JSUndefined.VALUE ? spec.recursive() : options.recursive();

    JSArray ancestors = new JSArray();
    ancestors.push(JSObject.of("schema", this, "value", originalValue));
    if (from instanceof JSArray) {
      ancestors.pushAll((JSArray) from);
    } else {
      throw JSError.typeError("from is not iterable");
    }
    options.put("from", ancestors);
    options.put("__validating", Boolean.TRUE);
    options.put("originalValue", originalValue);

    Object[] original = {originalValue};
    super.validateInternal(rawValue, options, panic, (objectErrors, value) -> {
      if (!JS.truthy(recursive) || !JS.isPlainObject(value)) {
        next.call(objectErrors, value);
        return;
      }
      original[0] = JS.truthy(original[0]) ? original[0] : value;

      List<Test> tests = new ArrayList<>();
      for (String key : nodes) {
        Object field = fields.get(key);
        if (!JS.truthy(field) || Reference.isRef(field)) continue;
        tests.add(nestedTest(field, new ISchema.NestedTestConfig(options, value, original[0],
            options.path(), key, JSUndefined.VALUE)));
      }

      runTests(new TestRun(tests, options.path(), options, original[0], value), panic,
          (fieldErrors, ignored) -> {
            List<ValidationError> sorted = new ArrayList<>(fieldErrors);
            sorted.sort(sortErrors);
            sorted.addAll(objectErrors);
            next.call(sorted, value);
          });
    });
  }

  private static Test nestedTest(Object schema, ISchema.NestedTestConfig config) {
    if (schema instanceof ISchema) return ((ISchema) schema).asNestedTest(config);
    throw JSError.typeError("field.asNestedTest is not a function");
  }

  @Override
  public ObjectSchema clone(JSObject specOverrides) {
    ObjectSchema next = (ObjectSchema) super.clone(specOverrides);
    // The constructor of the base class clones before these fields have their first value, just
    // as the field initialisers of the TypeScript class run after its super call.
    next.fields = fields == null ? new JSObject() : fields.copy();
    next.nodes = nodes == null ? new ArrayList<>() : nodes;
    next.excludedEdges = excludedEdges == null ? new ArrayList<>() : excludedEdges;
    next.sortErrors = sortErrors == null ? Sorting.byKeyOrder(new ArrayList<>()) : sortErrors;
    return next;
  }

  @Override
  public Schema concat(Object other) {
    ObjectSchema next = (ObjectSchema) super.concat(other);
    JSObject nextFields = next.fields;
    for (String field : fields.keys()) {
      Object target = nextFields.get(field);
      nextFields.put(field, target == JSUndefined.VALUE ? fields.get(field) : target);
    }
    List<Object> edges = new ArrayList<>(excludedEdges);
    edges.addAll(((ObjectSchema) other).excludedEdges);
    JSObject finalFields = nextFields;
    return next.withMutation(schema -> ((ObjectSchema) schema).setFields(finalFields, edges));
  }

  @Override
  protected Object getDefaultInternal(Options options) {
    if (spec.hasDefault()) return super.getDefaultInternal(options);
    if (nodes.isEmpty()) return JSUndefined.VALUE;

    JSObject defaults = new JSObject();
    for (String key : nodes) {
      Object field = fields.get(key);
      Options innerOptions = options;
      if (options != null && JS.truthy(options.value())) {
        innerOptions = Options.from(options);
        innerOptions.put("parent", options.value());
        innerOptions.put("value", JS.get(options.value(), key));
      }
      boolean hasDefault = JS.truthy(field) && JS.propertyIn(field, "getDefault");
      defaults.put(key, hasDefault && field instanceof Schema
          ? ((Schema) field).getDefault(innerOptions) : JSUndefined.VALUE);
    }
    return defaults;
  }

  /** Replaces the fields, and works out the order they depend on each other in. */
  private ObjectSchema setFields(JSObject shape, List<Object> edges) {
    ObjectSchema next = (ObjectSchema) clone();
    next.fields = shape;
    next.nodes = Sorting.sortFields(shape, stringEdges(edges));
    next.sortErrors = Sorting.byKeyOrder(shape.keys());
    if (edges != null) next.excludedEdges = edges;
    return next;
  }

  private static List<String[]> stringEdges(List<Object> edges) {
    List<String[]> out = new ArrayList<>();
    if (edges == null) return out;
    for (Object edge : edges) {
      if (!(edge instanceof JSArray)) throw JSError.typeError("edge is not iterable");
      JSArray pair = (JSArray) edge;
      out.add(new String[] {JS.toStr(pair.get(0)), JS.toStr(pair.get(1))});
    }
    return out;
  }

  /** {@code object().shape(additions, excludes)}. */
  public Schema shape(Object... args) {
    Object additions = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object given = args.length > 1 ? args[1] : JSUndefined.VALUE;
    Object excludes = given == JSUndefined.VALUE ? new JSArray() : given;
    return clone().withMutation(schema -> {
      ObjectSchema next = (ObjectSchema) schema;
      List<Object> edges = next.excludedEdges;
      if (JS.truthy(JS.get(excludes, "length"))) {
        Object list = excludes;
        if (!JS.isArray(JS.get(excludes, "0"))) {
          JSArray wrapped = new JSArray();
          wrapped.push(excludes);
          list = wrapped;
        }
        edges = new ArrayList<>(next.excludedEdges);
        if (list instanceof JSArray) {
          edges.addAll(((JSArray) list).toList());
        } else {
          throw JSError.typeError("excludes is not iterable");
        }
      }
      JSObject merged = next.fields;
      if (!JS.nullish(additions)) {
        for (String key : JS.keys(additions)) merged.put(key, JS.get(additions, key));
      }
      return next.setFields(merged, edges);
    });
  }

  /** {@code object().partial()}. */
  public Schema partial() {
    JSObject partial = new JSObject();
    for (String key : fields.keys()) {
      Object field = fields.get(key);
      boolean canBeOptional = JS.propertyIn(field, "optional")
          && JS.get(field, "optional") instanceof JSFunction;
      partial.put(key, canBeOptional ? optionalOf(field) : field);
    }
    return setFields(partial, null);
  }

  private static Object optionalOf(Object schema) {
    if (schema instanceof Schema) return ((Schema) schema).optional();
    if (schema instanceof Lazy) return ((Lazy) schema).optional();
    return schema;
  }

  /** {@code object().deepPartial()}. */
  public Schema deepPartial() {
    return (Schema) deepPartialOf(this);
  }

  private static Object deepPartialOf(Object schema) {
    if (schema instanceof ObjectSchema) {
      ObjectSchema object = (ObjectSchema) schema;
      JSObject partial = new JSObject();
      for (String key : object.fields.keys()) {
        partial.put(key, deepPartialOf(object.fields.get(key)));
      }
      return object.setFields(partial, null);
    }
    if (schema instanceof ArraySchema) {
      ArraySchema array = (ArraySchema) ((ArraySchema) schema).optional();
      if (JS.truthy(array.innerType())) {
        array.setInnerType(deepPartialOf(array.innerType()));
      }
      return array;
    }
    if (schema instanceof TupleSchema) {
      TupleSchema tuple = (TupleSchema) schema;
      Object types = tuple.spec().types();
      JSArray partialTypes = new JSArray();
      if (types instanceof JSArray) {
        for (Object type : ((JSArray) types).toList()) partialTypes.push(deepPartialOf(type));
      } else {
        throw JSError.typeError("schema.spec.types.map is not a function");
      }
      JSObject override = new JSObject();
      override.put("types", partialTypes);
      return ((Schema) tuple.optional()).clone(override);
    }
    if (JS.propertyIn(schema, "optional")) return optionalOf(schema);
    return schema;
  }

  /** {@code object().pick(keys)}. */
  public Schema pick(Object keys) {
    if (!(keys instanceof JSArray)) throw JSError.typeError("keys is not iterable");
    JSArray list = (JSArray) keys;
    JSObject picked = new JSObject();
    for (Object key : list.toList()) {
      String name = JS.toStr(key);
      if (JS.truthy(fields.get(name))) picked.put(name, fields.get(name));
    }
    List<Object> edges = new ArrayList<>();
    for (Object edge : excludedEdges) {
      Object a = JS.get(edge, "0");
      Object b = JS.get(edge, "1");
      if (includes(list, a) && includes(list, b)) edges.add(edge);
    }
    return setFields(picked, edges);
  }

  private static boolean includes(JSArray array, Object value) {
    for (Object item : array.toList()) {
      if (JS.strictEq(item, value)) return true;
    }
    return false;
  }

  /** {@code object().omit(keys)}. */
  public Schema omit(Object keys) {
    if (!(keys instanceof JSArray)) throw JSError.typeError("keys.includes is not a function");
    JSArray remaining = new JSArray();
    for (String key : fields.keys()) {
      if (includes((JSArray) keys, key)) continue;
      remaining.push(key);
    }
    return pick(remaining);
  }

  /** {@code object().from(from, to, alias)}. */
  public Schema from(Object... args) {
    Object from = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object to = args.length > 1 ? args[1] : JSUndefined.VALUE;
    Object alias = args.length > 2 ? args[2] : JSUndefined.VALUE;
    String fromPath = JS.toStr(from);
    return transform(JSFunction.of("", (self, callArgs) -> {
      Object obj = JSFunction.arg(callArgs, 0);
      if (!JS.truthy(obj)) return obj;
      if (!deepHas(obj, fromPath)) return obj;
      JSObject newObject = new JSObject();
      for (String key : JS.keys(obj)) newObject.put(key, JS.get(obj, key));
      if (!JS.truthy(alias)) newObject.delete(JS.toStr(from));
      newObject.put(JS.toStr(to), PropertyExpr.getValue(fromPath, obj, true));
      return newObject;
    }));
  }

  /** {@code deepHas(obj, path)}. */
  private static boolean deepHas(Object obj, String path) {
    List<String> parts = new ArrayList<>(PropertyExpr.normalizePath(path));
    if (parts.size() == 1) return JS.propertyIn(obj, parts.get(0));
    String last = parts.remove(parts.size() - 1);
    Object parent = PropertyExpr.getValue(PropertyExpr.join(parts), obj, true);
    return JS.truthy(parent) && JS.propertyIn(parent, last);
  }

  /** {@code object().json()}. */
  public Schema json() {
    return transform(ParseJson.TRANSFORM);
  }

  /** {@code object().exact(message)}. */
  public Schema exact(Object... args) {
    Object message = args.length > 0 ? args[0] : JSUndefined.VALUE;
    return test(Test.TestConfig.of(
        "name", "exact",
        "exclusive", Boolean.TRUE,
        "message", JS.truthy(message) ? message : Locale.OBJECT.get("exact"),
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          if (JS.nullish(value)) return Boolean.TRUE;
          List<String> unknownKeys = unknownKeys(ctx.schema(), value);
          if (unknownKeys.isEmpty()) return Boolean.TRUE;
          JSObject overrides = new JSObject();
          overrides.put("params", JSObject.of("properties", String.join(", ", unknownKeys)));
          return ctx.createError(overrides);
        })).raw());
  }

  /** The keys of a value that the schema has no field for. */
  private static List<String> unknownKeys(Schema schema, Object value) {
    List<String> known = schema instanceof ObjectSchema
        ? ((ObjectSchema) schema).fields.keys() : new ArrayList<>();
    List<String> unknown = new ArrayList<>();
    for (String key : JS.keys(value)) {
      if (!known.contains(key)) unknown.add(key);
    }
    return unknown;
  }

  /** {@code object().stripUnknown()}. */
  public Schema stripUnknown() {
    JSObject override = new JSObject();
    override.put("noUnknown", Boolean.TRUE);
    return clone(override);
  }

  /** {@code object().noUnknown(noAllow, message)}. */
  public Schema noUnknown(Object... args) {
    Object noAllow = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0] : Boolean.TRUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.OBJECT.get("noUnknown");
    if (!(noAllow instanceof Boolean)) {
      message = noAllow;
      noAllow = Boolean.TRUE;
    }
    Object allow = noAllow;
    Schema next = test(Test.TestConfig.of(
        "name", "noUnknown",
        "exclusive", Boolean.TRUE,
        "message", message,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          if (JS.nullish(value)) return Boolean.TRUE;
          List<String> unknown = unknownKeys(ctx.schema(), value);
          if (!JS.truthy(allow) || unknown.isEmpty()) return Boolean.TRUE;
          JSObject overrides = new JSObject();
          overrides.put("params", JSObject.of("unknown", String.join(", ", unknown)));
          return ctx.createError(overrides);
        })).raw());
    next.spec.put("noUnknown", allow);
    return next;
  }

  /** {@code object().unknown(allow, message)}. */
  public Schema unknown(Object... args) {
    Object allow = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0] : Boolean.TRUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.OBJECT.get("noUnknown");
    return noUnknown(!JS.truthy(allow), message);
  }

  /** {@code object().transformKeys(fn)}. */
  public Schema transformKeys(Object fn) {
    return transform(JSFunction.of("", (self, args) -> {
      Object obj = JSFunction.arg(args, 0);
      if (!JS.truthy(obj)) return obj;
      JSObject result = new JSObject();
      for (String key : JS.keys(obj)) {
        Object renamed = JS.call(fn, "fn", JSUndefined.VALUE, key);
        result.put(JS.toStr(renamed), JS.get(obj, key));
      }
      return result;
    }));
  }

  /** {@code object().camelCase()}. */
  public Schema camelCase() {
    return transformKeys(JSFunction.of("camelCase",
        (self, args) -> TinyCase.camelCase(JS.toStr(JSFunction.arg(args, 0)))));
  }

  /** {@code object().snakeCase()}. */
  public Schema snakeCase() {
    return transformKeys(JSFunction.of("snakeCase",
        (self, args) -> TinyCase.snakeCase(JS.toStr(JSFunction.arg(args, 0)))));
  }

  /** {@code object().constantCase()}. */
  public Schema constantCase() {
    return transformKeys(JSFunction.of("", (self, args) ->
        TinyCase.snakeCase(JS.toStr(JSFunction.arg(args, 0))).toUpperCase(java.util.Locale.ROOT)));
  }

  @Override
  public Object describe(Options options) {
    ObjectSchema next = (ObjectSchema) (options != null ? resolve(options) : this).clone();
    JSObject base = (JSObject) super.describe(options);
    JSObject described = new JSObject();
    for (String key : next.fields.keys()) {
      Object field = next.fields.get(key);
      Options innerOptions = options;
      if (options != null && JS.truthy(options.value())) {
        innerOptions = Options.from(options);
        innerOptions.put("parent", options.value());
        innerOptions.put("value", JS.get(options.value(), key));
      }
      described.put(key, describeField(field, innerOptions));
    }
    base.put("fields", described);
    return base;
  }

  private static Object describeField(Object field, Options options) {
    if (field instanceof ISchema) return ((ISchema) field).describe(options);
    if (field instanceof Reference) return ((Reference) field).describe();
    throw JSError.typeError("value.describe is not a function");
  }

  @Override
  public Object getMember(String key) {
    switch (key) {
      case "fields":
        return fields;
      case "_sortErrors":
        return JSFunction.of("", (self, args) -> JSUndefined.VALUE);
      case "_nodes":
        return JSArray.from(nodes);
      case "_excludedEdges":
        return JSArray.from(excludedEdges);
      default:
        return super.getMember(key);
    }
  }

  @Override
  public List<String> ownKeys() {
    List<String> keys = super.ownKeys();
    // The clone of the base constructor creates these in this order, before the field
    // initialisers of this class give them their first value.
    keys.addAll(java.util.Arrays.asList("fields", "_nodes", "_excludedEdges", "_sortErrors"));
    return keys;
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(object, ...)} extends. */
  public static Proto objectProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new ObjectSchema(true);
  }
}
