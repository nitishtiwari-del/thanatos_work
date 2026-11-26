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

import org.traccar.config.Config;
import org.traccar.config.Keys;

import jakarta.inject.Inject;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.util.concurrent.CompletionException;
import java.util.concurrent.ExecutionException;

/**
 * Maps every exception raised while a request is served to the response the original API
 * returned: the status of the failure for API errors, bad request for everything else,
 * with the stack trace of the failure as the response body.
 */
public class ResourceErrorHandler {

    private final boolean showStackTraces;

    @Inject
    public ResourceErrorHandler(Config config) {
        showStackTraces = config.getBoolean(Keys.WEB_SHOW_STACK_TRACES);
    }

    private static boolean isConcurrencyWrapper(Throwable throwable) {
        return throwable instanceof CompletionException || throwable instanceof ExecutionException;
    }

    public ResourceResponse toResponse(Throwable exception) {
        Throwable throwable = exception;
        while (isConcurrencyWrapper(throwable) && throwable.getCause() != null) {
            throwable = throwable.getCause();
        }

        String message;
        if (showStackTraces) {
            StringWriter stringWriter = new StringWriter();
            PrintWriter printWriter = new PrintWriter(stringWriter);
            throwable.printStackTrace(printWriter);
            message = stringWriter.toString();
        } else {
            message = throwable.getMessage();
        }

        if (throwable instanceof ApiException apiException) {
            ResourceResponse response = ResourceResponse.status(apiException.status());
            response.headers().putAll(apiException.headers());
            return response.entity(message);
        } else {
            return ResourceResponse.status(400).entity(message);
        }
    }

}
