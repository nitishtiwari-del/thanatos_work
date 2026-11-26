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
package org.apache.tika.server.core;

import java.util.Arrays;
import java.util.List;

import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaTypes;
import org.apache.tika.server.core.web.TikaResourceComparator;
import org.apache.tika.server.core.web.TikaRouteMethod;
import org.apache.tika.server.core.web.TikaRouteRequest;
import org.apache.tika.server.core.web.TikaRouteResource;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/**
 * Resource comparator based to produce type.
 * In an ambiguous call, request handler will be chosen based on the type of data it returns.
 */
public class ProduceTypeResourceComparator implements TikaResourceComparator {

    /**
     * The prioritized media type list.
     * The lower in list (higher index value), the higher priority it has.
     * In case of no matching in this list, it will be treated as media type all.
     */
    public static final List<HttpMediaType> PRIORITIZED_MEDIA_LIST =
            Arrays.asList(HttpMediaType.parse("text/plain"), HttpMediaType.parse("application/json"),
                    HttpMediaType.parse("text/html"), HttpMediaType.parse("text/xml"));
    /**
     * The logger
     */
    private static final Logger LOG = LoggerFactory.getLogger(ProduceTypeResourceComparator.class);

    /**
     * Initiates the comparator.
     * Currently, no op.
     */
    public ProduceTypeResourceComparator() {
    }

    /**
     * Compares the class to handle.
     * Nothing is handled here, and this is handed over to default logic.
     *
     * @param first    the first resource
     * @param second   the second resource
     * @param request  the request to route
     * @return value based on chosen class. (Always 0 is returned)
     */
    @Override
    public int compare(TikaRouteResource first, TikaRouteResource second, TikaRouteRequest request) {
        return 0;
    }

    /**
     * Compares the method to handle.
     * Gets the maximum priority match for both handlers,
     * and chooses the handler that has the maximum priority match.
     *
     * @param first    the first resource handler
     * @param second   the second resource handler
     * @param request  the request to route
     * @return value based on chosen handler. Returns -1 if first, 1 if second and 0 if no decision.
     */
    @Override
    public int compare(TikaRouteMethod first, TikaRouteMethod second, TikaRouteRequest request) {
        // getting all message context data
        final List<HttpMediaType> acceptTypes = HttpMediaTypes.parse(request.getAccept());

        LOG.debug("Message Method : {}, ContentType : {}, Accept Types : {}", request.getHttpMethod(),
                request.getContentType(), acceptTypes);

        int result = compareProduceTypes(first, second, acceptTypes);

        String firstMethod = first.getName();
        String secondMethod = second.getName();

        if (result != 0) {
            String chosen = result == -1 ? firstMethod : secondMethod;
            LOG.debug("Between {} and {}, {} is chosen for handling the current request", firstMethod,
                    secondMethod, chosen);
        }

        return result;
    }

    /**
     * Compares the method to handle.
     * Gets the maximum priority match for both handlers,
     * and chooses the handler that has the maximum priority match.
     *
     * @param first       the first resource handler
     * @param second      the second resource handler
     * @param acceptTypes the list acceptable response mime type, for the message
     * @return value based on chosen handler. Returns -1 if first, 1 if second and 0 if no decision.
     */
    private int compareProduceTypes(TikaRouteMethod first, TikaRouteMethod second,
            final List<HttpMediaType> acceptTypes) {
        // getting matched produce type for both handlers.
        // this is required if a method can produce multiple types.
        List<HttpMediaType> firstMatched =
                HttpMediaTypes.acceptMatches(acceptTypes, first.getProduceTypes());
        List<HttpMediaType> secondMatched =
                HttpMediaTypes.acceptMatches(acceptTypes, second.getProduceTypes());

        // calculate the max priority for both handlers
        int firstPriority = firstMatched
                .stream()
                .mapToInt(PRIORITIZED_MEDIA_LIST::indexOf)
                .max()
                .getAsInt();
        int secondPriority = secondMatched
                .stream()
                .mapToInt(PRIORITIZED_MEDIA_LIST::indexOf)
                .max()
                .getAsInt();

        // final calculation
        return firstPriority == secondPriority ? 0 : (firstPriority > secondPriority ? -1 : 1);
    }

}
