package io.containerapps.javaruntime.workshop.micronaut;

import io.micronaut.context.annotation.Replaces;
import io.micronaut.http.HttpMethod;
import io.micronaut.http.MutableHttpResponse;
import io.micronaut.http.server.exceptions.response.ErrorContext;
import io.micronaut.http.server.exceptions.response.ErrorResponseProcessor;
import io.micronaut.http.server.exceptions.response.JsonErrorResponseBodyProvider;
import jakarta.inject.Singleton;

/**
 * Builds every error response of the application. The errors are always rendered as JSON, whatever
 * the media types the client accepts.
 */
@Singleton
@Replaces(ErrorResponseProcessor.class)
public class JsonErrorResponses implements ErrorResponseProcessor<Object> {

    private final JsonErrorResponseBodyProvider<?> jsonBodyProvider;

    public JsonErrorResponses(JsonErrorResponseBodyProvider<?> jsonBodyProvider) {
        this.jsonBodyProvider = jsonBodyProvider;
    }

    @Override
    @SuppressWarnings("unchecked")
    public MutableHttpResponse<Object> processResponse(ErrorContext errorContext, MutableHttpResponse<?> response) {
        if (errorContext.getRequest().getMethod() == HttpMethod.HEAD) {
            return (MutableHttpResponse<Object>) response;
        }
        return (MutableHttpResponse<Object>) response
            .contentType(jsonBodyProvider.contentType())
            .body(jsonBodyProvider.body(errorContext, response));
    }
}
