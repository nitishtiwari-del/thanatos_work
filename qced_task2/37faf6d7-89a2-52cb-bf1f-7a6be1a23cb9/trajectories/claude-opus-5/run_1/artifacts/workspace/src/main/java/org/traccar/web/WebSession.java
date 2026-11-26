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
package org.traccar.web;

import java.io.Serializable;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

public class WebSession {

    private final String id;
    private final Map<String, Serializable> attributes;

    private volatile long lastAccess;

    public WebSession(String id, Map<String, Serializable> attributes, long lastAccess) {
        this.id = id;
        this.attributes = new ConcurrentHashMap<>(attributes);
        this.lastAccess = lastAccess;
    }

    public String getId() {
        return id;
    }

    public Map<String, Serializable> getAttributes() {
        return attributes;
    }

    public long getLastAccess() {
        return lastAccess;
    }

    public void setLastAccess(long lastAccess) {
        this.lastAccess = lastAccess;
    }

    public Serializable getAttribute(String name) {
        return attributes.get(name);
    }

    public void setAttribute(String name, Serializable value) {
        attributes.put(name, value);
    }

    public void removeAttribute(String name) {
        attributes.remove(name);
    }

}
