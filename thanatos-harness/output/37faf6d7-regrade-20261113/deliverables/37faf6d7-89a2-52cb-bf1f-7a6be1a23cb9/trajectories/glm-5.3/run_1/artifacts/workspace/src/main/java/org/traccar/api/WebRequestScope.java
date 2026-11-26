/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.api;

import com.google.inject.Key;
import com.google.inject.Provider;
import com.google.inject.Scope;

import java.util.HashMap;
import java.util.Map;

/**
 * Request scope of the API: bindings annotated with {@link RequestScoped} are resolved once
 * per request and cached on the thread that serves it. The routing layer opens the scope
 * before a request is handled and closes it afterwards. The scope nests, so a handler that
 * serves the API in process runs inside the scope of the request that caused it.
 */
public final class WebRequestScope implements Scope {

    private final ThreadLocal<Map<Key<?>, Object>> instances = new ThreadLocal<>();
    private final ThreadLocal<int[]> depth = new ThreadLocal<>();

    public void open() {
        int[] counter = depth.get();
        if (counter == null) {
            counter = new int[1];
            depth.set(counter);
            instances.set(new HashMap<>());
        }
        counter[0]++;
    }

    public void close() {
        int[] counter = depth.get();
        if (counter == null || --counter[0] > 0) {
            return;
        }
        depth.remove();
        instances.remove();
    }

    @Override
    @SuppressWarnings("unchecked")
    public <T> Provider<T> scope(Key<T> key, Provider<T> unscoped) {
        return () -> {
            Map<Key<?>, Object> cached = instances.get();
            if (cached == null) {
                throw new IllegalStateException(
                        "Request scoped binding accessed outside of a request: " + key);
            }
            Object instance = cached.get(key);
            if (instance == null) {
                instance = unscoped.get();
                cached.put(key, instance);
            }
            return (T) instance;
        };
    }

    @Override
    public String toString() {
        return "WebRequestScope";
    }

}
