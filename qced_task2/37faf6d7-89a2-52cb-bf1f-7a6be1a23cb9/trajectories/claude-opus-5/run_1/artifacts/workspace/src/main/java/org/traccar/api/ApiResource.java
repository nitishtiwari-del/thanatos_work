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

public interface ApiResource {

    /**
     * Path of the resource, relative to the API root.
     */
    String path();

    /**
     * Media type accepted by the routes of the resource unless a route overrides it.
     */
    default String consumes() {
        return ApiMediaTypes.JSON;
    }

    /**
     * Media type produced by the routes of the resource unless a route overrides it.
     */
    default String produces() {
        return ApiMediaTypes.JSON;
    }

    void routes(ApiRoutes routes);

}
