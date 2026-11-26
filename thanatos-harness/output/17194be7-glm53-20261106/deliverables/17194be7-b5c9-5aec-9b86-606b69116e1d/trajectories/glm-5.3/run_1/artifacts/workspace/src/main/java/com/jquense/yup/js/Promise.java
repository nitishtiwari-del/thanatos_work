// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;

/**
 * A JavaScript promise. Reactions run as microtasks, in the order they were registered, exactly as
 * the runtime queues them: the command drains {@link Microtasks} after each request, and when the
 * queue runs dry with a promise still pending the process has no work left and exits.
 */
public final class Promise {
  private interface Reaction {
    void run();
  }

  private static final class Resolver {
    final Promise promise;
    boolean called;

    Resolver(Promise promise) {
      this.promise = promise;
    }

    void resolve(Object value) {
      if (called) return;
      called = true;
      promise.fulfill(value);
    }

    void reject(Object reason) {
      if (called) return;
      called = true;
      promise.doReject(reason);
    }
  }

  private enum State {
    PENDING,
    FULFILLED,
    REJECTED
  }

  /** A function of one argument that may throw a {@link JsThrow}. */
  public interface Handler {
    Object apply(Object value);
  }

  /** The executor of a new promise: it may settle the promise at any time. */
  public interface Executor {
    void execute(Handler resolve, Handler reject);
  }

  /** A named one-argument function, the bridge between the catalog and promise handlers. */
  public static final class Fn extends JsFunction {
    private final Handler handler;

    public Fn(String name, Handler handler) {
      super(name);
      this.handler = handler;
    }

    @Override
    public Object call(Object thisArg, Object[] args) {
      return handler.apply(args.length > 0 ? args[0] : null);
    }
  }

  private State state = State.PENDING;
  private Object value;
  private final List<Reaction> reactions = new ArrayList<>();

  public Promise() {}

  public Promise(Executor executor) {
    Resolver resolver = new Resolver(this);
    try {
      executor.execute(
          resolved -> {
            resolver.resolve(resolved);
            return null;
          },
          rejected -> {
            resolver.reject(rejected);
            return null;
          });
    } catch (RuntimeException | Error err) {
      resolver.reject(thrown(err));
    }
  }

  /** Promise.resolve(value). */
  public static Promise resolve(Object value) {
    if (value instanceof Promise) return (Promise) value;
    Promise promise = new Promise();
    promise.fulfill(value);
    return promise;
  }

  public static Promise reject(Object reason) {
    Promise promise = new Promise();
    promise.doReject(reason);
    return promise;
  }

  public boolean isPending() {
    return state == State.PENDING;
  }

  public boolean isFulfilled() {
    return state == State.FULFILLED;
  }

  public Object value() {
    return value;
  }

  private void fulfill(Object value) {
    if (state != State.PENDING) return;
    if (Js.isThenable(value)) {
      // The runtime adopts a thenable by calling its `then` in a microtask.
      Object thenable = value;
      Microtasks.enqueue(() -> {
        if (state != State.PENDING) return;
        Object then = Js.get(thenable, "then");
        if (!(then instanceof JsFunction)) {
          settle(State.FULFILLED, thenable);
          return;
        }
        Resolver resolver = new Resolver(this);
        try {
          ((JsFunction) then)
              .call(
                  thenable,
                  new Object[] {
                    new Fn(
                        "resolve",
                        resolved -> {
                          resolver.resolve(resolved);
                          return null;
                        }),
                    new Fn(
                        "reject",
                        rejected -> {
                          resolver.reject(rejected);
                          return null;
                        })
                  });
        } catch (RuntimeException | Error err) {
          resolver.reject(thrown(err));
        }
      });
      return;
    }
    settle(State.FULFILLED, value);
  }

  /**
   * The JavaScript value a Java exception stands for: the value a {@code JsThrow} carries, and the
   * exception itself for every other throw, as the runtime's own errors are.
   */
  private static Object thrown(Throwable err) {
    if (err instanceof JsThrow jsThrow) return jsThrow.value();
    return err;
  }

  private void doReject(Object reason) {
    if (state != State.PENDING) return;
    settle(State.REJECTED, reason);
  }

  private void settle(State newState, Object newValue) {
    if (state != State.PENDING) return;
    state = newState;
    value = newValue;
    for (Reaction reaction : reactions) Microtasks.enqueue(reaction::run);
    reactions.clear();
  }

  private void addReaction(Reaction reaction) {
    if (state != State.PENDING) {
      Microtasks.enqueue(reaction::run);
    } else {
      reactions.add(reaction);
    }
  }

  /** promise.then(onFulfilled, onRejected), with the runtime's adoption of thenables. */
  public Promise then(Handler onFulfilled, Handler onRejected) {
    Promise target = new Promise();
    addReaction(() -> {
      boolean fulfilled = state == State.FULFILLED;
      Handler handler = fulfilled ? onFulfilled : onRejected;
      if (handler == null) {
        target.settleFrom(state, value);
        return;
      }
      Object result;
      try {
        result = handler.apply(value);
      } catch (RuntimeException | Error err) {
        target.doReject(thrown(err));
        return;
      }
      target.fulfill(result);
    });
    return target;
  }

  private void settleFrom(State from, Object fromValue) {
    if (from == State.FULFILLED) settle(State.FULFILLED, fromValue);
    else settle(State.REJECTED, fromValue);
  }
}
