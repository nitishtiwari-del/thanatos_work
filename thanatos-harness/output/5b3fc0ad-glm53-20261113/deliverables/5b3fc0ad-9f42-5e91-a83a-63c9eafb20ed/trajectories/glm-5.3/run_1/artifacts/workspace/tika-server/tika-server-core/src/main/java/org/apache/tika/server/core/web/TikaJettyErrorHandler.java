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

import java.io.IOException;
import java.util.Set;

import org.eclipse.jetty.http.HttpHeader;
import org.eclipse.jetty.http.HttpStatus;
import org.eclipse.jetty.server.Request;
import org.eclipse.jetty.server.Response;
import org.eclipse.jetty.server.handler.ErrorHandler;
import org.eclipse.jetty.util.BufferUtil;
import org.eclipse.jetty.util.Callback;

/**
 * The page that the web server answers a request it cannot even read with. A
 * request whose path or request line the web server refuses never reaches the
 * routing of the server, so the web server answers it on its own: with the
 * status that the web server chose for it and with a page that names the
 * status and the reason of the refusal, the same page whatever the request
 * asked the answer to be written as.
 * <p>
 * The reasons that the web server reports for the paths it refuses are the
 * reasons of its own URI rules. The URI rules that the server runs with
 * ({@link TikaUriCompliance}) let every path through that they did when the
 * server was written for, and the reasons that those paths were refused with
 * are the ones that the rules knew then: the few paths that the rules of the
 * web server refuse for reasons that those rules did not know are answered
 * with the reason of the status alone.
 */
public class TikaJettyErrorHandler extends ErrorHandler {

    private static final String CONTENT_TYPE = "text/html;charset=iso-8859-1";

    /**
     * The reasons that the URI rules of the web server report for the paths
     * that they refuse for reasons that the URI rules of the server did not
     * know when it was written for, answered with the reason of the status
     * instead.
     */
    private static final Set<String> UNKNOWN_REASONS =
            Set.of("UTF-16 encoding", "Bad percent encoding", "Truncated UTF-8 encoding",
                    "Bad UTF-8 encoding", "Illegal path characters", "Suspicious path characters");

    public TikaJettyErrorHandler() {
        // the page is the whole answer to the request: nothing about it may be
        // cached, so it asks for no cache rule of its own
        setCacheControl(null);
    }

    /**
     * Writes the page of a request that the web server refused.
     *
     * @param request  the request that was refused
     * @param response the answer to write the page of
     * @param code     the status that the web server chose for the request
     * @param message  the reason that the web server chose for the status
     * @param cause    the failure behind the status, {@code null} when the
     *                 request was only refused
     * @param callback the callback to complete when the page is written
     * @throws IOException when the page cannot be written
     */
    @Override
    protected void generateResponse(Request request, Response response, int code, String message,
            Throwable cause, Callback callback) throws IOException {
        String reason = UNKNOWN_REASONS.contains(message) ? null : message;
        if (reason == null) {
            reason = HttpStatus.getMessage(code);
        }
        if (HttpStatus.hasNoBody(code)) {
            callback.succeeded();
            return;
        }
        response.getHeaders().put(HttpHeader.CONTENT_TYPE, CONTENT_TYPE);
        response.write(true,
                BufferUtil.toBuffer("<h1>Bad Message " + code + "</h1><pre>reason: " + reason + "</pre>"),
                callback);
    }
}
