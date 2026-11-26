package com.example.accessingdatarest.rest;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.Map;

import jakarta.enterprise.context.ApplicationScoped;
import jakarta.enterprise.event.Observes;
import jakarta.ws.rs.core.HttpHeaders;
import jakarta.ws.rs.core.MediaType;
import jakarta.ws.rs.core.Response;

import io.vertx.core.MultiMap;
import io.vertx.core.buffer.Buffer;
import io.vertx.core.http.HttpMethod;
import io.vertx.core.http.HttpServerRequest;
import io.vertx.core.http.HttpServerResponse;
import io.vertx.ext.web.Router;
import io.vertx.ext.web.RoutingContext;

/**
 * The conventions the HTTP server holds to around the endpoints: status lines carry no reason,
 * answers state the request headers they vary on, headers are written under their usual spelling
 * and in a fixed order, and requests the server will not route are refused before any endpoint
 * runs.
 */
@ApplicationScoped
public class HttpConventions {

	/** Set on a request whose answer is written before the headers it varies on are decided. */
	public static final String VARY_UNKNOWN = "vary.unknown";

	/** Set on a request whose answer is written by a writer that names no format. */
	public static final String TYPE_UNNAMED = "type.unnamed";

	/** The order headers are written in; any other header follows them, in the order it was set. */
	private static final List<String> HEADER_ORDER = List.of("Vary", "Accept", "Allow", "Accept-Patch", "Link",
			"Location", "ETag", "Content-Type", "Content-Language", "Content-Length", "Transfer-Encoding");

	/** The request headers every answer is allowed to differ on. */
	private static final List<String> VARIANTS = List.of("Origin", "Access-Control-Request-Method",
			"Access-Control-Request-Headers");

	private static final String SERVED_METHODS = "HEAD, DELETE, POST, GET, OPTIONS, PUT";

	void install(@Observes Router router) {
		router.route().order(Integer.MIN_VALUE).handler(this::apply);
	}

	private void apply(RoutingContext context) {
		HttpServerRequest request = context.request();
		HttpServerResponse response = context.response();
		response.setStatusMessage("");
		context.addHeadersEndHandler(ignored -> rewrite(context, response.headers()));
		if (request.method() == HttpMethod.TRACE) {
			context.put(VARY_UNKNOWN, true);
			response.setStatusCode(Response.Status.METHOD_NOT_ALLOWED.getStatusCode())
					.putHeader(HttpHeaders.ALLOW, SERVED_METHODS)
					.end();
			return;
		}
		if (!readable(request.getHeader(HttpHeaders.ACCEPT))) {
			context.put(VARY_UNKNOWN, true);
			response.setStatusCode(Response.Status.INTERNAL_SERVER_ERROR.getStatusCode()).end();
			return;
		}
		String path = request.path();
		if (path.length() > 1 && (path.endsWith("/") || path.contains("//"))) {
			report(context);
			return;
		}
		context.next();
	}

	/** A request stating formats that cannot be read is refused before it reaches an endpoint. */
	private static boolean readable(String accept) {
		if (accept == null) {
			return true;
		}
		try {
			for (String type : accept.split(",")) {
				MediaType.valueOf(type.trim());
			}
			return true;
		}
		catch (IllegalArgumentException ex) {
			return false;
		}
	}

	/**
	 * Reports an address the server does not route, in the format the request accepts; an address
	 * holding an empty segment or ending in a separator names no resource.
	 */
	private static void report(RoutingContext context) {
		HttpServerRequest request = context.request();
		Response.Status status = Response.Status.NOT_FOUND;
		ErrorDocuments.Rendering rendering = ErrorDocuments.render(status.getStatusCode(), status.getReasonPhrase(),
				request.path(), MediaTypes.accepted(request.getHeader(HttpHeaders.ACCEPT)));
		HttpServerResponse response = context.response().setStatusCode(status.getStatusCode());
		if (rendering.type() != null) {
			response.putHeader(HttpHeaders.CONTENT_TYPE, rendering.type().toString());
		}
		response.end(Buffer.buffer(rendering.body()));
	}

	private static void rewrite(RoutingContext context, MultiMap headers) {
		if (context.get(TYPE_UNNAMED) != null) {
			headers.remove(HttpHeaders.CONTENT_TYPE);
		}
		if (context.get(VARY_UNKNOWN) == null) {
			VARIANTS.forEach(variant -> headers.add(HttpHeaders.VARY, variant));
		}
		List<Map.Entry<String, String>> written = new ArrayList<>(headers.entries());
		written.sort(Comparator.comparingInt(header -> position(header.getKey())));
		headers.clear();
		written.forEach(header -> headers.add(spelling(header.getKey()), header.getValue()));
	}

	private static int position(String header) {
		int position = HEADER_ORDER.indexOf(spelling(header));
		return position < 0 ? HEADER_ORDER.size() : position;
	}

	private static String spelling(String header) {
		for (String known : HEADER_ORDER) {
			if (known.equalsIgnoreCase(header)) {
				return known;
			}
		}
		return header;
	}
}
