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

import io.helidon.http.HeaderNames;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.web.WebErrorPage;
import org.traccar.web.WebRequest;
import org.traccar.web.WebSessionManager;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.OutputStream;

/**
 * Serves the API: turns a server request into a {@link WebRequest}, lets the dispatcher produce the answer and writes
 * it. Answers up to the buffer size get a content length, longer ones are chunked.
 */
@Singleton
public class ApiService implements Handler {

    private static final Logger LOGGER = LoggerFactory.getLogger(ApiService.class);

    private static final int BUFFER_SIZE = 8192;

    private final ApiDispatcher dispatcher;
    private final ResourceErrorHandler errorHandler;
    private final CorsResponseFilter corsFilter;
    private final WebSessionManager sessionManager;
    private final ApiEntityWriter entityWriter;

    @Inject
    public ApiService(
            ApiDispatcher dispatcher, ResourceErrorHandler errorHandler, CorsResponseFilter corsFilter,
            WebSessionManager sessionManager, ApiEntityWriter entityWriter) {
        this.dispatcher = dispatcher;
        this.errorHandler = errorHandler;
        this.corsFilter = corsFilter;
        this.sessionManager = sessionManager;
        this.entityWriter = entityWriter;
    }

    @Override
    public void handle(ServerRequest serverRequest, ServerResponse serverResponse) {
        WebRequest request = new WebRequest(serverRequest, sessionManager);
        ApiResult result = dispatcher.dispatch(request);
        write(serverRequest, serverResponse, request, result, true);
    }

    private void write(
            ServerRequest serverRequest, ServerResponse serverResponse,
            WebRequest request, ApiResult result, boolean recover) {

        ApiResponse response = result.response();
        corsFilter.filter(request, response);
        String contentType = response.getContentType() != null ? response.getContentType() : result.contentType();

        Runnable commit = () -> {
            serverResponse.status(response.getStatus());
            if (request.isSessionCookieRequired()) {
                serverResponse.header(HeaderNames.SET_COOKIE, sessionCookie(request));
                serverResponse.header(HeaderNames.EXPIRES, "Thu, 01 Jan 1970 00:00:00 GMT");
            }
            if (response.getEntity() != null && contentType != null) {
                serverResponse.header(HeaderNames.CONTENT_TYPE, contentType);
            }
            response.getHeaders().forEach(serverResponse::header);
        };

        request.saveSession();

        if (response.getEntity() == null) {
            if (response.getStatus() >= 400) {
                commit.run();
                WebErrorPage.send(serverRequest, serverResponse, response.getStatus());
            } else {
                commit.run();
                serverResponse.send();
            }
            return;
        }

        BufferedBody body = new BufferedBody(serverResponse, commit);
        try {
            entityWriter.write(body, response.getEntity());
            body.finish();
        } catch (Exception e) {
            if (body.isCommitted()) {
                LOGGER.warn("Failed to write response", e);
            } else if (recover) {
                write(serverRequest, serverResponse, request,
                        new ApiResult(errorHandler.toResponse(e), ApiMediaTypes.TEXT), false);
            } else {
                LOGGER.warn("Failed to write error response", e);
            }
        }
    }

    private String sessionCookie(WebRequest request) {
        StringBuilder cookie = new StringBuilder("JSESSIONID=" + request.getSession(true).getId() + "; Path=/");
        if (sessionManager.getSessionTimeout() > 0) {
            cookie.append("; Max-Age=").append(sessionManager.getSessionTimeout());
        }
        cookie.append(sessionManager.getCookieAttributes());
        return cookie.toString();
    }

    /**
     * Collects the answer in memory and only switches to a chunked body once it does not fit the buffer.
     */
    private static final class BufferedBody extends OutputStream {

        private final ServerResponse response;
        private final Runnable commit;

        private ByteArrayOutputStream buffer = new ByteArrayOutputStream();
        private OutputStream stream;

        private BufferedBody(ServerResponse response, Runnable commit) {
            this.response = response;
            this.commit = commit;
        }

        private boolean isCommitted() {
            return stream != null;
        }

        @Override
        public void write(int value) throws IOException {
            write(new byte[] {(byte) value}, 0, 1);
        }

        @Override
        public void write(byte[] bytes, int offset, int length) throws IOException {
            if (stream == null) {
                if (buffer.size() + length <= BUFFER_SIZE) {
                    buffer.write(bytes, offset, length);
                    return;
                }
                commit.run();
                stream = response.outputStream();
                buffer.writeTo(stream);
                buffer = null;
            }
            stream.write(bytes, offset, length);
        }

        private void finish() throws IOException {
            if (stream != null) {
                stream.close();
            } else {
                commit.run();
                response.send(buffer.toByteArray());
            }
        }

    }

}
