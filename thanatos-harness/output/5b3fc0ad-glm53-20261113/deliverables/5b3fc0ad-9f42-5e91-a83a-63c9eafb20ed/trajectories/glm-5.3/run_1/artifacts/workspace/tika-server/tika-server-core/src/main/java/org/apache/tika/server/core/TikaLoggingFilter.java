/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file distributed with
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

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/**
 * Logs the address that a request asks for, at the level that the deployment
 * asks for. The server keeps no record of the requests that it answers unless
 * the deployment asks it to.
 */
public class TikaLoggingFilter {

    private static final Logger LOG = LoggerFactory.getLogger(TikaLoggingFilter.class);

    private final boolean infoLevel;

    /**
     * Logs the requests at the level that the deployment asks for.
     *
     * @param infoLevel {@code true} to log at the info level, {@code false} for the debug level
     */
    public TikaLoggingFilter(boolean infoLevel) {
        this.infoLevel = infoLevel;
    }

    /**
     * Logs the address that a request asks for.
     *
     * @param requestUri the address that the request asks for
     */
    public void log(String requestUri) {
        if (infoLevel) {
            LOG.info("Request URI: {}", requestUri);
        } else {
            LOG.debug("Request URI: {}", requestUri);
        }
    }
}
