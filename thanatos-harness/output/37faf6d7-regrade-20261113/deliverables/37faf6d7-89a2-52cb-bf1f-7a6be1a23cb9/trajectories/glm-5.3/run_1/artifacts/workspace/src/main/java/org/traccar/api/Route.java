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

import java.util.List;

/**
 * Single endpoint registered in the routing table. Combines an HTTP method and a path pattern
 * with the media types the endpoint consumes and produces, and the handler that serves it.
 * Routes that share a path and a method are ordered: the first one is preferred when the
 * client does not express a preference through the Accept header.
 */
public class Route {

    public interface ApiHandler {
        Object handle(ApiContext context) throws Exception;
    }

    private final String method;
    private final String pattern;
    private final List<String> consumes;
    private final List<String> produces;
    private final boolean permitAll;
    private final ApiHandler handler;

    public Route(
            String method, String pattern, List<String> consumes, List<String> produces,
            boolean permitAll, ApiHandler handler) {
        this.method = method;
        this.pattern = pattern;
        this.consumes = List.copyOf(consumes);
        this.produces = List.copyOf(produces);
        this.permitAll = permitAll;
        this.handler = handler;
    }

    public String method() {
        return method;
    }

    public String pattern() {
        return pattern;
    }

    public List<String> consumes() {
        return consumes;
    }

    public List<String> produces() {
        return produces;
    }

    public boolean permitAll() {
        return permitAll;
    }

    public ApiHandler handler() {
        return handler;
    }

    public boolean matchesPath(String path) {
        return PathMatcher.matches(pattern, path);
    }

    public PathMatcher.Result matchPath(String path) {
        return PathMatcher.match(pattern, path);
    }

}
