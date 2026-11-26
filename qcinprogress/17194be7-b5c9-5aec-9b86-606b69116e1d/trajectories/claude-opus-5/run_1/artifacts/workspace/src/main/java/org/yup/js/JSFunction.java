/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

/** A callable JavaScript value. */
public abstract class JSFunction {
  private String name;

  protected JSFunction(String name) {
    this.name = name;
  }

  /** Calls the function; missing arguments read as {@code undefined}. */
  public abstract Object call(Object thisArg, Object... args);

  public final Object callWith(Object thisArg, java.util.List<Object> args) {
    return call(thisArg, args.toArray());
  }

  public final String name() {
    return name;
  }

  /** {@code Object.defineProperty(fn, 'name', { value })}. */
  public final void rename(String name) {
    this.name = name;
  }

  /** The argument at an index, {@code undefined} when it was not passed. */
  public static Object arg(Object[] args, int index) {
    return index < args.length ? args[index] : JSUndefined.VALUE;
  }

  /** Creates a function from a lambda. */
  public static JSFunction of(String name, Body body) {
    return new JSFunction(name) {
      @Override
      public Object call(Object thisArg, Object... args) {
        return body.call(thisArg, args);
      }
    };
  }

  /** The body of a function made with {@link #of}. */
  public interface Body {
    Object call(Object thisArg, Object[] args);
  }
}
