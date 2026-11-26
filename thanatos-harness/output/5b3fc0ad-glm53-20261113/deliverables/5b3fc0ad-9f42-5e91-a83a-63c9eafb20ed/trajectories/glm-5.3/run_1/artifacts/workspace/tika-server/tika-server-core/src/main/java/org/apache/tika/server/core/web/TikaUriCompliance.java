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
package org.apache.tika.server.core.web;

import java.util.EnumSet;

import org.eclipse.jetty.http.UriCompliance;

/**
 * The URI rules that the web server reads the paths of the requests with. The
 * server routes the path of a request as the request wrote it: the encoded
 * characters of a path stay the way the request wrote them, so that a path
 * that names a value of the routing the way the request wrote it reaches the
 * same value whatever it encoded. Only the paths that the rules refuse reach
 * the client with the page of the web server ({@link TikaJettyErrorHandler}).
 * <p>
 * The rules read a path as a whole: an empty segment of a path and an encoded
 * dot segment could name a different path than the one the request wrote, and
 * an encoding that stands for a character of a text of a writing system
 * rather than for a character of a path makes no sense in one, so the rules
 * refuse them, and they refuse the encodings that no path is written with.
 * Every other path is a path of the routing, written the way the request
 * wrote it.
 */
public final class TikaUriCompliance {

    /**
     * The paths that the rules refuse: the ones with an empty segment or an
     * encoded dot segment, which could name a different path than the one the
     * request wrote, the ones with an encoding of a text of a writing system
     * in them, the ones with an encoding that no path is written with and the
     * ones with a part that the path of a request has no place for.
     */
    private static final UriCompliance COMPLIANCE = new UriCompliance("tika-server",
            EnumSet.complementOf(EnumSet.of(UriCompliance.Violation.AMBIGUOUS_PATH_SEGMENT,
                    UriCompliance.Violation.AMBIGUOUS_EMPTY_SEGMENT,
                    UriCompliance.Violation.UTF16_ENCODINGS,
                    UriCompliance.Violation.BAD_PERCENT_ENCODING,
                    UriCompliance.Violation.TRUNCATED_UTF8_ENCODING,
                    UriCompliance.Violation.USER_INFO)));

    private TikaUriCompliance() {
    }

    /**
     * The URI rules of the web server of a deployment.
     *
     * @return the URI rules that read the paths of the requests
     */
    public static UriCompliance compliance() {
        return COMPLIANCE;
    }
}
