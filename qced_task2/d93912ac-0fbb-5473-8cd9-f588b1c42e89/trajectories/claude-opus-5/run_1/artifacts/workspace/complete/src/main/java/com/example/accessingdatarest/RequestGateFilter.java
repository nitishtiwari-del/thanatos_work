package com.example.accessingdatarest;

import io.vertx.core.http.HttpServerRequest;
import jakarta.ws.rs.container.ContainerRequestContext;
import jakarta.ws.rs.core.Response;
import org.jboss.resteasy.reactive.server.ServerRequestFilter;

/**
 * Turns away the requests that never reach a resource: cross-origin requests, which the service
 * does not take, and addresses carrying a segment with nothing in it, which name no resource.
 */
public class RequestGateFilter {

	@ServerRequestFilter(preMatching = true)
	public Response gate(ContainerRequestContext request, HttpServerRequest wire) {
		if (isCrossOriginPreflight(request)) {
			request.setProperty(ResponseWireFilter.SUPPRESS_CONTENT_TYPE, Boolean.TRUE);
			return Response.status(403).entity("Invalid CORS request").build();
		}
		if (hasEmptySegment(wire.path())) {
			return ErrorPayload.reported(404, wire.path(), request.getHeaderString("Accept")).build();
		}
		return null;
	}

	private static boolean isCrossOriginPreflight(ContainerRequestContext request) {
		return "OPTIONS".equals(request.getMethod()) && request.getHeaderString("Origin") != null
				&& request.getHeaderString("Access-Control-Request-Method") != null;
	}

	/** {@code /people/} and {@code /people//1} name nothing, where {@code /} names the index. */
	private static boolean hasEmptySegment(String path) {
		return path.length() > 1 && (path.endsWith("/") || path.contains("//"));
	}
}
