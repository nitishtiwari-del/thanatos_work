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

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * HTTP session state. Mirrors the session semantics of the original servlet container:
 * attribute map plus bookkeeping timestamps, persistable in the same format the original
 * used, so sessions survive restarts.
 */
public class WebSession {

    public static final String COOKIE_NAME = "JSESSIONID";

    private final String id;
    private final Map<String, Object> attributes = new ConcurrentHashMap<>();

    private long creationTime;
    private long lastAccessedTime;
    private long lastSavedTime;
    private long cookieTime;
    private long expiryTime;
    private long maxInterval;
    private boolean newSession;

    public WebSession(String id, long creationTime, long maxInterval) {
        this.id = id;
        this.creationTime = creationTime;
        this.lastAccessedTime = creationTime;
        this.cookieTime = creationTime;
        this.maxInterval = maxInterval;
        this.expiryTime = creationTime + maxInterval;
        this.newSession = true;
    }

    public boolean isNew() {
        return newSession;
    }

    public void setNewSession(boolean newSession) {
        this.newSession = newSession;
    }

    public String getId() {
        return id;
    }

    public long getCreationTime() {
        return creationTime;
    }

    public void setCreationTime(long creationTime) {
        this.creationTime = creationTime;
    }

    public long getLastAccessedTime() {
        return lastAccessedTime;
    }

    public void setLastAccessedTime(long lastAccessedTime) {
        this.lastAccessedTime = lastAccessedTime;
    }

    public long getLastSavedTime() {
        return lastSavedTime;
    }

    public void setLastSavedTime(long lastSavedTime) {
        this.lastSavedTime = lastSavedTime;
    }

    public long getCookieTime() {
        return cookieTime;
    }

    public void setCookieTime(long cookieTime) {
        this.cookieTime = cookieTime;
    }

    public long getExpiryTime() {
        return expiryTime;
    }

    public void setExpiryTime(long expiryTime) {
        this.expiryTime = expiryTime;
    }

    public long getMaxInterval() {
        return maxInterval;
    }

    public void setMaxInterval(long maxInterval) {
        this.maxInterval = maxInterval;
    }

    public Object getAttribute(String name) {
        return attributes.get(name);
    }

    public void setAttribute(String name, Object value) {
        if (value != null) {
            attributes.put(name, value);
        } else {
            attributes.remove(name);
        }
    }

    public void removeAttribute(String name) {
        attributes.remove(name);
    }

    public Map<String, Object> getAttributes() {
        return attributes;
    }

    public boolean isExpired(long now) {
        return expiryTime > 0 && now >= expiryTime;
    }

}
