/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.LinkedHashMap;
import java.util.Map;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;

/** The public interface of the library: the factories and the functions it exports. */
public final class Yup {
  private static final Map<String, SchemaType> SCHEMA_TYPES = new LinkedHashMap<>();

  static {
    Methods.install();
    SCHEMA_TYPES.put("mixed", new SchemaType(MixedSchema.mixedProto(), true));
    SCHEMA_TYPES.put("string", new SchemaType(StringSchema.stringProto(), true));
    SCHEMA_TYPES.put("number", new SchemaType(NumberSchema.numberProto(), true));
    SCHEMA_TYPES.put("boolean", new SchemaType(BooleanSchema.booleanProto(), true));
    SCHEMA_TYPES.put("bool", new SchemaType(BooleanSchema.booleanProto(), true));
    SCHEMA_TYPES.put("date", new SchemaType(DateSchema.dateProto(), true));
    SCHEMA_TYPES.put("object", new SchemaType(ObjectSchema.objectProto(), true));
    SCHEMA_TYPES.put("array", new SchemaType(ArraySchema.arrayProto(), true));
    SCHEMA_TYPES.put("tuple", new SchemaType(TupleSchema.tupleProto(), true));
    // The lazy factory and the Lazy class have prototypes that are not yup schemas.
    SCHEMA_TYPES.put("lazy", new SchemaType(Lazy.lazyProto(), false));
    SCHEMA_TYPES.put("ref", new SchemaType(null, false));
    SCHEMA_TYPES.put("Schema", new SchemaType(Schema.baseProto(), true));
    SCHEMA_TYPES.put("MixedSchema", new SchemaType(MixedSchema.mixedProto(), true));
    SCHEMA_TYPES.put("StringSchema", new SchemaType(StringSchema.stringProto(), true));
    SCHEMA_TYPES.put("NumberSchema", new SchemaType(NumberSchema.numberProto(), true));
    SCHEMA_TYPES.put("BooleanSchema", new SchemaType(BooleanSchema.booleanProto(), true));
    SCHEMA_TYPES.put("DateSchema", new SchemaType(DateSchema.dateProto(), true));
    SCHEMA_TYPES.put("ObjectSchema", new SchemaType(ObjectSchema.objectProto(), true));
    SCHEMA_TYPES.put("ArraySchema", new SchemaType(ArraySchema.arrayProto(), true));
    SCHEMA_TYPES.put("TupleSchema", new SchemaType(TupleSchema.tupleProto(), true));
    SCHEMA_TYPES.put("LazySchema", new SchemaType(Lazy.lazyProto(), false));
  }

  private Yup() {}

  /** {@code isSchema(value)}. */
  public static boolean isSchema(Object value) {
    return JS.truthy(isSchemaValue(value));
  }

  /** {@code obj && obj.__isYupSchema__}, which is what the export answers. */
  public static Object isSchemaValue(Object value) {
    return JS.truthy(value) ? JS.optionalGet(value, "__isYupSchema__") : value;
  }

  /** The schema type a name stands for, or null. */
  public static SchemaType schemaType(String name) {
    return SCHEMA_TYPES.get(name);
  }

  /** {@code addMethod(schemaType, name, fn)}. */
  public static void addMethod(Object schemaType, Object name, Object fn) {
    boolean prototypeIsSchema =
        schemaType instanceof SchemaType && ((SchemaType) schemaType).prototypeIsSchema();
    if (!JS.truthy(schemaType) || !prototypeIsSchema) {
      throw JSError.typeError("You must provide a yup schema constructor function");
    }
    if (!(name instanceof String)) throw JSError.typeError("A Method name must be provided");
    if (!(fn instanceof JSFunction)) throw JSError.typeError("Method function must be provided");
    ((SchemaType) schemaType).proto().define((String) name, (JSFunction) fn);
  }

  /** {@code mixed(spec)}. */
  public static MixedSchema mixed(Object... args) {
    return args.length == 0 ? new MixedSchema() : new MixedSchema(args[0]);
  }

  /** {@code string()}. */
  public static StringSchema string() {
    return new StringSchema();
  }

  /** {@code number()}. */
  public static NumberSchema number() {
    return new NumberSchema();
  }

  /** {@code boolean()} and {@code bool()}. */
  public static BooleanSchema bool() {
    return new BooleanSchema();
  }

  /** {@code date()}. */
  public static DateSchema date() {
    return new DateSchema();
  }

  /** {@code object(shape)}. */
  public static ObjectSchema object(Object... args) {
    return args.length == 0 ? new ObjectSchema() : new ObjectSchema(args[0]);
  }

  /** {@code array(type)}. */
  public static ArraySchema array(Object... args) {
    return args.length == 0 ? new ArraySchema() : new ArraySchema(args[0]);
  }

  /** {@code tuple(schemas)}. */
  public static TupleSchema tuple(Object... args) {
    return new TupleSchema(args.length == 0 ? org.yup.js.JSUndefined.VALUE : args[0]);
  }

  /** {@code lazy(builder)}. */
  public static Lazy lazy(Object... args) {
    return new Lazy(args.length == 0 ? org.yup.js.JSUndefined.VALUE : args[0]);
  }

  /** {@code ref(key, options)}. */
  public static Reference ref(Object... args) {
    Object key = args.length > 0 ? args[0] : org.yup.js.JSUndefined.VALUE;
    Object options = args.length > 1 ? args[1] : org.yup.js.JSUndefined.VALUE;
    return new Reference(key, options);
  }

  /** {@code defaultLocale}. */
  public static JSObject defaultLocale() {
    return Locale.ALL;
  }
}
