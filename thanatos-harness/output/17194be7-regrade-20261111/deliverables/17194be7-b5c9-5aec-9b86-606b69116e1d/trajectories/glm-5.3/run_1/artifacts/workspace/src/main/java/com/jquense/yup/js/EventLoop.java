// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;

/**
 * The JavaScript job queues. Microtasks (promise reactions) run to exhaustion before the next immediate, as the
 * ECMAScript job order prescribes; a run ends when no job is left, which is when Node.js would exit.
 */
public final class EventLoop {
  /** The runtime's one job queue, as Node.js has one. */
  private static final EventLoop GLOBAL = new EventLoop();

  /** The global loop, on which the library's promise jobs run. */
  public static EventLoop global() {
    return GLOBAL;
  }

  private final ArrayDeque<Runnable> microtasks = new ArrayDeque<>();
  private final ArrayDeque<Runnable> immediates = new ArrayDeque<>();

  /** Enqueues a microtask job, the equivalent of queuing a promise reaction. */
  public void enqueueMicrotask(Runnable job) {
    microtasks.add(job);
  }

  /** Enqueues an immediate job, the equivalent of setImmediate. */
  public void enqueueImmediate(Runnable job) {
    immediates.add(job);
  }

  /** Runs every microtask that is queued now or becomes queued while running. */
  public void drainMicrotasks() {
    while (!microtasks.isEmpty()) {
      Runnable job = microtasks.poll();
      job.run();
    }
  }

  private void runOneImmediate() {
    List<Runnable> batch = new ArrayList<>(immediates);
    immediates.clear();
    for (Runnable job : batch) {
      job.run();
    }
    drainMicrotasks();
  }

  /**
   * Runs jobs until the tracked promise settles. When nothing is left to do, the run ends the same way Node.js
   * ends a program whose work is done while a promise is still pending: {@code null}.
   */
  public Object run(JsPromise promise) {
    while (true) {
      drainMicrotasks();
      if (promise.isSettled()) {
        return promise;
      }
      if (!immediates.isEmpty()) {
        runOneImmediate();
        continue;
      }
      return null;
    }
  }

  /** A promise that is settled by jobs on this loop. */
  public JsPromise newPromise() {
    return new JsPromise(this);
  }

  /** A helper for jobs that resolve or reject a promise. */
  public void whenSettled(JsPromise promise, Consumer<JsPromise> reaction) {
    if (promise.isSettled()) {
      reaction.accept(promise);
    } else {
      promise.addReaction(reaction);
    }
  }
}
