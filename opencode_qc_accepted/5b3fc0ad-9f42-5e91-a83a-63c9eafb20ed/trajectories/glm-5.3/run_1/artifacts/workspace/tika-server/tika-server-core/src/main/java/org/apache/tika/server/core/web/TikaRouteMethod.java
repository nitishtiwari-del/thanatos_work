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

import java.lang.reflect.Method;
import java.util.List;

/**
 * One method of a resource that answers requests: the HTTP method it answers,
 * the path template it answers on, and the media types it consumes and
 * produces. The instance holds what the routing needs when it decides which
 * method answers a request; the values that the path template read from the
 * request are held with the routing result.
 */
public final class TikaRouteMethod {

    private final Object instance;

    private final Class<?> serviceClass;

    private final Method method;

    private final String httpMethod;

    private final TikaUriTemplate uriTemplate;

    private final List<HttpMediaType> consumeTypes;

    private final List<HttpMediaType> produceTypes;

    TikaRouteMethod(Object instance, Class<?> serviceClass, Method method, String httpMethod,
            TikaUriTemplate uriTemplate, List<HttpMediaType> consumeTypes, List<HttpMediaType> produceTypes) {
        this.instance = instance;
        this.serviceClass = serviceClass;
        this.method = method;
        this.httpMethod = httpMethod;
        this.uriTemplate = uriTemplate;
        this.consumeTypes = consumeTypes;
        this.produceTypes = produceTypes;
    }

    /**
     * The resource that holds the method.
     *
     * @return the instance of the resource
     */
    public Object getInstance() {
        return instance;
    }

    /**
     * The class of the resource that holds the method.
     *
     * @return the class of the resource
     */
    public Class<?> getServiceClass() {
        return serviceClass;
    }

    /**
     * The method to invoke, its parameters bound to the request.
     *
     * @return the method
     */
    public Method getMethod() {
        return method;
    }

    /**
     * The HTTP method that this method answers, such as {@code PUT}.
     *
     * @return the HTTP method, never {@code null} for a resource method
     */
    public String getHttpMethod() {
        return httpMethod;
    }

    /**
     * The path template that the method answers on, relative to the path of
     * its resource.
     *
     * @return the path template, never {@code null}
     */
    public TikaUriTemplate getUriTemplate() {
        return uriTemplate;
    }

    /**
     * The media types that the request body may carry. A method that declares
     * none consumes any media type.
     *
     * @return the consumed media types, never {@code null}
     */
    public List<HttpMediaType> getConsumeTypes() {
        return consumeTypes;
    }

    /**
     * The media types that the response may carry. A method that declares none
     * produces any media type.
     *
     * @return the produced media types, never {@code null}
     */
    public List<HttpMediaType> getProduceTypes() {
        return produceTypes;
    }

    /**
     * The type name of the method, as the log of the routing names it.
     *
     * @return the name of the method
     */
    public String getName() {
        return serviceClass.getName() + "#" + method.getName();
    }
}
