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

import io.helidon.http.Method;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

/**
 * Explicit route table of the API. Resources add their routes while they are registered, relative to the path of the
 * resource and with its media types as defaults.
 */
public final class ApiRoutes {

    public static final String PREFIX = "/api";

    private final List<ApiRoute> routes = new ArrayList<>();

    private String base = "";
    private String baseConsumes;
    private String baseProduces;

    public void register(ApiResource resource) {
        base = resource.path();
        baseConsumes = resource.consumes();
        baseProduces = resource.produces();
        resource.routes(this);
    }

    public List<ApiRoute> getRoutes() {
        return routes.stream().sorted(Comparator.comparing(ApiRoute::path)).toList();
    }

    public Builder get(String path) {
        return new Builder(Method.GET.text(), path);
    }

    public Builder post(String path) {
        return new Builder(Method.POST.text(), path);
    }

    public Builder put(String path) {
        return new Builder(Method.PUT.text(), path);
    }

    public Builder delete(String path) {
        return new Builder(Method.DELETE.text(), path);
    }

    public final class Builder {

        private final String method;
        private final String path;

        private String consumes = baseConsumes;
        private String produces = baseProduces;
        private boolean permitAll;

        private Builder(String method, String path) {
            this.method = method;
            this.path = path;
        }

        public Builder consumes(String value) {
            consumes = value;
            return this;
        }

        public Builder produces(String value) {
            produces = value;
            return this;
        }

        public Builder permitAll() {
            permitAll = true;
            return this;
        }

        public void handler(ApiHandler handler) {
            String full = PREFIX + "/" + (path.isEmpty() ? base : base + "/" + path);
            routes.add(new ApiRoute(method, new ApiPath(full), consumes, produces, permitAll, handler));
        }

    }

}
