/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JSFunction;

/**
 * Registers the builder methods of the schema classes on their prototypes, which is what makes
 * them callable by name, beside the methods {@code addMethod} installs.
 */
final class Methods {
  private static boolean installed;

  private Methods() {}

  static synchronized void install() {
    if (installed) return;
    installed = true;
    base();
    string();
    number();
    bool();
    date();
    object();
    array();
    lazy();
    reserveOthers();
  }

  /**
   * The members of the prototypes that no schema expression can call: the ones the library uses
   * itself. {@code addMethod} refuses to replace them.
   */
  private static void reserveOthers() {
    Schema.baseProto().reserve("clone", "withMutation", "isType", "resolve", "resolveOptions",
        "cast", "_cast", "_validate", "runTests", "asNestedTest", "validate", "validateSync",
        "isValid", "isValidSync", "_getDefault", "getDefault", "nullability", "optionality",
        "describe", "validateAt", "validateSyncAt", "~standard", "_type", "__isYupSchema__");
    StringSchema.stringProto().reserve("constructor");
    NumberSchema.numberProto().reserve("constructor");
    BooleanSchema.booleanProto().reserve("constructor");
    DateSchema.dateProto().reserve("constructor", "prepareParam");
    ObjectSchema.objectProto().reserve("constructor", "_cast", "_validate", "clone", "_getDefault",
        "setFields", "describe");
    ArraySchema.arrayProto().reserve("constructor", "_cast", "_validate", "clone", "describe");
    TupleSchema.tupleProto().reserve("constructor", "_cast", "_validate", "describe");
    MixedSchema.mixedProto().reserve("constructor");
    Lazy.lazyProto().reserve("constructor", "clone", "optionality", "resolve", "cast",
        "asNestedTest", "validate", "validateSync", "validateAt", "validateSyncAt", "isValid",
        "isValidSync", "describe", "~standard");
  }

  private static void define(Proto proto, String name, JSFunction.Body body) {
    proto.define(name, JSFunction.of(name, body));
  }

  private static void base() {
    Proto proto = Schema.baseProto();
    define(proto, "label", (self, args) -> ((Schema) self).label(JSFunction.arg(args, 0)));
    define(proto, "meta", (self, args) -> ((Schema) self).meta(args));
    define(proto, "default", (self, args) -> ((Schema) self).defaultMethod(args));
    define(proto, "strict", (self, args) -> ((Schema) self).strict(args));
    define(proto, "optional", (self, args) -> ((Schema) self).optional());
    define(proto, "defined", (self, args) -> ((Schema) self).defined(args));
    define(proto, "nullable", (self, args) -> ((Schema) self).nullable());
    define(proto, "nonNullable", (self, args) -> ((Schema) self).nonNullable(args));
    define(proto, "required", (self, args) -> ((Schema) self).required(args));
    define(proto, "notRequired", (self, args) -> ((Schema) self).notRequired());
    define(proto, "transform", (self, args) -> ((Schema) self).transform(JSFunction.arg(args, 0)));
    define(proto, "test", (self, args) -> ((Schema) self).test(args));
    define(proto, "when", (self, args) -> ((Schema) self).when(args));
    define(proto, "typeError",
        (self, args) -> ((Schema) self).typeError(JSFunction.arg(args, 0)));
    define(proto, "oneOf", (self, args) -> ((Schema) self).oneOf(args));
    define(proto, "equals", (self, args) -> ((Schema) self).oneOf(args));
    define(proto, "is", (self, args) -> ((Schema) self).oneOf(args));
    define(proto, "notOneOf", (self, args) -> ((Schema) self).notOneOf(args));
    define(proto, "not", (self, args) -> ((Schema) self).notOneOf(args));
    define(proto, "nope", (self, args) -> ((Schema) self).notOneOf(args));
    define(proto, "strip", (self, args) -> ((Schema) self).strip(args));
    define(proto, "concat", (self, args) -> ((Schema) self).concat(JSFunction.arg(args, 0)));
  }

  private static void string() {
    Proto proto = StringSchema.stringProto();
    define(proto, "required", (self, args) -> ((StringSchema) self).required(args));
    define(proto, "notRequired", (self, args) -> ((StringSchema) self).notRequired());
    define(proto, "length", (self, args) -> ((StringSchema) self).length(args));
    define(proto, "min", (self, args) -> ((StringSchema) self).min(args));
    define(proto, "max", (self, args) -> ((StringSchema) self).max(args));
    define(proto, "matches", (self, args) -> ((StringSchema) self).matches(args));
    define(proto, "email", (self, args) -> ((StringSchema) self).email(args));
    define(proto, "url", (self, args) -> ((StringSchema) self).url(args));
    define(proto, "uuid", (self, args) -> ((StringSchema) self).uuid(args));
    define(proto, "datetime", (self, args) -> ((StringSchema) self).datetime(args));
    define(proto, "ensure", (self, args) -> ((StringSchema) self).ensure());
    define(proto, "trim", (self, args) -> ((StringSchema) self).trim(args));
    define(proto, "lowercase", (self, args) -> ((StringSchema) self).lowercase(args));
    define(proto, "uppercase", (self, args) -> ((StringSchema) self).uppercase(args));
  }

  private static void number() {
    Proto proto = NumberSchema.numberProto();
    define(proto, "min", (self, args) -> ((NumberSchema) self).min(args));
    define(proto, "max", (self, args) -> ((NumberSchema) self).max(args));
    define(proto, "lessThan", (self, args) -> ((NumberSchema) self).lessThan(args));
    define(proto, "moreThan", (self, args) -> ((NumberSchema) self).moreThan(args));
    define(proto, "positive", (self, args) -> ((NumberSchema) self).positive(args));
    define(proto, "negative", (self, args) -> ((NumberSchema) self).negative(args));
    define(proto, "integer", (self, args) -> ((NumberSchema) self).integer(args));
    define(proto, "truncate", (self, args) -> ((NumberSchema) self).truncate());
    define(proto, "round", (self, args) -> ((NumberSchema) self).round(args));
  }

  private static void bool() {
    Proto proto = BooleanSchema.booleanProto();
    define(proto, "isTrue", (self, args) -> ((BooleanSchema) self).isTrue(args));
    define(proto, "isFalse", (self, args) -> ((BooleanSchema) self).isFalse(args));
  }

  private static void date() {
    Proto proto = DateSchema.dateProto();
    define(proto, "min", (self, args) -> ((DateSchema) self).min(args));
    define(proto, "max", (self, args) -> ((DateSchema) self).max(args));
  }

  private static void object() {
    Proto proto = ObjectSchema.objectProto();
    define(proto, "shape", (self, args) -> ((ObjectSchema) self).shape(args));
    define(proto, "pick", (self, args) -> ((ObjectSchema) self).pick(JSFunction.arg(args, 0)));
    define(proto, "omit", (self, args) -> ((ObjectSchema) self).omit(JSFunction.arg(args, 0)));
    define(proto, "partial", (self, args) -> ((ObjectSchema) self).partial());
    define(proto, "deepPartial", (self, args) -> ((ObjectSchema) self).deepPartial());
    define(proto, "from", (self, args) -> ((ObjectSchema) self).from(args));
    define(proto, "json", (self, args) -> ((ObjectSchema) self).json());
    define(proto, "exact", (self, args) -> ((ObjectSchema) self).exact(args));
    define(proto, "stripUnknown", (self, args) -> ((ObjectSchema) self).stripUnknown());
    define(proto, "noUnknown", (self, args) -> ((ObjectSchema) self).noUnknown(args));
    define(proto, "unknown", (self, args) -> ((ObjectSchema) self).unknown(args));
    define(proto, "transformKeys",
        (self, args) -> ((ObjectSchema) self).transformKeys(JSFunction.arg(args, 0)));
    define(proto, "camelCase", (self, args) -> ((ObjectSchema) self).camelCase());
    define(proto, "snakeCase", (self, args) -> ((ObjectSchema) self).snakeCase());
    define(proto, "constantCase", (self, args) -> ((ObjectSchema) self).constantCase());
  }

  private static void array() {
    Proto proto = ArraySchema.arrayProto();
    define(proto, "of", (self, args) -> ((ArraySchema) self).of(JSFunction.arg(args, 0)));
    define(proto, "json", (self, args) -> ((ArraySchema) self).json());
    define(proto, "length", (self, args) -> ((ArraySchema) self).length(args));
    define(proto, "min", (self, args) -> ((ArraySchema) self).min(args));
    define(proto, "max", (self, args) -> ((ArraySchema) self).max(args));
    define(proto, "ensure", (self, args) -> ((ArraySchema) self).ensure());
    define(proto, "compact", (self, args) -> ((ArraySchema) self).compact(args));
  }

  private static void lazy() {
    Proto proto = Lazy.lazyProto();
    define(proto, "optional", (self, args) -> ((Lazy) self).optional());
    define(proto, "meta", (self, args) -> ((Lazy) self).meta(args));
  }
}
