// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's schema.ts, the abstract base of every schema.
package com.jquense.yup;

import com.jquense.yup.js.EventLoop;
import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsPromise;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import com.jquense.yup.util.Reach;
import com.jquense.yup.util.PrintValue;
import java.util.ArrayList;
import java.util.List;
import java.util.function.BiConsumer;

/**
 * The base of every schema: its type check, its spec, its transforms and tests, its conditions, and the
 * cast, validate and describe operations the schema kinds share. Schemas are immutable: the builder methods
 * clone, and only the constructor-time mutations of the original mutate.
 */
public abstract class Schema implements HasOwnKeys, Ischema {
  /**
   * The type check of a schema: the function the options name {@code check}, which the command prints of the
   * schema as the original's class field does.
   */
  protected interface TypeCheck extends com.jquense.yup.js.JsFunction {
    boolean test(Schema self, Object value);

    /** The options' check function is named "check". */
    @Override
    default String name() {
      return "check";
    }

    /** The check called as a function: the boolean it answers, as the original's check would. */
    @Override
    default Object call(Object self, List<Object> args) {
      return test((Schema) self, args.get(0)) ? Boolean.TRUE : Boolean.FALSE;
    }
  }

  /** The type name of the schema, as describe and the messages print it. */
  public Object type;

  /** The paths the schema's conditions depend on, the sibling references it reads. */
  public List<String> deps = new ArrayList<>();

  /** The schema's tests, in the order they run. */
  public List<Validation> tests = new ArrayList<>();

  /** The schema's transforms, in the order they run. */
  public List<JsFunction> transforms = new ArrayList<>();

  private List<Condition> conditions = new ArrayList<>();

  private boolean mutating;

  /** The tests the schema runs before its own, keyed by name. */
  public JsObject internalTests = new JsObject();

  /** The values the schema accepts, its oneOf set. */
  public JsValues.ReferenceSet whitelist = new JsValues.ReferenceSet();

  /** The values the schema rejects, its notOneOf set. */
  public JsValues.ReferenceSet blacklist = new JsValues.ReferenceSet();

  /** The names of the schema's exclusive tests. */
  public JsObject exclusiveTests = new JsObject();

  private TypeCheck typeCheck;

  /** The schema's spec, its flags and settings. */
  public SchemaSpec spec;

  protected Schema(String type, TypeCheck check, JsObject specOptions) {
    this((Object) type, check, specOptions);
  }

  /**
   * The options a schema is built from: its type name, its type check and the spec members it starts with. The
   * type error test and the non-nullable setting are installed as the original's constructor does. The type is
   * the raw value the options name, which a mixed schema's options can replace with anything.
   */
  protected Schema(Object type, TypeCheck check, JsObject specOptions) {
    this.tests = new ArrayList<>();
    this.transforms = new ArrayList<>();

    withMutation(s -> {
      s.typeError(Locale.mixed("notType"));
      return null;
    });

    this.type = type;
    this.typeCheck = check;

    this.spec = new SchemaSpec(specOptions);

    withMutation(s -> {
      s.nonNullable(Undefined.VALUE);
      return null;
    });
  }

  /** The blank instance of the subclass, which clone fills in, as the original's prototype-based clone does. */
  protected abstract Schema blank();

  /**
   * The clone of the schema, with the spec members of the override on top; while mutating, the schema itself
   * with the override assigned, as the original's mutation mode does.
   */
  public Schema clone(JsObject specOverride) {
    if (mutating) {
      if (specOverride != null) {
        spec.assign(specOverride);
      }
      return this;
    }

    Schema next = blank();
    next.type = this.type;
    next.typeCheck = this.typeCheck;

    next.whitelist = this.whitelist.cloneSet();
    next.blacklist = this.blacklist.cloneSet();
    next.internalTests = JsObject.spread(this.internalTests);
    next.exclusiveTests = JsObject.spread(this.exclusiveTests);

    next.deps = new ArrayList<>(this.deps);
    next.conditions = new ArrayList<>(this.conditions);
    next.tests = new ArrayList<>(this.tests);
    next.transforms = new ArrayList<>(this.transforms);
    next.spec = this.spec.cloneSpec(specOverride);

    return next;
  }

  public Schema clone() {
    return clone(null);
  }

  /** label: the label of the schema, printed in its messages. */
  public Schema label(Object label) {
    Schema next = clone();
    next.spec.set("label", label);
    return next;
  }

  /** meta: the schema's metadata, or the schema with the metadata members merged in. */
  public Object meta() {
    return spec.get("meta");
  }

  public Schema meta(Object metadata) {
    Schema next = clone();
    JsObject existing = spec.get("meta") instanceof JsObject object ? object : new JsObject();
    JsObject merged = JsObject.spread(existing);
    merged.assignValue(metadata);
    next.spec.set("meta", merged);
    return next;
  }

  /** withMutation: the mutation mode of the original, in which clone returns the schema itself. */
  public Object withMutation(java.util.function.Function<Schema, Object> fn) {
    boolean before = mutating;
    mutating = true;
    try {
      return fn.apply(this);
    } finally {
      mutating = before;
    }
  }

  /**
   * concat: the merge of this schema with another of the same type, the other's spec and tests winning, and
   * the type mismatch the original reports.
   */
  public Schema concat(Object other) {
    // `!schema || schema === this` answers this schema itself, without a copy.
    if (!Js.truthy(other) || other == this) {
      return this;
    }
    Object otherType = other instanceof Schema schema ? schema.schemaType() : Js.getMember(other, "type");
    if (!Js.strictEquals(otherType, this.schemaType()) && !Js.toString(this.schemaType()).equals("mixed")) {
      throw JsThrow.typeError(
          "You cannot `concat()` schema's of different types: " + Strings.jsToString(this.schemaType())
              + " and " + Strings.jsToString(otherType));
    }
    if (!(other instanceof Schema schema)) {
      // `schema.clone()` of a value that is not a schema.
      throw JsThrow.typeError("schema.clone is not a function");
    }

    Schema combined = schema.clone();

    SchemaSpec mergedSpec = this.spec.cloneSpec(null);
    for (String key : schema.spec.keys()) {
      mergedSpec.set(key, schema.spec.get(key));
    }
    combined.spec = mergedSpec;

    JsObject mergedInternalTests = JsObject.spread(this.internalTests);
    for (String key : schema.internalTests.keys()) {
      mergedInternalTests.set(key, schema.internalTests.get(key));
    }
    combined.internalTests = mergedInternalTests;

    combined.whitelist = this.whitelist.merge(schema.whitelist, schema.blacklist);
    combined.blacklist = this.blacklist.merge(schema.blacklist, schema.whitelist);

    // start with the current tests; the arrays are the base's own, and the mutation below adds to them
    combined.tests = this.tests;
    combined.exclusiveTests = this.exclusiveTests;

    combined.withMutation(next -> {
      for (Validation fn : schema.tests) {
        ((Schema) next).test(fn.options);
      }
      return null;
    });

    List<JsFunction> mergedTransforms = new ArrayList<>(this.transforms);
    mergedTransforms.addAll(combined.transforms);
    combined.transforms = mergedTransforms;
    return combined;
  }

  /** The type name of the schema kind, which reach and the descriptions print. */
  @Override
  public Object schemaType() {
    return type;
  }

  /** isType: whether the value satisfies the schema's type, optionality and nullability. */
  public boolean isType(Object v) {
    if (v == null || v == Undefined.VALUE) {
      if (v == null && spec.flag("nullable")) {
        return true;
      }
      if (v == Undefined.VALUE && spec.flag("optional")) {
        return true;
      }
      return false;
    }
    return typeCheck(v);
  }

  /** resolve: the schema with its conditions resolved for the options. */
  public Schema resolve(Types.InternalOptions options) {
    Schema schema = this;
    if (!schema.conditions.isEmpty()) {
      List<Condition> conditions = schema.conditions;
      schema = schema.clone();
      schema.setConditions(new ArrayList<>());
      for (Condition condition : conditions) {
        schema = condition.resolve(schema, options);
      }
      schema = schema.resolve(options);
    }
    return schema;
  }

  private void setConditions(List<Condition> conditions) {
    this.conditions = conditions;
  }

  /** The conditions of the schema, which describe and resolve read. */
  public List<Condition> conditions() {
    return conditions;
  }

  /**
   * cast: the value transformed by the schema's transforms and checked against its type, with the
   * TypeError the original throws when the result does not satisfy the type.
   */
  public Object cast(Object value, Types.InternalOptions options) {
    // this.resolve({ value, ...options }): an options value member wins over the cast value.
    Types.InternalOptions resolveOptions = options == null ? new Types.InternalOptions() : options.copy();
    if (options == null || !options.valueSet) {
      resolveOptions.value = value;
    }
    Schema resolvedSchema = resolve(resolveOptions);

    boolean allowOptionality = options != null && Js.strictEquals(options.assertValue, "ignore-optionality");
    boolean assertResult = options == null || !Js.strictEquals(options.assertValue, Boolean.FALSE);

    Object result = resolvedSchema.castInternal(value, options);

    if (assertResult && !resolvedSchema.isType(result)) {
      if (allowOptionality && JsValues.isAbsent(result)) {
        return result;
      }

      String formattedValue = PrintValue.printValue(value, false);
      String formattedResult = PrintValue.printValue(result, false);
      Object path = options == null ? Undefined.VALUE : options.path;
      throw JsThrow.typeError(
          "The value of " + (Js.truthy(path) ? Strings.jsToString(path) : "field")
              + " could not be cast to a value that satisfies the schema type: \"" + resolvedSchema.type
              + "\". \n\nattempted value: " + formattedValue + " \n"
              + (!formattedResult.equals(formattedValue) ? "result of cast: " + formattedResult : ""));
    }

    return result;
  }

  /** The schema's own cast: the transforms run over the value, then the default when the result is undefined. */
  protected Object castInternal(Object rawValue, Types.InternalOptions options) {
    Object value = rawValue == Undefined.VALUE ? rawValue
        : runTransforms(rawValue, rawValue);

    if (value == Undefined.VALUE) {
      value = getDefault(options);
    }

    return value;
  }

  /** The transform pipeline over the value, with the schema as the receiver and the third argument. */
  private Object runTransforms(Object value, Object rawValue) {
    Object result = value;
    for (JsFunction fn : transforms) {
      result = fn.call(this, java.util.Arrays.asList(result, rawValue, this));
    }
    return result;
  }

  /** The default value of the schema, or the value the default function returns. */
  protected Object defaultInternal(Types.InternalOptions options) {
    Object defaultValue = spec.get("default");
    if (defaultValue == null || defaultValue == Undefined.VALUE) {
      return defaultValue;
    }
    if (defaultValue instanceof JsFunction fn) {
      return fn.call(this, List.of(options == null ? Undefined.VALUE : options));
    }
    return JsValues.cloneDeep(defaultValue);
  }

  /** getDefault: the default of the schema resolved for the options. */
  public Object getDefault(Types.InternalOptions options) {
    Schema schema = resolve(options == null ? new Types.InternalOptions() : options);
    return schema.defaultInternal(options);
  }

  /** default(): the current default of the schema, without resolving it. */
  public Object defaultValue() {
    return defaultInternal(null);
  }

  /** default(def): the schema with a default value or default function. */
  public Schema default$(Object def) {
    return clone(JsObject.of("default", def));
  }

  /** strict: the schema that only validates, without casting. */
  public Schema strict(Object isStrict) {
    return clone(JsObject.of("strict", isStrict == Undefined.VALUE ? Boolean.TRUE : isStrict));
  }

  /** The nullability flag with its internal test. */
  protected Schema nullability(boolean nullable, Object message) {
    Schema next = clone(JsObject.of("nullable", nullable ? Boolean.TRUE : Boolean.FALSE));
    Validation.TestConfig config = new Validation.TestConfig();
    config.name = "nullable";
    config.message = message;
    config.test = (self, args) -> {
      Types.TestContext ctx = (Types.TestContext) self;
      Object value = args.get(0);
      return value == null ? ctx.schema.spec.flag("nullable") : Boolean.TRUE;
    };
    next.internalTests.set("nullable", new Validation(config));
    return next;
  }

  /** The optionality flag with its internal test. */
  protected Schema optionality(boolean optional, Object message) {
    Schema next = clone(JsObject.of("optional", optional ? Boolean.TRUE : Boolean.FALSE));
    Validation.TestConfig config = new Validation.TestConfig();
    config.name = "optionality";
    config.message = message;
    config.test = (self, args) -> {
      Types.TestContext ctx = (Types.TestContext) self;
      Object value = args.get(0);
      return value == Undefined.VALUE ? ctx.schema.spec.flag("optional") : Boolean.TRUE;
    };
    next.internalTests.set("optionality", new Validation(config));
    return next;
  }

  /** optional: the schema that accepts undefined; a message argument is ignored, as the original does. */
  public Schema optional(Object message) {
    return optionality(true, Undefined.VALUE);
  }

  /** defined: the schema that requires a value, rejecting undefined. */
  public Schema defined(Object message) {
    return optionality(false, message == Undefined.VALUE ? Locale.mixed("defined") : message);
  }

  /** nullable: the schema that accepts null. */
  public Schema nullable(Object message) {
    return nullability(true, message);
  }

  /** nonNullable: the schema that rejects null. */
  public Schema nonNullable(Object message) {
    return nullability(false, message == Undefined.VALUE ? Locale.mixed("notNull") : message);
  }

  /** required: the schema that requires a value, rejecting both null and undefined. */
  public Schema required(Object message) {
    Object theMessage = message == Undefined.VALUE ? Locale.mixed("required") : message;
    return (Schema) clone().withMutation(
        next -> ((Schema) next).nonNullable(theMessage).defined(theMessage));
  }

  /** notRequired: the schema that accepts both null and undefined. */
  public Schema notRequired() {
    return (Schema) clone().withMutation(next -> ((Schema) next).nullable(Undefined.VALUE).optional(Undefined.VALUE));
  }

  /** transform: the schema with a transform appended. */
  public Schema transform(JsFunction fn) {
    Schema next = clone();
    next.transforms.add(fn);
    return next;
  }

  /**
   * test: the schema with a test added, exclusive tests replacing those of the same name, and the
   * configuration errors the original reports.
   */
  public Schema test(Validation.TestConfig opts) {
    if (opts.message == Undefined.VALUE) {
      opts.message = Locale.mixed("default");
    }
    if (!(opts.test instanceof JsFunction)) {
      throw JsThrow.typeError("`test` is a required parameters");
    }

    Schema next = clone();
    Validation validate = new Validation(opts);

    boolean isExclusive = opts.exclusive
        || (Js.truthy(opts.name) && next.exclusiveTests.get(Js.toString(opts.name)) == Boolean.TRUE);

    if (opts.exclusive && !Js.truthy(opts.name)) {
      throw JsThrow.typeError("Exclusive tests must provide a unique `name` identifying the test");
    }

    if (Js.truthy(opts.name)) {
      next.exclusiveTests.set(Js.toString(opts.name), opts.exclusive ? Boolean.TRUE : Boolean.FALSE);
    }

    List<Validation> kept = new ArrayList<>();
    for (Validation fn : next.tests) {
      if (Js.strictEquals(fn.options.name, opts.name)) {
        if (isExclusive) {
          continue;
        }
        if (fn.options.test == validate.options.test) {
          continue;
        }
      }
      kept.add(fn);
    }
    next.tests = kept;
    next.tests.add(validate);

    return next;
  }

  /**
   * when: the schema with a condition, built from the keys it depends on and the branch builder or the
   * is/then/otherwise configuration the call gives.
   */
  public Schema when(Object keysOrOptions, Object optionsOrBuilder) {
    Object keys = keysOrOptions;
    Object options = optionsOrBuilder;
    if (!(keys instanceof String) && !(keys instanceof JsArray)) {
      options = keysOrOptions;
      keys = ".";
    }

    Schema next = clone();
    List<Reference> refs = new ArrayList<>();
    for (Object key : JsValues.toArray(keys)) {
      refs.add(new Reference(key, null));
    }

    for (Reference dep : refs) {
      if (dep.isSibling()) {
        next.deps.add(dep.key());
      }
    }

    Condition condition = options instanceof JsFunction
        ? new Condition(refs, (JsFunction) options)
        : Condition.fromOptions(refs, options);
    next.conditions.add(condition);

    return next;
  }

  /** typeError: the schema with the internal test that reports a type mismatch. */
  public Schema typeError(Object message) {
    Schema next = clone();
    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message;
    config.name = "typeError";
    config.skipAbsent = true;
    config.test = (self, args) -> {
      Types.TestContext ctx = (Types.TestContext) self;
      Object value = args.get(0);
      if (!ctx.schema.typeCheck(value)) {
        return ctx.createError(JsObject.of("params", JsObject.of("type", ctx.schema.type)));
      }
      return Boolean.TRUE;
    };
    next.internalTests.set("typeError", new Validation(config));
    return next;
  }

  /** oneOf: the schema that accepts the given values, adding them to its whitelist. */
  public Schema oneOf(JsArray enums, Object message) {
    Schema next = clone();
    for (int i = 0; i < enums.length(); i++) {
      next.whitelist.add(enums.get(i));
      next.blacklist.delete(enums.get(i));
    }

    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message == Undefined.VALUE ? Locale.mixed("oneOf") : message;
    config.name = "oneOf";
    config.skipAbsent = true;
    config.test = (self, args) -> {
      Types.TestContext ctx = (Types.TestContext) self;
      Object value = args.get(0);
      JsValues.ReferenceSet valids = ctx.schema.whitelist;
      List<Object> resolved = valids.resolveAll(ctx::resolve);
      if (includesValue(resolved, value)) {
        return Boolean.TRUE;
      }
      return ctx.createError(JsObject.of("params",
          JsObject.of("values", Strings.join(valids.values(), ", "), "resolved", toJsArray(resolved.toArray()))));
    };
    next.internalTests.set("whiteList", new Validation(config));

    return next;
  }

  /** notOneOf: the schema that rejects the given values, adding them to its blacklist. */
  public Schema notOneOf(JsArray enums, Object message) {
    Schema next = clone();
    for (int i = 0; i < enums.length(); i++) {
      next.blacklist.add(enums.get(i));
      next.whitelist.delete(enums.get(i));
    }

    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message == Undefined.VALUE ? Locale.mixed("notOneOf") : message;
    config.name = "notOneOf";
    config.test = (self, args) -> {
      Types.TestContext ctx = (Types.TestContext) self;
      Object value = args.get(0);
      JsValues.ReferenceSet invalids = ctx.schema.blacklist;
      List<Object> resolved = invalids.resolveAll(ctx::resolve);
      if (includesValue(resolved, value)) {
        return ctx.createError(JsObject.of("params",
            JsObject.of("values", Strings.join(invalids.values(), ", "), "resolved", toJsArray(resolved.toArray()))));
      }
      return Boolean.TRUE;
    };
    next.internalTests.set("blacklist", new Validation(config));

    return next;
  }

  /** Array.prototype.includes: SameValueZero, so NaN is found and -0 matches 0. */
  private static boolean includesValue(List<Object> values, Object value) {
    for (Object item : values) {
      if (item instanceof Double a && value instanceof Double b) {
        if (a.doubleValue() == b.doubleValue() || (Double.isNaN(a) && Double.isNaN(b))) {
          return true;
        }
        continue;
      }
      if (Js.strictEquals(item, value)) {
        return true;
      }
    }
    return false;
  }

  static JsArray toJsArray(Object[] values) {
    JsArray array = new JsArray();
    for (Object value : values) {
      array.push(value);
    }
    return array;
  }

  /** strip: the schema whose value is removed from its parent object. */
  public Schema strip(Object strip) {
    return clone(JsObject.of("strip", strip == Undefined.VALUE ? Boolean.TRUE : strip));
  }

  /**
   * describe: the serialized description of the schema, with its type, flags, default, oneOf values and
   * tests, with the fields or inner types the schema kinds add.
   */
  public JsObject describe(Types.InternalOptions options) {
    Schema next = Js.truthy(options) ? resolve(options) : this;
    next = next.clone();
    Object label = next.spec.get("label");
    Object metaValue = next.spec.get("meta");
    boolean optional = next.spec.flag("optional");
    boolean nullable = next.spec.flag("nullable");

    JsObject description = new JsObject();
    description.set("meta", metaValue);
    description.set("label", label);
    description.set("optional", optional ? Boolean.TRUE : Boolean.FALSE);
    description.set("nullable", nullable ? Boolean.TRUE : Boolean.FALSE);
    description.set("default", next.getDefault(options));
    description.set("type", next.type);
    description.set("oneOf", toJsArray(next.whitelist.describe().toArray()));
    description.set("notOneOf", toJsArray(next.blacklist.describe().toArray()));
    description.set("tests", describeTests(next, options));
    return description;
  }

  private static JsArray describeTests(Schema next, Types.InternalOptions options) {
    JsArray tests = new JsArray();
    for (int idx = 0; idx < next.tests.size(); idx++) {
      Validation fn = next.tests.get(idx);
      // The first test of this name, as findIndex keeps it.
      int first = 0;
      while (first < next.tests.size() && !Js.strictEquals(next.tests.get(first).options.name, fn.options.name)) {
        first++;
      }
      if (first != idx) {
        continue;
      }

      Object params = fn.options.params;
      if (Js.truthy(fn.options.params) && Js.truthy(options)) {
        JsObject copy = JsValues.spreadObject(fn.options.params);
        params = Validation.resolveParams(copy,
            JsObject.of("value", options.value, "parent", options.parent, "context", options.context));
      }
      JsObject entry = new JsObject();
      entry.set("name", fn.options.name);
      entry.set("params", params);
      tests.push(entry);
    }
    return tests;
  }

  /**
   * The validation of a value: the internal tests then the schema's own, reported through the callbacks,
   * with the strict flag controlling the cast before them.
   */
  protected void validateInternal(Object castableValue, Types.InternalOptions options,
      Types.SchemaPanic panic, BiConsumer<List<ValidationError>, Object> next) {
    Types.InternalOptions opts = options == null ? new Types.InternalOptions() : options;
    Object path = opts.path;
    Object originalValue = opts.originalValue == Undefined.VALUE ? castableValue : opts.originalValue;
    boolean strict = opts.strict == Undefined.VALUE ? spec.flag("strict") : Js.truthy(opts.strict);

    Object value = castableValue;
    if (!strict) {
      Types.InternalOptions castOptions = opts.copy();
      castOptions.assertValue = Boolean.FALSE;
      value = castInternal(value, castOptions);
    }
    final Object castValue = value;

    List<Validation> initialTests = new ArrayList<>();
    for (String key : internalTests.keys()) {
      Object test = internalTests.get(key);
      if (test != Undefined.VALUE && test != null) {
        initialTests.add((Validation) test);
      }
    }

    Types.TestOptions runOptions = new Types.TestOptions(castValue, path, opts, originalValue, this);
    runTests(runOptions, initialTests, panic, (initialErrors, innerValue) -> {
      if (!initialErrors.isEmpty()) {
        next.accept(initialErrors, castValue);
        return;
      }
      runTests(runOptions, this.tests, panic, next);
    });
  }

  /** The tests of a run, each reporting through the once-only callbacks. */
  protected void runTests(Types.TestOptions runOptions, List<Validation> tests, Types.SchemaPanic panic,
      BiConsumer<List<ValidationError>, Object> next) {
    boolean[] fired = {false};
    Object value = runOptions.value;

    List<ValidationError> nestedErrors = new ArrayList<>();
    if (tests.isEmpty()) {
      nextOnce(fired, next, new ArrayList<>(), value);
      return;
    }

    int[] count = {tests.size()};

    for (Validation test : tests) {
      test.run(runOptions, err -> panicOnce(fired, panic, err, value), err -> {
        if (err != null) {
          if (err instanceof List<?> list) {
            for (Object error : list) {
              nestedErrors.add((ValidationError) error);
            }
          } else {
            nestedErrors.add((ValidationError) err);
          }
        }
        if (--count[0] <= 0) {
          nextOnce(fired, next, nestedErrors, value);
        }
      });
    }
  }

  private static void panicOnce(boolean[] fired, Types.SchemaPanic panic, Object error, Object value) {
    if (fired[0]) {
      return;
    }
    fired[0] = true;
    panic.panic(error, value);
  }

  private static void nextOnce(boolean[] fired, BiConsumer<List<ValidationError>, Object> next,
      List<ValidationError> errors, Object value) {
    if (fired[0]) {
      return;
    }
    fired[0] = true;
    next.accept(errors, value);
  }

  /**
   * The test a nested schema runs as: the member of the parent it validates, with the path and the strict
   * mode the nested validation requires.
   */
  public Validation asNestedTest(Object key, Double index, Object parent, Object parentPath, Object originalParent,
      Types.InternalOptions options) {
    Object k = key == Undefined.VALUE || key == null ? index : key;
    if (k == null || k == Undefined.VALUE) {
      throw JsThrow.typeError("Must include `key` or `index` for nested validations");
    }
    boolean isIndex = k instanceof Double;
    Object value = Js.getMember(parent, Js.toString(k));

    Types.InternalOptions testOptions =
        (options == null ? new Types.InternalOptions() : options).copy();
    testOptions.strict = Boolean.TRUE;
    testOptions.parent = parent;
    testOptions.value = value;
    testOptions.valueSet = true;
    testOptions.originalValue = Js.getMember(originalParent, Js.toString(k));
    testOptions.key = Undefined.VALUE;
    if (isIndex) {
      testOptions.index = k;
    } else {
      testOptions.key = k;
    }
    String parentPathString = Js.truthy(parentPath) ? Strings.jsToString(parentPath) : "";
    String kString = Js.toString(k);
    if (isIndex || kString.contains(".")) {
      testOptions.path = parentPathString + "[" + (isIndex ? kString : "\"" + kString + "\"") + "]";
    } else {
      testOptions.path = (parentPathString.isEmpty() ? "" : parentPathString + ".") + key;
    }

    Schema schema = this;
    return Validation.ofRunner((runOptions, panic, next) -> schema.resolve(testOptions).validateInternal(value,
        testOptions, (error, atValue) -> panic.panic(error),
        (errors, validated) -> next.next(errors.isEmpty() ? null : errors)));
  }

  /** validate: the value validated, rejecting with the validation error of the failed tests. */
  public JsPromise validate(Object value, Types.InternalOptions options) {
    Types.InternalOptions resolveOptions = options == null ? new Types.InternalOptions() : options.copy();
    resolveOptions.value = value;
    resolveOptions.valueSet = true;
    Schema schema = resolve(resolveOptions);
    boolean disableStackTrace = options == null || options.disableStackTrace == Undefined.VALUE
        ? schema.spec.flag("disableStackTrace")
        : Js.truthy(options.disableStackTrace);

    Types.InternalOptions opts = options == null ? new Types.InternalOptions() : options;
    return JsPromise.create(EventLoop.global(), promise -> {
      schema.validateInternal(value, opts, (error, parsed) -> {
        if (ValidationError.isError(error)) {
          ((ValidationError) error).setValue(parsed);
        }
        promise.reject(error);
      }, (errors, validated) -> {
        if (!errors.isEmpty()) {
          promise.reject(new ValidationError(errors, validated, Undefined.VALUE, Undefined.VALUE,
              disableStackTrace ? Boolean.TRUE : Boolean.FALSE));
        } else {
          promise.resolve(validated);
        }
      });
    });
  }

  /** validateSync: the value validated in one pass, throwing the validation error of the failed tests. */
  public Object validateSync(Object value, Types.InternalOptions options) {
    Types.InternalOptions resolveOptions = options == null ? new Types.InternalOptions() : options.copy();
    resolveOptions.value = value;
    resolveOptions.valueSet = true;
    Schema schema = resolve(resolveOptions);
    boolean disableStackTrace = options == null || options.disableStackTrace == Undefined.VALUE
        ? schema.spec.flag("disableStackTrace")
        : Js.truthy(options.disableStackTrace);

    Object[] result = {null};
    Types.InternalOptions syncOptions = options == null ? new Types.InternalOptions() : options.copy();
    syncOptions.sync = true;
    schema.validateInternal(value, syncOptions, (error, parsed) -> {
      if (ValidationError.isError(error)) {
        ((ValidationError) error).setValue(parsed);
      }
      throw JsThrow.of(error);
    }, (errors, validated) -> {
      if (!errors.isEmpty()) {
        throw JsThrow.of(new ValidationError(errors, value, Undefined.VALUE, Undefined.VALUE,
            disableStackTrace ? Boolean.TRUE : Boolean.FALSE));
      }
      result[0] = validated;
    });

    return result[0];
  }

  /** validateAt: the member the path points into, validated. */
  @Override
  public JsPromise validateAt(String path, Object value, Types.InternalOptions options) {
    return (JsPromise) validateAt("validate", path, value, options);
  }

  /** validateSyncAt: the member the path points into, validated in one pass. */
  @Override
  public Object validateSyncAt(String path, Object value, Types.InternalOptions options) {
    return validateAt("validateSync", path, value, options);
  }

  /**
   * The validate call of the *At methods: the schema the walk stops at, validating the member of the parent
   * the walk read, as the original's prototype methods do.
   */
  private Object validateAt(String method, String path, Object value, Types.InternalOptions options) {
    Reach.In in = Reach.getIn(this, path, value,
        options == null || options.context == Undefined.VALUE ? Undefined.VALUE : options.context);
    Object schema = in.schema();
    // `schema[method](...)`: the call site's source text names the member access, not the method
    if (!(schema instanceof Ischema)) {
      throw JsThrow.notAFunction("schema[method]");
    }
    Types.InternalOptions opts = options == null ? new Types.InternalOptions() : options.copy();
    opts.parent = in.parent();
    opts.path = path;
    Object member = Js.truthy(in.parent())
        ? Js.getMember(in.parent(), in.parentPath())
        : in.parent();
    if (method.equals("validateSync")) {
      return ((Ischema) schema).validateSync(member, opts);
    }
    return ((Ischema) schema).validate(member, opts);
  }

  /** isValid: whether the value validates, with validation errors answered as false. */
  public JsPromise isValid(Object value, Types.InternalOptions options) {
    return validate(value, options).then(v -> Boolean.TRUE, err -> {
      if (ValidationError.isError(err)) {
        return Boolean.FALSE;
      }
      throw new JsThrow(err);
    });
  }

  /** isValidSync: whether the value validates in one pass. */
  public boolean isValidSync(Object value, Types.InternalOptions options) {
    try {
      validateSync(value, options);
      return true;
    } catch (JsThrow e) {
      if (ValidationError.isError(e.value())) {
        return false;
      }
      throw e;
    }
  }

  /** The schema's standard-schema properties, as the standardValidate operation reads them. */
  public JsObject standardProps() {
    Schema schema = this;
    JsObject standard = new JsObject();
    standard.set("version", 1.0);
    standard.set("vendor", "yup");
    standard.set("validate", (JsFunction) (self, args) -> {
      Object value = args.get(0);
      return validate(value, withAbortEarly(false)).then(result -> {
        JsObject out = new JsObject();
        out.set("value", result);
        return out;
      }, err -> {
        if (err instanceof ValidationError) {
          JsObject out = new JsObject();
          out.set("issues", StandardSchema.issuesFromValidationError((ValidationError) err, null));
          return out;
        }
        throw new JsThrow(err);
      });
    });
    return standard;
  }

  private static Types.InternalOptions withAbortEarly(boolean abortEarly) {
    Types.InternalOptions options = new Types.InternalOptions();
    options.abortEarly = abortEarly ? Boolean.TRUE : Boolean.FALSE;
    return options;
  }

  /** The schema's own members, as the runtime reads them. */
  @Override
  public List<String> keys() {
    // The own members in the order the original's class fields define them; __isYupSchema__ is on the prototype.
    List<String> keys = new ArrayList<>();
    keys.add("type");
    keys.add("deps");
    keys.add("tests");
    keys.add("transforms");
    keys.add("conditions");
    keys.add("_mutate");
    keys.add("internalTests");
    keys.add("_whitelist");
    keys.add("_blacklist");
    keys.add("exclusiveTests");
    keys.add("_typeCheck");
    keys.add("spec");
    return keys;
  }

  @Override
  public Object own(String key) {
    return switch (key) {
      case "type" -> type;
      case "deps" -> toJsArray(deps.toArray());
      case "tests" -> toJsArray(tests.toArray());
      case "transforms" -> toJsArray(transforms.toArray());
      case "conditions" -> toJsArray(conditions.toArray());
      case "_mutate" -> mutating ? Boolean.TRUE : Undefined.VALUE;
      case "internalTests" -> internalTests;
      case "_whitelist" -> whitelist;
      case "_blacklist" -> blacklist;
      case "exclusiveTests" -> exclusiveTests;
      case "_typeCheck" -> typeCheck;
      case "spec" -> spec;
      default -> Undefined.VALUE;
    };
  }

  /** The type check of the schema, which the internal tests and the cast use. */
  public boolean typeCheck(Object value) {
    return typeCheck.test(this, value);
  }

  @Override
  public String toString() {
    return "[object Object]";
  }
}
