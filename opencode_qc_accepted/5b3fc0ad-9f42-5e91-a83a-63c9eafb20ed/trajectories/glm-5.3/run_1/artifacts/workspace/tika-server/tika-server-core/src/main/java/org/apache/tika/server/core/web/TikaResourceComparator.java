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

/**
 * Chooses between the resources and between the methods that a request may
 * answer. The routing asks the comparator before it applies its own rules, so
 * that a deployment can prefer one resource or method over another when the
 * routing alone cannot decide. The comparator sees the request as the routing
 * sees it, and it is asked only between resources and methods that both match
 * the request.
 */
public interface TikaResourceComparator {

    /**
     * Chooses between two resources that match the request path.
     *
     * @param first the first resource
     * @param second the second resource
     * @param request the request to route
     * @return a negative number if the first resource answers the request, a positive
     *         number if the second one does, 0 to let the routing decide
     */
    int compare(TikaRouteResource first, TikaRouteResource second, TikaRouteRequest request);

    /**
     * Chooses between two methods that match the request.
     *
     * @param first the first method
     * @param second the second method
     * @param request the request to route
     * @return a negative number if the first method answers the request, a positive
     *         number if the second one does, 0 to let the routing decide
     */
    int compare(TikaRouteMethod first, TikaRouteMethod second, TikaRouteRequest request);
}
