/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.apache.tika.server.core.web;

import java.util.Collections;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/**
 * One resource of the server: the instance that answers the requests, the path
 * template that it answers on and the methods that it answers with. A resource
 * inherits the path of the class it extends, so that a resource that
 * specializes another one serves on the same paths.
 */
public final class TikaRouteResource {

    private final Object instance;

    private final Class<?> serviceClass;

    private final TikaUriTemplate uriTemplate;

    private final List<TikaRouteMethod> methods;

    private final Set<String> allowedMethods;

    TikaRouteResource(Object instance, TikaUriTemplate uriTemplate, List<TikaRouteMethod> methods) {
        this.instance = instance;
        this.serviceClass = instance.getClass();
        this.uriTemplate = uriTemplate;
        this.methods = methods;
        Set<String> allowed = new HashSet<>();
        for (TikaRouteMethod method : methods) {
            allowed.add(method.getHttpMethod());
        }
        this.allowedMethods = Collections.unmodifiableSet(allowed);
    }

    /**
     * The instance that answers the requests.
     *
     * @return the instance, never {@code null}
     */
    public Object getInstance() {
        return instance;
    }

    /**
     * The class of the instance, as the logging of the routing names it.
     *
     * @return the class of the instance
     */
    public Class<?> getServiceClass() {
        return serviceClass;
    }

    /**
     * The path template that the resource answers on. A resource without a
     * path serves on the root path.
     *
     * @return the path template, never {@code null}
     */
    public TikaUriTemplate getUriTemplate() {
        return uriTemplate;
    }

    /**
     * The methods of the resource, in the order in which they were registered.
     *
     * @return the resource methods, never {@code null}
     */
    public List<TikaRouteMethod> getMethods() {
        return methods;
    }

    /**
     * The HTTP methods that the resource answers with, as the {@code Allow}
     * headers of the error responses list them.
     *
     * @return the HTTP methods, never {@code null}
     */
    public Set<String> getAllowedMethods() {
        return allowedMethods;
    }
}
