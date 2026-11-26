// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;

/**
 * The library's front door, as the original's default export: the factories of every schema
 * type, the schema types themselves, and the two things it installs on them.
 */
public final class Yup {
  private Yup() {}

  /** The prototype of a schema type: the object `name in proto` and addMethod work with. */
  public static final class Prototype {
    /** The class whose methods the prototype carries, null when it carries none. */
    final Class<?> type;

    private Prototype(Class<?> type) {
      this.type = type;
    }
  }

  /** A schema type the command can name, with the prototype addMethod installs on. */
  public static final class SchemaType {
    /** The prototype of the type, null when the type has no schema prototype. */
    public final Prototype prototype;

    SchemaType(Prototype prototype) {
      this.prototype = prototype;
    }
  }

  private static final Prototype MIXED = new Prototype(MixedSchema.class);
  private static final Prototype STRING = new Prototype(StringSchema.class);
  private static final Prototype NUMBER = new Prototype(NumberSchema.class);
  private static final Prototype BOOLEAN = new Prototype(BooleanSchema.class);
  private static final Prototype DATE = new Prototype(DateSchema.class);
  private static final Prototype OBJECT = new Prototype(ObjectSchema.class);
  private static final Prototype ARRAY = new Prototype(ArraySchema.class);
  private static final Prototype TUPLE = new Prototype(TupleSchema.class);

  // The lazy and reference types are no schemas on their prototypes, which is what the
  // original's addMethod checks: their prototypes are undefined, and undefined is no schema.
  private static final Prototype NO_PROTOTYPE = new Prototype(null);
  private static final Prototype BASE = new Prototype(Schema.class);

  private static final java.util.Map<String, SchemaType> SCHEMA_TYPES =
      java.util.Map.ofEntries(
          java.util.Map.entry("mixed", new SchemaType(MIXED)),
          java.util.Map.entry("string", new SchemaType(STRING)),
          java.util.Map.entry("number", new SchemaType(NUMBER)),
          java.util.Map.entry("boolean", new SchemaType(BOOLEAN)),
          java.util.Map.entry("bool", new SchemaType(BOOLEAN)),
          java.util.Map.entry("date", new SchemaType(DATE)),
          java.util.Map.entry("object", new SchemaType(OBJECT)),
          java.util.Map.entry("array", new SchemaType(ARRAY)),
          java.util.Map.entry("tuple", new SchemaType(TUPLE)),
          java.util.Map.entry("lazy", new SchemaType(NO_PROTOTYPE)),
          java.util.Map.entry("ref", new SchemaType(NO_PROTOTYPE)),
          java.util.Map.entry("Schema", new SchemaType(BASE)),
          java.util.Map.entry("MixedSchema", new SchemaType(MIXED)),
          java.util.Map.entry("StringSchema", new SchemaType(STRING)),
          java.util.Map.entry("NumberSchema", new SchemaType(NUMBER)),
          java.util.Map.entry("BooleanSchema", new SchemaType(BOOLEAN)),
          java.util.Map.entry("DateSchema", new SchemaType(DATE)),
          java.util.Map.entry("ObjectSchema", new SchemaType(OBJECT)),
          java.util.Map.entry("ArraySchema", new SchemaType(ARRAY)),
          java.util.Map.entry("TupleSchema", new SchemaType(TUPLE)),
          java.util.Map.entry("LazySchema", new SchemaType(NO_PROTOTYPE)));

  /** The schema type a name in a request names, null when the name is not one. */
  public static SchemaType schemaType(String name) {
    return SCHEMA_TYPES.get(name);
  }

  /** The prototype of a schema type, as the command reads `schemaType.prototype`. */
  public static Object prototypeOf(SchemaType type) {
    return type.prototype;
  }

  /**
   * The value the library's `isSchema` returns: `obj && obj.__isYupSchema__`, so a falsy value comes
   * back as itself and everything else as the member, undefined on a plain object.
   */
  public static Object schemaValue(Object value) {
    if (!Js.truthy(value)) return value;
    if (value instanceof Prototype prototype) return prototype.type != null ? Boolean.TRUE : null;
    if (value instanceof Schema || value instanceof Lazy) return Boolean.TRUE;
    if (value instanceof com.jquense.yup.js.JsObject object) {
      return object.get("__isYupSchema__");
    }
    return null;
  }

  /** isSchema(value): whether the value is one of the library's schemas, or one of its prototypes. */
  public static boolean isSchema(Object value) {
    if (value instanceof Prototype prototype) return prototype.type != null;
    if (value instanceof Schema || value instanceof Lazy) return true;
    if (value == null || value == com.jquense.yup.js.JsNull.NULL) return false;
    if (!Js.isObjectLike(value)) return false;
    return Js.truthy(Js.ownMember(value, "__isYupSchema__"));
  }

  /** `name in proto`: whether the prototype, or the value, carries the member. */
  public static boolean hasMemberIn(Object proto, String name) {
    if (proto instanceof Prototype prototype) {
      return prototype.type != null && Schema.hasMember(prototype.type, name);
    }
    if (proto instanceof Schema schema) return schema.hasMethod(name);
    if (proto instanceof Lazy) return name.equals("optional") || name.equals("meta");
    if (proto instanceof JsObject object) {
      return object.has(name) || Schema.OBJECT_MEMBERS.contains(name);
    }
    if (proto instanceof com.jquense.yup.js.JsArray array) {
      int index = JsObject.arrayIndex(name);
      if (index >= 0 && array.has(index)) return true;
      return array.extraKeys().contains(name) || Schema.OBJECT_MEMBERS.contains(name);
    }
    return Schema.OBJECT_MEMBERS.contains(name);
  }

  /** Deletes the member the command installed on the prototype, as the request ends. */
  public static void deleteMethod(Object proto, String name) {
    if (proto instanceof Prototype prototype && prototype.type != null) {
      Schema.deleteMethod(prototype.type, name);
    }
  }

  /**
   * addMethod(schemaType, name, fn), as the library installs a method on a schema type's
   * prototype. The schema type is whatever the request named, a type or a value.
   */
  public static void addMethod(Object schemaType, Object name, Object fn) {
    if (!(name instanceof String)) {
      throw JsError.typeError("A Method name must be provided");
    }
    if (!(fn instanceof JsFunction)) {
      throw JsError.typeError("Method function must be provided");
    }

    // a schema class of this port, as the original's own schema constructors are: the base class
    // carries the method for every schema type that extends it
    if (schemaType instanceof Class<?> type && Schema.class.isAssignableFrom(type)) {
      Schema.installMethod(type, (String) name, (JsFunction) fn);
      return;
    }

    Object proto = prototype(schemaType);
    if (!isSchema(proto)) {
      throw JsError.typeError("You must provide a yup schema constructor function");
    }

    if (proto instanceof Prototype prototype && prototype.type != null) {
      Schema.installMethod(prototype.type, (String) name, (JsFunction) fn);
    }
    // A value the request named has its `prototype` member set instead, which no schema type
    // reads its methods from; the install changes nothing the command can see.
  }

  /** schemaType.prototype, for a type or for a value. */
  private static Object prototype(Object schemaType) {
    if (schemaType instanceof SchemaType type) return type.prototype;
    if (schemaType == null) return null;
    return Js.get(schemaType, "prototype");
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The factories

  /** mixed(). */
  public static MixedSchema mixed() {
    return new MixedSchema();
  }

  /** string(). */
  public static StringSchema string() {
    return new StringSchema();
  }

  /** number(). */
  public static NumberSchema number() {
    return new NumberSchema();
  }

  /** boolean(). */
  public static BooleanSchema booleanSchema() {
    return new BooleanSchema();
  }

  /** bool(), the alias of boolean. */
  public static BooleanSchema bool() {
    return new BooleanSchema();
  }

  /** date(). */
  public static DateSchema date() {
    return new DateSchema();
  }

  /** object(shape?). */
  public static ObjectSchema object(JsObject shape) {
    return new ObjectSchema(shape);
  }

  /** array(type?). */
  public static ArraySchema array(Object type) {
    return new ArraySchema(type);
  }

  /** tuple(schemas). */
  public static TupleSchema tuple(Object types) {
    return new TupleSchema(types);
  }

  /** lazy(builder). */
  public static Lazy lazy(JsFunction builder) {
    return new Lazy(builder);
  }

  /** ref(key, options?). */
  public static Reference ref(Object key, Object options) {
    return new Reference(key, options);
  }

  /** setLocale(custom). */
  public static void setLocale(Object custom) {
    Locale.setLocale(custom);
  }

  /** The library's own messages, which the command's locale operation shows. */
  public static JsObject defaultLocale() {
    return Locale.LOCALE;
  }
}
