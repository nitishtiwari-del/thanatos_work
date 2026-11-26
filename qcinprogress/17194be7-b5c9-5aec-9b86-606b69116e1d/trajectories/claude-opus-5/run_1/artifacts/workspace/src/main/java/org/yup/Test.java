/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;

/** One check a schema runs, with the configuration it was made from. */
public final class Test {
  /** Reports an error that ends the validation. */
  public interface Panic {
    void call(Object error);
  }

  /** Reports the outcome of a test: null, one error, or a list of them. */
  public interface Next {
    void call(Object errorOrErrors);
  }

  /** What a test is given to work with. */
  public static final class Args {
    public final Object value;
    public final Object path;
    public final Options options;
    public final Object originalValue;
    public final Schema schema;

    public Args(Object value, Object path, Options options, Object originalValue, Schema schema) {
      this.value = value;
      this.path = path;
      this.options = options;
      this.originalValue = originalValue;
      this.schema = schema;
    }
  }

  /** The body of a test. */
  public interface Runner {
    void run(Args args, Panic panic, Next next);
  }

  private final TestConfig config;
  private final Runner runner;

  private Test(TestConfig config, Runner runner) {
    this.config = config;
    this.runner = runner;
  }

  public static Test of(TestConfig config, Runner runner) {
    return new Test(config, runner);
  }

  /** A nested validation, which has no configuration of its own. */
  public static Test nested(Runner runner) {
    return new Test(null, runner);
  }

  /** {@code test.OPTIONS}. */
  public TestConfig options() {
    return config;
  }

  public void run(Args args, Panic panic, Next next) {
    runner.run(args, panic, next);
  }

  /** The test as the value it is in JavaScript: a function with its configuration attached. */
  public org.yup.js.JSFunction asFunction() {
    return org.yup.js.JSFunction.of("validate", (self, args) -> JSUndefined.VALUE);
  }

  /** The configuration a test was made from: {@code { name, message, test, params, ... }}. */
  public static final class TestConfig {
    /** The configuration object itself, which a caller of {@code test()} may have written. */
    private final Object raw;

    public TestConfig(Object raw) {
      this.raw = raw;
    }

    public static TestConfig of(Object... keyValues) {
      JSObject object = new JSObject();
      for (int i = 0; i < keyValues.length; i += 2) {
        object.put((String) keyValues[i], keyValues[i + 1]);
      }
      return new TestConfig(object);
    }

    public Object raw() {
      return raw;
    }

    public Object name() {
      return JS.get(raw, "name");
    }

    public Object message() {
      return JS.get(raw, "message");
    }

    public Object test() {
      return JS.get(raw, "test");
    }

    public Object params() {
      return JS.get(raw, "params");
    }

    public boolean exclusive() {
      return JS.truthy(JS.get(raw, "exclusive"));
    }

    public boolean skipAbsent() {
      return JS.truthy(JS.get(raw, "skipAbsent"));
    }

    /** The name as a property key, as the exclusive-test bookkeeping uses it. */
    public String nameKey() {
      Object name = name();
      return name == JSUndefined.VALUE ? "undefined" : JS.toStr(name);
    }
  }
}
