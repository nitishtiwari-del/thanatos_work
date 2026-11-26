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

import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * Exception that maps directly to an HTTP error response, the counterpart of the exception
 * the original resource layer threw for unsupported requests. Carries the response status and
 * optional response headers; the error handler adds the response body.
 */
public class ApiException extends RuntimeException {

    private final int status;
    private final Map<String, String> headers;

    public ApiException(int status) {
        this(status, Collections.emptyMap());
    }

    public ApiException(int status, Map<String, String> headers) {
        super("HTTP " + status + " " + Reason.phrase(status));
        this.status = status;
        this.headers = new LinkedHashMap<>(headers);
    }

    public ApiException(int status, String headerName, String headerValue) {
        this(status, Map.of(headerName, headerValue));
    }

    public ApiException(int status, Throwable cause) {
        super("HTTP " + status + " " + Reason.phrase(status), cause);
        this.status = status;
        this.headers = new LinkedHashMap<>();
    }

    public int status() {
        return status;
    }

    public Map<String, String> headers() {
        return Collections.unmodifiableMap(headers);
    }

    /**
     * Reason phrases used by the responses this class produces.
     */
    public static final class Reason {

        private Reason() {
        }

        public static String phrase(int status) {
            return switch (status) {
                case 400 -> "Bad Request";
                case 401 -> "Unauthorized";
                case 403 -> "Forbidden";
                case 404 -> "Not Found";
                case 405 -> "Method Not Allowed";
                case 406 -> "Not Acceptable";
                case 409 -> "Conflict";
                case 413 -> "Payload Too Large";
                case 415 -> "Unsupported Media Type";
                case 500 -> "Internal Server Error";
                case 503 -> "Service Unavailable";
                default -> "Unknown Status";
            };
        }

    }

}
