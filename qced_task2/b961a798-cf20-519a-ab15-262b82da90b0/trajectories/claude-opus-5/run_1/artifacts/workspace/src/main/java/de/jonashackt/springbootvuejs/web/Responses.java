package de.jonashackt.springbootvuejs.web;

import io.vertx.core.buffer.Buffer;
import io.vertx.core.http.HttpHeaders;
import io.vertx.core.http.HttpMethod;
import io.vertx.core.http.HttpServerResponse;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

import java.nio.charset.StandardCharsets;
import java.util.List;

/** Writes the response bodies of successful requests. */
@ApplicationScoped
public class Responses {

    private final Json json;
    private final ErrorResponses errorResponses;

    @Inject
    Responses(Json json, ErrorResponses errorResponses) {
        this.json = json;
        this.errorResponses = errorResponses;
    }

    /** Answers with a text payload, written as the media type the request accepts. */
    public void text(RoutingContext context, String body) {
        MediaRange selected = ContentNegotiation.select(ContentNegotiation.accepted(context), ContentNegotiation.TEXT);
        if (selected == null) {
            errorResponses.send(context, 406);
            return;
        }
        MediaRange contentType = selected.isJson() ? selected : selected.withCharsetIfAbsent("UTF-8");
        write(context, 200, contentType, body.getBytes(contentType.charsetOrDefault(StandardCharsets.UTF_8)));
    }

    /** Answers with a JSON payload, written as the JSON media type the request accepts. */
    public void json(RoutingContext context, int status, Object body) {
        writeJson(context, status, body, ContentNegotiation.JSON, false);
    }

    /** Answers with the JSON payload of a management endpoint. */
    void management(RoutingContext context, Object body) {
        writeJson(context, 200, body, ContentNegotiation.MANAGEMENT, true);
    }

    private void writeJson(RoutingContext context, int status, Object body, List<MediaRange> producible,
            boolean failOnUnwritableCharset) {
        MediaRange selected = ContentNegotiation.select(ContentNegotiation.accepted(context), producible);
        if (selected == null) {
            errorResponses.send(context, 406);
            return;
        }
        if (!selected.hasWritableJsonCharset()) {
            if (failOnUnwritableCharset) {
                write(context, 500, null, new byte[0]);
            } else {
                errorResponses.send(context, 406);
            }
            return;
        }
        write(context, status, selected, json.write(body, selected.charsetOrDefault(StandardCharsets.UTF_8)));
    }

    /** Writes a response, leaving out the body of a {@code HEAD} request. */
    static void write(RoutingContext context, int status, MediaRange contentType, byte[] body) {
        HttpServerResponse response = context.response().setStatusCode(status);
        if (contentType != null) {
            response.putHeader(HttpHeaders.CONTENT_TYPE, contentType.headerValue());
        }
        if (context.request().method() == HttpMethod.HEAD) {
            response.putHeader(HttpHeaders.CONTENT_LENGTH, String.valueOf(body.length)).end();
        } else {
            response.end(Buffer.buffer(body));
        }
    }
}
